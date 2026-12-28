package exercise

import (
	"errors"
	"strings"
	"testing"
)

func TestRLE(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"a", "1a"},
		{"aaab", "3a1b"},
		{"zz", "2z"},
		{"aaaaaaaaaaaa", "12a"},
	}
	for _, tt := range tests {
		if got := RLE(tt.in); got != tt.want {
			t.Errorf("RLE(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestUnRLEMalformed(t *testing.T) {
	for _, in := range []string{"a", "3", "2a3"} {
		if _, err := UnRLE(in); !errors.Is(err, ErrMalformed) {
			t.Errorf("UnRLE(%q) error = %v, want ErrMalformed", in, err)
		}
	}
}

// FuzzRLE checks that decoding an encoded string gives back the original. go test
// runs the seed values below. Run go test -fuzz FuzzRLE to search for more inputs.
func FuzzRLE(f *testing.F) {
	f.Add("aab")
	f.Add("")
	f.Add("zzzzzzzzzzzzzzzzz")
	f.Fuzz(func(t *testing.T, s string) {
		// Keep only the letters RLE accepts.
		clean := strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' {
				return r
			}
			return -1
		}, s)
		enc := RLE(clean)
		dec, err := UnRLE(enc)
		if err != nil || dec != clean {
			t.Errorf("UnRLE(RLE(%q)) = %q, %v; want %q, nil", clean, dec, err, clean)
		}
	})
}
