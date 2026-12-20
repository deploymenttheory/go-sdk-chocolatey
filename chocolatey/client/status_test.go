package client

import (
	"github.com/deploymenttheory/go-sdk-chocolatey/chocolatey/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransportStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()
	tr, err := NewTransport(&config.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		code int
	}{{"/found", http.StatusOK}, {"/missing", http.StatusNotFound}} {
		resp, _, err := tr.NewRequest(t.Context()).GetBytes(tc.path)
		if resp == nil || resp.StatusCode() != tc.code || (err != nil) != (tc.code >= 400) {
			t.Fatalf("%s expected HTTP %d, got %v %v", tc.path, tc.code, resp, err)
		}

	}
}
