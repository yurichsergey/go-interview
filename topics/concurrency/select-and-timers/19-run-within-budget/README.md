# 19 — Stop a batch when its time budget runs out

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/19-run-within-budget) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/19-run-within-budget/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/19-run-within-budget/timers_test.go)

## Task

In `timers.go`, implement `RunWithBudget(tasks []func(), budget time.Duration) int`. It runs the tasks one after another, and it stops starting new tasks once the budget has passed:

- Record the time when the call begins.
- Before each task, check how long has passed. If it is at least `budget`, stop.
- Otherwise run the task and count it.
- Return the count of tasks that ran. A budget of `0` or less means no task runs.

A task that has already started is not stopped. The budget only decides whether the next one starts. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/19-run-within-budget
```

The tests fail until you implement the function.

## Hints

- `time.Since(start)` gives the time that has passed. `time.Now()` gives the start.
- Compare with `>=`, so a budget of `0` stops before the first task.
- Check the budget before each task, not after.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The check happens before each task. A task that starts before the budget ends always finishes, because the function has no way to interrupt it.
- A budget of `0` or less passes the check at once, so no task runs, which is what the spec asks.
- This is a simple form of a time budget for a batch job. Running tasks in parallel with a `context.WithTimeout` would be the next step.

```go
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/19-run-within-budget`.

</details>
