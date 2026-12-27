package media

import (
	"net/url"
	"testing"
)

// The generic GET-search mapping: q from the query, format preserved from the
// configured URL, remaining scalar fields forwarded. Without q, SearXNG
// answers its HTML page instead of JSON.
func TestGenericSearchParams(t *testing.T) {
	got, err := genericSearchParams(
		"http://localhost:4000/search?format=json",
		[]byte(`{"query":"go memory model","max_results":3,"language":"id"}`),
	)
	if err != nil {
		t.Fatalf("genericSearchParams: %v", err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse %q: %v", got, err)
	}
	q := u.Query()
	if q.Get("q") != "go memory model" {
		t.Errorf("q = %q", q.Get("q"))
	}
	if q.Get("format") != "json" {
		t.Errorf("format = %q, want json (the configured URL's query must survive)", q.Get("format"))
	}
	if q.Get("max_results") != "3" {
		t.Errorf("max_results = %q", q.Get("max_results"))
	}
	if q.Get("language") != "id" {
		t.Errorf("language = %q", q.Get("language"))
	}

	if _, err := genericSearchParams("http://localhost:4000/search", []byte(`{"model":"x"}`)); err == nil {
		t.Error("a request without a query must be refused")
	}
}
