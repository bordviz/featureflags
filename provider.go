package featureflags

import (
	"context"
)

// Provider is a common interface for providers
type Provider interface {
	// Fetch gets a new config from the specified resource
	Fetch(ctx context.Context) (*Config, error)
}
