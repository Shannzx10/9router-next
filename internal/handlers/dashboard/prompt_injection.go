package dashboard

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"9router/proxy/internal/handlers/chat"
	"9router/proxy/internal/handlerutil"
)

// Prompt Injection management (9Router Pro port) — the dashboard surface for
// the kv data the chat engine's injection stack consumes (see
// internal/handlers/chat/prompt_injection.go and
// .changes/1740-prompt-injection-ui.md). Storage is exactly Pro's shape:
//
//	scope "promptInjections": "global" → entry, "byKey" → {apiKeyId: entry},
//	  "variants" → {name: entry + model}, "prompts" → {model: entry}
//	  (legacy per-model map the Go engine still honours),
//	  "byKeyModel" → {apiKeyId: {model: entry}}
//	scope "promptPresets": "list" → [template] (library only, never fired)
//
// entry = {mode, content, turns, position, enabled, updatedAt, templateName,
// name}. Cleaning mirrors Pro's promptInjectRepo.js cleanEntry /
// cleanVariantName / cleanSamplingParams. Writes replace only the targeted
// coordinate inside its kv row: sibling entries are carried as raw JSON, so
// saving one variant never rewrites another entry's stored bytes (the engine
// cleans on read anyway).

const (
	promptInjectionScope = "promptInjections"
	promptPresetsScope   = "promptPresets"
	// A prompt is often a pasted document; the ceiling matches the jailbreak
	// surface's, generous while still bounded.
	maxPromptInjectionBodyBytes = 512 * 1024
	injectMaxTurns              = 50
	injectMaxVariantName        = 80
)

// injectTurnJSON is one scripted turn of a "chat" mode entry.
type injectTurnJSON struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// injectSamplingJSON is a variant's locked sampling params (Pro R7).
type injectSamplingJSON struct {
	Temperature *float64 `json:"temperature,omitempty"`
	TopP        *float64 `json:"top_p,omitempty"`
	MaxTokens   *float64 `json:"max_tokens,omitempty"`
}

// injectEntryJSON is the cleaned, stored shape of one injection entry. It
// doubles as the wire shape of the GET document and of save responses.
type injectEntryJSON struct {
	Mode         string           `json:"mode"`
	Content      string           `json:"content"`
	Turns        []injectTurnJSON `json:"turns"`
	Position     string           `json:"position"`
	Enabled      bool             `json:"enabled"`
	UpdatedAt    *string          `json:"updatedAt"`
	TemplateName *string          `json:"templateName"`
	Name         *string          `json:"name"`
}

// injectVariantJSON is a cleaned variant: an entry plus its backing target.
type injectVariantJSON struct {
	Mode         string              `json:"mode"`
	Content      string              `json:"content"`
	Turns        []injectTurnJSON    `json:"turns"`
	Position     string              `json:"position"`
	Enabled      bool                `json:"enabled"`
	UpdatedAt    *string             `json:"updatedAt"`
	TemplateName *string             `json:"templateName"`
	Name         *string             `json:"name"`
	Model        string              `json:"model"`
	ComboID      *string             `json:"comboId"`
	Sampling     *injectSamplingJSON `json:"sampling,omitempty"`
}

// injectTemplateJSON is one promptPresets entry: a named library prompt.
type injectTemplateJSON struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Mode         string           `json:"mode"`
	Content      string           `json:"content"`
	Turns        []injectTurnJSON `json:"turns"`
	Position     string           `json:"position"`
	Enabled      bool             `json:"enabled"`
	UpdatedAt    *string          `json:"updatedAt"`
	TemplateName *string          `json:"templateName"`
}

// injectEntryRaw is the permissive parse shape for stored or submitted
// entries: every field optional, cleaning decides what survives.
type injectEntryRaw struct {
	Mode         string              `json:"mode"`
	Content      string              `json:"content"`
	Turns        []injectTurnJSON    `json:"turns"`
	Position     string              `json:"position"`
	Enabled      *bool               `json:"enabled"`
	UpdatedAt    *string             `json:"updatedAt"`
	TemplateName *string             `json:"templateName"`
	Name         *string             `json:"name"`
	Label        *string             `json:"label"`
	Model        string              `json:"model"`
	ComboID      *string             `json:"comboId"`
	Sampling     *injectSamplingJSON `json:"sampling"`
}

