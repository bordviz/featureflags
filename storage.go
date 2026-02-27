package featureflags

import (
	"sync"
)

// storage is responsible for storing and specific access to the configuration
type storage struct {
	mu     sync.RWMutex
	config *Config
}

// UpdateConfig is responsible for updating the config
func (s *storage) UpdateConfig(newCfg *Config) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.config = newCfg
}

// GetConfig returns the current config
func (s *storage) GetConfig() *Config {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Return an immutable reference
	return s.config
}

// GetFlag returns a flag and a boolean variable
// that indicates the existence of the flag
func (s *storage) GetFlag(flagKey string) (Flag, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// If the config is nil or the flags map is not initialized, false is returned
	if s.config == nil || s.config.Flags == nil {
		return Flag{}, false
	}

	flag, ok := s.config.Flags[flagKey]
	return flag, ok
}
