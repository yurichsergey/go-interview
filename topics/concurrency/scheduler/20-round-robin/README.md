# 20 — A round-robin scheduler

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/20-round-robin) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/20-round-robin/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/20-round-robin/scheduler_test.go)

## Task

In `scheduler.go`, build a tiny cooperative scheduler. Each task is a function that calls `yield(label)` to record one step and pause. Only one task runs at a time.

- `RoundRobin(tasks []func(yield func(string))) []string` — run the tasks in turns. Each turn resumes one task, and that task runs until it calls `yield` or returns. Go through the tasks in order, and keep going round the list while some tasks are still running. Return the labels in the order that they were yielded. A task that returns without yielding adds nothing. `RoundRobin(nil)` returns no labels.

For example, with task A that yields `"a1"`, `"a2"`, `"a3"` and task B that yields `"b1"`, `"b2"`, the result is `["a1", "b1", "a2", "b2", "a3"]`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/20-round-robin
```

The tests fail until you implement the function.

## Hints

- Start one goroutine per task. Each goroutine waits on its own `resume` channel before it runs its first step.
- Inside a task, `yield` sends the label to the scheduler on a `report` channel, and then waits on `resume` for the next turn.
- When the task returns, the goroutine sends a `done` report.
- The scheduler loop sends `resume` to each live task, receives its report, and drops the task when it reports `done`. Repeat until no task is live.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each task is a goroutine, but the scheduler decides exactly when each one runs. A task waits on `resume` until it gets a turn, so only one task runs at a time, and the order is the order of the loop.
- The scheduler does not start the next turn until it has the report of the current one. That makes the output order fixed, even with many Ps.
- Each `yield` is a handoff: the task sends its label, then waits for the next `resume`. This is how cooperative scheduling works. The task keeps the processor until it chooses to yield, and the Go runtime's own scheduler plays the same role for goroutines, with preemption as a backstop.

```go
type step struct {
	label string
	done  bool
}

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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/20-round-robin`.

</details>
