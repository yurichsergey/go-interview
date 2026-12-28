//go:build solution

package exercise

// Compose returns a function that applies fs in order, from left to right. The
// result of each function is the input of the next. With no functions, the
// returned function returns its argument unchanged.
func Compose(fs ...func(int) int) func(int) int {
	return func(x int) int {
		for _, f := range fs {
			x = f(x)
		}
		return x
	}
}
