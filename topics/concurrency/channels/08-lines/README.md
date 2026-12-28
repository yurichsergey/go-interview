# 08 — Send the lines of a string

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/08-lines) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/08-lines/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/08-lines/channels_test.go)

## Task

In `channels.go`, implement:

- `Lines(s string) <-chan string` — return a channel that sends each line of `s` (without the `"\n"`), then closes it. Rules:
  - A trailing `"\n"` does not add an extra empty line: `"a\nb\n"` gives `a`, `b`.
  - An empty string has no lines, so the channel is closed at once.
  - An empty line in the middle is sent as `""`: `"a\n\nb"` gives `a`, `""`, `b`.

Send the lines from a goroutine, so `Lines` returns straight away. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/08-lines
```

The tests fail until you implement the function.

## Hints

- `strings.Split` splits on a separator. Remove the trailing `"\n"` first with `strings.TrimSuffix`.
- Handle `""` before you split. `strings.Split("", "\n")` returns one empty string, which is not what the spec asks for.
- `defer close(out)` closes the channel on every path, including the early return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `TrimSuffix` removes one trailing newline, so `"a\nb\n"` and `"a\nb"` split the same way.
- The empty-string check is needed because `strings.Split` never returns an empty slice. Without it, `""` would send one empty line.
- The goroutine sends and closes. The caller gets the channel at once and reads at its own pace.

```go
func Lines(s string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		if s == "" {
			return
		}
		for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
			out <- line
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/08-lines`.

</details>
