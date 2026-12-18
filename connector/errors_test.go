package connector

import (
	"errors"
	"fmt"
	"testing"
)

func TestHTTPErrorWrapped(t *testing.T) {
	err := fmt.Errorf("notion.patch-page: %w", &HTTPError{Status: 404, Body: "{}"})
	if got, want := err.Error(), "notion.patch-page: HTTP 404: {}"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != 404 {
		t.Errorf("errors.As = %v, want *HTTPError with Status 404", httpErr)
	}
}
