package chat

import (
	"context"
	json "encoding/json/v2"
	"slices"
	"strings"
	"time"

	"9router/proxy/internal/handlers/shared"
	"9router/proxy/internal/log"
	"9router/proxy/internal/middleware"
	"9router/proxy/internal/providers"
	"9router/proxy/internal/translator"
)

// Prompt Injection, ported from 9Router Pro (giienew/9router-pro). This is a
// Pro-only operator feature, NOT upstream decolua/9router parity — see
// .changes/1739-prompt-injection-pro-port.md. Behavioural spec: Pro's
// src/lib/db/repos/promptInjectRepo.js (storage + selection) and
// open-sse/handlers/chatCore.js + open-sse/rtk/systemInject.js (application).
//
// Injections live in the kv scope "promptInjections", attached by target
// coordinate: a global entry, a per-API-key entry, a per-model entry, a
// per-model+key entry, and VARIANTS — custom-named models backed by exactly
// one provider/model or combo, served WITH the variant's prompt while the
// raw backing model stays undisturbed. A request stacks its matches least
// to most specific: global → key → variant → model → model+key. A variant
// pick suppresses the model scopes: the variant is a different model
// identity, and the raw model's prompt must never leak into it.
//
// The combo layer of Pro's stack is deliberately not stacked here: this
// codebase already injects a combo's own custom prompt in
// handleComboFallback (combo_fallback_chat.go), before any attempt runs.
//
// Everything here is fail-open: a storage error or a malformed entry
// resolves to no injection, never to a failed request.

const (
	injectScope          = "promptInjections"
	injectSnapshotTTL    = 3 * time.Second
	injectMaxTurns       = 50
	injectVariantMaxHops = 8 // Pro VARIANT_COMBO_MAX_DEPTH
)

// injectTurn is one scripted conversation turn of a "chat" mode entry.
type injectTurn struct {
	Role    string
	Content string
}

// injectEntry is one cleaned injection: either a single system prompt
// ("single") or a scripted fake-history conversation ("chat").
type injectEntry struct {
	Mode     string // "single" | "chat"
	Content  string
	Turns    []injectTurn
	Position string // "prepend" | "append"
	Enabled  bool
}

// injectVariant is a cleaned variant: an entry plus its backing target and
// optional locked sampling params.
type injectVariant struct {
	injectEntry
	Model    string
	Sampling *shared.VariantSampling
}

// injectSnapshot is the cleaned, request-ready view of the whole
// "promptInjections" scope, cached for injectSnapshotTTL like Pro's
// resolver snapshot.
type injectSnapshot struct {
	at         time.Time
	global     *injectEntry
	byKey      map[string]*injectEntry
	byModel    map[string]*injectEntry
	byKeyModel map[string]map[string]*injectEntry
	variants   map[string]*injectVariant
}

func (s *injectSnapshot) empty() bool {
	return s == nil || (s.global == nil && len(s.byKey) == 0 && len(s.byModel) == 0 &&
		len(s.byKeyModel) == 0 && len(s.variants) == 0)
}

// rawInjectEntry mirrors the stored JSON shape of one entry (and, with
// Model/Sampling set, of one variant).
type rawInjectEntry struct {
	Mode     string             `json:"mode"`
	Content  string             `json:"content"`
	Turns    []rawInjectTurn    `json:"turns"`
	Position string             `json:"position"`
	Enabled  *bool              `json:"enabled"`
	Model    string             `json:"model"`
	Sampling *rawInjectSampling `json:"sampling"`
}

type rawInjectTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type rawInjectSampling struct {
	Temperature *float64 `json:"temperature"`
	TopP        *float64 `json:"top_p"`
	MaxTokens   *float64 `json:"max_tokens"`
}

// cleanInjectTurns keeps only user/assistant turns with non-empty content,
// capped at injectMaxTurns (Pro cleanTurns).
func cleanInjectTurns(raw []rawInjectTurn) []injectTurn {
	out := make([]injectTurn, 0, len(raw))
	for _, t := range raw {
		if t.Role != "user" && t.Role != "assistant" {
			continue
		}
		if strings.TrimSpace(t.Content) == "" {
			continue
		}
		out = append(out, injectTurn{Role: t.Role, Content: t.Content})
		if len(out) >= injectMaxTurns {
			break
		}
	}
	return out
}

