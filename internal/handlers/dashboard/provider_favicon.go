package dashboard

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"9router/proxy/internal/handlerutil"
)

// Favicon proxy for cited sources.
//
// The dashboard may only load assets from the gateway's own origin (§6.G), but
// a cited source's favicon lives on the source's host. The browser therefore
// asks the gateway (GET /api/providers/favicon?url=<origin>) and the gateway
// fetches it, with the same SSRF refusal the media lanes apply and a bounded
// in-memory cache so one page of citations costs one fetch per host, not one
// per render.

const (
	faviconFetchTimeout = 5 * time.Second
	faviconMaxBytes     = 256 * 1024
	faviconCacheTTL     = 24 * time.Hour
	// faviconCacheMax bounds the map on the small target (§4.G): entries are
	// tiny, but an unbounded map keyed by a client-supplied host is a leak.
	faviconCacheMax = 512
)

type faviconEntry struct {
	body        []byte
	contentType string
	fetchedAt   time.Time
}

var (
	faviconCacheMu sync.Mutex
	faviconCache   = map[string]faviconEntry{}
	// assertFaviconURL is swapped in tests: httptest origins are loopback and
	// the production guard refuses those on purpose.
	assertFaviconURL = handlerutil.AssertPublicURL
)

// faviconLinkRE finds the first <link ... rel="...icon..." ... href="...">.
var faviconLinkRE = regexp.MustCompile(`(?i)<link[^>]+rel=["']?[^"'>]*icon[^"'>]*["']?[^>]*>`)
var faviconHrefRE = regexp.MustCompile(`(?i)href=["']([^"']+)["']`)

// HandleProviderFavicon serves one origin's favicon from the gateway's own
// origin. Only the scheme+host of ?url is used: an origin, not a path, so the
// endpoint cannot be turned into a general fetcher.
func (h *DashboardHandler) HandleProviderFavicon(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("url"))
	if raw == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing url")
		return
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "url must be an http(s) origin")
		return
	}
	origin := parsed.Scheme + "://" + parsed.Host
	if err := assertFaviconURL(origin + "/"); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if entry, ok := cachedFavicon(origin); ok {
		writeFavicon(w, entry)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), faviconFetchTimeout)
	defer cancel()
	entry, err := fetchFavicon(ctx, origin)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "no favicon at "+origin)
		return
	}
	storeFavicon(origin, entry)
	writeFavicon(w, entry)
}

func cachedFavicon(origin string) (faviconEntry, bool) {
	faviconCacheMu.Lock()
	defer faviconCacheMu.Unlock()
	entry, ok := faviconCache[origin]
	if !ok || time.Since(entry.fetchedAt) > faviconCacheTTL {
		return faviconEntry{}, false
	}
	return entry, true
}

func storeFavicon(origin string, entry faviconEntry) {
	faviconCacheMu.Lock()
	defer faviconCacheMu.Unlock()
	if len(faviconCache) >= faviconCacheMax {
		// Drop the oldest half in one pass rather than evicting per insert.
		keys := make([]string, 0, len(faviconCache))
		for key := range faviconCache {
			keys = append(keys, key)
		}
		slices.SortFunc(keys, func(a, b string) int { return faviconCache[a].fetchedAt.Compare(faviconCache[b].fetchedAt) })
		for _, key := range keys[:len(keys)/2] {
			delete(faviconCache, key)
		}
	}
	faviconCache[origin] = entry
}

func writeFavicon(w http.ResponseWriter, entry faviconEntry) {
	w.Header().Set("Content-Type", entry.contentType)
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(faviconCacheTTL.Seconds())))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(entry.body)
}

// fetchFavicon tries /favicon.ico first, then the page's <link rel="icon">.
func fetchFavicon(ctx context.Context, origin string) (faviconEntry, error) {
	client := &http.Client{Timeout: faviconFetchTimeout}
	get := func(target string) ([]byte, string, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, "", err
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return nil, "", fmt.Errorf("%s answered %d", target, res.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, faviconMaxBytes))
		if err != nil {
			return nil, "", err
		}
		return body, res.Header.Get("Content-Type"), nil
	}
	if body, ct, err := get(origin + "/favicon.ico"); err == nil && len(body) > 0 {
		return faviconEntry{body: body, contentType: faviconContentType(ct), fetchedAt: time.Now()}, nil
	}
	page, _, err := get(origin + "/")
	if err != nil {
		return faviconEntry{}, err
	}
	link := faviconLinkRE.FindString(string(page))
	if link == "" {
		return faviconEntry{}, fmt.Errorf("no icon link at %s", origin)
	}
	href := faviconHrefRE.FindStringSubmatch(link)
	if len(href) < 2 {
		return faviconEntry{}, fmt.Errorf("icon link without href at %s", origin)
	}
	base, err := url.Parse(origin + "/")
	if err != nil {
		return faviconEntry{}, err
	}
	target, err := url.Parse(href[1])
	if err != nil {
		return faviconEntry{}, err
	}
	body, ct, err := get(base.ResolveReference(target).String())
	if err != nil {
		return faviconEntry{}, err
	}
	if len(body) == 0 {
		return faviconEntry{}, fmt.Errorf("empty favicon at %s", origin)
	}
	return faviconEntry{body: body, contentType: faviconContentType(ct), fetchedAt: time.Now()}, nil
}

// faviconContentType keeps an image type the origin declared, and refuses to
// relay a page as if it were an icon.
func faviconContentType(ct string) string {
	ct = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	if strings.HasPrefix(ct, "image/") {
		return ct
	}
	return "image/x-icon"
}
