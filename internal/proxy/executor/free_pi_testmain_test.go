package executor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"9router/proxy/internal/providers"
)

// TestMain pins free-pi's /client-version endpoint for the whole package.
// ResolveFreePiClientVersion refreshes that endpoint from the request path, so
// without this every test that forwards a free-pi request dials the real
// origin — the unit suite then depends on the network and starts failing when
// upstream publishes a new release (AGENTS.md §5.C.3). Individual tests that
// need a scripted sequence still override it through versionStub.
func TestMain(m *testing.M) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"min":"` + providers.FreePiClientVersion + `","latest":"` + providers.FreePiClientVersion + `"}`))
	}))

	restore := providers.SetFreePiClientVersionEndpointForTesting(srv.URL)
	providers.ResetFreePiClientVersionForTesting()

	code := m.Run()

	restore()
	srv.Close()
	os.Exit(code)
}