// cleanInjectSampling validates locked sampling params (Pro
// cleanSamplingParams): temperature 0–2, top_p (0,1], max_tokens a positive
// integer. Invalid fields are dropped, never clamped.
func cleanInjectSampling(raw *rawInjectSampling) *shared.VariantSampling {
	if raw == nil {
		return nil
	}
	out := &shared.VariantSampling{}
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

// cleanInjectEntry normalizes one stored entry (Pro cleanEntry). A "chat"
// entry needs at least one valid turn; a "single" entry needs non-empty
// content. Anything else cleans to nil and never fires.
func cleanInjectEntry(raw *rawInjectEntry) *injectEntry {
	if raw == nil {
		return nil
	}
	out := &injectEntry{
		Position: "append",
		Enabled:  raw.Enabled == nil || *raw.Enabled,
	}
	if raw.Position == "prepend" {
		out.Position = "prepend"
	}
	if raw.Mode == "chat" {
		turns := cleanInjectTurns(raw.Turns)
		if len(turns) == 0 {
			return nil
		}
		out.Mode = "chat"
		out.Turns = turns
		return out
	}
	if strings.TrimSpace(raw.Content) == "" {
		return nil
	}
	out.Mode = "single"
	out.Content = raw.Content
	return out
}

// cleanInjectVariantName mirrors Pro cleanVariantName: non-empty after
// trim, at most 80 chars, and never containing "/" (a "/" would make it a
// provider/model value, not a variant name).
func cleanInjectVariantName(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > 80 || strings.Contains(name, "/") {
		return "", false
	}
	return name, true
}

// loadInjectSnapshot reads and cleans the whole injection scope, cached on
// the handler for injectSnapshotTTL. Fail-open: any read or parse error
// yields an empty snapshot for this call (uncached, so a transient error
// does not stick).
func (h *ChatHandler) loadInjectSnapshot(ctx context.Context) *injectSnapshot {
	if h == nil || h.Repo == nil {
		return &injectSnapshot{}
	}
	h.injectSnapMu.Lock()
	defer h.injectSnapMu.Unlock()
	if h.injectSnap != nil && time.Since(h.injectSnap.at) < injectSnapshotTTL {
		return h.injectSnap
	}
	snap := &injectSnapshot{at: time.Now()}
	read := func(key string) (string, bool) {
		v, err := h.Repo.GetKVContext(ctx, injectScope, key)
		if err != nil || v == "" {
			return "", false
		}
		return v, true
	}
	if v, ok := read("global"); ok {
		var raw rawInjectEntry
		if err := json.Unmarshal([]byte(v), &raw); err == nil {
			snap.global = cleanInjectEntry(&raw)
		}
	}
	parseMap := func(key string) map[string]*injectEntry {
		out := map[string]*injectEntry{}
		v, ok := read(key)
		if !ok {
			return out
		}
		var rawMap map[string]rawInjectEntry
		if err := json.Unmarshal([]byte(v), &rawMap); err != nil {
			return out
		}
		for name, rawEntry := range rawMap {
			rawEntry := rawEntry
			if e := cleanInjectEntry(&rawEntry); e != nil && name != "" {
				out[name] = e
			}
		}
		return out
	}
	snap.byKey = parseMap("byKey")
	snap.byModel = parseMap("prompts")
	if v, ok := read("byKeyModel"); ok {
		snap.byKeyModel = map[string]map[string]*injectEntry{}
		var rawKM map[string]map[string]rawInjectEntry
		if err := json.Unmarshal([]byte(v), &rawKM); err == nil {
			for keyID, models := range rawKM {
				cleaned := map[string]*injectEntry{}
				for name, rawEntry := range models {
					rawEntry := rawEntry
					if e := cleanInjectEntry(&rawEntry); e != nil && name != "" {
						cleaned[name] = e
					}
				}
				if keyID != "" && len(cleaned) > 0 {
					snap.byKeyModel[keyID] = cleaned
				}
			}
		}
	}
	if v, ok := read("variants"); ok {
		snap.variants = map[string]*injectVariant{}
		var rawVariants map[string]rawInjectEntry
		if err := json.Unmarshal([]byte(v), &rawVariants); err == nil {
			for name, rawEntry := range rawVariants {
				rawEntry := rawEntry
				cleanName, ok := cleanInjectVariantName(name)
				if !ok {
					continue
				}
				backing := strings.TrimSpace(rawEntry.Model)
				if backing == "" {
					continue
				}
				entry := cleanInjectEntry(&rawEntry)
				if entry == nil {
					continue
				}
				snap.variants[cleanName] = &injectVariant{
					injectEntry: *entry,
					Model:       backing,
					Sampling:    cleanInjectSampling(rawEntry.Sampling),
				}
			}
		}
	}
	h.injectSnap = snap
	return snap
}

// injectStackItem is one resolved injection ready to apply, in stack order.
type injectStackItem struct {
	Name     string
	Mode     string // "single" | "chat"
	Text     string
	Turns    []injectTurn
	Position string
}

// selectInjectStack is Pro's selectPromptInjectionsDetailed minus the
// combo layer (handled separately in this codebase, see the file header):
// global → key → variant → model → model+key. A variant hit — the pick
// identity is a bare name present in the variants map and enabled —
// suppresses the model scopes. Model scopes match exactly one key: the
// resolved "provider/model" serving this attempt.
func selectInjectStack(snap *injectSnapshot, apiKeyID, requestedModel, resolvedModel string) (stack []injectStackItem, isVariantPick bool) {
	if snap == nil {
		return nil, false
	}
	push := func(name string, e *injectEntry) {
		if e == nil || !e.Enabled {
			return
		}
		if e.Mode == "chat" {
			stack = append(stack, injectStackItem{Name: name, Mode: "chat", Turns: e.Turns, Position: e.Position})
		} else {
			stack = append(stack, injectStackItem{Name: name, Mode: "single", Text: e.Content, Position: e.Position})
		}
	}
	push("global", snap.global)
	if apiKeyID != "" {
		push("user", snap.byKey[apiKeyID])
	}
	variantHit := false
	if requestedModel != "" && !strings.Contains(requestedModel, "/") {
		if v := snap.variants[requestedModel]; v != nil && v.Enabled {
			variantHit = true
			push(requestedModel, &v.injectEntry)
		}
	}
	if !variantHit && resolvedModel != "" {
		push(resolvedModel, snap.byModel[resolvedModel])
		if apiKeyID != "" {
			if scoped := snap.byKeyModel[apiKeyID]; scoped != nil {
				push(resolvedModel, scoped[resolvedModel])
			}
		}
	}
	return stack, variantHit
}

// --- variant pick context -------------------------------------------------

type variantPickKey struct{}

// withVariantPick records that this request picked the named variant, so
// every attempt (single dispatch or each combo member) resolves the
// variant's prompt and suppresses the model scopes, exactly like Pro's
// injectModelName threading.
func withVariantPick(ctx context.Context, name string) context.Context {
	if ctx == nil || name == "" {
		return ctx
	}
	return context.WithValue(ctx, variantPickKey{}, name)
}

// variantPickFromContext returns the variant name this request picked, or
// "" when it picked none.
func variantPickFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(variantPickKey{}).(string); ok {
		return v
	}
	return ""
}

