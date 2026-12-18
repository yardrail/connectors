package connector

import "fmt"

// HTTPError is an API response with status 400 or above. Generated and
// hand-written connectors return it, wrapped with their
// "<connector>.<operation>:" prefix, for every such response; the worker
// reads it with errors.As to decide whether a call is retried.
type HTTPError struct {
	Status int
	Body   string
}

// Error returns the status and response body.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Status, e.Body)
}
