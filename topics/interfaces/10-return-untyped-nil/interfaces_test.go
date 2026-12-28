package exercise

import (
	"errors"
	"testing"
)

func TestValidateValid(t *testing.T) {
	for _, age := range []int{0, 1, 42} {
		// A typed nil would make err != nil true here.
		if err := Validate(age); err != nil {
			t.Errorf("Validate(%d) = %v, want nil", age, err)
		}
	}
}

func TestValidateInvalid(t *testing.T) {
	err := Validate(-1)
	if err == nil {
		t.Fatal("Validate(-1) = nil, want an error")
	}
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("Validate(-1) = %T, want *ValidationError", err)
	}
	if verr.Field != "age" {
		t.Errorf("Field = %q, want %q", verr.Field, "age")
	}
	if got, want := err.Error(), "invalid age"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
