package exercise

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	if got := (Rectangle{W: 2, H: 3}).Area(); got != 6 {
		t.Errorf("Rectangle.Area() = %v, want 6", got)
	}
	if got := (Circle{R: 1}).Area(); math.Abs(got-math.Pi) > 1e-9 {
		t.Errorf("Circle.Area() = %v, want pi", got)
	}
}

func TestTotalArea(t *testing.T) {
	tests := []struct {
		name   string
		shapes []Shape
		want   float64
	}{
		{"none", nil, 0},
		{"rectangle", []Shape{Rectangle{W: 2, H: 3}}, 6},
		{"circle", []Shape{Circle{R: 1}}, math.Pi},
		{"mixed", []Shape{Rectangle{W: 1, H: 2}, Circle{R: 2}}, 2 + 4*math.Pi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TotalArea(tt.shapes)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("TotalArea() = %v, want %v", got, tt.want)
			}
		})
	}
}
