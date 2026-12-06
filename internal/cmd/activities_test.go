package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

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
