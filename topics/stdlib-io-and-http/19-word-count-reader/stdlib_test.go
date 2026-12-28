package exercise

import (
	"errors"
	"strings"
	"testing"
)

type brokenReader struct{}

func (brokenReader) Read(p []byte) (int, error) {
	return 0, errors.New("connection reset")
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		name, in string
		want     int
	}{
		{"empty", "", 0},
		{"spaces only", "   \n\t ", 0},
		{"one word", "hello", 1},
		{"across lines", "one two\n three\n", 3},
		{"many spaces", "a    b", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := WordCount(strings.NewReader(tt.in))
			if err != nil || got != tt.want {
				t.Errorf("WordCount(%q) = %d, %v; want %d, nil", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestWordCountReadError(t *testing.T) {
	if _, err := WordCount(brokenReader{}); err == nil {
		t.Error("WordCount with a broken reader returned nil error")
	}
}
