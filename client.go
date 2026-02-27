package featureflags

import (
	"context"
	"log/slog"
	"time"

	"github.com/bordviz/featureflags/hash"
)

// The Client is responsible for receiving a new [Config] from the provider.
// It also returns a response whether the user has access according to a certain [Flag]
type Client struct {
	// Provider for receiving new configs
	provider Provider

	// Config retrieval interval
	interval time.Duration

	// Config storage
	storage *storage

	// Logger for displaying errors from the client daemon (optional)
	logger *slog.Logger

	// Context close function for stopping the client daemon
	cancelFn context.CancelFunc
}

// ClientOption allows you to customize the client
type ClientOption func(*Client)

// WithInterval sets the interval for config retrieval
func WithInterval(interval time.Duration) ClientOption {
	return func(c *Client) {
		c.interval = interval
	}
}

// WithLogger assigns a logger to display errors in the client daemon
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *Client) {
		c.logger = logger
	}
}

// NewClient returns a new client with the specified [ClientOption] parameters
// Default client options:
//   - Interval: 1 minute
//   - Logger:   slog.New(slog.DiscardHandler),
func NewClient(provider Provider, opts ...ClientOption) *Client {
	// Context for stopping the client daemon
	ctx, cancel := context.WithCancel(context.Background())
	client := &Client{
		provider: provider,
		interval: time.Minute,
		storage:  &storage{},
		logger:   slog.New(slog.DiscardHandler),
		cancelFn: cancel,
	}

	// Using ClientOption for a client
	for _, opt := range opts {
		opt(client)
	}

	// Channel for waiting for the first initialization of the config
	firstInitCh := make(chan struct{})

	// Launching the client daemon
	go client.startUpdater(ctx, firstInitCh)

	<-firstInitCh

	return client
}

// Client daemon for updating config
func (c *Client) startUpdater(ctx context.Context, firstInitCh chan struct{}) {
	fetchAndStore := func() {
		// Fetching a new config
		newConfig, err := c.provider.Fetch(ctx)
		if err != nil {
			c.logger.Error("failed to fetch new config", slog.String("error", err.Error()))
			return
		}

		c.storage.UpdateConfig(newConfig)
	}

	// Initial fetch so clients don't wait for the first tick
	fetchAndStore()
	// Close the channel after the first initialization of the config
	close(firstInitCh)

	// Ticker with config update interval
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fetchAndStore()
		}
	}
}

// GetConfig returns a copy of the current [Config]
func (c *Client) GetConfig() Config {
	cfg := c.storage.GetConfig()
	if cfg == nil {
		return Config{}
	}

	// Returning a copy to avoid a race condition
	return *cfg
}

// IsEnabled returns a boolean variable that indicates whether the user
// will have access to the resource based on the flag specified in [FlagRule]
func (c *Client) IsEnabled(flagKey, userID string) bool {
	flag, ok := c.storage.GetFlag(flagKey)

	// If the flag does not exist, return false.
	if !ok {
		return false
	}

	// If the flag is disabled, return false.
	if !flag.Enabled {
		return false
	}

	// If the user ID is in the flag allowed list, return true
	for _, id := range flag.Rule.Allowlist {
		if id == userID {
			return true
		}
	}

	// If the user ID is in the flag deny list, return false
	for _, id := range flag.Rule.Denylist {
		if id == userID {
			return false
		}
	}

	// The bucket the user is placed into (range 0-100)
	bucket := hash.GetUserBucket(flag.Key, userID)
	// Return a comparison of the user's bucket and the flag's access percentage
	return bucket < flag.Rule.RolloutPercentage
}

// Close is closing client daemon
func (c *Client) Close() {
	c.cancelFn()
}
