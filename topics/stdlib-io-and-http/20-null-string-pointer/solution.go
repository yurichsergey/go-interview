//go:build solution

package exercise

import "database/sql"

// NullToPtr converts a sql.NullString to a *string. If n is not valid (the column was
// NULL), it returns nil. Otherwise it returns a pointer to a new copy of n.String, so
// changing the value behind the pointer does not change n.
func NullToPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	s := n.String
	return &s
}
