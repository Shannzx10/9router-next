package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"9router/proxy/internal/mlai"
	"9router/proxy/internal/providers"
)

func init() {
	Register("mlai", refreshMlAI)
}

// mlaiBaseURL is a variable so tests can point the mint call at an httptest
// server instead of the real code.ml.ai host.
var mlaiBaseURL = mlai.DefaultBaseURL

// refreshMlAI renews an ML AI run token. The connection stores the long-lived
// device token in refreshToken and the 12-hour run token in accessToken/apiKey;
// minting a new run token is the whole refresh, and the device token is
// handed back unchanged so the next renewal still has it.
func refreshMlAI(ctx context.Context, p *Params) (*TokenResult, error) {
	if p == nil {
		return nil, fmt.Errorf("mlai: params are required")
	}
	if p.RefreshToken == "" {
		return nil, fmt.Errorf("mlai: device token is required")
	}
	httpClient := p.Client
	if httpClient == nil {
		httpClient = defaultRefreshHTTPClient
	}
	client := mlai.NewClient(mlaiBaseURL, httpClient)
	run, err := client.MintRun(ctx, p.RefreshToken)
	if err != nil {
		var apiErr *mlai.APIError
		if errors.As(err, &apiErr) && (apiErr.Status == http.StatusUnauthorized || apiErr.Status == http.StatusForbidden) {
			return nil, fmt.Errorf("mlai: %w", &providers.OAuthRefreshError{Status: apiErr.Status, Body: apiErr.Body})
		}
		return nil, fmt.Errorf("mlai: mint run token: %w", err)
	}
	expiresIn := int(time.Until(run.Expires).Seconds())
	if expiresIn <= 0 {
		expiresIn = int(mlai.RunTokenLifetime.Seconds())
	}
	return &TokenResult{
		AccessToken:  run.Token,
		RefreshToken: p.RefreshToken,
		ExpiresIn:    expiresIn,
		APIKey:       run.Token,
	}, nil
}
