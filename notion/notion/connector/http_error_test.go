package connector

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yardrail/connectors/connector"
)

func TestErrorResponseIsHTTPError(t *testing.T) {
	t.Parallel()

	notionVersion := make(chan string, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		notionVersion <- r.Header.Get("Notion-Version")

		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"object_not_found"}`))
	}))
	t.Cleanup(srv.Close)

	fn, err := Resolve("integration", "retrieve-a-page", connector.BearerCredentials{Token: "t"}, map[string]string{"base_url": srv.URL}, nil)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	_, err = fn(context.Background(), json.RawMessage(`{"pageId":"p1"}`))

	var httpErr *connector.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != http.StatusNotFound {
		t.Fatalf("error = %v, want *connector.HTTPError with Status 404", err)
	}

	if want := `notion.retrieve-a-page: HTTP 404: {"code":"object_not_found"}`; err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}

	if got := <-notionVersion; got != "2026-03-11" {
		t.Errorf("Notion-Version = %q, want 2026-03-11", got)
	}
}
