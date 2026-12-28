# 13 — Functional options

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/13-functional-options) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/13-functional-options/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/13-functional-options/structs_test.go)

## Task

In `structs.go`, build a server with optional settings. This is the functional options pattern, used by many Go libraries.

- `WithPort(port int) Option` — return an `Option` that sets `Port`.
- `WithTimeout(d time.Duration) Option` — return an `Option` that sets `Timeout`.
- `NewServer(host string, opts ...Option) *Server` — start with `Port` 8080 and `Timeout` 30 seconds, then apply each option in order. A later option wins.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/13-functional-options
```

The tests fail until you implement the functions.

## Hints

- An `Option` is a function that takes a `*Server`. Return a closure that captures the value.
- Build the `Server` with the defaults first, then loop over `opts` and call each one with the server.
- Return a pointer to the server.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each option is a function that changes a `*Server`. A closure captures the port or timeout, so the option can be passed around as a value.
- The defaults go in first, so options only need to set what they change. A caller who passes no options gets the defaults.
- Options run in order, so a later option overwrites an earlier one.
- This pattern scales better than a long constructor with many parameters. It also lets you add a new option without changing the signature of `NewServer`.

```go
func WithPort(port int) Option {
	return func(s *Server) {
		s.Port = port
	}
}

func WithTimeout(d time.Duration) Option {
	return func(s *Server) {
		s.Timeout = d
	}
}

func NewServer(host string, opts ...Option) *Server {
	s := &Server{Host: host, Port: 8080, Timeout: 30 * time.Second}
	for _, opt := range opts {
		opt(s)
	}
	return s
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/13-functional-options`.

</details>
