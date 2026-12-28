//go:build !solution

package exercise

// RoundRobin runs the tasks in turns. Each turn resumes one task, which runs
// until it calls yield(label) or returns. The scheduler goes through the tasks
// in order and keeps going while some are still running. It returns the labels
// in the order they were yielded. RoundRobin(nil) returns no labels.
func RoundRobin(tasks []func(yield func(string))) []string {
	// TODO: implement
	return nil
}
