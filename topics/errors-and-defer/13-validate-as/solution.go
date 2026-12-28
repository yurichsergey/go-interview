//go:build solution

package exercise

// ValidationError says which field is wrong and why.
type ValidationError struct {
	Field  string
	Reason string
}

// Error returns a message in the form "invalid <field>: <reason>".
func (e *ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Reason
}

// Validate checks a user's name and age. The name must not be empty. The age must
// be from 0 to 150, inclusive. It returns a *ValidationError for the first
// problem it finds, with Field "name" or "age", and nil when both are valid.
func Validate(name string, age int) error {
	if name == "" {
		return &ValidationError{Field: "name", Reason: "required"}
	}
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Reason: "out of range"}
	}
	return nil
}