type variantDepthKey struct{}

func variantDepthFromContext(ctx context.Context) int {
	if ctx == nil {
		return 0
	}
	if v, ok := ctx.Value(variantDepthKey{}).(int); ok {
		return v
	}
	return 0
}

func withVariantDepth(ctx context.Context, depth int) context.Context {
	return context.WithValue(ctx, variantDepthKey{}, depth)
}

// resolveVariantModel resolves a bare name that names a Prompt Injection
// variant to its backing target: a "provider/model" backing resolves as a
// single model, a bare backing recurses (a combo name, or another variant)
// with the hop cap Pro applies. The returned ModelInfo carries the variant
// name and any locked sampling so dispatch can thread them through.
// Returns nil when the name is not a variant.
func (h *ChatHandler) resolveVariantModel(ctx context.Context, modelStr string) *ModelInfo {
	if variantDepthFromContext(ctx) >= injectVariantMaxHops {
		return nil
	}
	snap := h.loadInjectSnapshot(ctx)
	variant := snap.variants[modelStr]
	if variant == nil {
		return nil
	}
	info, err := h.resolveModel(withVariantDepth(ctx, variantDepthFromContext(ctx)+1), variant.Model)
	if err != nil || info == nil {
		return nil
	}
	info.VariantName = modelStr
	info.VariantSampling = variant.Sampling
	return info
}

// applyVariantPick threads a resolved variant pick into the dispatch
// context and applies the variant's locked sampling params to the body
// (Pro applyVariantSampling: variant sampling wins over client defaults).
// A non-variant resolution passes both through untouched.
func applyVariantPick(ctx context.Context, body []byte, info *ModelInfo) (context.Context, []byte) {
	if info == nil || info.VariantName == "" {
		return ctx, body
	}
	ctx = withVariantPick(ctx, info.VariantName)
	if info.VariantSampling == nil {
		return ctx, body
	}
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		return ctx, body
	}
	applyVariantSamplingToMap(req, info.VariantSampling)
	out, err := json.Marshal(req)
	if err != nil {
		return ctx, body
	}
	return ctx, out
}

