package exercise

import "testing"

func TestNextDeadline(t *testing.T) {
	tests := []struct {
		start, d, want string
	}{
		{"2024-03-09T10:00:00Z", "90m", "2024-03-09T11:30:00Z"},
		{"2024-03-09T23:30:00Z", "1h", "2024-03-10T00:30:00Z"},
		{"2024-02-28T12:00:00Z", "24h", "2024-02-29T12:00:00Z"},
	}
	for _, tt := range tests {
		got, err := NextDeadline(tt.start, tt.d)
		if err != nil || got != tt.want {
			t.Errorf("NextDeadline(%q, %q) = %q, %v; want %q, nil", tt.start, tt.d, got, err, tt.want)
		}
	}
}

func TestNextDeadlineBadInput(t *testing.T) {
	if _, err := NextDeadline("not a time", "1h"); err == nil {
		t.Error("bad start time returned nil error")
	}
	if _, err := NextDeadline("2024-03-09T10:00:00Z", "soon"); err == nil {
		t.Error("bad duration returned nil error")
	}
}
