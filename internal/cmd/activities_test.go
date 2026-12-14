package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/Msksgm/strava-go"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestActivitiesListCmdRun(t *testing.T) {
	cases := map[string]struct {
		from              string
		until             string
		bodies            []string
		wantErr           bool
		wantErrorContains []string
		wantOutput        string
	}{
		"accepts a valid time range": {
			from:              "2023-11-14T22:13:20Z",
			until:             "2023-11-15T22:13:20Z",
			bodies:            []string{"[]"},
			wantErr:           false,
			wantErrorContains: []string{},
			wantOutput:        "[]\n",
		},
		"outputs fetched activities as JSON": {
			from:              "2023-11-14T22:13:20Z",
			until:             "2023-11-15T22:13:20Z",
			bodies:            []string{`[{"id":1}]`, "[]"},
			wantErr:           false,
			wantErrorContains: []string{},
			wantOutput:        "[{\"id\":1}]\n",
		},
		"rejects equal start and end times": {
			from:              "2023-11-14T22:13:20Z",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"must be after from"},
		},
		"rejects a reversed time range": {
			from:              "2023-11-15T22:13:20Z",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"must be after from"},
		},
		"rejects an invalid from value": {
			from:              "invalid",
			until:             "2023-11-14T22:13:20Z",
			wantErr:           true,
			wantErrorContains: []string{"invalid --from:"},
		},
		"rejects an invalid until value": {
			from:              "2023-11-14T22:13:20Z",
			until:             "invalid",
			wantErr:           true,
			wantErrorContains: []string{"invalid --until:"},
		},
		"reports both errors when from and until are invalid": {
			from:              "invalid",
			until:             "invalid",
			wantErr:           true,
			wantErrorContains: []string{"invalid --from:", "invalid --until:"},
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			t.Setenv("STRAVA_ACCESS_TOKEN", "test-token")
			calls := 0
			httpClient := &http.Client{
				Transport: testTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if calls > len(tt.bodies) {
						return nil, fmt.Errorf(
							"expected at most %d requests, got %d",
							len(tt.bodies), calls,
						)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(tt.bodies[calls-1])),
						Request:    req,
					}, nil
				}),
			}

			activitiesListCmd := ActivitiesListCmd{From: tt.from, Until: tt.until, HTTPClient: httpClient}

			var out bytes.Buffer
			err := activitiesListCmd.Run(context.Background(), &out)

			if calls != len(tt.bodies) {
				t.Errorf("expected %d requests, got %d", len(tt.bodies), calls)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error=%t, got %v", tt.wantErr, err)
			}
			if err != nil {
				for _, expected := range tt.wantErrorContains {
					if !strings.Contains(err.Error(), expected) {
						t.Errorf("expected error to contain %q, got %q", expected, err.Error())
					}
				}
			}
			if got := out.String(); got != tt.wantOutput {
				t.Errorf("expected output %q, got %q", tt.wantOutput, got)
			}
		})
	}
}

type testPage struct {
	statusCode int
	body       string
}

