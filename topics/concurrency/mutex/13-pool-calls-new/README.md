# 13 — sync.Pool calls New when empty

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/13-pool-calls-new) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/13-pool-calls-new/main.go)

## Question

```go
func main() {
	calls := 0
	p := sync.Pool{
		New: func() any {
			calls++
			return "fresh"
		},
	}

	v := p.Get()
	fmt.Println(v, calls)
}
```

Predict the output. The pool is empty. What does `Get` return, and how many times is `New` called?

Run it: `go run ./topics/concurrency/mutex/13-pool-calls-new`

<details markdown="1">
<summary>Answer</summary>

```text
fresh 1
```

**Explanation**

- `Get` returns an item from the pool if there is one. The pool is empty here, so `Get` calls `New` once and returns its result.
- The program reads `calls` only after `Get` has returned. Splitting the call into `v := p.Get()` matters: in a single `Println(p.Get(), calls)`, Go does not guarantee whether `calls` is read before or after the call.
- A pool is a cache of temporary objects, not a list you can count on. The garbage collector may empty it at any time, so a `Get` after a `Put` can call `New` again. Never rely on getting back the same object.
- Use a pool to reduce allocations, for example buffers in a hot path. Reset the object before you put it back.

</details>
