package strava

import (
	"errors"
	"testing"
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
