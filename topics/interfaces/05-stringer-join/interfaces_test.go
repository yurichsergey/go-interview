package exercise

import (
	"fmt"
	"testing"
)

// money is a test type that implements fmt.Stringer.
type money int

func (m money) String() string { return fmt.Sprintf("$%d", int(m)) }

func TestJoin(t *testing.T) {
	tests := []struct {
		name  string
		items []fmt.Stringer
		sep   string
		want  string
	}{
		{"none", nil, ", ", ""},
		{"one", []fmt.Stringer{money(5)}, ", ", "$5"},
		{"many", []fmt.Stringer{money(1), money(20), money(300)}, ", ", "$1, $20, $300"},
		{"other separator", []fmt.Stringer{money(1), money(2)}, " | ", "$1 | $2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Join(tt.items, tt.sep); got != tt.want {
				t.Errorf("Join() = %q, want %q", got, tt.want)
			}
		})
	}
}
