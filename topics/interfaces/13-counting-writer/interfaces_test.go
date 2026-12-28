package exercise

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"
)

// Compile-time check: *CountingWriter must satisfy io.Writer.
var _ io.Writer = (*CountingWriter)(nil)

func TestCountingWriter(t *testing.T) {
	const want = "hello, go!"
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}

	if _, err := cw.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(cw, ", %s!", "go"); err != nil {
		t.Fatal(err)
	}

	if got := buf.String(); got != want {
		t.Errorf("buffer = %q, want %q", got, want)
	}
	if cw.N != len(want) {
		t.Errorf("N = %d, want %d", cw.N, len(want))
	}
}

// failingWriter always returns an error after writing n bytes.
type failingWriter struct{ n int }

var errFull = errors.New("disk full")

func (f failingWriter) Write(p []byte) (int, error) {
	return f.n, errFull
}

func TestCountingWriterPassesErrors(t *testing.T) {
	cw := &CountingWriter{W: failingWriter{n: 2}}
	n, err := cw.Write([]byte("abcd"))
	if n != 2 || !errors.Is(err, errFull) {
		t.Errorf("Write() = %d, %v; want 2, %v", n, err, errFull)
	}
	if cw.N != 2 {
		t.Errorf("N = %d, want 2", cw.N)
	}
}
