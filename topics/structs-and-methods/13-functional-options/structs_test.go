package exercise

import (
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	s := NewServer("example.com")
	if s.Host != "example.com" || s.Port != 8080 || s.Timeout != 30*time.Second {
		t.Errorf("defaults = %+v; want host example.com, port 8080, timeout 30s", *s)
	}
}

func TestOptionsSetFields(t *testing.T) {
	s := NewServer("api.test", WithPort(9000), WithTimeout(5*time.Second))
	if s.Host != "api.test" || s.Port != 9000 || s.Timeout != 5*time.Second {
		t.Errorf("NewServer with options = %+v; want host api.test, port 9000, timeout 5s", *s)
	}
}

func TestLaterOptionWins(t *testing.T) {
	s := NewServer("h", WithPort(1), WithPort(2))
	if s.Port != 2 {
		t.Errorf("Port = %d, want 2 (the later option)", s.Port)
	}
}

func TestNoOptionsKeepsDefaults(t *testing.T) {
	a := NewServer("a")
	b := NewServer("b")
	if a == b {
		t.Fatal("NewServer returned the same pointer twice")
	}
	if a.Port != b.Port || a.Timeout != b.Timeout {
		t.Errorf("default fields differ: %+v and %+v", *a, *b)
	}
}
