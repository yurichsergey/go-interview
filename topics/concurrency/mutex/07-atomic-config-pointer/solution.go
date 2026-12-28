//go:build solution

package exercise

import "sync/atomic"

// Config is a set of settings. Once a Config has been passed to Replace, it
// must not be changed, because readers use it without a lock.
type Config struct {
	Name  string
	Limit int
}

// ConfigHolder gives readers the current Config without a lock. A writer
// replaces the whole Config at once. The zero value is ready to use.
type ConfigHolder struct {
	p atomic.Pointer[Config]
}

// Load returns the current config, or nil if none has been stored.
func (h *ConfigHolder) Load() *Config {
	return h.p.Load()
}

// Replace makes c the current config.
func (h *ConfigHolder) Replace(c *Config) {
	h.p.Store(c)
}
