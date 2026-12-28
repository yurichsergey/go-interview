//go:build solution

package exercise

import "time"

// Server is configured with NewServer.
type Server struct {
	Host    string
	Port    int
	Timeout time.Duration
}

// Option changes a Server while it is being built.
type Option func(*Server)

// WithPort returns an Option that sets the port.
func WithPort(port int) Option {
	return func(s *Server) {
		s.Port = port
	}
}

// WithTimeout returns an Option that sets the timeout.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) {
		s.Timeout = d
	}
}

// NewServer returns a server for host. It starts with Port 8080 and Timeout 30
// seconds, then applies opts in order, so a later option wins.
func NewServer(host string, opts ...Option) *Server {
	s := &Server{Host: host, Port: 8080, Timeout: 30 * time.Second}
	for _, opt := range opts {
		opt(s)
	}
	return s
}
