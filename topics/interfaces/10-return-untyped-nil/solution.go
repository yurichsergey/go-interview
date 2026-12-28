//go:build solution

package exercise

// ValidationError reports that a field has an invalid value.
type ValidationError struct {
	Field string
}

// Error returns a message that names the field.
func (e *ValidationError) Error() string {
	return "invalid " + e.Field
}

// Validate returns a *ValidationError with Field "age" when age is negative.
// It returns nil when age is valid.
//
// The result type is error. Be careful: returning a nil *ValidationError
// through an error gives a non-nil interface.
func Validate(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age"}
	}
	return nil
}
