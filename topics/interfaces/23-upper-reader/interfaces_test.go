package exercise

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

// Compile-time check: UpperReader must satisfy io.Reader.
var _ io.Reader = UpperReader{}

func TestUpperReader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"lower", "hello, go", "HELLO, GO"},
		{"mixed", "ABC 123 xyz!", "ABC 123 XYZ!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := io.ReadAll(UpperReader{R: strings.NewReader(tt.in)})
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("ReadAll() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpperReaderOneByteAtATime(t *testing.T) {
	// OneByteReader returns one byte per Read, so this checks that only the
	// bytes that were actually read are changed.
	src := iotest.OneByteReader(strings.NewReader("go is fun"))
	got, err := io.ReadAll(UpperReader{R: src})
	if err != nil {
		t.Fatal(err)
	}
	if want := "GO IS FUN"; string(got) != want {
		t.Errorf("ReadAll() = %q, want %q", got, want)
	}
}
