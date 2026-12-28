//go:build solution

package exercise

// Curry3 turns a function of three arguments into a chain of one-argument functions.
// Curry3(f)(a)(b)(c) gives the same result as f(a, b, c).
func Curry3(f func(a, b, c int) int) func(int) func(int) func(int) int {
	return func(a int) func(int) func(int) int {
		return func(b int) func(int) int {
			return func(c int) int {
				return f(a, b, c)
			}
		}
	}
}
