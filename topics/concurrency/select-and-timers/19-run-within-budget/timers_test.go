package exercise

import (
	"testing"
	"time"
)

func TestRunWithBudgetRunsAll(t *testing.T) {
	ran := 0
	tasks := []func(){
		func() { ran++ },
		func() { ran++ },
		func() { ran++ },
	}
	if got := RunWithBudget(tasks, time.Hour); got != 3 {
		t.Errorf("RunWithBudget() = %d, want 3", got)
	}
	if ran != 3 {
		t.Errorf("tasks that ran = %d, want 3", ran)
	}
}

func TestRunWithBudgetNone(t *testing.T) {
	ran := 0
	tasks := []func(){func() { ran++ }}
	if got := RunWithBudget(tasks, 0); got != 0 || ran != 0 {
		t.Errorf("RunWithBudget(budget 0) = %d, ran %d; want 0 and 0", got, ran)
	}
}
