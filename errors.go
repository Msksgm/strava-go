package strava

import "fmt"

// APIError represents an unsuccessful HTTP response from Strava.
type APIError struct {
	StatusCode int           `json:"-"`
	Message    string        `json:"message"`
	Errors     []ErrorDetail `json:"errors"`
}

// ErrorDetail describes a specific error reported by Strava.
type ErrorDetail struct {
	Resource string `json:"resource"`
	Field    string `json:"field"`
	Code     string `json:"code"`
}

// Error returns a description of the API failure.
func (e *APIError) Error() string {
	return fmt.Sprintf(
		"strava: HTTP %d: %s",
		e.StatusCode,
		e.Message,
	)
}