func trimmedPtr(raw *string, maxLen int) *string {
	if raw == nil {
		return nil
	}
	v := strings.TrimSpace(*raw)
	if v == "" {
		return nil
	}
	if len(v) > maxLen {
		v = v[:maxLen]
	}
	return &v
}

// cleanInjectTurns mirrors Pro cleanTurns: user/assistant only, non-empty
// content, capped at injectMaxTurns.
func cleanInjectTurns(raw []injectTurnJSON) []injectTurnJSON {
	out := make([]injectTurnJSON, 0, len(raw))
	for _, t := range raw {
		if t.Role != "user" && t.Role != "assistant" {
			continue
		}
		if strings.TrimSpace(t.Content) == "" {
			continue
		}
		out = append(out, t)
		if len(out) >= injectMaxTurns {
			break
		}
	}
	return out
}

// cleanInjectEntryForRead mirrors Pro cleanEntry: a "chat" entry needs at
// least one valid turn, a "single" entry needs non-empty content; anything
// else cleans to nil. updatedAt is carried from the stored row.
func cleanInjectEntryForRead(raw *injectEntryRaw) *injectEntryJSON {
	if raw == nil {
		return nil
	}
	base := injectEntryJSON{
		Position:     "append",
		Enabled:      raw.Enabled == nil || *raw.Enabled,
		UpdatedAt:    raw.UpdatedAt,
		TemplateName: trimmedPtr(raw.TemplateName, 80),
	}
	if raw.Position == "prepend" {
		base.Position = "prepend"
	}
	if name := trimmedPtr(raw.Name, 80); name != nil {
		base.Name = name
	} else if label := trimmedPtr(raw.Label, 80); label != nil {
		base.Name = label
	}
	if raw.Mode == "chat" {
		turns := cleanInjectTurns(raw.Turns)
		if len(turns) == 0 {
			return nil
		}
		base.Mode = "chat"
		base.Content = ""
		base.Turns = turns
		return &base
	}
	if strings.TrimSpace(raw.Content) == "" {
		return nil
	}
	base.Mode = "single"
	base.Content = raw.Content
	base.Turns = []injectTurnJSON{}
	return &base
}

// stampInjectEntry cleans a submitted entry for storage, stamping a fresh
// updatedAt (Pro's stamp()). Nil means the submission is not a valid entry.
func stampInjectEntry(raw *injectEntryRaw) *injectEntryJSON {
	if raw == nil {
		return nil
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	cp := *raw
	cp.UpdatedAt = &now
	return cleanInjectEntryForRead(&cp)
}

// cleanInjectSampling mirrors Pro cleanSamplingParams: invalid fields are
// dropped, never clamped; nil when nothing valid remains.
func cleanInjectSampling(raw *injectSamplingJSON) *injectSamplingJSON {
	if raw == nil {
		return nil
	}
	out := &injectSamplingJSON{}
	if raw.Temperature != nil && *raw.Temperature >= 0 && *raw.Temperature <= 2 {
		out.Temperature = raw.Temperature
	}
	if raw.TopP != nil && *raw.TopP > 0 && *raw.TopP <= 1 {
		out.TopP = raw.TopP
	}
	if raw.MaxTokens != nil && *raw.MaxTokens >= 1 && *raw.MaxTokens <= 1000000 &&
		*raw.MaxTokens == float64(int64(*raw.MaxTokens)) {
		out.MaxTokens = raw.MaxTokens
	}
	if out.Temperature == nil && out.TopP == nil && out.MaxTokens == nil {
		return nil
	}
	return out
}

// cleanInjectVariantName mirrors Pro cleanVariantName: non-empty after trim,
// at most 80 chars, never containing "/" (that would make it a
// provider/model value, not a variant name).
func cleanInjectVariantName(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > injectMaxVariantName || strings.Contains(name, "/") {
		return ""
	}
	return name
}

// isReservedInjectVariantName mirrors Pro isReservedVariantName: "global"
// and "user" collide with the resolver's stack entry names.
func isReservedInjectVariantName(name string) bool {
	return name == "global" || name == "user"
}

// cleanInjectVariant mirrors Pro cleanVariantEntry.
func cleanInjectVariant(raw *injectEntryRaw) *injectVariantJSON {
	if raw == nil {
		return nil
	}
	backing := strings.TrimSpace(raw.Model)
	if backing == "" {
		return nil
	}
	entry := cleanInjectEntryForRead(raw)
	if entry == nil {
		return nil
	}
	out := &injectVariantJSON{
		Mode: entry.Mode, Content: entry.Content, Turns: entry.Turns,
		Position: entry.Position, Enabled: entry.Enabled, UpdatedAt: entry.UpdatedAt,
		TemplateName: entry.TemplateName, Name: entry.Name,
		Model: backing, ComboID: raw.ComboID,
	}
	if s := cleanInjectSampling(raw.Sampling); s != nil {
		out.Sampling = s
	}
	return out
}

// --- storage helpers -------------------------------------------------------

// readInjectKV returns one raw kv value of the promptInjections scope (""
// when absent).
func (h *DashboardHandler) readInjectKV(ctx context.Context, key string) (string, error) {
	return h.Repo.GetKVContext(ctx, promptInjectionScope, key)
}

// parseInjectRawMap parses a stored JSON object into raw entries for the
// cleaned read view. Invalid JSON reads as an empty map (the engine fails
// open the same way).
func parseInjectRawMap(value string) map[string]*injectEntryRaw {
	out := map[string]*injectEntryRaw{}
	if value == "" {
		return out
	}
	var raw map[string]*injectEntryRaw
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return out
	}
	for k, v := range raw {
		if v != nil {
			out[k] = v
		}
	}
	return out
}

