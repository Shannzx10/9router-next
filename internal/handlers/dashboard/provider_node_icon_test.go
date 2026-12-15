package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 1x1 transparent PNG.
const testIconDataURI = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8Xw8AAwMCAO+ip1sAAAAASUVORK5CYII="

func TestValidateProviderNodeIcon(t *testing.T) {
	tests := []struct {
		name    string
		icon    string
		wantErr bool
	}{
		{name: "empty clears", icon: "", wantErr: false},
		{name: "https URL", icon: "https://cdn.example.com/logo.png", wantErr: false},
		{name: "http URL", icon: "http://localhost:8080/logo.svg", wantErr: false},
		{name: "png data URI", icon: testIconDataURI, wantErr: false},
		{name: "svg data URI", icon: "data:image/svg+xml;base64,PHN2Zy8+", wantErr: false},
		{name: "relative path", icon: "/providers/acme.png", wantErr: true},
		{name: "bare word", icon: "acme", wantErr: true},
		{name: "javascript scheme", icon: "javascript:alert(1)", wantErr: true},
		{name: "ftp scheme", icon: "ftp://example.com/logo.png", wantErr: true},
		{name: "data text", icon: "data:text/html;base64,PHNjcmlwdD4=", wantErr: true},
		{name: "data not base64", icon: "data:image/png,rawbytes", wantErr: true},
		{name: "data bad base64", icon: "data:image/png;base64,!!!", wantErr: true},
		{name: "data empty payload", icon: "data:image/png;base64,", wantErr: true},
		{name: "oversized data URI", icon: "data:image/png;base64," + strings.Repeat("A", maxProviderNodeIconDataURI), wantErr: true},
		{name: "oversized URL", icon: "https://example.com/" + strings.Repeat("a", maxProviderNodeIconURL), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProviderNodeIcon(tt.icon)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProviderNodeIcon() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProviderNodeIconRoundTrip(t *testing.T) {
	repo, cleanup := setupNodeTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/provider-nodes", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	decodeNode := func(rec *httptest.ResponseRecorder) ProviderNodeResponse {
		t.Helper()
		var out struct {
			Node ProviderNodeResponse `json:"node"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode node: %v (%s)", err, rec.Body.String())
		}
		return out.Node
	}

	// Create with an uploaded icon.
	rec := post(`{"name":"Acme","prefix":"acme-icon","apiType":"chat","baseUrl":"https://a.example.com/v1","icon":"` + testIconDataURI + `"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	node := decodeNode(rec)
	if node.Icon != testIconDataURI {
		t.Fatalf("create response icon = %q, want the data URI", node.Icon)
	}

	// An invalid icon is refused on create.
	rec = post(`{"name":"Bad","prefix":"bad-icon","apiType":"chat","baseUrl":"https://a.example.com/v1","icon":"javascript:alert(1)"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create invalid icon: expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	// Update omitting icon keeps the stored one (older clients).
	rec = putNode(t, router, node.ID, `{"name":"Acme 2","prefix":"acme-icon","apiType":"chat","baseUrl":"https://a.example.com/v1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update omit icon: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decodeNode(rec).Icon; got != testIconDataURI {
		t.Fatalf("update omit icon: icon = %q, want kept data URI", got)
	}

	// Update with a URL icon replaces it.
	rec = putNode(t, router, node.ID, `{"name":"Acme 2","prefix":"acme-icon","apiType":"chat","baseUrl":"https://a.example.com/v1","icon":"https://cdn.example.com/acme.png"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update URL icon: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decodeNode(rec).Icon; got != "https://cdn.example.com/acme.png" {
		t.Fatalf("update URL icon: icon = %q", got)
	}

	// The list returns the icon too.
	req := httptest.NewRequest(http.MethodGet, "/api/provider-nodes", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, req)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var list struct {
		Nodes []ProviderNodeResponse `json:"nodes"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	found := false
	for _, n := range list.Nodes {
		if n.ID == node.ID {
			found = true
			if n.Icon != "https://cdn.example.com/acme.png" {
				t.Fatalf("list icon = %q, want URL icon", n.Icon)
			}
		}
	}
	if !found {
		t.Fatalf("node %s missing from list", node.ID)
	}

	// Explicit empty string clears it; an invalid value is a 400.
	rec = putNode(t, router, node.ID, `{"name":"Acme 2","prefix":"acme-icon","apiType":"chat","baseUrl":"https://a.example.com/v1","icon":"data:text/html;base64,PHNjcmlwdD4="}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update invalid icon: expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = putNode(t, router, node.ID, `{"name":"Acme 2","prefix":"acme-icon","apiType":"chat","baseUrl":"https://a.example.com/v1","icon":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update clear icon: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decodeNode(rec).Icon; got != "" {
		t.Fatalf("update clear icon: icon = %q, want empty", got)
	}
}
