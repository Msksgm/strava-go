package strava

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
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

func TestListActivitiesAPIError(t *testing.T) {
	cases := map[string]struct {
		statusCode      int
		body            string
		expectedMessage string
		expectedDetails []ErrorDetail
	}{
		"unauthorized": {
			statusCode:      http.StatusUnauthorized,
			body:            `{"message":"Authorization Error","errors":[{"resource":"AccessToken","field":"access_token","code":"invalid"}]}`,
			expectedMessage: "Authorization Error",
			expectedDetails: []ErrorDetail{{Resource: "AccessToken", Field: "access_token", Code: "invalid"}},
		},
		"rate limited": {
			statusCode:      http.StatusTooManyRequests,
			body:            `{"message":"Rate Limit Exceeded","errors":[{"resource":"Application","field":"rate limit","code":"exceeded"}]}`,
			expectedMessage: "Rate Limit Exceeded",
			expectedDetails: []ErrorDetail{{Resource: "Application", Field: "rate limit", Code: "exceeded"}},
		},
		"server error with HTML": {
			statusCode:      http.StatusInternalServerError,
			body:            `<html><body>Internal Server Error</body></html>`,
			expectedMessage: "Internal Server Error",
		},
		"server error with empty body": {
			statusCode:      http.StatusInternalServerError,
			expectedMessage: "Internal Server Error",
		},
		"JSON without a message": {
			statusCode:      http.StatusForbidden,
			body:            `{"errors":[{"resource":"Activity","field":"activity:read_all","code":"missing"}]}`,
			expectedMessage: "Forbidden",
			expectedDetails: []ErrorDetail{{Resource: "Activity", Field: "activity:read_all", Code: "missing"}},
		},
		"invalid error detail discards partially decoded fields": {
			statusCode:      http.StatusInternalServerError,
			body:            `{"message":"unusable message","errors":[{"resource":"Activity"},{"code":123}]}`,
			expectedMessage: "Internal Server Error",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			body := &activityTestBody{Reader: strings.NewReader(tt.body)}
			headers := http.Header{"X-Readratelimit-Usage": {"100,1000"}}
			client, err := NewClient(ClientConfig{
				TokenSource: StaticTokenSource("test-token"),
				HTTPClient: &http.Client{
					Transport: activityTestTransport(func(req *http.Request) (*http.Response, error) {
						return &http.Response{
							StatusCode: tt.statusCode,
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

			activities, response, err := client.ListActivities(context.Background(), ListActivitiesOptions{})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if activities != nil {
				t.Error("expected nil activities on API failure")
			}
			if apiErr.StatusCode != tt.statusCode || apiErr.Message != tt.expectedMessage {
				t.Errorf("expected status %d and message %q, got %v", tt.statusCode, tt.expectedMessage, apiErr)
			}
			if !slices.Equal(apiErr.Errors, tt.expectedDetails) {
				t.Errorf("expected error details %#v, got %#v", tt.expectedDetails, apiErr.Errors)
			}
			if response == nil || response.StatusCode != tt.statusCode {
				t.Fatalf("expected response with status %d, got %v", tt.statusCode, response)
			}
			headers.Set("X-ReadRateLimit-Usage", "0,0")
			if response.Header.Get("X-ReadRateLimit-Usage") != "100,1000" {
				t.Error("API error response headers were not preserved independently")
			}
			if !body.closed {
				t.Error("response body was not closed on API failure")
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

func TestListActivitiesInvalidOptions(t *testing.T) {
	earlier := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	later := earlier.Add(time.Hour)

	cases := map[string]struct {
		opts          ListActivitiesOptions
		expectedField string
	}{
		"negative Page": {
			opts:          ListActivitiesOptions{Page: -1},
			expectedField: "page",
		},
		"negative PerPage": {
			opts:          ListActivitiesOptions{PerPage: -1},
			expectedField: "per_page",
		},
		"exceed maximum of PerPage": {
			opts:          ListActivitiesOptions{PerPage: 201},
			expectedField: "per_page",
		},
		"After is equal to Before": {
			opts:          ListActivitiesOptions{After: &earlier, Before: &earlier},
			expectedField: "after",
		},
		"After is larger than Before": {
			opts:          ListActivitiesOptions{After: &later, Before: &earlier},
			expectedField: "after",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			calls := 0
			tokenCalls := 0
			client, err := NewClient(ClientConfig{
				TokenSource: activityTestTokenSource(func(_ context.Context) (string, error) {
					tokenCalls++
					return "test-token", nil
				}),
				HTTPClient: &http.Client{
					Transport: activityTestTransport(func(_ *http.Request) (*http.Response, error) {
						calls++
						return nil, errors.New("unexpected HTTP request")
					}),
				},
			})
			if err != nil {
				t.Fatalf("failed to create client: %v", err)
			}

			activities, response, err := client.ListActivities(context.Background(), tt.opts)

			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("expected *ValidationError, got %T: %v", err, err)
			}

			if validationErr.Field != tt.expectedField {
				t.Errorf("expected field %q, got %q", tt.expectedField, validationErr.Field)
			}

			if activities != nil || response != nil {
				t.Error("expected nil activities and response on validation failure")
			}

			if calls != 0 {
				t.Errorf("expected no HTTP requests, got %d", calls)
			}
			if tokenCalls != 0 {
				t.Errorf("expected no token requests, got %d", tokenCalls)
			}
		})
	}
}

type activityTestTokenSource func(context.Context) (string, error)

func (f activityTestTokenSource) AccessToken(ctx context.Context) (string, error) {
	return f(ctx)
}

func TestListAllActivities(t *testing.T) {
	after := time.Unix(1700000000, 0).In(time.FixedZone("JST", 9*60*60))
	before := time.Unix(1700086400, 0).In(time.FixedZone("JST", 9*60*60))
	cases := map[string]struct {
		bodies                 []string
		expectedQueries        []url.Values
		opts                   ListAllActivitiesOptions
		expectedCount          int
		expectedIDs            []int64
		expectedRateLimitUsage string
	}{
		"returns an empty slice when the first page is empty": {
			bodies: []string{`[]`},
			expectedQueries: []url.Values{
				{
					"after": {"1700000000"}, "before": {"1700086400"},
					"page": {"1"}, "per_page": {"2"},
				},
			},
			opts: ListAllActivitiesOptions{
				After:   &after,
				Before:  &before,
				PerPage: 2,
			},
			expectedCount:          0,
			expectedIDs:            []int64{},
			expectedRateLimitUsage: "1,1",
		},
		"collects full and partial pages until an empty page": {
			bodies: []string{
				`[{"id":1},{"id":2}]`,
				`[{"id":3}]`,
				`[]`,
			},
			expectedQueries: []url.Values{
				{
					"after": {"1700000000"}, "before": {"1700086400"},
					"page": {"1"}, "per_page": {"2"},
				},
				{
					"after": {"1700000000"}, "before": {"1700086400"},
					"page": {"2"}, "per_page": {"2"},
				},
				{
					"after": {"1700000000"}, "before": {"1700086400"},
					"page": {"3"}, "per_page": {"2"},
				},
			},
			opts: ListAllActivitiesOptions{
				After:   &after,
				Before:  &before,
				PerPage: 2,
			},
			expectedCount:          3,
			expectedIDs:            []int64{1, 2, 3},
			expectedRateLimitUsage: "3,3",
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			headers := http.Header{"X-Ratelimit-Usage": {"1,1"}}
			calls := 0
			client, err := NewClient(ClientConfig{
				TokenSource: StaticTokenSource("test-token"),
				HTTPClient: &http.Client{
					Transport: activityTestTransport(func(req *http.Request) (*http.Response, error) {
						calls++
						if calls > len(tt.bodies) {
							return nil, fmt.Errorf("expected at most %d requests, got %d", len(tt.bodies), calls)
						}
						headers.Set("X-Ratelimit-Usage", fmt.Sprintf("%d,%d", calls, calls))
						body := &activityTestBody{Reader: strings.NewReader(tt.bodies[calls-1])}
						expectedQuery := tt.expectedQueries[calls-1]
						if req.Method != http.MethodGet || req.URL.Scheme != "https" ||
							req.URL.Host != "www.strava.com" || req.URL.Path != "/api/v3/athlete/activities" {
							t.Errorf("unexpected request: %s %s", req.Method, req.URL)
						}
						if req.URL.Query().Encode() != expectedQuery.Encode() {
							t.Errorf("expected query %q, got %q", expectedQuery.Encode(), req.URL.RawQuery)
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

			allActivities, response, err := client.ListAllActivities(context.Background(), tt.opts)
			if err != nil {
				t.Fatalf("no expected error, got %v", err)
			}
			if calls != len(tt.bodies) {
				t.Errorf("expected %d requests, got %d", len(tt.bodies), calls)
			}
			if response == nil || response.StatusCode != http.StatusOK {
				t.Fatalf("expected HTTP response metadata, got %v", response)
			}
			headers.Set("X-Ratelimit-Usage", "2,2")
			if got := response.Header.Get("X-Ratelimit-Usage"); got != tt.expectedRateLimitUsage {
				t.Errorf("expected rate limit usage %q, got %q", tt.expectedRateLimitUsage, got)
			}
			if allActivities == nil || len(allActivities) != tt.expectedCount {
				t.Fatalf("expected non-nil list of %d activities, got %#v", tt.expectedCount, allActivities)
			}
			ids := make([]int64, 0, len(allActivities))
			for i, activity := range allActivities {
				if activity.ID == nil {
					t.Fatalf("activity at index %d has a nil ID", i)
				}
				ids = append(ids, *activity.ID)
			}
			if !slices.Equal(ids, tt.expectedIDs) {
				t.Errorf("expected activity IDs %v in order, got %v", tt.expectedIDs, ids)
			}
		})
	}
}

func TestListAllActivitiesAPIError(t *testing.T) {
	type activityTestPage struct {
		statusCode int
		body       string
	}
	cases := map[string]struct {
		pages              []activityTestPage
		expectedStatusCode int
		expectedCalls      int
	}{
		"stops on an API error in the second page": {
			pages: []activityTestPage{
				{statusCode: http.StatusOK, body: `[{"id":1},{"id":2}]`},
				{statusCode: http.StatusInternalServerError, body: ""},
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedCalls:      2,
		},
	}

	for testName, tt := range cases {
		t.Run(testName, func(t *testing.T) {
			headers := http.Header{"X-Ratelimit-Usage": {"1,1"}}
			calls := 0
			client, err := NewClient(ClientConfig{
				TokenSource: StaticTokenSource("test-token"),
				HTTPClient: &http.Client{
					Transport: activityTestTransport(func(req *http.Request) (*http.Response, error) {
						calls++
						if calls > len(tt.pages) {
							return nil, fmt.Errorf("expected at most %d requests, got %d", len(tt.pages), calls)
						}
						page := tt.pages[calls-1]
						body := &activityTestBody{Reader: strings.NewReader(page.body)}
						return &http.Response{StatusCode: page.statusCode, Header: headers, Body: body, Request: req}, nil
					}),
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			allActivities, response, err := client.ListAllActivities(context.Background(), ListAllActivitiesOptions{})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tt.expectedStatusCode {
				t.Fatalf("expected API error status %d, got %d", tt.expectedStatusCode, apiErr.StatusCode)
			}
			if calls != tt.expectedCalls {
				t.Errorf("expected %d request, got %d", tt.expectedCalls, calls)
			}
			if response == nil || response.StatusCode != tt.expectedStatusCode {
				t.Fatalf("expected HTTP response metadata, got %v", response)
			}
			headers.Set("X-Ratelimit-Usage", "2,2")
			if response.Header.Get("X-Ratelimit-Usage") != "1,1" {
				t.Error("response headers were not copied")
			}
			if allActivities != nil {
				t.Fatalf("expected nil , got %#v", allActivities)
			}
		})
	}
}