func cleanInjectEntryMap(raw map[string]*injectEntryRaw) map[string]*injectEntryJSON {
	out := map[string]*injectEntryJSON{}
	for name, entry := range raw {
		if name == "" {
			continue
		}
		if e := cleanInjectEntryForRead(entry); e != nil {
			out[name] = e
		}
	}
	return out
}

func cleanInjectKeyModelMap(value string) map[string]map[string]*injectEntryJSON {
	out := map[string]map[string]*injectEntryJSON{}
	if value == "" {
		return out
	}
	var raw map[string]map[string]*injectEntryRaw
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return out
	}
	for keyID, models := range raw {
		cleaned := cleanInjectEntryMap(models)
		if keyID != "" && len(cleaned) > 0 {
			out[keyID] = cleaned
		}
	}
	return out
}

func cleanInjectVariantMap(value string) map[string]*injectVariantJSON {
	out := map[string]*injectVariantJSON{}
	for name, rawEntry := range parseInjectRawMap(value) {
		cleanName := cleanInjectVariantName(name)
		if cleanName == "" {
			continue
		}
		if v := cleanInjectVariant(rawEntry); v != nil {
			out[cleanName] = v
		}
	}
	return out
}

func cleanInjectTemplates(value string) []*injectTemplateJSON {
	out := []*injectTemplateJSON{}
	if value == "" {
		return out
	}
	var rawList []*injectEntryRawWithID
	if err := json.Unmarshal([]byte(value), &rawList); err != nil {
		return out
	}
	for _, raw := range rawList {
		if t := cleanInjectTemplate(raw); t != nil {
			out = append(out, t)
		}
	}
	return out
}

// injectEntryRawWithID is a stored template: an entry plus id/name identity.
type injectEntryRawWithID struct {
	injectEntryRaw
	ID string `json:"id"`
}

// cleanInjectTemplate mirrors Pro cleanTemplate: id and name are required,
// and the entry itself must clean.
func cleanInjectTemplate(raw *injectEntryRawWithID) *injectTemplateJSON {
	if raw == nil {
		return nil
	}
	id := strings.TrimSpace(raw.ID)
	name := ""
	if raw.Name != nil {
		name = strings.TrimSpace(*raw.Name)
		if len(name) > 80 {
			name = name[:80]
		}
	}
	if id == "" || name == "" {
		return nil
	}
	entry := cleanInjectEntryForRead(&raw.injectEntryRaw)
	if entry == nil {
		return nil
	}
	return &injectTemplateJSON{
		ID: id, Name: name, Mode: entry.Mode, Content: entry.Content,
		Turns: entry.Turns, Position: entry.Position, Enabled: entry.Enabled,
		UpdatedAt: entry.UpdatedAt, TemplateName: entry.TemplateName,
	}
}

