package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/bordviz/featureflags"
	"github.com/bordviz/featureflags/provider"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("missing/invalid X-API-Key"))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		data, _ := os.ReadFile("examples/http-json/config.json")
		_, _ = w.Write(data)
	}))
	defer server.Close()

	p := provider.NewHTTPProvider(server.URL, provider.WithHeader("X-API-Key", "secret"))
	c := featureflags.NewClient(
		p,
		featureflags.WithInterval(30*time.Second),
		featureflags.WithLogger(slog.Default()),
	)
	defer c.Close()

	fmt.Println("new_checkout for user-1:", c.IsEnabled("new_checkout", "user-1"))
}
