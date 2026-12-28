package exercise

import (
	"reflect"
	"testing"
)

func TestCountWords(t *testing.T) {
	texts := []string{"go is fun", "go go", "fun is  go"}
	want := map[string]int{"go": 4, "is": 2, "fun": 2}

	tests := []struct {
		name    string
		texts   []string
		workers int
		want    map[string]int
	}{
		{"no texts", nil, 3, map[string]int{}},
		{"empty text", []string{""}, 2, map[string]int{}},
		{"one worker", texts, 1, want},
		{"several workers", texts, 2, want},
		{"more workers than texts", texts, 10, want},
		{"case-sensitive", []string{"Go go GO"}, 2, map[string]int{"Go": 1, "go": 1, "GO": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CountWords(tt.texts, tt.workers); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CountWords(%d texts, %d workers) = %v, want %v",
					len(tt.texts), tt.workers, got, tt.want)
			}
		})
	}
}
