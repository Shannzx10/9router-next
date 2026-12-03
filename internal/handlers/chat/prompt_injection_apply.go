package chat

import (
	json "encoding/json/v2"
	"strings"
)

// Application of a resolved Prompt Injection stack to an outbound request
// body, ported from 9Router Pro's open-sse/rtk/systemInject.js as driven by
// open-sse/handlers/chatCore.js. "single" entries are grouped into one
// injector pass per position (same-position texts joined with "\n\n", in
// stack order); "chat" entries are flattened in stack order and inserted
// as fake history right after the system message(s). Every path is
// fail-open: an unparseable body or an unknown shape returns the body
// untouched.

const injectSep = "\n\n"

// applyInjectStackToBody applies the stack to body and returns the new
// body. claudeNative selects the Claude Messages wire shape (top-level
// "system") over the OpenAI shape, mirroring how the token savers pick
// their injector.
func applyInjectStackToBody(body []byte, stack []injectStackItem, claudeNative bool) []byte {
	var prepends, appends []string
	var turns []injectTurn
	for _, item := range stack {
		switch {
		case item.Mode == "chat":
			turns = append(turns, item.Turns...)
		case item.Position == "prepend" && item.Text != "":
			prepends = append(prepends, item.Text)
		case item.Text != "":
			appends = append(appends, item.Text)
		}
	}
	if len(prepends) == 0 && len(appends) == 0 && len(turns) == 0 {
		return body
	}
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		return body
	}
	if claudeNative {
		if len(prepends) > 0 {
			injectClaudeSystem(req, strings.Join(prepends, injectSep), "prepend")
		}
		if len(appends) > 0 {
			injectClaudeSystem(req, strings.Join(appends, injectSep), "append")
		}
		if len(turns) > 0 {
			if msgs, ok := req["messages"].([]any); ok {
				req["messages"] = insertTurnsIntoMessages(msgs, turns)
			}
		}
	} else {
		applyInjectStackOpenAI(req, prepends, appends, turns)
	}
	out, err := json.Marshal(req)
	if err != nil {
		return body
	}
	return out
}

// applyInjectStackOpenAI dispatches by wire shape the way Pro's injector
// does: an instructions string wins, then messages[] (Chat), then input[]
// (Responses), then Gemini contents[].
func applyInjectStackOpenAI(req map[string]any, prepends, appends []string, turns []injectTurn) {
	if _, isString := req["instructions"].(string); isString {
		if len(prepends) > 0 {
			injectInstructionsSystem(req, strings.Join(prepends, injectSep), "prepend")
		}
		if len(appends) > 0 {
			injectInstructionsSystem(req, strings.Join(appends, injectSep), "append")
		}
		if input, ok := req["input"].([]any); ok && len(turns) > 0 {
			req["input"] = insertTurnsIntoResponsesInput(input, turns)
		}
		return
	}
	if msgs, ok := req["messages"].([]any); ok {
		if len(prepends) > 0 {
			req["messages"] = injectChatSystem(msgs, strings.Join(prepends, injectSep), "prepend")
		}
		if len(appends) > 0 {
			req["messages"] = injectChatSystem(msgs, strings.Join(appends, injectSep), "append")
		}
		if len(turns) > 0 {
			req["messages"] = insertTurnsIntoMessages(req["messages"].([]any), turns)
		}
		return
	}
	if input, ok := req["input"].([]any); ok {
		if len(prepends) > 0 {
			req["input"] = injectResponsesSystem(input, strings.Join(prepends, injectSep), "prepend")
		}
		if len(appends) > 0 {
			req["input"] = injectResponsesSystem(input, strings.Join(appends, injectSep), "append")
		}
		if len(turns) > 0 {
			req["input"] = insertTurnsIntoResponsesInput(req["input"].([]any), turns)
		}
		return
	}
	if _, ok := req["contents"].([]any); ok {
		if len(prepends) > 0 {
			injectGeminiSystem(req, strings.Join(prepends, injectSep), "prepend")
		}
		if len(appends) > 0 {
			injectGeminiSystem(req, strings.Join(appends, injectSep), "append")
		}
		if len(turns) > 0 {
			target := req
			if inner, ok := req["request"].(map[string]any); ok {
				if _, has := inner["contents"].([]any); has {
					target = inner
				}
			}
			target["contents"] = insertTurnsIntoContents(target["contents"].([]any), turns)
		}
	}
}