// rawInjectObject parses a stored kv value into its raw JSON object form so
// a write can replace one key without re-serialising its siblings.
func rawInjectObject(value string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if value == "" {
		return out
	}
	if err := json.Unmarshal([]byte(value), &out); err != nil {
		return map[string]json.RawMessage{}
	}
	if out == nil {
		return map[string]json.RawMessage{}
	}
	return out
}

// writeInjectKV marshals and stores one kv row of the injection scope.
func (h *DashboardHandler) writeInjectKV(ctx context.Context, key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return h.Repo.SetKVContext(ctx, promptInjectionScope, key, string(data))
}

// newInjectTemplateID mirrors Pro's generated template id shape.
func newInjectTemplateID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "tpl-" + strconv.FormatInt(time.Now().UnixMilli(), 36)
	}
	n := binary.LittleEndian.Uint64(b[:])
	return "tpl-" + strconv.FormatInt(time.Now().UnixMilli(), 36) + "-" + strconv.FormatUint(n%2176782336, 36)
}

// --- GET -------------------------------------------------------------------

type promptInjectionKeyRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type promptInjectionDoc struct {
	Global     *injectEntryJSON                       `json:"global"`
	ByKey      map[string]*injectEntryJSON            `json:"byKey"`
	Prompts    map[string]*injectEntryJSON            `json:"prompts"`
	ByKeyModel map[string]map[string]*injectEntryJSON `json:"byKeyModel"`
	Variants   map[string]*injectVariantJSON          `json:"variants"`
	Templates  []*injectTemplateJSON                  `json:"templates"`
	Models     []string                               `json:"models"`
	Combos     []string                               `json:"combos"`
	Keys       []promptInjectionKeyRef                `json:"keys"`
}

// HandleGetPromptInjection serves GET /api/prompt-injection: the full
// cleaned document plus the picker catalogues (routable model ids, combo
// names, API key id/name pairs — never key material).
func (h *DashboardHandler) HandleGetPromptInjection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	doc := &promptInjectionDoc{
		ByKey: map[string]*injectEntryJSON{}, Prompts: map[string]*injectEntryJSON{},
		ByKeyModel: map[string]map[string]*injectEntryJSON{},
		Variants:   map[string]*injectVariantJSON{},
		Templates:  []*injectTemplateJSON{},
		Models:     []string{}, Combos: []string{}, Keys: []promptInjectionKeyRef{},
	}
	read := func(key string) string {
		v, err := h.Repo.GetKVContext(ctx, promptInjectionScope, key)
		if err != nil {
			return ""
		}
		return v
	}
	if v := read("global"); v != "" {
		var raw injectEntryRaw
		if err := json.Unmarshal([]byte(v), &raw); err == nil {
			doc.Global = cleanInjectEntryForRead(&raw)
		}
	}
	doc.ByKey = cleanInjectEntryMap(parseInjectRawMap(read("byKey")))
	doc.Prompts = cleanInjectEntryMap(parseInjectRawMap(read("prompts")))
	doc.ByKeyModel = cleanInjectKeyModelMap(read("byKeyModel"))
	doc.Variants = cleanInjectVariantMap(read("variants"))
	if v, err := h.Repo.GetKVContext(ctx, promptPresetsScope, "list"); err == nil {
		doc.Templates = cleanInjectTemplates(v)
	}

	// Picker catalogues are derived data: a failure here degrades the
	// pickers to free text rather than blocking edits to stored data.
	chatH := chat.NewChatHandler(h.Repo, nil)
	result := chatH.BuildModelsListResult(ctx, chat.ListModeCatalog)
	seen := map[string]bool{}
	for _, m := range result.Models {
		if m.ID != "" && !seen[m.ID] {
			seen[m.ID] = true
			doc.Models = append(doc.Models, m.ID)
		}
	}
	sort.Strings(doc.Models)
	if combos, err := h.Repo.GetCombos(); err == nil {
		for _, c := range combos {
			if c != nil && c.Name != "" {
				doc.Combos = append(doc.Combos, c.Name)
			}
		}
		sort.Strings(doc.Combos)
	}
	if keys, err := h.Repo.GetApiKeys(); err == nil {
		for _, k := range keys {
			if k == nil || k.ID == "" {
				continue
			}
			ref := promptInjectionKeyRef{ID: k.ID}
			if k.Name != nil {
				ref.Name = *k.Name
			}
			doc.Keys = append(doc.Keys, ref)
		}
	}
	handlerutil.WriteJSON(w, http.StatusOK, doc)
}
