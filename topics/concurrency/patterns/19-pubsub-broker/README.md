# 19 — A publish and subscribe broker

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/19-pubsub-broker) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/19-pubsub-broker/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/19-pubsub-broker/patterns_test.go)

## Task

In `patterns.go`, implement a small broker that sends each message to every subscriber. The stub declares `Broker`, and you add its state. Implement:

- `NewBroker() *Broker` — return a broker with no subscribers.
- `(b *Broker) Subscribe() <-chan string` — return a new channel, with a buffer of 10. It gets every message published after this call. If the broker is already closed, return a channel that is already closed.
- `(b *Broker) Publish(msg string)` — send `msg` to every subscriber, in order. Do nothing after `Close`.
- `(b *Broker) Close()` — close every subscriber channel. Later publishes do nothing.

Every method must be safe for concurrent use. Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/19-pubsub-broker
```

The tests fail until you implement the methods. The stub's `Broker` struct already has the fields the answer uses: a mutex, the subscriber channels, and the closed flag.

## Hints

- Keep the subscriber channels in a slice, and a `closed` flag. Guard both with a `sync.Mutex`.
- `Publish` sends to each channel while holding the lock, so a `Close` cannot race with it and close a channel mid-send.
- `Close` closes each channel once, and sets the flag so later calls know.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The mutex protects the subscriber list and the `closed` flag. A `Publish` and a `Close` can never run at the same time, so no send hits a closed channel.
- `Publish` sends in the order it is called, because it holds the lock for the whole loop. Two publishes never interleave.
- The buffer of 10 lets a subscriber fall a little behind. A full buffer makes `Publish` wait, so one slow subscriber can hold up the rest. Real brokers use a timeout or drop messages.

```go
type Broker struct {
	mu     sync.Mutex
	subs   []chan string
	closed bool
}

func (b *Broker) Subscribe() <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan string, 10)
	if b.closed {
		close(ch)
		return ch
	}
	b.subs = append(b.subs, ch)
	return ch
}

func (b *Broker) Publish(msg string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	for _, ch := range b.subs {
		ch <- msg
	}
}

func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	for _, ch := range b.subs {
		close(ch)
	}
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/19-pubsub-broker`.

</details>
