package exercise

import (
	"errors"
	"testing"
)

func TestValidateOK(t *testing.T) {
	if err := Validate("Ann", 30); err != nil {
		t.Errorf("Validate(Ann, 30) = %v, want nil", err)
	}
	if err := Validate("Bo", 0); err != nil {
		t.Errorf("Validate(Bo, 0) = %v, want nil", err)
	}
}

func TestValidateErrors(t *testing.T) {
	tests := []struct {
		name      string
		userName  string
		age       int
		wantField string
		wantWhy   string
	}{
		{"empty name", "", 30, "name", "required"},
		{"negative age", "Ann", -1, "age", "out of range"},
		{"too old", "Ann", 151, "age", "out of range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.userName, tt.age)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("Validate(%q, %d) error = %v, want a *ValidationError", tt.userName, tt.age, err)
			}
			if ve.Field != tt.wantField || ve.Reason != tt.wantWhy {
				t.Errorf("got Field %q, Reason %q; want %q, %q", ve.Field, ve.Reason, tt.wantField, tt.wantWhy)
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	err := &ValidationError{Field: "age", Reason: "out of range"}
	if got, want := err.Error(), "invalid age: out of range"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
