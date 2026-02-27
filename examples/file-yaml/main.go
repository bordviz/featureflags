package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/bordviz/featureflags"
	"github.com/bordviz/featureflags/provider"
)

func main() {
	p := provider.NewFileProvider("examples/file-yaml/config.yaml", provider.WithFormat(provider.FileFormatYAML))
	c := featureflags.NewClient(
		p,
		featureflags.WithInterval(30*time.Second),
		featureflags.WithLogger(slog.Default()),
	)
	defer c.Close()

	fmt.Println("new_checkout for vip-1:", c.IsEnabled("new_checkout", "vip-1"))
}
