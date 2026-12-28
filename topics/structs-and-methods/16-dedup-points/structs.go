//go:build !solution

package exercise

// Point is a position on a grid.
type Point struct {
	X, Y int
}

// Equal reports whether p and q have the same X and Y.
func (p Point) Equal(q Point) bool {
	// TODO: implement
	return false
}

// Dedup returns the points without repeats, in their original order. When a point
// appears more than once, keep its first occurrence. Two points are repeats when
// they are equal.
func Dedup(pts []Point) []Point {
	// TODO: implement
	return nil
}
