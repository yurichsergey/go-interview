package exercise

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"a", true},
		{"racecar", true},
		{"Go", false},
		{"ab", false},
		{"A man, a plan, a canal: Panama", true},
		{"No 'x' in Nixon", true},
		{"héh", true},
		{"...!!", true},
		{"12321", true},
		{"123ab", false},
	}
	for _, tt := range tests {
		if got := IsPalindrome(tt.in); got != tt.want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
