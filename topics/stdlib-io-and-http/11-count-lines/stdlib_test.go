package exercise

import (
	"errors"
	"strings"
	"testing"
)

// failingReader always returns an error, to check that CountLines reports it.
type failingReader struct{}

func (failingReader) Read(p []byte) (int, error) {
	return 0, errors.New("disk on fire")
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		name, in string
		want     int
	}{
		{"empty", "", 0},
		{"one line", "hello\n", 1},
		{"no final newline", "a\nb", 2},
		{"three lines", "a\nb\nc\n", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CountLines(strings.NewReader(tt.in))
			if err != nil || got != tt.want {
				t.Errorf("CountLines(%q) = %d, %v; want %d, nil", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestCountLinesReportsReadError(t *testing.T) {
	if _, err := CountLines(failingReader{}); err == nil {
		t.Error("CountLines with a failing reader returned nil error, want the read error")
	}
}
