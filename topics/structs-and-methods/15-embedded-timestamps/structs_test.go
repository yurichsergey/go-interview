package exercise

import "testing"

func TestTouchIsPromoted(t *testing.T) {
	p := Post{Timestamps: Timestamps{CreatedAt: 100}, Title: "hello"}
	p.Touch(150)
	if p.UpdatedAt != 150 {
		t.Errorf("UpdatedAt after Touch(150) = %d, want 150", p.UpdatedAt)
	}
	if p.CreatedAt != 100 {
		t.Errorf("CreatedAt changed to %d, want 100", p.CreatedAt)
	}
}

func TestAge(t *testing.T) {
	p := Post{Timestamps: Timestamps{CreatedAt: 100}}
	if got := p.Age(160); got != 60 {
		t.Errorf("Age(160) = %d, want 60", got)
	}
}

func TestAgeIgnoresUpdates(t *testing.T) {
	p := Post{Timestamps: Timestamps{CreatedAt: 100}}
	p.Touch(500)
	if got := p.Age(200); got != 100 {
		t.Errorf("Age(200) after Touch = %d, want 100", got)
	}
}
