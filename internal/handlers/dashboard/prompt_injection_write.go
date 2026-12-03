package dashboard

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"9router/proxy/internal/handlerutil"
)

// Write side of the Prompt Injection surface. Every handler changes exactly
// one coordinate of one kv row: the row is parsed as a raw JSON object, the
// single targeted key is replaced or removed, and the row is stored back —
// sibling entries keep their stored bytes verbatim. Validation mirrors
// Pro's /api/prompt-injection route: invalid submissions are refused with
// 400 and the reason, never silently stored or silently turned into a
// delete (deletes have their own endpoints).

func readInjectBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxPromptInjectionBodyBytes+1))
	if err != nil || len(body) > maxPromptInjectionBodyBytes {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return nil, false
	}
	return body, true
}

const injectEntryInvalidMsg = "Injection needs a non-empty prompt (single mode) or at least one valid chat turn (chat mode)"

// HandlePutPromptInjectionGlobal handles PUT /api/prompt-injection/global:
// save (replace) the global entry.
func (h *DashboardHandler) HandlePutPromptInjectionGlobal(w http.ResponseWriter, r *http.Request) {
	body, ok := readInjectBody(w, r)
	if !ok {
		return
	}
	var raw injectEntryRaw
	if err := json.Unmarshal(body, &raw); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	entry := stampInjectEntry(&raw)
	if entry == nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, injectEntryInvalidMsg)
		return
	}
	if err := h.writeInjectKV(r.Context(), "global", entry); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"global": entry})
}

// HandleDeletePromptInjectionGlobal handles
// DELETE /api/prompt-injection/global: remove the global entry.
func (h *DashboardHandler) HandleDeletePromptInjectionGlobal(w http.ResponseWriter, r *http.Request) {
	existing, err := h.readInjectKV(r.Context(), "global")
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == "" {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": false})
		return
	}
	if err := h.Repo.DeleteKV(promptInjectionScope, "global"); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// injectVariantInput is the PUT body for a variant: the entry fields plus
// the variant identity (name) and backing (model).
type injectVariantInput struct {
	injectEntryRaw
	Name string `json:"name"`
}

// HandlePutPromptInjectionVariant handles PUT /api/prompt-injection/variants:
// create or replace one variant, keyed by its name.
func (h *DashboardHandler) HandlePutPromptInjectionVariant(w http.ResponseWriter, r *http.Request) {
	body, ok := readInjectBody(w, r)
	if !ok {
		return
	}
	var input injectVariantInput
	if err := json.Unmarshal(body, &input); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name := cleanInjectVariantName(input.Name)
	if name == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Variant needs a custom name without \"/\" and at most 80 characters")
		return
	}
	if isReservedInjectVariantName(name) {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Variant name \""+name+"\" is reserved — pick another name")
		return
	}
	backing := strings.TrimSpace(input.Model)
	if backing == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Variant needs a backing provider/model or a combo name")
		return
	}
	ctx := r.Context()
	stored, err := h.readInjectKV(ctx, "variants")
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	obj := rawInjectObject(stored)
	_, exists := obj[name]
	// A new variant name must not shadow a combo: dispatch checks combos
	// first, so a colliding variant would be unreachable (Pro parity).
	if !exists {
		if combo, err := h.Repo.GetComboByName(name); err == nil && combo != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "Name \""+name+"\" is already used by a combo — pick another name")
			return
		}
	}
	// A bare backing (no "/") must name an existing combo (Pro parity).
	if !strings.Contains(backing, "/") {
		combo, err := h.Repo.GetComboByName(backing)
		if err != nil || combo == nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "No combo named \""+backing+"\" — pick a provider/model or an existing combo")
			return
		}
	}
	stamped := stampInjectEntry(&input.injectEntryRaw)
	if stamped == nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, injectEntryInvalidMsg)
		return
	}
	variant := &injectVariantJSON{
		Mode: stamped.Mode, Content: stamped.Content, Turns: stamped.Turns,
		Position: stamped.Position, Enabled: stamped.Enabled, UpdatedAt: stamped.UpdatedAt,
		TemplateName: stamped.TemplateName, Name: stamped.Name,
		Model: backing, ComboID: nil,
	}
	if s := cleanInjectSampling(input.Sampling); s != nil {
		variant.Sampling = s
	}
	data, err := json.Marshal(variant)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	obj[name] = data
	if err := h.writeInjectKV(ctx, "variants", obj); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"variant": variant})
}

