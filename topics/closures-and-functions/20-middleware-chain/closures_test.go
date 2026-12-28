package exercise

import "testing"

// wrap returns middleware that puts open and close around the result.
func wrap(open, close string) Middleware {
	return func(next Handler) Handler {
		return func(s string) string {
			return open + next(s) + close
		}
	}
}

func TestChainOrder(t *testing.T) {
	core := func(s string) string { return "(" + s + ")" }
	h := Chain(core, wrap("[", "]"), wrap("{", "}"))
	// The first middleware is the outermost: [ { (x) } ].
	if got := h("x"); got != "[{(x)}]" {
		t.Errorf("Chain(...)(x) = %q, want %q", got, "[{(x)}]")
	}
}

func TestChainNoMiddleware(t *testing.T) {
	core := func(s string) string { return s + "!" }
	if got := Chain(core)("hi"); got != "hi!" {
		t.Errorf("Chain(core)(hi) = %q, want %q", got, "hi!")
	}
}

func TestChainWithOneMiddleware(t *testing.T) {
	core := func(s string) string { return s }
	h := Chain(core, wrap("<", ">"))
	if got := h("a"); got != "<a>" {
		t.Errorf("Chain(core, wrap)(a) = %q, want %q", got, "<a>")
	}
}
