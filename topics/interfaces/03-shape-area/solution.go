//go:build solution

package exercise

import "math"

// Shape is anything that has an area.
type Shape interface {
	Area() float64
}

// Rectangle has a width W and a height H.
type Rectangle struct {
	W, H float64
}

// Circle has a radius R.
type Circle struct {
	R float64
}

// Area returns W * H.
func (r Rectangle) Area() float64 {
	return r.W * r.H
}

// Area returns pi * R * R.
func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

// TotalArea returns the sum of the areas of all shapes. For no shapes it returns 0.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}
