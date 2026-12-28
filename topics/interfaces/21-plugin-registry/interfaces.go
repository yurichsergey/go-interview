//go:build !solution

package exercise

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
	// TODO: implement. The map must be created here, or Register panics.
	return &Registry{}
}

// Register adds p under p.Name(). It returns an error if a plugin with the
// same name is already registered.
func (r *Registry) Register(p Plugin) error {
	// TODO: implement
	return nil
}

// Run calls the plugin called name with input and returns its result. It
// returns an error if no plugin has that name.
func (r *Registry) Run(name, input string) (string, error) {
	// TODO: implement
	return "", nil
}