func TestActivitiesListCmdRunOAuth(t *testing.T) {
	t.Setenv("STRAVA_ACCESS_TOKEN", "")
	if err := os.Unsetenv("STRAVA_ACCESS_TOKEN"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRAVA_CLIENT_ID", "test-client-id")
	t.Setenv("STRAVA_CLIENT_SECRET", "test-client-secret")
	t.Setenv("STRAVA_REFRESH_TOKEN", "test-initial-refresh-token")
	dir := filepath.Join(t.TempDir(), "strava-go")
	t.Setenv("STRAVA_GO_CONFIG_DIR", dir)
	tokenPath := filepath.Join(dir, "tokens.json")

	tokenCalls := 0
	activityCalls := 0
	pages := []string{`[{"id":1}]`, `[]`}
	httpClient := &http.Client{
		Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.Scheme != "https" || req.URL.Host != "www.strava.com" {
				return nil, fmt.Errorf("unexpected request URL: %s", req.URL)
			}
			var body string
			switch req.URL.Path {
			case "/oauth/token":
				tokenCalls++
				if tokenCalls > 1 {
					return nil, errors.New("unexpected additional token refresh")
				}
				if req.Method != http.MethodPost {
					return nil, fmt.Errorf("expected token request method=%q, got %q", http.MethodPost, req.Method)
				}
				if err := req.ParseForm(); err != nil {
					return nil, fmt.Errorf("failed to parse token request: %w", err)
				}
				expectedForm := map[string]string{
					"grant_type":    "refresh_token",
					"client_id":     "test-client-id",
					"client_secret": "test-client-secret",
					"refresh_token": "test-initial-refresh-token",
				}
				for key, expected := range expectedForm {
					if req.PostForm.Get(key) != expected {
						t.Errorf("unexpected value for token request field %s", key)
					}
				}
				body = `{"access_token":"test-access-token","token_type":"Bearer","refresh_token":"test-updated-refresh-token","expires_in":3600}`
			case "/api/v3/athlete/activities":
				activityCalls++
				if activityCalls > len(pages) {
					return nil, fmt.Errorf("expected at most %d activity requests, got %d", len(pages), activityCalls)
				}
				if req.Method != http.MethodGet {
					return nil, fmt.Errorf("expected activity request method=%q, got %q", http.MethodGet, req.Method)
				}
				if req.Header.Get("Authorization") != "Bearer test-access-token" {
					t.Error("activity request did not use the OAuth access token")
				}
				if got := req.URL.Query().Get("page"); got != strconv.Itoa(activityCalls) {
					t.Errorf("expected page=%d, got %q", activityCalls, got)
				}
				if activityCalls == 1 {
					saved, err := loadTokenFile(tokenPath)
					if err != nil {
						return nil, fmt.Errorf("tokens were not saved before fetching activities: %w", err)
					}
					if saved.RefreshToken != "test-updated-refresh-token" {
						t.Error("the rotated refresh token was not saved before fetching activities")
					}
				}
				body = pages[activityCalls-1]
			default:
				return nil, fmt.Errorf("unexpected request path: %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}

	// Fail locally if Run does not supply its HTTP client for token refresh.
	fallbackClient := &http.Client{
		Transport: testTransport(func(_ *http.Request) (*http.Response, error) {
			return nil, errors.New("token request bypassed the command HTTP client")
		}),
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, fallbackClient)
	startedAt := time.Now()

	// Each Run loads a new TokenSource; the second run must reuse the saved file.
	for run := 1; run <= 2; run++ {
		activityCalls = 0
		command := ActivitiesListCmd{
			From:       "2023-11-14T22:13:20Z",
			Until:      "2023-11-15T22:13:20Z",
			HTTPClient: httpClient,
		}
		var out bytes.Buffer
		if err := command.Run(ctx, &out); err != nil {
			t.Fatalf("run %d failed: %v", run, err)
		}
		if got := out.String(); got != "[{\"id\":1}]\n" {
			t.Errorf("run %d: expected activity JSON, got %q", run, got)
		}
		if tokenCalls != 1 {
			t.Errorf("run %d: expected 1 total token request, got %d", run, tokenCalls)
		}
		if activityCalls != len(pages) {
			t.Errorf("run %d: expected %d activity requests, got %d", run, len(pages), activityCalls)
		}

		saved, err := loadTokenFile(tokenPath)
		if err != nil {
			t.Fatalf("run %d: failed to load saved tokens: %v", run, err)
		}
		if saved.AccessToken != "test-access-token" || saved.RefreshToken != "test-updated-refresh-token" || saved.TokenType != "Bearer" {
			t.Errorf("run %d: saved tokens do not match the OAuth response", run)
		}
		if saved.Expiry.Before(startedAt.Add(time.Hour)) || saved.Expiry.After(time.Now().Add(time.Hour)) {
			t.Errorf("run %d: expected saved expiry approximately one hour after token acquisition, got %v", run, saved.Expiry)
		}
	}
}

func TestActivitiesListCmdRunAPIError(t *testing.T) {
	cases := map[string]struct {
		pages          []testPage
		wantStatusCode int
		wantOutput     string
	}{
		"does not output partial activities on API failure": {
			pages: []testPage{
				{statusCode: http.StatusOK, body: `[{"id":1}]`},
				{statusCode: http.StatusInternalServerError, body: ""},
			},
			wantStatusCode: http.StatusInternalServerError,
			wantOutput:     "",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			t.Setenv("STRAVA_ACCESS_TOKEN", "test-token")
			calls := 0
			httpClient := &http.Client{
				Transport: testTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if calls > len(tt.pages) {
						return nil, fmt.Errorf(
							"expected at most %d requests, got %d",
							len(tt.pages), calls,
						)
					}
					page := tt.pages[calls-1]
					return &http.Response{
						StatusCode: page.statusCode,
						Body:       io.NopCloser(strings.NewReader(page.body)),
						Request:    req,
					}, nil
				}),
			}
			command := ActivitiesListCmd{
				From:       "2023-11-14T22:13:20Z",
				Until:      "2023-11-15T22:13:20Z",
				HTTPClient: httpClient,
			}

			var out bytes.Buffer
			err := command.Run(context.Background(), &out)

			var apiErr *strava.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *strava.APIError, got %T: %v", err, err)
			}

			if apiErr.StatusCode != tt.wantStatusCode {
				t.Fatalf("expected API error status %d, got %d", tt.wantStatusCode, apiErr.StatusCode)
			}

			if calls != len(tt.pages) {
				t.Errorf("expected %d requests, got %d", len(tt.pages), calls)
			}

			if got := out.String(); got != tt.wantOutput {
				t.Errorf("expected output %q, got %q", tt.wantOutput, got)
			}
		})
	}
}
