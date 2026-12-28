# Go Concurrency Patterns — Exercises

20 exercises on common concurrency patterns in Go, from easy to hard: worker pools, semaphores, pipelines, fan-in, cancellation, retries, de-duplication and pub/sub. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README. Each program prints the same output on every run, because the code sorts results or waits for every goroutine before it prints.
- **Implement** — fill in the stub in `patterns.go`, then run `go test -race` until it passes. A test file is included, and a reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 03 | [A two-stage pipeline](03-pipeline-double/README.md) | Predict |
| 09 | [Retry until the call succeeds](09-retry-count/README.md) | Predict |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 01 | [A worker pool that sums results](01-worker-pool-sum/README.md) | Predict |
| 02 | [A channel as a semaphore](02-semaphore-total/README.md) | Predict |
| 04 | [Fan-in: merge two producers](04-fan-in-sorted/README.md) | Predict |
| 05 | [Stop a producer with a done channel](05-done-stops-producer/README.md) | Predict |
| 06 | [Keep the first error from several goroutines](06-first-error-wins/README.md) | Predict |
| 07 | [sync.OnceValue computes a value once](07-oncevalue-lazy/README.md) | Predict |
| 08 | [A bucket of tokens with select and default](08-token-bucket-empty/README.md) | Predict |
| 10 | [Drain the queue before shutdown](10-graceful-drain/README.md) | Predict |
| 11 | [A worker pool that keeps the input order](11-worker-pool-ordered/README.md) | Implement |
| 12 | [A semaphore type built on a channel](12-semaphore-type/README.md) | Implement |
| 13 | [Run tasks in parallel and return an error](13-first-error/README.md) | Implement |
| 16 | [Retry with exponential backoff](16-retry-backoff/README.md) | Implement |
| 18 | [Drain a channel with a fixed number of workers](18-drain-all/README.md) | Implement |
| 20 | [Sum a slice in parallel chunks](20-parallel-sum/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 14 | [A pipeline that stops when told to](14-generate-square-cancel/README.md) | Implement |
| 15 | [Merge any number of channels](15-merge-many/README.md) | Implement |
| 17 | [Share one call between concurrent callers](17-singleflight-group/README.md) | Implement |
| 19 | [A publish and subscribe broker](19-pubsub-broker/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/patterns/01-worker-pool-sum

# one implement exercise (fails until you fill in patterns.go)
go test -race ./topics/concurrency/patterns/11-worker-pool-ordered

# check the reference solution for an implement exercise
go test -race -tags solution ./topics/concurrency/patterns/11-worker-pool-ordered

# all implement exercises against your code
go test -race ./topics/concurrency/patterns/...
```
