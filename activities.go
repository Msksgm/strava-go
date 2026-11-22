package strava

import (
	"context"
	"encoding/json"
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
