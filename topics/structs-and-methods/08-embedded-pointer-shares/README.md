# 08 — An embedded pointer is shared by copies

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/08-embedded-pointer-shares) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/08-embedded-pointer-shares/main.go)

## Question

```go
type Log struct{ lines []string }

func (l *Log) Add(s string) { l.lines = append(l.lines, s) }

type Service struct {
	*Log
	name string
}

func main() {
	s := Service{Log: &Log{}, name: "api"}
	s.Add("start")

	s2 := s
	s2.Add("stop")

	fmt.Println(len(s.lines), s.lines)
}
```

Predict the output. `Log` is embedded as a pointer, not as a value. What does copying `s` copy, and what does it share?

Run it: `go run ./topics/structs-and-methods/08-embedded-pointer-shares`

<details markdown="1">
<summary>Answer</summary>

```text
2 [start stop]
```

**Explanation**

- `s2 := s` copies the `Service` struct, which holds a `*Log` pointer. Both copies point to the same `Log`.
- `s2.Add("stop")` changes that shared `Log`, so `s.lines` shows it too.
- If `Log` were embedded by value, `s2` would have its own `Log` and `s` would still show only `start`.
- Embedding a pointer gives you shared state. Decide on purpose whether a copy should share it.

</details>