// hasPromptSegment reports whether prompt already appears in haystack as
// its own "\n\n"-delimited segment (or as the whole string) — Pro's exact
// idempotency check, so a retry never double-injects.
func hasPromptSegment(haystack, prompt string) bool {
	if haystack == "" {
		return false
	}
	if haystack == prompt {
		return true
	}
	for _, seg := range strings.Split(haystack, injectSep) {
		if seg == prompt {
			return true
		}
	}
	return false
}

// joinPromptText merges prompt into an existing system string at the
// requested position, unless it is already present as a segment.
func joinPromptText(curr, prompt, position string) string {
	if curr == "" {
		return prompt
	}
	if hasPromptSegment(curr, prompt) {
		return curr
	}
	if position == "prepend" {
		return prompt + injectSep + curr
	}
	return curr + injectSep + prompt
}

func isSystemRole(role string) bool { return role == "system" || role == "developer" }

func messageRole(m any) (string, bool) {
	msg, ok := m.(map[string]any)
	if !ok {
		return "", false
	}
	role, _ := msg["role"].(string)
	return role, true
}

// contentHasPrompt scans system/developer messages for the prompt as a
// segment of a string content or as an exact text block.
func contentHasPrompt(msgs []any, prompt string) bool {
	for _, m := range msgs {
		role, ok := messageRole(m)
		if !ok || !isSystemRole(role) {
			continue
		}
		switch c := m.(map[string]any)["content"].(type) {
		case string:
			if hasPromptSegment(c, prompt) {
				return true
			}
		case []any:
			for _, part := range c {
				if block, ok := part.(map[string]any); ok {
					if text, _ := block["text"].(string); hasPromptSegment(text, prompt) {
						return true
					}
				}
			}
		}
	}
	return false
}

// injectChatSystem inserts prompt into the first system/developer message
// of an OpenAI Chat messages[] array, or unshifts a new system message
// when there is none (Pro injectChatSystem).
func injectChatSystem(msgs []any, prompt, position string) []any {
	if contentHasPrompt(msgs, prompt) {
		return msgs
	}
	for i, m := range msgs {
		role, ok := messageRole(m)
		if !ok || !isSystemRole(role) {
			continue
		}
		msg := m.(map[string]any)
		switch c := msg["content"].(type) {
		case string:
			msg["content"] = joinPromptText(c, prompt, position)
		case []any:
			block := map[string]any{"type": "text", "text": prompt}
			if position == "prepend" {
				msg["content"] = append([]any{block}, c...)
			} else {
				msg["content"] = append(c, block)
			}
		default:
			msg["content"] = prompt
		}
		msgs[i] = msg
		return msgs
	}
	return append([]any{map[string]any{"role": "system", "content": prompt}}, msgs...)
}

// injectInstructionsSystem merges prompt into a Responses "instructions"
// string (Pro injectInstructionsSystem).
func injectInstructionsSystem(req map[string]any, prompt, position string) {
	curr, _ := req["instructions"].(string)
	req["instructions"] = joinPromptText(curr, prompt, position)
}

// injectResponsesSystem inserts prompt into the first system/developer
// message item of a Responses input[] array, or unshifts one (Pro
// injectResponsesInputSystem).
func injectResponsesSystem(input []any, prompt, position string) []any {
	for _, item := range input {
		it, ok := item.(map[string]any)
		if !ok || it["type"] != "message" {
			continue
		}
		role, _ := it["role"].(string)
		if !isSystemRole(role) {
			continue
		}
		switch c := it["content"].(type) {
		case string:
			if hasPromptSegment(c, prompt) {
				return input
			}
		case []any:
			for _, part := range c {
				if block, ok := part.(map[string]any); ok {
					if text, _ := block["text"].(string); hasPromptSegment(text, prompt) {
						return input
					}
				}
			}
		}
	}
	for i, item := range input {
		it, ok := item.(map[string]any)
		if !ok || it["type"] != "message" {
			continue
		}
		role, _ := it["role"].(string)
		if !isSystemRole(role) {
			continue
		}
		switch c := it["content"].(type) {
		case string:
			it["content"] = joinPromptText(c, prompt, position)
		case []any:
			block := map[string]any{"type": "input_text", "text": prompt}
			if position == "prepend" {
				it["content"] = append([]any{block}, c...)
			} else {
				it["content"] = append(c, block)
			}
		default:
			it["content"] = []any{map[string]any{"type": "input_text", "text": prompt}}
		}
		input[i] = it
		return input
	}
	msg := map[string]any{
		"type":    "message",
		"role":    "system",
		"content": []any{map[string]any{"type": "input_text", "text": prompt}},
	}
	return append([]any{msg}, input...)
}

