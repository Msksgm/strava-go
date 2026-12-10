package strava

import (
	"context"
	"errors"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

// OAuthConfig configures OAuth token refresh for a Strava account.
// All fields are required.
type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RefreshToken string
}

type oauthTokenSource struct {
	config *oauth2.Config
	token  *oauth2.Token
	mu     sync.Mutex
}

// NewOAuthTokenSource creates an OAuth token source without making a network request.
// Token retrieval and refresh are deferred to AccessToken.
// It returns an error if oauthConfig is nil or any required field is empty.
func NewOAuthTokenSource(oauthConfig *OAuthConfig) (AccessTokenSource, error) {
	if oauthConfig == nil {
		return nil, errors.New("strava: OAuth config is required")
	}

	if oauthConfig.ClientID == "" {
		return nil, &ValidationError{Field: "client_id", Message: "is required"}
	}
	if oauthConfig.ClientSecret == "" {
		return nil, &ValidationError{Field: "client_secret", Message: "is required"}
	}
	if oauthConfig.RefreshToken == "" {
		return nil, &ValidationError{Field: "refresh_token", Message: "is required"}
	}

	endpoint := endpoints.Strava
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	config := &oauth2.Config{
		ClientID:     oauthConfig.ClientID,
		ClientSecret: oauthConfig.ClientSecret,
		Endpoint:     endpoint,
	}

	token := &oauth2.Token{RefreshToken: oauthConfig.RefreshToken}

	return &oauthTokenSource{
		config: config,
		token:  token,
	}, nil
}

func (o *oauthTokenSource) AccessToken(ctx context.Context) (string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return "", err
	}
	source := o.config.TokenSource(ctx, o.token)
	token, err := source.Token()
	if err != nil {
		return "", err
	}
	o.token = token
	return token.AccessToken, nil
}
