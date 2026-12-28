package exercise

import "testing"

func TestExactTotalKeepsDigits(t *testing.T) {
	// 12345678901234567890 is larger than 2^53, so a float64 would not keep it.
	got, err := ExactTotal([]byte(`{"total": 12345678901234567890}`))
	if err != nil {
		t.Fatalf("ExactTotal() error = %v", err)
	}
	if got != "12345678901234567890" {
		t.Errorf("ExactTotal() = %q, want the exact digits", got)
	}
}

func TestExactTotalDecimal(t *testing.T) {
	got, err := ExactTotal([]byte(`{"total": 19.90, "other": 1}`))
	if err != nil || got != "19.90" {
		t.Errorf("ExactTotal() = %q, %v; want \"19.90\", nil", got, err)
	}
}

func TestExactTotalMissing(t *testing.T) {
	got, err := ExactTotal([]byte(`{"other": 1}`))
	if err != nil || got != "" {
		t.Errorf("ExactTotal(no total) = %q, %v; want \"\", nil", got, err)
	}
}

func TestExactTotalBadJSON(t *testing.T) {
	if _, err := ExactTotal([]byte(`{"total": `)); err == nil {
		t.Error("ExactTotal of broken JSON returned nil error")
	}
}
