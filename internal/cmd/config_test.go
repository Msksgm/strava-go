package cmd

import (
	"os"
	"testing"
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
