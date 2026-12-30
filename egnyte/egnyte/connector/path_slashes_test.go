package connector

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yardrail/connectors/connector"
)

func TestPathSlashesAreLiteral(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		function string
		inputs   string
		want     string
	}{
		{"leading slash", "portal-prod-get-fs-v1", `{"path":"/Shared/Photos"}`, "/pubapi/v1/fs/Shared/Photos"},
		{"no leading slash", "portal-prod-get-fs-v1", `{"path":"Shared/Photos"}`, "/pubapi/v1/fs/Shared/Photos"},
		{"other characters stay encoded", "portal-prod-get-fs-v1", `{"path":"/Shared/My Photos/a#b?c;100%.jpg"}`, "/pubapi/v1/fs/Shared/My%20Photos/a%23b%3Fc%3B100%25.jpg"},
		{"query is kept", "portal-prod-get-fs-v1", `{"path":"/Shared","list_content":true}`, "/pubapi/v1/fs/Shared?list_content=true"},
		{"ID path", "portal-prod-get-fs-content-by-id-v1", `{"id":"g1"}`, "/pubapi/v1/fs-content/ids/file/g1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uri := make(chan string, 1)

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				uri <- r.RequestURI

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			t.Cleanup(srv.Close)

			fn, err := Resolve("oauth", tt.function, connector.BearerCredentials{Token: "t"}, map[string]string{"base_url": srv.URL + "/pubapi"}, nil)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}

			if _, err := fn(context.Background(), json.RawMessage(tt.inputs)); err != nil {
				t.Fatalf("call: %v", err)
			}

			if got := <-uri; got != tt.want {
				t.Errorf("request URI = %q, want %q", got, tt.want)
			}
		})
	}
}
