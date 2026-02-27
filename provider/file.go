package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bordviz/featureflags"
	"gopkg.in/yaml.v3"
	"os"
)

// FileFormat - file format for parsing
type FileFormat string

const (
	FileFormatJSON FileFormat = "json"
	FileFormatYAML FileFormat = "yaml"
)

// FileProvider receives JSON or YAML config from the file
// and converts it to [featureflags.Config] format
type FileProvider struct {
	// Path to the file
	path string

	// File format
	//  - [FileFormatJSON]
	//  - [FileFormatYAML]
	fileFormat FileFormat
}

// FileOption allows you to customize the provider
type FileOption func(*FileProvider)

// WithFormat adds file format
func WithFormat(format FileFormat) FileOption {
	return func(p *FileProvider) {
		p.fileFormat = format
	}
}

// NewFileProvider returns a new provider with the specified [FileOption] parameters
func NewFileProvider(path string, opts ...FileOption) *FileProvider {
	provider := &FileProvider{
		path:       path,
		fileFormat: FileFormatJSON,
	}

	// Using FileOption for a provider
	for _, opt := range opts {
		opt(provider)
	}

	return provider
}

// Fetch gets a new config from the file
func (p *FileProvider) Fetch(ctx context.Context) (*featureflags.Config, error) {
	// Context canceled check
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}

	data, err := os.ReadFile(p.path)
	if err != nil {
		return nil, fmt.Errorf("provider error, failed to read file: %w", err)
	}

	var cfg featureflags.Config

	// Unmarshal file data to config
	switch p.fileFormat {
	case FileFormatJSON:
		if err = json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("provider error, failed to parse JSON: %w", err)
		}
	case FileFormatYAML:
		if err = yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("provider error, failed to parse YAML: %w", err)
		}
	}

	return &cfg, nil
}
