package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"9router/proxy/internal/auth"
	"9router/proxy/internal/db"
	"9router/proxy/internal/developer"
	"9router/proxy/internal/handlerutil"
)

// DeveloperTokenInfo is the authenticated developer token carried on the
// request context for the Developer API handlers.
type DeveloperTokenInfo struct {
	ID         string
	Name       string
	Scopes     []string
	CreatedAt  string
	LastUsedAt string
	ExpiresAt  string
}

// HasScope reports whether the token was granted scope.
func (i *DeveloperTokenInfo) HasScope(scope string) bool {
	if i == nil {
		return false
	}
	for _, s := range i.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

type developerTokenCtxKey struct{}

// DeveloperTokenFromContext returns the developer token authenticated by
// RequireDeveloperToken, or nil when the request is not on a developer route or
// the middleware was not installed.
func DeveloperTokenFromContext(ctx context.Context) *DeveloperTokenInfo {
	if ctx == nil {
		return nil
	}
	info, _ := ctx.Value(developerTokenCtxKey{}).(*DeveloperTokenInfo)
	return info
}

// extractDeveloperCredential reads a developer token from the standard headers.
// Query-string credentials are deliberately not accepted: management tokens are
// long-lived and must not end up in access logs or browser history.
func extractDeveloperCredential(r *http.Request) string {
	if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); authHeader != "" {
		if parts := strings.SplitN(authHeader, " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
			return strings.TrimSpace(parts[1])
		}
	}
	if key := strings.TrimSpace(r.Header.Get("X-API-Key")); key != "" {
		return key
	}
	return strings.TrimSpace(r.Header.Get("X-Developer-Token"))
}

// RequireOperatorAuth gates routes that mint or revoke credentials: a
// dashboard session, the local CLI token, or an open install with login
// disabled. An engine client API key is deliberately refused, so a leaked or
// tenant inference key cannot escalate itself into developer-token management.
func RequireOperatorAuth(repo *db.Repo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !auth.RequireLogin(repo) || auth.SessionValid(r) || auth.ValidCLIToken(r.Header.Get(auth.CLITokenHeader)) {
				next.ServeHTTP(w, r)
				return
			}
			handlerutil.WriteJSONErrorCode(w, http.StatusUnauthorized, "dashboard_session_required",
				"Unauthorized: dashboard session required")
		})
	}
}

// RequireDeveloperToken authenticates a Developer API request against the
// developer_tokens table. It rejects missing, unknown, expired and revoked
// tokens with 401 before any scope check runs.
func RequireDeveloperToken(repo *db.Repo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := extractDeveloperCredential(r)
			if raw == "" {
				handlerutil.WriteJSONErrorCode(w, http.StatusUnauthorized, "missing_developer_token",
					"Provide a developer token via Authorization: Bearer 9rd_... or X-API-Key.")
				return
			}
			if !strings.HasPrefix(raw, developer.TokenPrefix) {
				handlerutil.WriteJSONErrorCode(w, http.StatusUnauthorized, "invalid_developer_token",
					"Invalid developer token.")
				return
			}
			if repo == nil {
				handlerutil.WriteJSONError(w, http.StatusInternalServerError, "developer API is not configured")
				return
			}
			hash := developer.HashToken(raw)
			tok, err := repo.GetDeveloperTokenByHash(r.Context(), hash)
			if err != nil {
				handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to verify developer token")
				return
			}
			if tok == nil {
				handlerutil.WriteJSONErrorCode(w, http.StatusUnauthorized, "invalid_developer_token",
					"Invalid developer token.")
				return
			}
			now := time.Now().UTC()
			if developer.IsExpired(tok.ExpiresAt, now) {
				handlerutil.WriteJSONErrorCode(w, http.StatusUnauthorized, "developer_token_expired",
					"This developer token has expired.")
				return
			}
			// Record use for the token list; a failure here must not block the
			// authenticated request.
			_ = repo.TouchDeveloperTokenLastUsed(r.Context(), tok.ID, now.Format(time.RFC3339))
			info := &DeveloperTokenInfo{
				ID:         tok.ID,
				Name:       tok.Name,
				Scopes:     tok.Scopes,
				CreatedAt:  tok.CreatedAt,
				LastUsedAt: now.Format(time.RFC3339),
				ExpiresAt:  tok.ExpiresAt,
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), developerTokenCtxKey{}, info)))
		})
	}
}

// RequireDeveloperScope enforces one scope on a Developer API route. It must
// run after RequireDeveloperToken.
func RequireDeveloperScope(scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			info := DeveloperTokenFromContext(r.Context())
			if info == nil || !info.HasScope(scope) {
				handlerutil.WriteJSONErrorCode(w, http.StatusForbidden, "insufficient_scope",
					"Developer token lacks required scope: "+scope)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
