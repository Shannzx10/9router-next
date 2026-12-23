package searxng

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsEnablesJSON(t *testing.T) {
	got := Settings("abc123")
	if !strings.Contains(got, "formats:") || !strings.Contains(got, "- json") {
		t.Errorf("settings must enable JSON output (the gateway asks for format=json):\n%s", got)
	}
	if !strings.Contains(got, `secret_key: "abc123"`) {
		t.Errorf("settings must carry the given secret:\n%s", got)
	}
}

func TestComposePublishesLoopback(t *testing.T) {
	got := Compose()
	if !strings.Contains(got, "127.0.0.1:4000:8080") {
		t.Errorf("compose must publish on loopback:4000:\n%s", got)
	}
	if !strings.Contains(got, "./settings.yml:/etc/searxng/settings.yml:ro") {
		t.Errorf("compose must mount the settings read-only:\n%s", got)
	}
}

func TestEnsureFilesKeepsOperatorEdits(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureFiles(dir); err != nil {
		t.Fatalf("EnsureFiles: %v", err)
	}
	settings := filepath.Join(dir, "settings.yml")
	first, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(first), "- json") {
		t.Fatal("generated settings lack JSON")
	}
	// An operator edits the file; a second run must not overwrite it.
	if err := os.WriteFile(settings, []byte("edited-by-operator\n"), 0o600); err != nil {
		t.Fatalf("edit settings: %v", err)
	}
	if err := EnsureFiles(dir); err != nil {
		t.Fatalf("EnsureFiles again: %v", err)
	}
	second, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("read settings again: %v", err)
	}
	if string(second) != "edited-by-operator\n" {
		t.Errorf("operator edit was overwritten: %q", second)
	}
}

func TestUpRunsCompose(t *testing.T) {
	dir := t.TempDir()
	var gotName string
	var gotArgs []string
	run := func(_ context.Context, _ string, name string, args ...string) error {
		gotName = name
		gotArgs = args
		return nil
	}
	if err := Up(context.Background(), dir, run); err != nil {
		t.Fatalf("Up: %v", err)
	}
	if gotName != "docker" || strings.Join(gotArgs, " ") != "compose up -d" {
		t.Errorf("ran %q %v, want docker compose up -d", gotName, gotArgs)
	}
}
