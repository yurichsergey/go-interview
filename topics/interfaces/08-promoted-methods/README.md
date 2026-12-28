# 08 — Promoted methods and copies

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/08-promoted-methods) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/08-promoted-methods/main.go)

## Question

```go
type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{ prefix string }

func (c ConsoleLogger) Log(msg string) { fmt.Println(c.prefix + msg) }

type Service struct {
	ConsoleLogger
	name string
}

func main() {
	s := Service{ConsoleLogger{"[svc] "}, "api"}

	var l Logger = s
	l.Log("started " + s.name)

	s.prefix = "[new] "
	l.Log("again")
	s.Log("again")
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/08-promoted-methods`

<details markdown="1">
<summary>Answer</summary>

```text
[svc] started api
[svc] again
[new] again
```

**Explanation**

- `Service` embeds `ConsoleLogger`, so `Log` is promoted to `Service`. That makes `Service` satisfy `Logger` with no extra code.
- `var l Logger = s` copies `s`. Changing `s.prefix` later does not change the copy in `l`, so `l.Log` still prints `[svc]`.
- `s.Log` runs on the current `s`, which has the new prefix.

</details>
