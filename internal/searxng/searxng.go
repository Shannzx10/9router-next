// Package searxng provisions a local SearXNG instance for the gateway's web
// search lane. It is this fork's own convenience: upstream expects the
// operator to supply a search backend, and the gateway's searxng registry
// entry points at http://localhost:4000/search.
//
// The package only writes two files (a minimal settings.yml with JSON output
// enabled and a docker-compose.yml beside it) and shells out to Docker. It
// never touches the database, and every external command is injected so the
// files can be unit-tested without Docker.
package searxng

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	// DefaultPort is where the gateway's searxng registry entry points.
	DefaultPort   = 4000
	containerName = "9router-searxng"
)

// Settings renders the minimal SearXNG settings.
//
// JSON is the part that matters: the image serves HTML only by default, and
// the gateway asks for format=json. `use_default_settings` keeps the image's
// engine list, so this file only overrides what has to change.
func Settings(secret string) string {
	return `use_default_settings: true

server:
  secret_key: "` + secret + `"
  bind_address: "0.0.0.0"
  port: 8080
  limiter: false
  image_proxy: false

search:
  safe_search: 0
  formats:
    - html
    - json
`
}

// Compose renders the compose file: published on loopback only (the gateway
// calls it from the same machine), settings mounted read-only, restarted on
// boot.
func Compose() string {
	return fmt.Sprintf(`services:
  searxng:
    image: searxng/searxng:latest
    container_name: %s
    restart: unless-stopped
    ports:
      - "127.0.0.1:%d:8080"
    volumes:
      - ./settings.yml:/etc/searxng/settings.yml:ro
`, containerName, DefaultPort)
}

// EnsureFiles writes settings.yml (with a random secret, once) and
// docker-compose.yml into dir. Existing files are kept untouched: an
// operator's edit must survive a later run.
func EnsureFiles(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("searxng: create %s: %w", dir, err)
	}
	settings := filepath.Join(dir, "settings.yml")
	if _, err := os.Stat(settings); os.IsNotExist(err) {
		secret, err := randomSecret()
		if err != nil {
			return err
		}
		if err := os.WriteFile(settings, []byte(Settings(secret)), 0o600); err != nil {
			return fmt.Errorf("searxng: write settings: %w", err)
		}
	}
	compose := filepath.Join(dir, "docker-compose.yml")
	if _, err := os.Stat(compose); os.IsNotExist(err) {
		if err := os.WriteFile(compose, []byte(Compose()), 0o644); err != nil {
			return fmt.Errorf("searxng: write compose: %w", err)
		}
	}
	return nil
}

func randomSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("searxng: secret: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// Runner runs one external command in dir (docker, in production).
type Runner func(ctx context.Context, dir string, name string, args ...string) error

// Up writes the files and starts the container.
func Up(ctx context.Context, dir string, run Runner) error {
	if err := EnsureFiles(dir); err != nil {
		return err
	}
	return run(ctx, dir, "docker", "compose", "up", "-d")
}

// Down stops the container; the files (and settings) stay.
func Down(ctx context.Context, dir string, run Runner) error {
	return run(ctx, dir, "docker", "compose", "down")
}

// Reachable probes the local instance the gateway would call.
func Reachable(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("http://127.0.0.1:%d/", DefaultPort), nil)
	if err != nil {
		return false
	}
	client := &http.Client{Timeout: 3 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = res.Body.Close() }()
	return res.StatusCode < 500
}
