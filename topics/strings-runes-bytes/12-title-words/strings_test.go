package exercise

import "testing"

func TestTitleWords(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"go", "Go"},
		{"go is fun", "Go Is Fun"},
		{"élan vital", "Élan Vital"},
		{"hELLO wORLD", "HELLO WORLD"},
		{"go  is", "Go  Is"},
	}
	for _, tt := range tests {
		if got := TitleWords(tt.in); got != tt.want {
			t.Errorf("TitleWords(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
