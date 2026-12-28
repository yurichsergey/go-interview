# Channels — Exercises

20 exercises on channels in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program gives the same output on every run.
- **Implement** — fill in the stub in `channels.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

Implement tests that wait for a channel use a timeout, so a stub that never sends fails quickly instead of hanging.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [len and cap of a buffered channel](01-buffer-len-and-cap/) | Predict |
| 02 | [Closing a channel keeps its buffered values](02-close-drains-buffer/) | Predict |
| 03 | [range stops when the channel is closed](03-range-until-closed/) | Predict |
| 04 | [Sending on a closed channel](04-send-on-closed-panics/) | Predict |
| 05 | [Generate a sequence](05-generate/) | Implement |
| 06 | [Sum a channel](06-sum-channel/) | Implement |
| 07 | [Take the first n values](07-first-n/) | Implement |
| 08 | [Send the lines of a string](08-lines/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [A nil channel is never ready](09-nil-channel-in-select/) | Predict |
| 10 | [A non-blocking send](10-select-with-default/) | Predict |
| 11 | [A channel orders memory access](11-happens-before-via-channel/) | Predict |
| 12 | [Channel direction types](12-direction-types/) | Predict |
| 13 | [A two-stage pipeline](13-pipeline-order/) | Predict |
| 14 | [Fan-in: merging two channels](14-fan-in-sum/) | Predict |
| 15 | [A pipeline stage](15-square-stage/) | Implement |
| 16 | [Fan-in](16-fan-in/) | Implement |
| 17 | [Batch values from a channel](17-batch/) | Implement |
| 18 | [Receive with a timeout](18-receive-with-timeout/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Tee: copy a channel into two](19-tee/) | Implement |
| 20 | [Or-done: stop on a done signal](20-or-done/) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/channels/01-buffer-len-and-cap

# one implement exercise (fails until you fill in channels.go)
go test ./topics/concurrency/channels/05-generate

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/channels/05-generate

# all implement exercises against your code
go test -race ./topics/concurrency/channels/...
```
