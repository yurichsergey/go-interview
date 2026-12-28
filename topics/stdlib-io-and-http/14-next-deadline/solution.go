//go:build solution

package exercise

import "time"

// NextDeadline parses start as an RFC 3339 time, such as "2024-03-09T10:00:00Z",
// adds the duration d, such as "90m", and returns the result in RFC 3339 form. If
// start or d cannot be parsed, it returns the error.
func NextDeadline(start, d string) (string, error) {
	t, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return "", err
	}
	dur, err := time.ParseDuration(d)
	if err != nil {
		return "", err
	}
	return t.Add(dur).Format(time.RFC3339), nil
}