// injectClaudeSystem merges prompt into a Claude body's top-level system
// field (Pro injectClaudeSystem): string rules for a string system, block
// rules for a block array — an append lands before the last cache_control
// block so the cached prefix stays stable.
func injectClaudeSystem(req map[string]any, prompt, position string) {
	switch sys := req["system"].(type) {
	case string:
		req["system"] = joinPromptText(sys, prompt, position)
	case []any:
		for _, part := range sys {
			if block, ok := part.(map[string]any); ok {
				if text, _ := block["text"].(string); text == prompt {
					return
				}
			}
		}
		block := map[string]any{"type": "text", "text": prompt}
		if position == "prepend" {
			req["system"] = append([]any{block}, sys...)
			return
		}
		lastCache := -1
		for i, part := range sys {
			if block, ok := part.(map[string]any); ok {
				if _, has := block["cache_control"]; has {
					lastCache = i
				}
			}
		}
		if lastCache >= 0 {
			out := make([]any, 0, len(sys)+1)
			out = append(out, sys[:lastCache]...)
			out = append(out, block)
			out = append(out, sys[lastCache:]...)
			req["system"] = out
			return
		}
		req["system"] = append(sys, block)
	default:
		req["system"] = prompt
	}
}

// injectGeminiSystem merges prompt into a Gemini body's systemInstruction
// parts (Pro injectGeminiSystem), honouring the snake_case key when the
// body already carries it and the body.request wrapper Antigravity uses.
func injectGeminiSystem(req map[string]any, prompt, position string) {
	target := req
	if inner, ok := req["request"].(map[string]any); ok {
		target = inner
	}
	key := "systemInstruction"
	if _, has := target["system_instruction"]; has {
		key = "system_instruction"
	}
	sys, _ := target[key].(map[string]any)
	parts, _ := sys["parts"].([]any)
	for _, part := range parts {
		if p, ok := part.(map[string]any); ok {
			if text, _ := p["text"].(string); text == prompt {
				return
			}
		}
	}
	block := map[string]any{"text": prompt}
	if position == "prepend" {
		parts = append([]any{block}, parts...)
	} else {
		parts = append(parts, block)
	}
	if sys == nil {
		sys = map[string]any{}
	}
	sys["parts"] = parts
	target[key] = sys
}

// insertTurnsIntoMessages inserts scripted turns as fake history right
// after any leading system/developer messages (Pro insertTurnsIntoMessages).
// When the following real message shares the last turn's role and has
// string content, the two are merged — providers like Anthropic reject
// consecutive same-role messages. Idempotent for an identical block
// already at the insertion point.
func insertTurnsIntoMessages(msgs []any, turns []injectTurn) []any {
	clean := cleanTurnList(turns)
	if len(clean) == 0 {
		return msgs
	}
	idx := 0
	for idx < len(msgs) {
		role, ok := messageRole(msgs[idx])
		if !ok || !isSystemRole(role) {
			break
		}
		idx++
	}
	already := len(clean) <= len(msgs)-idx
	for i := 0; already && i < len(clean); i++ {
		m, ok := msgs[idx+i].(map[string]any)
		if !ok {
			already = false
			break
		}
		content, _ := m["content"].(string)
		if m["role"] != clean[i].Role || content != clean[i].Content {
			already = false
		}
	}
	if already {
		return msgs
	}
	block := make([]any, len(clean))
	for i, t := range clean {
		block[i] = map[string]any{"role": t.Role, "content": t.Content}
	}
	rest := msgs[idx:]
	if len(rest) > 0 {
		next, ok := rest[0].(map[string]any)
		last := block[len(block)-1].(map[string]any)
		if ok && next["role"] == last["role"] {
			if nextContent, isStr := next["content"].(string); isStr {
				last["content"] = last["content"].(string) + injectSep + nextContent
				rest = rest[1:]
			}
		}
	}
	out := make([]any, 0, len(msgs)+len(block))
	out = append(out, msgs[:idx]...)
	out = append(out, block...)
	out = append(out, rest...)
	return out
}

