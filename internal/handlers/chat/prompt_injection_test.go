package chat

import (
	json "encoding/json/v2"
	"strings"
	"testing"

	"9router/proxy/internal/handlers/shared"
)

func TestCleanInjectEntry(t *testing.T) {
	tests := []struct {
		name     string
		raw      *rawInjectEntry
		wantNil  bool
		wantMode string
	}{
		{
			name:     "single with content",
			raw:      &rawInjectEntry{Mode: "single", Content: "be nice"},
			wantMode: "single",
		},
		{
			name:    "single with blank content is dropped",
			raw:     &rawInjectEntry{Mode: "single", Content: "   "},
			wantNil: true,
		},
		{
			name:     "chat with valid turns",
			raw:      &rawInjectEntry{Mode: "chat", Turns: []rawInjectTurn{{Role: "user", Content: "hi"}, {Role: "assistant", Content: "hello"}}},
			wantMode: "chat",
		},
		{
			name:    "chat with no valid turns is dropped",
			raw:     &rawInjectEntry{Mode: "chat", Turns: []rawInjectTurn{{Role: "system", Content: "nope"}, {Role: "user", Content: " "}}},
			wantNil: true,
		},
		{
			name:    "nil entry",
			raw:     nil,
			wantNil: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanInjectEntry(tt.raw)
			if tt.wantNil {
				if got != nil {
					t.Fatalf("cleanInjectEntry() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("cleanInjectEntry() = nil, want mode %q", tt.wantMode)
			}
			if got.Mode != tt.wantMode {
				t.Errorf("mode = %q, want %q", got.Mode, tt.wantMode)
			}
			if !got.Enabled {
				t.Errorf("enabled = false, want default true")
			}
			if got.Position != "append" {
				t.Errorf("position = %q, want default append", got.Position)
			}
		})
	}

	t.Run("explicit disabled and prepend survive cleaning", func(t *testing.T) {
		got := cleanInjectEntry(&rawInjectEntry{Mode: "single", Content: "x", Position: "prepend", Enabled: boolPtr(false)})
		if got == nil {
			t.Fatal("cleanInjectEntry() = nil")
		}
		if got.Enabled {
			t.Errorf("enabled = true, want false")
		}
		if got.Position != "prepend" {
			t.Errorf("position = %q, want prepend", got.Position)
		}
	})
}

func TestCleanInjectSampling(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	tests := []struct {
		name string
		raw  *rawInjectSampling
		want *shared.VariantSampling
	}{
		{name: "nil", raw: nil, want: nil},
		{name: "all valid", raw: &rawInjectSampling{Temperature: f(0.7), TopP: f(0.9), MaxTokens: f(100)},
			want: &shared.VariantSampling{Temperature: f(0.7), TopP: f(0.9), MaxTokens: f(100)}},
		{name: "out of range fields dropped", raw: &rawInjectSampling{Temperature: f(3), TopP: f(0), MaxTokens: f(2.5)}, want: nil},
		{name: "only temperature valid", raw: &rawInjectSampling{Temperature: f(2), TopP: f(1.5)},
			want: &shared.VariantSampling{Temperature: f(2)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanInjectSampling(tt.raw)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("cleanInjectSampling() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("cleanInjectSampling() = nil, want %+v", tt.want)
			}
			if (got.Temperature == nil) != (tt.want.Temperature == nil) ||
				(got.TopP == nil) != (tt.want.TopP == nil) ||
				(got.MaxTokens == nil) != (tt.want.MaxTokens == nil) {
				t.Errorf("cleanInjectSampling() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func singleEntry(text string) *injectEntry {
	return &injectEntry{Mode: "single", Content: text, Position: "append", Enabled: true}
}

func TestSelectInjectStack(t *testing.T) {
	variantEntry := singleEntry("variant prompt")
	variantEntry.Position = "append"
	snap := &injectSnapshot{
		global:  singleEntry("global prompt"),
		byKey:   map[string]*injectEntry{"key1": singleEntry("key prompt")},
		byModel: map[string]*injectEntry{"prov/model": singleEntry("model prompt")},
		byKeyModel: map[string]map[string]*injectEntry{
			"key1": {"prov/model": singleEntry("key model prompt")},
		},
		variants: map[string]*injectVariant{
			"myvariant": {injectEntry: *variantEntry, Model: "prov/model"},
		},
	}

	t.Run("plain model stacks global key model keymodel in order", func(t *testing.T) {
		stack, isVariant := selectInjectStack(snap, "key1", "prov/model", "prov/model")
		if isVariant {
			t.Fatalf("isVariantPick = true, want false")
		}
		want := []string{"global prompt", "key prompt", "model prompt", "key model prompt"}
		if len(stack) != len(want) {
			t.Fatalf("stack len = %d, want %d (%+v)", len(stack), len(want), stack)
		}
		for i, w := range want {
			if stack[i].Text != w {
				t.Errorf("stack[%d] = %q, want %q", i, stack[i].Text, w)
			}
		}
	})

	t.Run("variant pick suppresses model scopes", func(t *testing.T) {
		stack, isVariant := selectInjectStack(snap, "key1", "myvariant", "prov/model")
		if !isVariant {
			t.Fatalf("isVariantPick = false, want true")
		}
		for _, item := range stack {
			if item.Text == "model prompt" || item.Text == "key model prompt" {
				t.Errorf("model scope leaked into variant pick: %+v", stack)
			}
		}
		if len(stack) != 3 { // global + key + variant
			t.Fatalf("stack len = %d, want 3 (%+v)", len(stack), stack)
		}
	})

	t.Run("disabled variant falls back to model scopes", func(t *testing.T) {
		disabled := *variantEntry
		disabled.Enabled = false
		snap2 := &injectSnapshot{
			byModel:  snap.byModel,
			variants: map[string]*injectVariant{"myvariant": {injectEntry: disabled, Model: "prov/model"}},
		}
		stack, isVariant := selectInjectStack(snap2, "", "myvariant", "prov/model")
		if isVariant {
			t.Fatalf("isVariantPick = true for disabled variant, want false")
		}
		if len(stack) != 1 || stack[0].Text != "model prompt" {
			t.Fatalf("stack = %+v, want the model prompt only", stack)
		}
	})
}

func decodeBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	return out
}

func systemContent(t *testing.T, body map[string]any) string {
	t.Helper()
	msgs, _ := body["messages"].([]any)
	for _, m := range msgs {
		msg, _ := m.(map[string]any)
		if msg["role"] == "system" {
			content, _ := msg["content"].(string)
			return content
		}
	}
	return ""
}

func TestApplyInjectStackToBody(t *testing.T) {
	body := []byte(`{"model":"prov/model","messages":[{"role":"system","content":"base rules"},{"role":"user","content":"hello"}]}`)

	t.Run("append joins onto existing system content", func(t *testing.T) {
		out := applyInjectStackToBody(body, []injectStackItem{{Name: "v", Mode: "single", Text: "extra rules", Position: "append"}}, false)
		got := systemContent(t, decodeBody(t, out))
		if got != "base rules\n\nextra rules" {
			t.Errorf("system = %q, want %q", got, "base rules\n\nextra rules")
		}
	})

	t.Run("prepend puts the prompt first", func(t *testing.T) {
		out := applyInjectStackToBody(body, []injectStackItem{{Name: "v", Mode: "single", Text: "first rules", Position: "prepend"}}, false)
		got := systemContent(t, decodeBody(t, out))
		if got != "first rules\n\nbase rules" {
			t.Errorf("system = %q, want %q", got, "first rules\n\nbase rules")
		}
	})

	t.Run("no system message creates one at index 0", func(t *testing.T) {
		bare := []byte(`{"model":"prov/model","messages":[{"role":"user","content":"hello"}]}`)
		out := applyInjectStackToBody(bare, []injectStackItem{{Name: "v", Mode: "single", Text: "new rules", Position: "append"}}, false)
		decoded := decodeBody(t, out)
		msgs, _ := decoded["messages"].([]any)
		if len(msgs) != 2 {
			t.Fatalf("messages len = %d, want 2", len(msgs))
		}
		first, _ := msgs[0].(map[string]any)
		if first["role"] != "system" || first["content"] != "new rules" {
			t.Errorf("first message = %+v, want the injected system message", first)
		}
	})

	t.Run("applying twice does not duplicate the prompt", func(t *testing.T) {
		stack := []injectStackItem{{Name: "v", Mode: "single", Text: "extra rules", Position: "append"}}
		once := applyInjectStackToBody(body, stack, false)
		twice := applyInjectStackToBody(once, stack, false)
		got := systemContent(t, decodeBody(t, twice))
		if strings.Count(got, "extra rules") != 1 {
			t.Errorf("system = %q, prompt duplicated", got)
		}
	})

	t.Run("chat turns land after system and merge with the first user turn", func(t *testing.T) {
		stack := []injectStackItem{{
			Name: "v", Mode: "chat", Position: "append",
			Turns: []injectTurn{{Role: "user", Content: "earlier question"}, {Role: "assistant", Content: "earlier answer"}},
		}}
		out := applyInjectStackToBody(body, stack, false)
		msgs, _ := decodeBody(t, out)["messages"].([]any)
		if len(msgs) != 4 {
			t.Fatalf("messages len = %d, want 4 (%v)", len(msgs), msgs)
		}
		roles := []string{}
		for _, m := range msgs {
			msg, _ := m.(map[string]any)
			role, _ := msg["role"].(string)
			roles = append(roles, role)
		}
		if strings.Join(roles, ",") != "system,user,assistant,user" {
			t.Errorf("roles = %v, want [system user assistant user]", roles)
		}
	})

	t.Run("chat turns ending in user merge into the real user turn", func(t *testing.T) {
		stack := []injectStackItem{{
			Name: "v", Mode: "chat", Position: "append",
			Turns: []injectTurn{{Role: "user", Content: "scripted question"}},
		}}
		out := applyInjectStackToBody(body, stack, false)
		msgs, _ := decodeBody(t, out)["messages"].([]any)
		if len(msgs) != 2 {
			t.Fatalf("messages len = %d, want 2 after merge (%v)", len(msgs), msgs)
		}
		last, _ := msgs[1].(map[string]any)
		if last["content"] != "scripted question\n\nhello" {
			t.Errorf("merged content = %q, want %q", last["content"], "scripted question\n\nhello")
		}
	})

	t.Run("claude native writes the system field", func(t *testing.T) {
		claudeBody := []byte(`{"model":"claude-x","system":"base","messages":[{"role":"user","content":"hi"}]}`)
		out := applyInjectStackToBody(claudeBody, []injectStackItem{{Name: "v", Mode: "single", Text: "extra", Position: "append"}}, true)
		decoded := decodeBody(t, out)
		if decoded["system"] != "base\n\nextra" {
			t.Errorf("system = %q, want %q", decoded["system"], "base\n\nextra")
		}
	})

	t.Run("invalid body passes through untouched", func(t *testing.T) {
		bad := []byte(`not json`)
		out := applyInjectStackToBody(bad, []injectStackItem{{Name: "v", Mode: "single", Text: "x", Position: "append"}}, false)
		if string(out) != string(bad) {
			t.Errorf("out = %q, want the untouched body", out)
		}
	})
}
