package strava

import "net/http"

// Response contains metadata from a Strava API response.
type Response struct {
	StatusCode int
	Header     http.Header
}
