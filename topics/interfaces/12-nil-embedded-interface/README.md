# 12 — A nil embedded interface

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/12-nil-embedded-interface) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/12-nil-embedded-interface/main.go)

## Question

```go
type Logger interface {
	Log(msg string)
}

type Service struct {
	Logger
	name string
}

func main() {
	s := Service{name: "api"}
	fmt.Println(s.Logger == nil, s.name)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	s.Log("hello")
	fmt.Println("not reached")
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/12-nil-embedded-interface`

<details markdown="1">
<summary>Answer</summary>

```text
true api
recovered: runtime error: invalid memory address or nil pointer dereference
```

**Explanation**

- Embedding an interface in a struct adds its methods to the struct. The embedded field is still an interface value, and its zero value is `nil`.
- `s.Log` calls the method on the nil interface, and that panics with a nil pointer dereference.
- Fix: set the field (`Service{Logger: consoleLogger{}, name: "api"}`), or check `s.Logger != nil` before calling.

</details>
