package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bordviz/featureflags"
	"io"
	"net/http"
	"time"
)

// HTTPProvider receives JSON config from the specified resource
// and converts it to [featureflags.Config] format
type HTTPProvider struct {
	// URL of the source for configs
	url string

	// HTTP Client (optional)
	httpClient *http.Client

	// HTTP Request headers (optional)
	headers map[string]string

	// Data pre-processing function (optional)
	preprocess func([]byte) ([]byte, error)
}

// HTTPOption allows you to customize the provider
type HTTPOption func(*HTTPProvider)

// WithHTTPClient adds a custom [http.Client]
func WithHTTPClient(client *http.Client) HTTPOption {
	return func(p *HTTPProvider) {
		p.httpClient = client
	}
}

// WithHeader adds HTTP request headers
func WithHeader(key, value string) HTTPOption {
	return func(p *HTTPProvider) {
		if p.headers == nil {
			p.headers = make(map[string]string)
		}

		p.headers[key] = value
	}
}

// WithPreprocess adds data pre-processing function
func WithPreprocess(preprocess func([]byte) ([]byte, error)) HTTPOption {
	return func(p *HTTPProvider) {
		p.preprocess = preprocess
	}
}

// NewHTTPProvider returns a new provider with the specified [HTTPOption] parameters
//
// Default HTTPProvider:
//   - httpClient: &http.Client{Timeout: 10 * time.Second}
//   - headers: {"Accept": "application/json"}
func NewHTTPProvider(url string, opts ...HTTPOption) *HTTPProvider {
	provider := &HTTPProvider{
		url: url,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		headers: make(map[string]string),
	}

	// Using HTTPOption for a provider
	for _, opt := range opts {
		opt(provider)
	}

	return provider
}

// Fetch gets a new config from the specified resource
func (p *HTTPProvider) Fetch(ctx context.Context) (*featureflags.Config, error) {
	// Create a Get HTTP request to the specified URL
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return nil, fmt.Errorf("provider error, failed to create request: %w", err)
	}

	// Add request headers
	for k, v := range p.headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("provider error, failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("provider error, unexpected status code: %d, %s", resp.StatusCode, string(body))
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("provider error, failed to read response body: %w", err)
	}

	// Using the preprocessing function
	if p.preprocess != nil {
		raw, err = p.preprocess(raw)
		if err != nil {
			return nil, fmt.Errorf("provider error, failed to preprocess response body: %w", err)
		}
	}

	var cfg featureflags.Config
	if err = json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("provider error, failed to unmarshal response body: %w", err)
	}

	return &cfg, nil
}
