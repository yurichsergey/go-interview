//go:build solution

package exercise

// FirstNonNil returns the first pointer in ps that is not nil. If every pointer is
// nil, or there are none, it returns nil.
func FirstNonNil(ps ...*int) *int {
	for _, p := range ps {
		if p != nil {
			return p
		}
	}
	return nil
}
