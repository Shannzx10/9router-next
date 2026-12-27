package executor

import (
	"strings"
	"testing"
)

const pdfB64 = "JVBERi0xLjQKJcfsj6IKNSAwIG9iago="

func pdfFilePart(dataURI string) map[string]any {
	return map[string]any{
		"type": "file",
		"file": map[string]any{"file_data": dataURI},
	}
}

// Upstream open-sse/translator/request/openai-to-claude.js (v0.6.5) converts an
// OpenAI file block into a Claude document block for inline PDFs only; every
// other mime is unrepresentable and must not be forwarded.
func TestClaudeDocumentBlock(t *testing.T) {
	tests := []struct {
		name    string
		part    map[string]any
		wantOK  bool
		wantB64 string
	}{
		{
			name:    "valid pdf data uri",
			part:    pdfFilePart("data:application/pdf;base64," + pdfB64),
			wantOK:  true,
			wantB64: pdfB64,
		},
		{
			name:   "non-pdf mime rejected",
			part:   pdfFilePart("data:application/zip;base64," + pdfB64),
			wantOK: false,
		},
		{
			name:   "plain text rejected",
			part:   pdfFilePart("data:text/plain;base64,aGk="),
			wantOK: false,
		},
		{
			name:   "missing base64 marker rejected",
			part:   pdfFilePart("data:application/pdf," + pdfB64),
			wantOK: false,
		},
		{
			name:   "remote url rejected",
			part:   pdfFilePart("https://example.test/doc.pdf"),
			wantOK: false,
		},
		{
			name:   "missing file object rejected",
			part:   map[string]any{"type": "file"},
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block, ok := claudeDocumentBlock(tt.part)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !tt.wantOK {
				return
			}
			if block["type"] != "document" {
				t.Fatalf("type = %v, want document", block["type"])
			}
			src, _ := block["source"].(map[string]any)
			if src["type"] != "base64" || src["media_type"] != "application/pdf" || src["data"] != tt.wantB64 {
				t.Fatalf("unexpected source: %#v", src)
			}
		})
	}
}

func TestConvertClaudeMediaParts_FileToDocument(t *testing.T) {
	in := []any{
		map[string]any{"type": "text", "text": "read this"},
		pdfFilePart("data:application/pdf;base64," + pdfB64),
		pdfFilePart("data:application/octet-stream;base64,AAAA"),
	}
	out := convertClaudeMediaParts(in).([]any)
	if len(out) != 2 {
		t.Fatalf("want text + pdf document (non-pdf dropped), got %#v", out)
	}
	if out[0].(map[string]any)["type"] != "text" {
		t.Fatalf("text part must survive: %#v", out)
	}
	doc, ok := out[1].(map[string]any)
	if !ok || doc["type"] != "document" {
		t.Fatalf("file part must become a document block: %#v", out)
	}
	// The input is never mutated.
	if in[1].(map[string]any)["type"] != "file" {
		t.Fatalf("input was mutated: %#v", in)
	}
}

func TestConvertClaudeMediaParts_MixedImageAndPDF(t *testing.T) {
	in := []any{
		map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + pngB64}},
		pdfFilePart("data:application/pdf;base64," + pdfB64),
	}
	out := convertClaudeMediaParts(in).([]any)
	if len(out) != 2 {
		t.Fatalf("want image + document, got %#v", out)
	}
	if out[0].(map[string]any)["type"] != "image" || out[1].(map[string]any)["type"] != "document" {
		t.Fatalf("unexpected blocks: %#v", out)
	}
}

// A PDF attachment must reach the Claude request as a document block, and the
// OpenAI `file` tag must never survive onto the wire.
func TestEnsureClaudeMessages_FileBecomesDocument(t *testing.T) {
	msgs := claudeMessagesOf(t, `{"model":"claude-sonnet-5-5","messages":[
		{"role":"user","content":[{"type":"text","text":"summarize"},
			{"type":"file","file":{"file_data":"data:application/pdf;base64,`+pdfB64+`"}}]}]}`)
	blocks := contentBlocks(t, msgs[0])
	if len(blocks) != 2 {
		t.Fatalf("want text + document, got %#v", blocks)
	}
	doc := blocks[1].(map[string]any)
	if doc["type"] != "document" {
		t.Fatalf("expected document block, got %#v", doc)
	}
	for _, b := range blocks {
		if b.(map[string]any)["type"] == "file" {
			t.Fatalf("raw file part leaked to the Claude wire: %#v", blocks)
		}
	}
}

// A turn carrying only an unsupported file type is emptied by the conversion;
// it must be dropped rather than sent as `content: []`.
func TestEnsureClaudeMessages_UnsupportedFileOnlyTurnDropped(t *testing.T) {
	msgs := claudeMessagesOf(t, `{"model":"claude-sonnet-5-5","messages":[
		{"role":"user","content":"hello"},
		{"role":"assistant","content":"ok"},
		{"role":"user","content":[{"type":"file","file":{"file_data":"data:application/zip;base64,AAAA"}}]},
		{"role":"assistant","content":"saw it"},
		{"role":"user","content":"again"}]}`)
	for i, m := range msgs {
		if c, ok := m.(map[string]any)["content"].([]any); ok && len(c) == 0 {
			t.Fatalf("message %d still has empty content: %#v", i, msgs)
		}
		if _, leaked := m.(map[string]any)[mediaEmptiedMarker]; leaked {
			t.Fatalf("internal marker leaked into message %d: %#v", i, m)
		}
	}
	if len(msgs) != 3 {
		t.Fatalf("want 3 messages after the drop and same-role merge, got %d: %#v", len(msgs), msgs)
	}
}

// Guard against a regression where a remote file url sneaks through untouched.
func TestConvertClaudeMediaParts_DropsRemoteFile(t *testing.T) {
	in := []any{
		map[string]any{"type": "text", "text": "hi"},
		pdfFilePart("https://example.test/doc.pdf"),
	}
	out := convertClaudeMediaParts(in).([]any)
	if len(out) != 1 {
		t.Fatalf("remote file part must be dropped: %#v", out)
	}
	if strings.Contains(out[0].(map[string]any)["type"].(string), "file") {
		t.Fatalf("unexpected type: %#v", out[0])
	}
}
