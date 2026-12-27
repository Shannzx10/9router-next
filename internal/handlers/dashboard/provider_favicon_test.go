package dashboard

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

// allowLoopback lets the handler fetch an httptest origin: the production
// guard refuses loopback on purpose, so only the assertion is swapped.
func allowLoopback(t *testing.T) {
	t.Helper()
	orig := assertFaviconURL
	assertFaviconURL = func(string) error { return nil }
	t.Cleanup(func() { assertFaviconURL = orig })
}

func clearFaviconCache(t *testing.T) {
	t.Helper()
	faviconCacheMu.Lock()
	faviconCache = map[string]faviconEntry{}
	faviconCacheMu.Unlock()
}

func faviconRequest(t *testing.T, h *DashboardHandler, raw string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/providers/favicon?url="+url.QueryEscape(raw), nil)
	rec := httptest.NewRecorder()
	h.HandleProviderFavicon(rec, req)
	return rec
}

func TestProviderFaviconFetchesAndCaches(t *testing.T) {
	allowLoopback(t)
	clearFaviconCache(t)

	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/favicon.ico" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("\x89PNG-fake"))
	}))
	defer origin.Close()

	h := &DashboardHandler{}
	rec := faviconRequest(t, h, origin.URL)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", got)
	}
	if rec.Body.Len() == 0 {
		t.Error("empty favicon body")
	}

	// The second read is served from the cache: one upstream fetch per host.
	_ = faviconRequest(t, h, origin.URL)
	if got := hits.Load(); got != 1 {
		t.Errorf("upstream hits = %d, want 1 (cached)", got)
	}
}

func TestProviderFaviconFallsBackToIconLink(t *testing.T) {
	allowLoopback(t)
	clearFaviconCache(t)

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/favicon.ico":
			http.NotFound(w, r)
		case "/":
			_, _ = w.Write([]byte(`<html><head><link rel="icon" href="/icon.png"></head></html>`))
		case "/icon.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer origin.Close()

	rec := faviconRequest(t, &DashboardHandler{}, origin.URL)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	if rec.Body.String() != "png-bytes" {
		t.Errorf("body = %q, want the linked icon", rec.Body.String())
	}
}

// The production guard (not swapped here) must refuse a private origin: the
// proxy fetches on behalf of the browser, so it is an SSRF surface.
func TestProviderFaviconRefusesPrivateOrigin(t *testing.T) {
	clearFaviconCache(t)
	rec := faviconRequest(t, &DashboardHandler{}, "http://127.0.0.1:9/")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body)
	}
}

func TestFaviconContentTypeRefusesNonImage(t *testing.T) {
	if got := faviconContentType("text/html; charset=utf-8"); got != "image/x-icon" {
		t.Errorf("text/html relayed as %q, want image/x-icon", got)
	}
	if got := faviconContentType("image/svg+xml"); got != "image/svg+xml" {
		t.Errorf("image/svg+xml = %q", got)
	}
}
