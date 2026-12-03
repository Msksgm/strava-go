package strava

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ListActivities retrieves one page of activities for the authenticated athlete.
func (c *Client) ListActivities(
	ctx context.Context,
	opts ListActivitiesOptions,
) ([]SummaryActivity, *Response, error) {
	if opts.After != nil && opts.Before != nil && !opts.After.Before(*opts.Before) {
		return nil, nil, &ValidationError{Field: "after", Message: fmt.Sprintf("must be earlier than before, got after=%s, before=%s", opts.After.Format(time.RFC3339Nano), opts.Before.Format(time.RFC3339Nano))}
	}
	if opts.Page < 0 {
		return nil, nil, &ValidationError{Field: "page", Message: fmt.Sprintf("must be non-negative (0 uses the API default), got %d", opts.Page)}
	}
	if opts.PerPage < 0 || opts.PerPage > 200 {
		return nil, nil, &ValidationError{Field: "per_page", Message: fmt.Sprintf("must be between 1 and 200, or 0 to use the API default, got %d", opts.PerPage)}
	}
	query := url.Values{}

	if opts.After != nil {
		query.Set("after", strconv.FormatInt(opts.After.Unix(), 10))
	}
	if opts.Before != nil {
		query.Set("before", strconv.FormatInt(opts.Before.Unix(), 10))
	}
	if opts.Page > 0 {
		query.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		query.Set("per_page", strconv.Itoa(opts.PerPage))
	}

	endpoint := "https://www.strava.com/api/v3/athlete/activities"
	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		http.NoBody,
	)
	if err != nil {
		return nil, nil, err
	}

	token, err := c.tokenSource.AccessToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close() //nolint:errcheck // Response cleanup errors do not change the API result.

	response := &Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header.Clone(),
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
		}
		if err := json.NewDecoder(resp.Body).Decode(apiErr); err != nil {
			apiErr.Errors = nil
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
		if apiErr.Message == "" {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}

		return nil, response, apiErr
	}

	activities := make([]SummaryActivity, 0)
	if err := json.NewDecoder(resp.Body).Decode(&activities); err != nil {
		return nil, response, err
	}
	return activities, response, nil
}

// ListActivitiesOptions is a struct of query parameters.
// ref: https://developers.strava.com/docs/reference/#api-Activities-getLoggedInAthleteActivities
type ListActivitiesOptions struct {
	After   *time.Time
	Before  *time.Time
	Page    int
	PerPage int
}

// ValidationError describes an invalid option.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return "strava: " + e.Field + ": " + e.Message
}

// ListAllActivitiesOptions specifies filters and page size for fetching all activities.
type ListAllActivitiesOptions struct {
	After   *time.Time
	Before  *time.Time
	PerPage int
}

// ListAllActivities retrieves all pages of activities for the authenticated athlete.
func (c *Client) ListAllActivities(
	ctx context.Context,
	opts ListAllActivitiesOptions,
) ([]SummaryActivity, *Response, error) {
	allActivities := make([]SummaryActivity, 0)
	for page := 1; ; page++ {
		activities, response, err := c.ListActivities(ctx, ListActivitiesOptions{
			After:   opts.After,
			Before:  opts.Before,
			Page:    page,
			PerPage: opts.PerPage,
		})
		if err != nil {
			return nil, response, err
		}

		if len(activities) == 0 {
			return allActivities, response, nil
		}
		allActivities = append(allActivities, activities...)
	}
}
