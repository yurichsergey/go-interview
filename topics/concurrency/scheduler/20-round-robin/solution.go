//go:build solution

package exercise

// step is what a task reports to the scheduler: a yielded label, or done.
type step struct {
	label string
	done  bool
}

// RoundRobin runs the tasks in turns. Each turn resumes one task, which runs
// until it calls yield(label) or returns. The scheduler goes through the tasks
// in order and keeps going while some are still running. It returns the labels
// in the order they were yielded. RoundRobin(nil) returns no labels.
func RoundRobin(tasks []func(yield func(string))) []string {
	resume := make([]chan struct{}, len(tasks))
	report := make([]chan step, len(tasks))
	for i, task := range tasks {
		resume[i] = make(chan struct{})
		report[i] = make(chan step)
		go func() {
			<-resume[i] // wait for the first turn
			task(func(label string) {
				report[i] <- step{label: label}
				<-resume[i] // wait for the next turn
			})
			report[i] <- step{done: true}
		}()
	}

	var out []string
	live := make([]int, len(tasks))
	for i := range live {
		live[i] = i
	}
	for len(live) > 0 {
		var next []int
		for _, i := range live {
			resume[i] <- struct{}{}
			s := <-report[i]
			if s.done {
				continue
			}
			out = append(out, s.label)
			next = append(next, i)
		}
		live = next
	}
	return out
}
