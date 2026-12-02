package cluster

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"k8s.io/client-go/rest"
)

func TestServerVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/version" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"major":"1","minor":"30","gitVersion":"v1.30.0"}`)
	}))
	defer server.Close()

	got, err := ServerVersion(&rest.Config{Host: server.URL})
	if err != nil {
		t.Fatalf("ServerVersion() error = %v", err)
	}
	if got != "v1.30.0" {
		t.Fatalf("ServerVersion() = %q, want %q", got, "v1.30.0")
	}
}
