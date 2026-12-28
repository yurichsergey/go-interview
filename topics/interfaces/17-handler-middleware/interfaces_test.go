package exercise

import "testing"

// Compile-time check: HandlerFunc must satisfy Handler.
var _ Handler = HandlerFunc(nil)

// wrap returns a middleware that surrounds the response with name(...).
func wrap(name string) Middleware {
	return func(next Handler) Handler {
		return HandlerFunc(func(req string) string {
			return name + "(" + next.Handle(req) + ")"
		})
	}
}

func TestChain(t *testing.T) {
	base := HandlerFunc(func(req string) string { return req })

	tests := []struct {
		name string
		mws  []Middleware
		want string
	}{
		{"no middleware", nil, "x"},
		{"one middleware", []Middleware{wrap("A")}, "A(x)"},
		{"two middlewares", []Middleware{wrap("A"), wrap("B")}, "A(B(x))"},
		{"three middlewares", []Middleware{wrap("A"), wrap("B"), wrap("C")}, "A(B(C(x)))"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Chain(base, tt.mws...)
			if got := h.Handle("x"); got != tt.want {
				t.Errorf("Handle(x) = %q, want %q", got, tt.want)
			}
		})
	}
}
