package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// DeveloperToken is one management credential for the Developer API. The
// SHA-256 lookup hash authenticates each request; the plaintext token column is
// kept so the dashboard operator can reveal and copy it again like client API
// keys (the token is never returned to non-operator callers).
type DeveloperToken struct {
	ID          string
	Name        string
	TokenHash   string
	TokenPrefix string
	Token       string
	Scopes      []string
	CreatedAt   string
	LastUsedAt  string
	ExpiresAt   string
}

// CreateDeveloperToken inserts a developer token row.
func (r *Repo) CreateDeveloperToken(ctx context.Context, t DeveloperToken) error {
	scopes, err := json.Marshal(t.Scopes)
	if err != nil {
		return fmt.Errorf("create developer token: encode scopes: %w", err)
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO developer_tokens (id, name, token_hash, token_prefix, token, scopes, created_at, last_used_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.TokenHash, t.TokenPrefix, t.Token, string(scopes), t.CreatedAt, t.LastUsedAt, t.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("create developer token %s: %w", t.ID, err)
	}
	return nil
}

// ListDeveloperTokens returns every developer token, newest first. The secret
// hash is deliberately omitted: the list only needs metadata for the UI.
func (r *Repo) ListDeveloperTokens(ctx context.Context) ([]DeveloperToken, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, token_prefix, token, scopes, created_at, last_used_at, expires_at
		 FROM developer_tokens ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list developer tokens: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]DeveloperToken, 0)
	for rows.Next() {
		var t DeveloperToken
		var scopesJSON string
		if err := rows.Scan(&t.ID, &t.Name, &t.TokenPrefix, &t.Token, &scopesJSON, &t.CreatedAt, &t.LastUsedAt, &t.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scan developer token: %w", err)
		}
		t.Scopes = decodeDeveloperScopes(scopesJSON)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate developer tokens: %w", err)
	}
	return out, nil
}

// GetDeveloperTokenByHash looks up a token by its SHA-256 hash, returning
// (nil, nil) when no row matches.
func (r *Repo) GetDeveloperTokenByHash(ctx context.Context, hash string) (*DeveloperToken, error) {
	if hash == "" {
		return nil, nil
	}
	var t DeveloperToken
	var scopesJSON string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, token_hash, token_prefix, token, scopes, created_at, last_used_at, expires_at
		 FROM developer_tokens WHERE token_hash = ? LIMIT 1`, hash,
	).Scan(&t.ID, &t.Name, &t.TokenHash, &t.TokenPrefix, &t.Token, &scopesJSON, &t.CreatedAt, &t.LastUsedAt, &t.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get developer token by hash: %w", err)
	}
	t.Scopes = decodeDeveloperScopes(scopesJSON)
	return &t, nil
}

// DeleteDeveloperToken removes a token by id and reports whether a row was
// deleted.
func (r *Repo) DeleteDeveloperToken(ctx context.Context, id string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM developer_tokens WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete developer token %s: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete developer token %s rows: %w", id, err)
	}
	return affected > 0, nil
}

// TouchDeveloperTokenLastUsed records the last authenticated use of a token.
func (r *Repo) TouchDeveloperTokenLastUsed(ctx context.Context, id, at string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE developer_tokens SET last_used_at = ? WHERE id = ?`, at, id)
	if err != nil {
		return fmt.Errorf("touch developer token %s: %w", id, err)
	}
	return nil
}

func decodeDeveloperScopes(raw string) []string {
	var scopes []string
	if err := json.Unmarshal([]byte(raw), &scopes); err != nil {
		return []string{}
	}
	if scopes == nil {
		return []string{}
	}
	return scopes
}
