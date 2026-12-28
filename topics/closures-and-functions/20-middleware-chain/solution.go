//go:build solution

package exercise

// Handler turns a string into another string.
type Handler func(string) string

// Middleware wraps a Handler, and returns a new Handler that does extra work around it.
type Middleware func(Handler) Handler

// Chain wraps h with the middleware in mws. The first middleware is the outermost
// one, so Chain(h, m1, m2)(s) runs m1, then m2, then h, and returns the result in
// the reverse order. With no middleware it returns h.
func Chain(h Handler, mws ...Middleware) Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
