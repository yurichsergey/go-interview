package exercise

import (
	"database/sql"
	"testing"
)

func TestNullToPtrValid(t *testing.T) {
	n := sql.NullString{String: "x", Valid: true}
	p := NullToPtr(n)
	if p == nil || *p != "x" {
		t.Fatalf("NullToPtr(valid x) = %v, want a pointer to x", p)
	}
}

func TestNullToPtrNull(t *testing.T) {
	if p := NullToPtr(sql.NullString{}); p != nil {
		t.Errorf("NullToPtr(NULL) = %q, want nil", *p)
	}
}

func TestNullToPtrIsACopy(t *testing.T) {
	n := sql.NullString{String: "x", Valid: true}
	p := NullToPtr(n)
	if p == nil {
		t.Fatal("NullToPtr(valid x) = nil, want a pointer")
	}
	*p = "changed"
	if n.String != "x" {
		t.Errorf("changing *p changed n.String to %q, want x", n.String)
	}
}