// applyVariantSamplingToMap writes the locked sampling params into a
// decoded request body (Pro applyVariantSampling).
func applyVariantSamplingToMap(req map[string]any, sampling *shared.VariantSampling) {
	if sampling.Temperature != nil {
		req["temperature"] = *sampling.Temperature
	}
	if sampling.TopP != nil {
		req["top_p"] = *sampling.TopP
	}
	if sampling.MaxTokens != nil {
		req["max_tokens"] = *sampling.MaxTokens
	}
}

// resolveInjectStackForAttempt computes the injection stack for one
// upstream attempt: the pick identity is the variant name when this
// request picked one, else the originally requested model; the model
// scopes key on the attempt's resolved "provider/model".
func (h *ChatHandler) resolveInjectStackForAttempt(ctx context.Context, provider, model string) []injectStackItem {
	snap := h.loadInjectSnapshot(ctx)
	if snap.empty() {
		return nil
	}
	apiKeyID := ""
	if ak := middleware.AuthenticatedApiKeyFromContext(ctx); ak != nil {
		apiKeyID = ak.ID
	}
	requested := variantPickFromContext(ctx)
	if requested == "" {
		requested = translator.RequestedModelFromContext(ctx)
	}
	stack, _ := selectInjectStack(snap, apiKeyID, requested, provider+"/"+model)
	return stack
}

// appendVariants lists Prompt Injection variant names in /v1/models,
// mirroring Pro's models route: variants are directly routable models, so
// pickers keep offering them. Listed regardless of `enabled` (that flag
// only gates the prompt, not routability) and skipped when a combo owns
// the name (the combo entry already lists it — appendCombos ran first and
// marked it seen). Capabilities come from the backing: the provider/model
// itself, or a combo backing's first member.
func (h *ChatHandler) appendVariants(ctx context.Context, data []ModelInfoObject, seen map[string]bool, isExcluded func(provider, modelID string) bool) []ModelInfoObject {
	snap := h.loadInjectSnapshot(ctx)
	if len(snap.variants) == 0 {
		return data
	}
	names := make([]string, 0, len(snap.variants))
	for name := range snap.variants {
		names = append(names, name)
	}
	// Map iteration order is random; sort for a stable list.
	slices.Sort(names)
	for _, name := range names {
		if seen[name] || isExcluded("variant", name) {
			continue
		}
		variant := snap.variants[name]
		seen[name] = true
		entry := ModelInfoObject{ID: name, Object: "model", OwnedBy: "variant", Backing: variant.Model}
		if alias, modelID := h.variantBackingLeaf(ctx, variant.Model); alias != "" && modelID != "" {
			caps := providers.GetCapabilitiesDetailForModel(alias, modelID)
			entry.Capabilities = &caps
			entry.ContextLength = optionalTokenLimit(caps.ContextWindow)
			entry.MaxCompletionTokens = optionalTokenLimit(caps.MaxOutput)
			entry.ThinkingLevels = providers.GetThinkingLevels(alias, modelID)
		}
		data = append(data, entry)
	}
	return data
}

// variantBackingLeaf returns the provider alias + model id whose
// capabilities describe a variant backing: the backing itself when it is
// a provider/model, else the first member of the combo it names.
func (h *ChatHandler) variantBackingLeaf(ctx context.Context, backing string) (string, string) {
	if i := strings.Index(backing, "/"); i > 0 {
		return backing[:i], backing[i+1:]
	}
	if h.Repo == nil {
		return "", ""
	}
	combo, err := h.Repo.GetComboByName(backing)
	if err != nil || combo == nil || combo.Models == "" {
		return "", ""
	}
	var members []string
	if err := json.Unmarshal([]byte(combo.Models), &members); err != nil || len(members) == 0 {
		return "", ""
	}
	first := members[0]
	if i := strings.Index(first, "/"); i > 0 {
		return first[:i], first[i+1:]
	}
	return "", ""
}

// applyPromptInjections resolves and applies this attempt's injection
// stack to the outbound body. It runs outside applyTokenSavers on
// purpose: in Pro the injections are independent of the token savers, so
// neither a nil saver config nor the X-9Router-Token-Saver opt-out may
// skip them. Fail-open: no stack, no change. The log line names the
// fired coordinates only — never prompt text (Pro logs the same).
func (h *ChatHandler) applyPromptInjections(ctx context.Context, body []byte, claudeNative bool, provider, model string) []byte {
	stack := h.resolveInjectStackForAttempt(ctx, provider, model)
	if len(stack) == 0 {
		return body
	}
	names := make([]string, len(stack))
	for i, item := range stack {
		names[i] = item.Name
	}
	log.Info("prompt_injection", "injected prompts applied",
		"stack", strings.Join(names, " + "),
		"provider", provider,
		"model", model,
	)
	return applyInjectStackToBody(body, stack, claudeNative)
}
