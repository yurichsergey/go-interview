//go:build !solution

package exercise

// Number is any integer or float type, including named types such as Celsius.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum returns the total of xs. For an empty slice it returns 0.
func Sum[T Number](xs []T) T {
	// TODO: implement
	return 0
}
