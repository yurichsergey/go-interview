package exercise

import (
	"slices"
	"testing"
)

func TestCloneCopiesFields(t *testing.T) {
	orig := Team{Name: "core", Members: []string{"ann", "bob"}}
	c := orig.Clone()
	if c.Name != "core" || !slices.Equal(c.Members, []string{"ann", "bob"}) {
		t.Errorf("Clone() = %+v, want Name core and Members [ann bob]", c)
	}
}

func TestChangesToCopyDoNotLeak(t *testing.T) {
	orig := Team{Name: "core", Members: []string{"ann", "bob"}}
	c := orig.Clone()
	if len(c.Members) != 2 {
		t.Fatalf("Clone() has %d members, want 2", len(c.Members))
	}
	c.Name = "web"
	c.Members[0] = "cy"
	c.Members = append(c.Members, "dee")

	if orig.Name != "core" {
		t.Errorf("orig.Name = %q after changing the copy, want core", orig.Name)
	}
	if !slices.Equal(orig.Members, []string{"ann", "bob"}) {
		t.Errorf("orig.Members = %v after changing the copy, want [ann bob]", orig.Members)
	}
}

func TestChangesToOriginalDoNotLeak(t *testing.T) {
	orig := Team{Name: "core", Members: []string{"ann", "bob"}}
	c := orig.Clone()
	orig.Members[1] = "zed"
	if !slices.Equal(c.Members, []string{"ann", "bob"}) {
		t.Errorf("copy.Members = %v after changing the original, want [ann bob]", c.Members)
	}
}
