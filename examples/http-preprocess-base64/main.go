package main

import (
	"encoding/base64"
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
		w.Header().Set("Content-Type", "text/plain")
		data, _ := os.ReadFile("examples/http-preprocess-base64/config.json")
		encoded := base64.StdEncoding.EncodeToString(data)
		_, _ = w.Write([]byte(encoded))
	}))
	defer server.Close()

	p := provider.NewHTTPProvider(
		server.URL,
		provider.WithPreprocess(func(raw []byte) ([]byte, error) {
			decoded, err := base64.StdEncoding.DecodeString(string(raw))
			if err != nil {
				return nil, err
			}
			return decoded, nil
		}),
	)

	c := featureflags.NewClient(
		p,
		featureflags.WithInterval(30*time.Second),
		featureflags.WithLogger(slog.Default()),
	)
	defer c.Close()

	fmt.Println("new_checkout for vip-1:", c.IsEnabled("new_checkout", "vip-1"))
}