// insertTurnsIntoResponsesInput is insertTurnsIntoMessages for a Responses
// input[] array: turns become message items with input_text / output_text
// blocks (Pro insertTurnsIntoResponsesInput).
func insertTurnsIntoResponsesInput(input []any, turns []injectTurn) []any {
	clean := cleanTurnList(turns)
	if len(clean) == 0 {
		return input
	}
	idx := 0
	for idx < len(input) {
		it, ok := input[idx].(map[string]any)
		if !ok || it["type"] != "message" {
			break
		}
		role, _ := it["role"].(string)
		if !isSystemRole(role) {
			break
		}
		idx++
	}
	block := make([]any, len(clean))
	for i, t := range clean {
		blockType := "input_text"
		if t.Role == "assistant" {
			blockType = "output_text"
		}
		block[i] = map[string]any{
			"type":    "message",
			"role":    t.Role,
			"content": []any{map[string]any{"type": blockType, "text": t.Content}},
		}
	}
	rest := input[idx:]
	if len(rest) > 0 {
		next, ok := rest[0].(map[string]any)
		last := block[len(block)-1].(map[string]any)
		if ok && next["type"] == "message" && next["role"] == last["role"] {
			if content, isArr := next["content"].([]any); isArr && len(content) == 1 {
				if part, isMap := content[0].(map[string]any); isMap {
					if text, isStr := part["text"].(string); isStr {
						lastContent := last["content"].([]any)
						lastPart := lastContent[0].(map[string]any)
						lastPart["text"] = lastPart["text"].(string) + injectSep + text
						rest = rest[1:]
					}
				}
			}
		}
	}
	out := make([]any, 0, len(input)+len(block))
	out = append(out, input[:idx]...)
	out = append(out, block...)
	out = append(out, rest...)
	return out
}

// insertTurnsIntoContents inserts scripted turns at the head of a Gemini
// contents[] array, mapping assistant to "model" (Pro
// insertTurnsIntoContents), with the same idempotency and same-role merge.
func insertTurnsIntoContents(contents []any, turns []injectTurn) []any {
	clean := cleanTurnList(turns)
	if len(clean) == 0 {
		return contents
	}
	block := make([]any, len(clean))
	for i, t := range clean {
		role := t.Role
		if role == "assistant" {
			role = "model"
		}
		block[i] = map[string]any{"role": role, "parts": []any{map[string]any{"text": t.Content}}}
	}
	already := len(block) <= len(contents)
	for i := 0; already && i < len(block); i++ {
		c, ok := contents[i].(map[string]any)
		b := block[i].(map[string]any)
		if !ok || c["role"] != b["role"] {
			already = false
			break
		}
		parts, _ := c["parts"].([]any)
		if len(parts) != 1 {
			already = false
			break
		}
		part, _ := parts[0].(map[string]any)
		text, _ := part["text"].(string)
		wantParts := b["parts"].([]any)
		wantPart, _ := wantParts[0].(map[string]any)
		wantText, _ := wantPart["text"].(string)
		if text != wantText {
			already = false
		}
	}
	if already {
		return contents
	}
	rest := contents
	if len(rest) > 0 {
		next, ok := rest[0].(map[string]any)
		last := block[len(block)-1].(map[string]any)
		if ok && next["role"] == last["role"] {
			if parts, isArr := next["parts"].([]any); isArr && len(parts) == 1 {
				if part, isMap := parts[0].(map[string]any); isMap {
					if text, isStr := part["text"].(string); isStr {
						lastParts := last["parts"].([]any)
						lastPart := lastParts[0].(map[string]any)
						lastPart["text"] = lastPart["text"].(string) + injectSep + text
						rest = rest[1:]
					}
				}
			}
		}
	}
	out := make([]any, 0, len(contents)+len(block))
	out = append(out, block...)
	out = append(out, rest...)
	return out
}

// cleanTurnList drops turns that are not user/assistant or carry no text
// (Pro's injectChatTurns cleaning).
func cleanTurnList(turns []injectTurn) []injectTurn {
	out := make([]injectTurn, 0, len(turns))
	for _, t := range turns {
		if (t.Role == "user" || t.Role == "assistant") && strings.TrimSpace(t.Content) != "" {
			out = append(out, t)
		}
	}
	return out
}
