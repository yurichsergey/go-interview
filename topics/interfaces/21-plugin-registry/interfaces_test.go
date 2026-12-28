package exercise

import "testing"

// prefixPlugin adds a fixed prefix to its input.
type prefixPlugin struct {
	name   string
	prefix string
}

func (p prefixPlugin) Name() string            { return p.name }
func (p prefixPlugin) Run(input string) string { return p.prefix + input }

// Compile-time check: prefixPlugin must satisfy Plugin.
var _ Plugin = prefixPlugin{}

func TestRegistryRegisterAndRun(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(prefixPlugin{"hi", "hi "}); err != nil {
		t.Fatalf("Register(hi) = %v", err)
	}
	if err := r.Register(prefixPlugin{"bye", "bye "}); err != nil {
		t.Fatalf("Register(bye) = %v", err)
	}

	got, err := r.Run("hi", "ann")
	if err != nil || got != "hi ann" {
		t.Errorf("Run(hi) = %q, %v; want %q, nil", got, err, "hi ann")
	}
	got, err = r.Run("bye", "bob")
	if err != nil || got != "bye bob" {
		t.Errorf("Run(bye) = %q, %v; want %q, nil", got, err, "bye bob")
	}
}

func TestRegistryDuplicateName(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(prefixPlugin{"hi", "hi "}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(prefixPlugin{"hi", "again "}); err == nil {
		t.Error("Register with a duplicate name = nil, want an error")
	}
	// The first plugin must still be the one that runs.
	if got, _ := r.Run("hi", "ann"); got != "hi ann" {
		t.Errorf("Run(hi) = %q, want %q", got, "hi ann")
	}
}

func TestRegistryUnknownName(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Run("missing", "x"); err == nil {
		t.Error("Run(missing) = nil error, want an error")
	}
}
