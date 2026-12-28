//go:build solution

package exercise

import "time"

// RunWithBudget runs the tasks in order, one at a time. Before it starts each task,
// it checks how long has passed since the call began. Once budget has passed, it
// stops and starts no more tasks. It returns how many tasks ran. A budget of 0 or
// less runs no tasks.
func RunWithBudget(tasks []func(), budget time.Duration) int {
	start := time.Now()
	n := 0
	for _, task := range tasks {
		if time.Since(start) >= budget {
			break
		}
		task()
		n++
	}
	return n
}
