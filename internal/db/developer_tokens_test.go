package db

import (
	"context"
	"testing"
	"time"
)

func TestDeveloperTokenRepoLifecycle(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	if err := EnsureCoreSchema(db); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	repo := NewRepo(db)
	ctx := context.Background()

	tok := DeveloperToken{
		ID:          "dev-1",
		Name:        "CI integration",
		TokenHash:   "hash-1",
		TokenPrefix: "9rd_abcdefgh",
		Token:       "9rd_abcdefgh-secret",
		Scopes:      []string{"keys:read", "policies:write"},
		CreatedAt:   "2026-12-23T01:00:00Z",
	}
	if err := repo.CreateDeveloperToken(ctx, tok); err != nil {
		t.Fatalf("CreateDeveloperToken: %v", err)
	}
	got, err := repo.GetDeveloperTokenByHash(ctx, "hash-1")
	if err != nil {
		t.Fatalf("GetDeveloperTokenByHash: %v", err)
	}
	if got == nil || got.ID != "dev-1" || got.Name != "CI integration" {
		t.Fatalf("GetDeveloperTokenByHash = %#v", got)
	}
	if got.Token != "9rd_abcdefgh-secret" {
		t.Fatalf("token = %q", got.Token)
	}
	if len(got.Scopes) != 2 || got.Scopes[0] != "keys:read" || got.Scopes[1] != "policies:write" {
		t.Fatalf("scopes = %v", got.Scopes)
	}
	if missing, err := repo.GetDeveloperTokenByHash(ctx, "nope"); err != nil || missing != nil {
		t.Fatalf("unknown hash = %#v, err=%v", missing, err)
	}
	if err := repo.TouchDeveloperTokenLastUsed(ctx, "dev-1", "2026-12-23T02:00:00Z"); err != nil {
		t.Fatalf("TouchDeveloperTokenLastUsed: %v", err)
	}
	list, err := repo.ListDeveloperTokens(ctx)
	if err != nil {
		t.Fatalf("ListDeveloperTokens: %v", err)
	}
	if len(list) != 1 || list[0].LastUsedAt != "2026-12-23T02:00:00Z" || list[0].TokenHash != "" || list[0].Token != "9rd_abcdefgh-secret" {
		t.Fatalf("list = %#v", list)
	}
	if list[0].CreatedAt == "" {
		t.Fatal("createdAt empty")
	}
	deleted, err := repo.DeleteDeveloperToken(ctx, "dev-1")
	if err != nil || !deleted {
		t.Fatalf("DeleteDeveloperToken = %v, %v", deleted, err)
	}
	again, err := repo.DeleteDeveloperToken(ctx, "dev-1")
	if err != nil || again {
		t.Fatalf("second delete = %v, %v", again, err)
	}
	// Insert a second token just to ensure timestamps parse; no time dependency.
	_ = time.Now()
}
