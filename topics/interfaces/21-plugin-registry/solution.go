//go:build solution

package exercise

import "fmt"

// Plugin is a named unit of work that transforms a string.
type Plugin interface {
	Name() string
	Run(input string) string
}

// Registry holds plugins by name.
type Registry struct {
	plugins map[string]Plugin
}

// NewRegistry returns an empty registry that is ready to use.
func NewRegistry() *Registry {
	return &Registry{plugins: make(map[string]Plugin)}
}

// Register adds p under p.Name(). It returns an error if a plugin with the
// same name is already registered.
func (r *Registry) Register(p Plugin) error {
	if _, ok := r.plugins[p.Name()]; ok {
		return fmt.Errorf("plugin %q already registered", p.Name())
	}
	r.plugins[p.Name()] = p
	return nil
}

// Run calls the plugin called name with input and returns its result. It
// returns an error if no plugin has that name.
func (r *Registry) Run(name, input string) (string, error) {
	p, ok := r.plugins[name]
	if !ok {
		return "", fmt.Errorf("unknown plugin %q", name)
	}
	return p.Run(input), nil
}
