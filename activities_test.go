package strava

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestListActivities(t *testing.T) {
	after := time.Unix(1700000000, 0).In(time.FixedZone("JST", 9*60*60))
	before := time.Unix(1700086400, 0).In(time.FixedZone("JST", 9*60*60))
	cases := map[string]struct {
		body          string
		opts          ListActivitiesOptions
		expectedQuery url.Values
		expectedCount int
		expectError   bool
	}{
		"activities with explicit query parameters": {
			body: `[{"id":123,"name":"Morning run","distance":5000.5,"sport_type":"Run"}]`,
			opts: ListActivitiesOptions{
				After: &after, Before: &before, Page: 2, PerPage: 100,
			},
			expectedQuery: url.Values{
				"after": {"1700000000"}, "before": {"1700086400"},
				"page": {"2"}, "per_page": {"100"},
			},
			expectedCount: 1,
		},
		"zero options omit query parameters": {
			body:          `[{"id":123,"name":"Morning run","distance":5000.5,"sport_type":"Run"}]`,
			expectedCount: 1,
		},
		"empty activity list": {
			body: `[]`,
		},
		"malformed JSON": {
			body:        `[{`,
			expectError: true,
		},
		"invalid field after a valid activity": {
			body:        `[{"id":123},{"id":"not-an-integer"}]`,
			expectError: true,
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			body := &activityTestBody{Reader: strings.NewReader(tt.body)}
			headers := http.Header{"X-Ratelimit-Usage": {"1,1"}}
			calls := 0
			client, err := NewClient(ClientConfig{
				TokenSource: StaticTokenSource("test-token"),
				HTTPClient: &http.Client{
					Transport: activityTestTransport(func(req *http.Request) (*http.Response, error) {
						calls++
						if req.Method != http.MethodGet || req.URL.Scheme != "https" ||
							req.URL.Host != "www.strava.com" || req.URL.Path != "/api/v3/athlete/activities" {
							t.Errorf("unexpected request: %s %s", req.Method, req.URL)
						}
						if req.URL.Query().Encode() != tt.expectedQuery.Encode() {
							t.Errorf("expected query %q, got %q", tt.expectedQuery.Encode(), req.URL.RawQuery)
						}
						if req.Header.Get("Authorization") != "Bearer test-token" {
							t.Error("missing or incorrect Bearer authorization header")
						}
						return &http.Response{
							StatusCode: http.StatusOK,
							Header:     headers,
							Body:       body,
							Request:    req,
						}, nil
					}),
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			activities, response, err := client.ListActivities(context.Background(), tt.opts)
			if (err != nil) != tt.expectError {
				t.Fatalf("expected error=%t, got %v", tt.expectError, err)
			}
			if calls != 1 {
				t.Errorf("expected one request, got %d", calls)
			}
			if !body.closed {
				t.Error("response body was not closed")
			}
			if response == nil || response.StatusCode != http.StatusOK {
				t.Fatalf("expected HTTP response metadata, got %v", response)
			}
			headers.Set("X-Ratelimit-Usage", "2,2")
			if response.Header.Get("X-Ratelimit-Usage") != "1,1" {
				t.Error("response headers were not copied")
			}
			if tt.expectError {
				if activities != nil {
					t.Fatal("expected nil activities on decoding failure")
				}
				return
			}
			if activities == nil || len(activities) != tt.expectedCount {
				t.Fatalf("expected non-nil list of %d activities, got %#v", tt.expectedCount, activities)
			}
			if tt.expectedCount > 0 {
				activity := activities[0]
				if activity.ID == nil || *activity.ID != 123 ||
					activity.Distance == nil || *activity.Distance != 5000.5 ||
					activity.Name == nil || *activity.Name != "Morning run" ||
					activity.SportType == nil || *activity.SportType != "Run" {
					t.Fatal("activity fields were not decoded correctly")
				}
			}
		})
	}
}

func TestListActivitiesTokenFailure(t *testing.T) {
	calls := 0
	client, err := NewClient(ClientConfig{
		TokenSource: StaticTokenSource(""),
		HTTPClient: &http.Client{
			Transport: activityTestTransport(func(_ *http.Request) (*http.Response, error) {
				calls++
				return nil, errors.New("unexpected HTTP request")
			}),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	activities, response, err := client.ListActivities(context.Background(), ListActivitiesOptions{})
	if err == nil || activities != nil || response != nil {
		t.Fatal("expected an error with nil activities and response")
	}
	if calls != 0 {
		t.Fatalf("expected no HTTP request on token failure, got %d", calls)
	}
}

type activityTestTransport func(*http.Request) (*http.Response, error)

func (f activityTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type activityTestBody struct {
	io.Reader
	closed bool
}

func (b *activityTestBody) Close() error {
	b.closed = true
	return nil
}