// HandleDeletePromptInjectionVariant handles
// DELETE /api/prompt-injection/variants?name=<name>.
func (h *DashboardHandler) HandleDeletePromptInjectionVariant(w http.ResponseWriter, r *http.Request) {
	name := cleanInjectVariantName(r.URL.Query().Get("name"))
	if name == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a variant name")
		return
	}
	ctx := r.Context()
	stored, err := h.readInjectKV(ctx, "variants")
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	obj := rawInjectObject(stored)
	if _, ok := obj[name]; !ok {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": false})
		return
	}
	delete(obj, name)
	if err := h.writeInjectKV(ctx, "variants", obj); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// injectEntryInput is the shared PUT body for the coordinate saves: an entry
// plus its coordinate fields (model and/or keyId).
type injectEntryInput struct {
	injectEntryRaw
	KeyID string `json:"keyId"`
	Model string `json:"model"`
}

// parseInjectEntryInput reads and parses one coordinate-save body.
func parseInjectEntryInput(w http.ResponseWriter, r *http.Request) (*injectEntryInput, bool) {
	body, ok := readInjectBody(w, r)
	if !ok {
		return nil, false
	}
	var input injectEntryInput
	if err := json.Unmarshal(body, &input); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return nil, false
	}
	return &input, true
}

// putInjectCoordinate cleans the submitted entry and stores it at one
// coordinate of one map row, preserving sibling entries verbatim. path
// selects the nested key for the byKeyModel row (keyId → model).
func (h *DashboardHandler) putInjectCoordinate(w http.ResponseWriter, r *http.Request, input *injectEntryInput, rowKey string, path ...string) *injectEntryJSON {
	entry := stampInjectEntry(&input.injectEntryRaw)
	if entry == nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, injectEntryInvalidMsg)
		return nil
	}
	ctx := r.Context()
	stored, err := h.readInjectKV(ctx, rowKey)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	data, err := json.Marshal(entry)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	obj := rawInjectObject(stored)
	if len(path) == 1 {
		obj[path[0]] = data
	} else {
		inner := rawInjectObject(string(obj[path[0]]))
		inner[path[1]] = data
		innerData, err := json.Marshal(inner)
		if err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return nil
		}
		obj[path[0]] = innerData
	}
	if err := h.writeInjectKV(ctx, rowKey, obj); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	return entry
}

// HandlePutPromptInjectionModel handles PUT /api/prompt-injection/models:
// save the per-model entry (kv "prompts" map). The Go engine still honours
// this legacy scope, so the surface manages it directly.
func (h *DashboardHandler) HandlePutPromptInjectionModel(w http.ResponseWriter, r *http.Request) {
	input, ok := parseInjectEntryInput(w, r)
	if !ok {
		return
	}
	model := strings.TrimSpace(input.Model)
	if model == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a model")
		return
	}
	if entry := h.putInjectCoordinate(w, r, input, "prompts", model); entry != nil {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"model": model, "entry": entry})
	}
}

// HandlePutPromptInjectionKey handles PUT /api/prompt-injection/keys: save
// the per-API-key entry (kv "byKey" map).
func (h *DashboardHandler) HandlePutPromptInjectionKey(w http.ResponseWriter, r *http.Request) {
	input, ok := parseInjectEntryInput(w, r)
	if !ok {
		return
	}
	keyID := strings.TrimSpace(input.KeyID)
	if keyID == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a keyId")
		return
	}
	if entry := h.putInjectCoordinate(w, r, input, "byKey", keyID); entry != nil {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"keyId": keyID, "entry": entry})
	}
}

// HandlePutPromptInjectionKeyModel handles
// PUT /api/prompt-injection/keys/model: save the per-key+model entry.
func (h *DashboardHandler) HandlePutPromptInjectionKeyModel(w http.ResponseWriter, r *http.Request) {
	input, ok := parseInjectEntryInput(w, r)
	if !ok {
		return
	}
	keyID := strings.TrimSpace(input.KeyID)
	model := strings.TrimSpace(input.Model)
	if keyID == "" || model == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a keyId and a model")
		return
	}
	if entry := h.putInjectCoordinate(w, r, input, "byKeyModel", keyID, model); entry != nil {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"keyId": keyID, "model": model, "entry": entry})
	}
}

