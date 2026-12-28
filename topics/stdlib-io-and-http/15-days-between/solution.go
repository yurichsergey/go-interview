//go:build solution

package exercise

import "time"

// DaysBetween counts the calendar days from a to b, using the UTC date of each time.
// The time of day is ignored, so 10:00 and 08:00 on the same date are 0 days apart.
// The result is negative when b is earlier than a.
func DaysBetween(a, b time.Time) int {
	a, b = a.UTC(), b.UTC()
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(db.Sub(da) / (24 * time.Hour))
}
