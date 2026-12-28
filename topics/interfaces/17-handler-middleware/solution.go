//go:build solution

package exercise

// Handler handles a request and returns a response.
type Handler interface {
	Handle(req string) string
}

// HandlerFunc is a function with the Handle signature. It lets an ordinary
// function be used as a Handler, as net/http does.
type HandlerFunc func(req string) string

// Handle calls f(req).
func (f HandlerFunc) Handle(req string) string {
	return f(req)
}

// Middleware wraps a Handler to add behaviour around it.
type Middleware func(next Handler) Handler

// Chain wraps h with the middlewares and returns the result.
// The first middleware is the outermost one, so it runs first on the way in
// and last on the way out. With no middlewares, Chain returns h.
func Chain(h Handler, mws ...Middleware) Handler {
	// Wrap from the last middleware to the first, so the first one ends up outermost.
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