// deleteInjectCoordinate removes one coordinate from one map row.
func (h *DashboardHandler) deleteInjectCoordinate(w http.ResponseWriter, r *http.Request, rowKey string, path ...string) {
	ctx := r.Context()
	stored, err := h.readInjectKV(ctx, rowKey)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	obj := rawInjectObject(stored)
	deleted := false
	if len(path) == 1 {
		if _, ok := obj[path[0]]; ok {
			delete(obj, path[0])
			deleted = true
		}
	} else {
		inner := rawInjectObject(string(obj[path[0]]))
		if _, ok := inner[path[1]]; ok {
			delete(inner, path[1])
			deleted = true
			if len(inner) == 0 {
				delete(obj, path[0])
			} else {
				data, err := json.Marshal(inner)
				if err != nil {
					handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
					return
				}
				obj[path[0]] = data
			}
		}
	}
	if deleted {
		if err := h.writeInjectKV(ctx, rowKey, obj); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
}

// HandleDeletePromptInjectionModel handles
// DELETE /api/prompt-injection/models?model=<provider/model>.
func (h *DashboardHandler) HandleDeletePromptInjectionModel(w http.ResponseWriter, r *http.Request) {
	model := strings.TrimSpace(r.URL.Query().Get("model"))
	if model == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a model")
		return
	}
	h.deleteInjectCoordinate(w, r, "prompts", model)
}

// HandleDeletePromptInjectionKey handles
// DELETE /api/prompt-injection/keys?keyId=<id>[&model=<provider/model>]:
// with a model it removes the key+model entry, without one the key entry.
func (h *DashboardHandler) HandleDeletePromptInjectionKey(w http.ResponseWriter, r *http.Request) {
	keyID := strings.TrimSpace(r.URL.Query().Get("keyId"))
	if keyID == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a keyId")
		return
	}
	if model := strings.TrimSpace(r.URL.Query().Get("model")); model != "" {
		h.deleteInjectCoordinate(w, r, "byKeyModel", keyID, model)
		return
	}
	h.deleteInjectCoordinate(w, r, "byKey", keyID)
}

// injectTemplateInput is the PUT body for a template upsert.
type injectTemplateInput struct {
	injectEntryRaw
	ID string `json:"id"`
}

// HandlePutPromptInjectionTemplate handles
// PUT /api/prompt-injection/templates: upsert one library template. An
// absent id generates one (Pro parity); the entry must clean and the name
// is required.
func (h *DashboardHandler) HandlePutPromptInjectionTemplate(w http.ResponseWriter, r *http.Request) {
	body, ok := readInjectBody(w, r)
	if !ok {
		return
	}
	var input injectTemplateInput
	if err := json.Unmarshal(body, &input); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = newInjectTemplateID()
	}
	stamped := stampInjectEntry(&input.injectEntryRaw)
	name := ""
	if input.Name != nil {
		name = strings.TrimSpace(*input.Name)
	}
	if stamped == nil || name == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Template needs a name and a non-empty prompt")
		return
	}
	template := &injectTemplateJSON{
		ID: id, Name: name, Mode: stamped.Mode, Content: stamped.Content,
		Turns: stamped.Turns, Position: stamped.Position, Enabled: stamped.Enabled,
		UpdatedAt: stamped.UpdatedAt, TemplateName: stamped.TemplateName,
	}
	ctx := r.Context()
	stored, err := h.Repo.GetKVContext(ctx, promptPresetsScope, "list")
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	list := []json.RawMessage{}
	if stored != "" {
		if err := json.Unmarshal([]byte(stored), &list); err != nil {
			list = []json.RawMessage{}
		}
	}
	data, err := json.Marshal(template)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	replaced := false
	for i, item := range list {
		var probe struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(item, &probe); err == nil && probe.ID == id {
			list[i] = data
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, data)
	}
	listData, err := json.Marshal(list)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.Repo.SetKVContext(ctx, promptPresetsScope, "list", string(listData)); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"template": template})
}

// HandleDeletePromptInjectionTemplate handles
// DELETE /api/prompt-injection/templates?id=<id>.
func (h *DashboardHandler) HandleDeletePromptInjectionTemplate(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Provide a template id")
		return
	}
	ctx := r.Context()
	stored, err := h.Repo.GetKVContext(ctx, promptPresetsScope, "list")
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	list := []json.RawMessage{}
	if stored != "" {
		if err := json.Unmarshal([]byte(stored), &list); err != nil {
			list = []json.RawMessage{}
		}
	}
	next := list[:0]
	deleted := false
	for _, item := range list {
		var probe struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(item, &probe); err == nil && probe.ID == id {
			deleted = true
			continue
		}
		next = append(next, item)
	}
	if deleted {
		listData, err := json.Marshal(next)
		if err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := h.Repo.SetKVContext(ctx, promptPresetsScope, "list", string(listData)); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
}
