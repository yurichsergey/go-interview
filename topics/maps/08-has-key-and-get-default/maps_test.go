package exercise

import "testing"

func TestHas(t *testing.T) {
	m := map[string]int{"zero": 0, "one": 1}

	if !Has(m, "zero") {
		t.Error(`Has(m, "zero") = false, want true (present with value 0)`)
	}
	if Has(m, "two") {
		t.Error(`Has(m, "two") = true, want false`)
	}
	if Has(nil, "x") {
		t.Error(`Has(nil, "x") = true, want false`)
	}
}

func TestGetOrDefault(t *testing.T) {
	m := map[string]int{"zero": 0, "one": 1}
	tests := []struct {
		name string
		m    map[string]int
		key  string
		def  int
		want int
	}{
		{"present", m, "one", 9, 1},
		{"present with zero value", m, "zero", 9, 0},
		{"missing", m, "two", 9, 9},
		{"nil map", nil, "x", 7, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetOrDefault(tt.m, tt.key, tt.def); got != tt.want {
				t.Errorf("GetOrDefault(%q, %d) = %d, want %d", tt.key, tt.def, got, tt.want)
			}
		})
	}
}
