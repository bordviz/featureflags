package featureflags

// FlagRule describes the conditions for enabling a flag
type FlagRule struct {
	// Percentage of users for whom the flag is enabled (0-100)
	RolloutPercentage int `json:"rollout_percentage" yaml:"rollout_percentage"`

	// Explicit list of user IDs for which the flag is always enabled
	Allowlist []string `json:"allowlist" yaml:"allowlist"`

	// Explicit list of user IDs for which the flag is always off
	Denylist []string `json:"denylist" yaml:"denylist"`
}

// Flag represents a single feature flag
type Flag struct {
	// Flag key
	Key string `json:"key" yaml:"key"`

	// FlagRule describes the conditions for enabling a flag
	Rule FlagRule `json:"rule" yaml:"rule"`

	// Global flag switch
	Enabled bool `json:"enabled" yaml:"enabled"`
}

// Config stores all current feature flags
type Config struct {
	// Feature flags map
	Flags map[string]Flag `json:"flags" yaml:"flags"`

	// Config version
	Version string `json:"version" yaml:"version"`
}
