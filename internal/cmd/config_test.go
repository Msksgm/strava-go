package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestLoadAccessToken(t *testing.T) {
	cases := map[string]struct {
		setEnv    bool
		value     string
		wantToken string
		wantErr   bool
	}{
		"returns the configured access token": {
			setEnv:    true,
			value:     "test-token",
			wantToken: "test-token",
		},
		"rejects an unset access token": {
			setEnv:  false,
			wantErr: true,
		},
		"rejects an empty access token": {
			setEnv:  true,
			value:   "",
			wantErr: true,
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			t.Setenv("STRAVA_ACCESS_TOKEN", tt.value)

			if !tt.setEnv {
				if err := os.Unsetenv("STRAVA_ACCESS_TOKEN"); err != nil {
					t.Fatal(err)
				}
			}
			token, err := loadAccessToken()

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error=%t, got %v", tt.wantErr, err)
			}
			if token != tt.wantToken {
				t.Error("returned token does not match the expected token")
			}
		})
	}
}

func TestLoadOAuthToken(t *testing.T) {
	const fileJSON = `{"access_token":"file-access-token","token_type":"Bearer","refresh_token":"file-refresh-token","expiry":"2026-12-15T00:00:00Z"}`
	fileToken := &oauth2.Token{
		AccessToken:  "file-access-token",
		TokenType:    "Bearer",
		RefreshToken: "file-refresh-token",
		Expiry:       time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC),
	}
	cases := map[string]struct {
		fileJSON            string
		setEnv              bool
		envToken            string
		expectedToken       *oauth2.Token
		expectedErrMessage  string
		expectedSyntaxError bool
	}{
		"prefers the token file over the environment": {
			fileJSON:      fileJSON,
			setEnv:        true,
			envToken:      "test-old-token",
			expectedToken: fileToken,
		},
		"loads the token file without an environment token": {
			fileJSON:      fileJSON,
			expectedToken: fileToken,
		},
		"uses the environment when the token file is missing": {
			setEnv:        true,
			envToken:      "test-token",
			expectedToken: &oauth2.Token{RefreshToken: "test-token"},
		},
		"rejects an unset refresh token when the file is missing": {
			expectedErrMessage: "STRAVA_REFRESH_TOKEN is not defined",
		},
		"rejects an empty refresh token when the file is missing": {
			setEnv:             true,
			expectedErrMessage: "STRAVA_REFRESH_TOKEN is not defined",
		},
		"does not fall back to the environment for invalid JSON": {
			fileJSON:            "{invalid-json}",
			setEnv:              true,
			envToken:            "test-token",
			expectedSyntaxError: true,
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			t.Setenv("STRAVA_REFRESH_TOKEN", tt.envToken)
			if !tt.setEnv {
				if err := os.Unsetenv("STRAVA_REFRESH_TOKEN"); err != nil {
					t.Fatal(err)
				}
			}

			path := filepath.Join(t.TempDir(), "tokens.json")
			// An empty fileJSON means that the token file does not exist.
			if tt.fileJSON != "" {
				if err := os.WriteFile(path, []byte(tt.fileJSON), 0o600); err != nil {
					t.Fatalf("failed to prepare token file: %v", err)
				}
			}

			token, err := loadOAuthToken(path)
			wantErr := tt.expectedErrMessage != "" || tt.expectedSyntaxError
			if (err != nil) != wantErr {
				t.Fatalf("expected error=%t, got %v", wantErr, err)
			}
			if wantErr {
				if token != nil {
					t.Error("expected a nil token on error")
				}
				if tt.expectedErrMessage != "" && err.Error() != tt.expectedErrMessage {
					t.Errorf("expected error message=%q, got %q", tt.expectedErrMessage, err.Error())
				}
				if tt.expectedSyntaxError {
					var syntaxErr *json.SyntaxError
					if !errors.As(err, &syntaxErr) {
						t.Errorf("expected *json.SyntaxError, got %T: %v", err, err)
					}
				}
				return
			}

			if token == nil {
				t.Fatal("expected a non-nil token, got nil")
			}
			if token.AccessToken != tt.expectedToken.AccessToken {
				t.Errorf("expected access token=%q, got %q", tt.expectedToken.AccessToken, token.AccessToken)
			}
			if token.TokenType != tt.expectedToken.TokenType {
				t.Errorf("expected token type=%q, got %q", tt.expectedToken.TokenType, token.TokenType)
			}
			if token.RefreshToken != tt.expectedToken.RefreshToken {
				t.Errorf("expected refresh token=%q, got %q", tt.expectedToken.RefreshToken, token.RefreshToken)
			}
			if !token.Expiry.Equal(tt.expectedToken.Expiry) {
				t.Errorf("expected expiry=%v, got %v", tt.expectedToken.Expiry, token.Expiry)
			}
		})
	}
}

func TestSaveAndLoadTokenFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "strava-go")
	path := filepath.Join(dir, "tokens.json")
	expected := &oauth2.Token{
		AccessToken:  "test-access-token",
		TokenType:    "Bearer",
		RefreshToken: "test-refresh-token",
		Expiry:       time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC),
	}

	if err := saveTokenFile(path, expected); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat token file: %v", err)
	}
	if got := fileInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("expected file permissions=%#o, got %#o", 0o600, got)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("failed to stat token directory: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Errorf("expected directory permissions=%#o, got %#o", 0o700, got)
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: read the test-created token file inside t.TempDir.
	if err != nil {
		t.Fatalf("failed to read saved JSON: %v", err)
	}
	var stored map[string]any
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatalf("saved token file is not valid JSON: %v", err)
	}
	expectedJSON := map[string]string{
		"access_token":  expected.AccessToken,
		"token_type":    expected.TokenType,
		"refresh_token": expected.RefreshToken,
		"expiry":        expected.Expiry.Format(time.RFC3339),
	}
	for key, value := range expectedJSON {
		if got := stored[key]; got != value {
			t.Errorf("expected JSON %s=%q, got %v", key, value, got)
		}
	}

	actual, err := loadTokenFile(path)
	if err != nil {
		t.Fatalf("failed to load token: %v", err)
	}
	if actual == nil {
		t.Fatal("expected a non-nil token, got nil")
	}
	if actual.AccessToken != expected.AccessToken {
		t.Errorf("expected access token=%q, got %q", expected.AccessToken, actual.AccessToken)
	}
	if actual.TokenType != expected.TokenType {
		t.Errorf("expected token type=%q, got %q", expected.TokenType, actual.TokenType)
	}
	if actual.RefreshToken != expected.RefreshToken {
		t.Errorf("expected refresh token=%q, got %q", expected.RefreshToken, actual.RefreshToken)
	}
	if !actual.Expiry.Equal(expected.Expiry) {
		t.Errorf("expected expiry=%v, got %v", expected.Expiry, actual.Expiry)
	}
}
