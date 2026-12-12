package strava

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestNewOAuthTokenSource(t *testing.T) {
	cases := map[string]struct {
		oauthConfig        *OAuthConfig
		expectedErrMessage string
		expectedField      string
	}{
		"accepts valid config": {
			oauthConfig: &OAuthConfig{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				RefreshToken: "test-refresh-token",
			},
			expectedErrMessage: "",
			expectedField:      "",
		},
		"rejects nil config": {
			oauthConfig:        nil,
			expectedErrMessage: "strava: OAuth config is required",
			expectedField:      "",
		},
		"rejects empty client ID": {
			oauthConfig: &OAuthConfig{
				ClientID:     "",
				ClientSecret: "test-client-secret",
				RefreshToken: "test-refresh-token",
			},
			expectedErrMessage: "strava: client_id: is required",
			expectedField:      "client_id",
		},
		"rejects empty client secret": {
			oauthConfig: &OAuthConfig{
				ClientID:     "test-client-id",
				ClientSecret: "",
				RefreshToken: "test-refresh-token",
			},
			expectedErrMessage: "strava: client_secret: is required",
			expectedField:      "client_secret",
		},
		"rejects empty refresh token": {
			oauthConfig: &OAuthConfig{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				RefreshToken: "",
			},
			expectedErrMessage: "strava: refresh_token: is required",
			expectedField:      "refresh_token",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			oauthTokenSource, err := NewOAuthTokenSource(tt.oauthConfig)

			if tt.expectedErrMessage == "" {
				if err != nil {
					t.Fatalf("error does not expected, go %v", err)
				}
				if oauthTokenSource == nil {
					t.Fatal("expected a non-nil token source, got nil")
				}
				return
			}

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if oauthTokenSource != nil {
				t.Fatal("expected a nil token source on error")
			}

			if tt.expectedErrMessage != err.Error() {
				t.Fatalf("expected error message=%v, got %v", tt.expectedErrMessage, err.Error())
			}

			if tt.expectedField != "" {
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("expected *ValidationError, got %T: %v", err, err)
				}

				if validationErr.Field != tt.expectedField {
					t.Errorf("expected field=%q, got %q", tt.expectedField, validationErr.Field)
				}
			}
		})
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestOAuthTokenSourceAccessToken(t *testing.T) {
	config := &OAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RefreshToken: "test-refresh-token",
	}

	cases := map[string]struct {
		accessTokenCalls  int
		expectedHTTPCalls int
		expectedToken     string
	}{
		"fetches an access token on first call": {
			accessTokenCalls:  1,
			expectedHTTPCalls: 1,
			expectedToken:     "test-access-token",
		},
		"reuses a valid access token": {
			accessTokenCalls:  2,
			expectedHTTPCalls: 1,
			expectedToken:     "test-access-token",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			oauthTokenSource, err := NewOAuthTokenSource(config)
			if err != nil {
				t.Fatalf("failed to create token source: %v", err)
			}

			calls := 0
			httpClient := &http.Client{
				Transport: testTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if calls > tt.expectedHTTPCalls {
						return nil, fmt.Errorf(
							"expected at most %d requests, got %d", 1, calls)
					}
					if req.Method != http.MethodPost {
						t.Errorf("expected method=%q, got %q", http.MethodPost, req.Method)
					}

					expectedURL := "https://www.strava.com/oauth/token"
					if req.URL.String() != expectedURL {
						t.Errorf("expected URL=%q, got %q", expectedURL, req.URL.String())
					}
					if err := req.ParseForm(); err != nil {
						return nil, fmt.Errorf("failed to parse request form: %w", err)
					}

					expectedForm := map[string]string{
						"grant_type":    "refresh_token",
						"client_id":     config.ClientID,
						"client_secret": config.ClientSecret,
						"refresh_token": config.RefreshToken,
					}

					for key, expected := range expectedForm {
						if got := req.PostForm.Get(key); got != expected {
							t.Errorf("expected form %s=%q, got %q", key, expected, got)
						}
					}

					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader("{\"access_token\":\"test-access-token\",\"expires_in\":3600}")),
						Request:    req,
					}, nil
				}),
			}
			ctx := context.WithValue(
				context.Background(),
				oauth2.HTTPClient,
				httpClient,
			)
			for range tt.accessTokenCalls {
				token, err := oauthTokenSource.AccessToken(ctx)
				if err != nil {
					t.Fatalf("failed to get access token: %v", err)
				}
				if token != tt.expectedToken {
					t.Errorf("expected token=%q, got %q", "test-access-token", token)
				}
			}

			if calls != tt.expectedHTTPCalls {
				t.Fatalf("expected %d requests, got %d", tt.expectedHTTPCalls, calls)
			}
		})
	}
}

