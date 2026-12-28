package exercise

import "testing"

func TestEval(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want int
	}{
		{"number", Num{5}, 5},
		{"add", Add{Num{1}, Num{2}}, 3},
		{"mul", Mul{Num{3}, Num{4}}, 12},
		{"nested", Mul{Add{Num{1}, Num{2}}, Num{4}}, 12},
		{"deep", Add{Mul{Num{2}, Num{3}}, Add{Num{1}, Mul{Num{1}, Num{1}}}}, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Eval(tt.in)
			if err != nil {
				t.Fatalf("Eval() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Eval() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		name string
		in   any
	}{
		{"nil", nil},
		{"string", "x"},
		{"bad left", Add{"x", Num{1}}},
		{"bad right nested", Mul{Num{2}, Add{Num{1}, 3.5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Eval(tt.in); err == nil {
				t.Errorf("Eval(%v) error = nil, want an error", tt.in)
			}
		})
	}
}
