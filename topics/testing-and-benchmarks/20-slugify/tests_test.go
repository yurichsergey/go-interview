package exercise

import "testing"

// This table covers the usual shapes of input. Each row is one case, so a new bug
// report becomes one new row.
func TestSlugify(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "Hello World", "hello-world"},
		{"punctuation", "Hello, World! 2024", "hello-world-2024"},
		{"runs collapse", "a   --  b", "a-b"},
		{"edges trimmed", "  --Go--  ", "go"},
		{"empty", "", ""},
		{"only symbols", "!!!", ""},
		{"digits kept", "v2 beta", "v2-beta"},
		{"non-ascii is a separator", "café au lait", "caf-au-lait"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Slugify(tt.in); got != tt.want {
				t.Errorf("Slugify(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
