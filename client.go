package strava

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ClientConfig configures a Strava API client.
type ClientConfig struct {
	HTTPClient  *http.Client
	TokenSource AccessTokenSource
}

// AccessTokenSource provides an access token for API requests.
type AccessTokenSource interface {
	AccessToken(ctx context.Context) (string, error)
}

// Client is a client for the Strava API.
type Client struct {
	httpClient  *http.Client
	tokenSource AccessTokenSource
}

// ErrTokenSourceRequired indicates that no token source was configured.
var ErrTokenSourceRequired = errors.New("strava: token source is required")

// NewClient creates a client without making an API request.
// TokenSource is required. If HTTPClient is nil, a client with a 30-second
// timeout is used.
func NewClient(config ClientConfig) (*Client, error) {
	if config.TokenSource == nil {
		return nil, ErrTokenSourceRequired
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &Client{
		httpClient:  httpClient,
		tokenSource: config.TokenSource,
	}, nil
}

// StaticTokenSource provides a fixed access token. It does not refresh tokens.
func StaticTokenSource(accessToken string) AccessTokenSource {
	return staticTokenSource{token: accessToken}
}

type staticTokenSource struct {
	token string
}

func (s staticTokenSource) AccessToken(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if s.token == "" {
		return "", errors.New("strava: access token is empty")
	}
	return s.token, nil
}
