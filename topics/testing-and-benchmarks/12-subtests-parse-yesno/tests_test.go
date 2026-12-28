package exercise

import (
	"errors"
	"testing"
)

// Subtests give each case its own name in the output. t.Run also lets you run one
// case with go test -run 'TestParseYesNo/yes'.
func TestParseYesNo(t *testing.T) {
	trueInputs := []string{"yes", "Y", " true ", "1", "YES"}
	falseInputs := []string{"no", "N", "false", "0", "No "}

	for _, in := range trueInputs {
		t.Run("true/"+in, func(t *testing.T) {
			got, err := ParseYesNo(in)
			if err != nil || !got {
				t.Errorf("ParseYesNo(%q) = %v, %v; want true, nil", in, got, err)
			}
		})
	}
	for _, in := range falseInputs {
		t.Run("false/"+in, func(t *testing.T) {
			got, err := ParseYesNo(in)
			if err != nil || got {
				t.Errorf("ParseYesNo(%q) = %v, %v; want false, nil", in, got, err)
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		_, err := ParseYesNo("maybe")
		if !errors.Is(err, ErrNotYesNo) {
			t.Errorf("ParseYesNo(maybe) error = %v, want ErrNotYesNo", err)
		}
	})
}
