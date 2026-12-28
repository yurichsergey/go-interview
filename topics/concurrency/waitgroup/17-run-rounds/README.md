# 17 — Rounds of parallel work

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/17-run-rounds) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/17-run-rounds/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/17-run-rounds/waitgroup_test.go)

## Task

Some jobs need a barrier: every worker must finish step 1 before any worker starts step 2. In `waitgroup.go`, implement:

- `RunRounds(rounds, workers int, work func(round, worker int))` — run `rounds` rounds. In each round, start `workers` goroutines, each calling `work(round, worker)`. Wait for all of them before you start the next round. Return after the last round.

Use one `sync.WaitGroup` for every round, reusing it. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/17-run-rounds
```

The tests fail until you implement the function.

## Hints

- Declare the WaitGroup once, before the loop over rounds.
- In each round: `Add(1)` for each worker, `go` the call with `defer wg.Done()`, then `Wait()` before the next round.
- `Wait` returns when the counter reaches zero, so the WaitGroup is ready to use again.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Wait` at the end of each round is the barrier. The next round's goroutines start only after every goroutine of this round has called `Done`.
- The WaitGroup is reused. After `Wait` returns the counter is zero, so the next round's `Add` calls start counting again from zero. This is allowed, as exercise 03 showed.
- The loop variables `round` and `worker` are per iteration (Go 1.22), so each goroutine gets its own values.
- A WaitGroup must not be reused while another goroutine is still in `Wait`. Here, all the waiting happens in the main goroutine, so that rule holds.

```go
func RunRounds(rounds, workers int, work func(round, worker int)) {
	var wg sync.WaitGroup
	for round := range rounds {
		for worker := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				work(round, worker)
			}()
		}
		wg.Wait()
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/17-run-rounds`.

</details>
