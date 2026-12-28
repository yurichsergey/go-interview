//go:build solution

package exercise

import "sync"

// ConfigStore is a map of settings. Many goroutines read it, and a few write
// it, so it uses a read-write lock.
type ConfigStore struct {
	mu     sync.RWMutex
	values map[string]string
}

// NewConfigStore returns an empty store.
func NewConfigStore() *ConfigStore {
	return &ConfigStore{values: make(map[string]string)}
}

// Get returns the value for key, and whether the key was set.
func (s *ConfigStore) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[key]
	return v, ok
}

// Set stores value under key.
func (s *ConfigStore) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = value
}

// Snapshot returns a copy of all the settings. Changing the copy does not
// change the store.
func (s *ConfigStore) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out
}
