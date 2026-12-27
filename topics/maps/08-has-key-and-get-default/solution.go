//go:build solution

package exercise

// Has reports whether key is in m. A key that is present with the value 0
// still counts as present.
func Has(m map[string]int, key string) bool {
	_, ok := m[key]
	return ok
}

// GetOrDefault returns the value stored under key. If key is not in m it
// returns def. A key that is present with the value 0 returns 0, not def.
func GetOrDefault(m map[string]int, key string, def int) int {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}