func TestOAuthTokenSourceRefreshesExpiredToken(t *testing.T) {
	config := &OAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RefreshToken: "test-refresh-token",
	}

	source, err := NewOAuthTokenSource(config)
	if err != nil {
		t.Fatalf("failed to create token source: %v", err)
	}

	calls := 0
	httpClient := &http.Client{
		Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if calls > 2 {
				return nil, fmt.Errorf(
					"expected at most %d requests, got %d", 2, calls)
			}
			if req.Method != http.MethodPost {
				t.Errorf("expected method=%q, got %q", http.MethodPost, req.Method)
			}

			expectedURL := "https://www.strava.com/oauth/token"
			if req.URL.String() != expectedURL {
				t.Errorf("expected URL=%q, got %q", expectedURL, req.URL.String())
			}
			if err := req.ParseForm(); err != nil {
				return nil, fmt.Errorf("failed to parse request form: %w", err)
			}

			expectedForm := map[string]string{
				"grant_type":    "refresh_token",
				"client_id":     config.ClientID,
				"client_secret": config.ClientSecret,
				"refresh_token": config.RefreshToken,
			}
			if calls == 2 {
				expectedForm["refresh_token"] = "updated-refresh-token"
			}

			for key, expected := range expectedForm {
				if got := req.PostForm.Get(key); got != expected {
					t.Errorf("expected form %s=%q, got %q", key, expected, got)
				}
			}

			var responseBody string
			if calls == 1 {
				responseBody = "{\"access_token\":\"first-access-token\",\"refresh_token\":\"updated-refresh-token\",\"expires_in\":3600}"
			} else {
				responseBody = "{\"access_token\":\"second-access-token\",\"refresh_token\":\"next-refresh-token\",\"expires_in\":3600}"
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(responseBody)),
				Request:    req,
			}, nil
		}),
	}
	ctx := context.WithValue(
		context.Background(),
		oauth2.HTTPClient,
		httpClient,
	)
	token, err := source.AccessToken(ctx)
	if err != nil {
		t.Fatalf("failed to get access token: %v", err)
	}
	if token != "first-access-token" {
		t.Fatalf("expected token=%q, got %q", "first-access-token", token)
	}

	state, ok := source.(*oauthTokenSource)
	if !ok {
		t.Fatalf("expected *oauthTokenSource, got %T", source)
	}

	state.token.Expiry = time.Now().Add(-time.Hour)

	token, err = source.AccessToken(ctx)
	if err != nil {
		t.Fatalf("failed to refresh access token: %v", err)
	}
	if token != "second-access-token" {
		t.Errorf("expected token=%q, got %q", "second-access-token", token)
	}
	if calls != 2 {
		t.Fatalf("expected 2 requests, got %d", calls)
	}
}

func TestOAuthTokenSourcePreservesTokenOnRefreshError(t *testing.T) {
	config := &OAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RefreshToken: "test-refresh-token",
	}

	source, err := NewOAuthTokenSource(config)
	if err != nil {
		t.Fatalf("failed to create token source: %v", err)
	}

	state, ok := source.(*oauthTokenSource)
	if !ok {
		t.Fatalf("expected *oauthTokenSource, got %T", source)
	}

	state.token.AccessToken = "previous-access-token"
	state.token.Expiry = time.Now().Add(-time.Hour)

	before := *state.token

	expectedErr := errors.New("token refresh failed")
	calls := 0
	httpClient := &http.Client{
		Transport: testTransport(func(_ *http.Request) (*http.Response, error) {
			calls++
			return nil, expectedErr
		}),
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, httpClient)

	token, err := source.AccessToken(ctx)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected refresh error %v, got %v", expectedErr, err)
	}
	if token != "" {
		t.Errorf("expected an empty access token on error, got %q", token)
	}
	if calls != 1 {
		t.Errorf("expected 1 request, got %d", calls)
	}

	if state.token == nil {
		t.Fatal("expected the stored token to be preserved, got nil")
	}
	if state.token.AccessToken != before.AccessToken {
		t.Errorf("expected access token=%q, got %q", before.AccessToken, state.token.AccessToken)
	}
	if state.token.RefreshToken != before.RefreshToken {
		t.Errorf("expected refresh token=%q, got %q", before.RefreshToken, state.token.RefreshToken)
	}
	if !state.token.Expiry.Equal(before.Expiry) {
		t.Errorf("expected expiry=%v, got %v", before.Expiry, state.token.Expiry)
	}
}
