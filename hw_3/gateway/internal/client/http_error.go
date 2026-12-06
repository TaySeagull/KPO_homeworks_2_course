package client

import "fmt"

// Structure for HTTP error
type HTTPError struct {
	StatusCode int
	Body       string
}

// Returns a string representation of the HTTP error
func (e *HTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("downstream service returned HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("downstream service returned HTTP %d: %s", e.StatusCode, e.Body)
}
