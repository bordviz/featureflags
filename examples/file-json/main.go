package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/bordviz/featureflags"
	"github.com/bordviz/featureflags/provider"
)

func main() {
	p := provider.NewFileProvider("examples/file-json/config.json")
	c := featureflags.NewClient(
		p,
		featureflags.WithInterval(30*time.Second),
		featureflags.WithLogger(slog.Default()),
	)
	defer c.Close()

	for _, userID := range []string{"vip-1", "banned-1", "user-1", "user-2"} {
		fmt.Printf("new_checkout for %s => %v\n", userID, c.IsEnabled("new_checkout", userID))
	}
}
