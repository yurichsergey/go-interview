//go:build !solution

package exercise

// ConfigStore is a map of settings. Many goroutines read it, and a few write
// it, so it uses a read-write lock.
type ConfigStore struct{}

// NewConfigStore returns an empty store.
func NewConfigStore() *ConfigStore {
	// TODO: implement
	return &ConfigStore{}
}

// Get returns the value for key, and whether the key was set.
func (s *ConfigStore) Get(key string) (string, bool) {
	// TODO: implement
	return "", false
}

// Set stores value under key.
func (s *ConfigStore) Set(key, value string) {
	// TODO: implement
}

// Snapshot returns a copy of all the settings. Changing the copy does not
// change the store.
func (s *ConfigStore) Snapshot() map[string]string {
	// TODO: implement
	return nil
}
