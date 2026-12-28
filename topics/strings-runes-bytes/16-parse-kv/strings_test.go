package exercise

import "testing"

func TestParseKV(t *testing.T) {
	tests := []struct {
		line      string
		wantKey   string
		wantValue string
		wantOK    bool
	}{
		{"name = Ann", "name", "Ann", true},
		{"a=b=c", "a", "b=c", true},
		{"k=", "k", "", true},
		{"novalue", "", "", false},
		{" = x", "", "", false},
		{"", "", "", false},
	}
	for _, tt := range tests {
		key, value, ok := ParseKV(tt.line)
		if key != tt.wantKey || value != tt.wantValue || ok != tt.wantOK {
			t.Errorf("ParseKV(%q) = %q, %q, %v; want %q, %q, %v",
				tt.line, key, value, ok, tt.wantKey, tt.wantValue, tt.wantOK)
		}
	}
}
