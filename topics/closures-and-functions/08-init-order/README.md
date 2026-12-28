# 08 — The order of package initialisation

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/08-init-order) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/08-init-order/main.go)

## Question

```go
var first = trace("var first")

var second = trace("var second")

func trace(s string) string {
	fmt.Println("init:", s)
	return s
}

func init() {
	fmt.Println("init func 1")
}

func init() {
	fmt.Println("init func 2")
}

func main() {
	fmt.Println("main")
}
```

Predict the five lines. Before `main` runs, a package sets up its package-level variables and then calls its `init` functions. In what order does each happen?

Run it: `go run ./topics/closures-and-functions/08-init-order`

<details markdown="1">
<summary>Answer</summary>

```text
init: var first
init: var second
init func 1
init func 2
main
```

**Explanation**

- Package-level variables are initialised first, in dependency order. With no dependencies between them, that is the order they appear in the file.
- Then the `init` functions run, in the order they appear in the file. A package can have several `init` functions, and you cannot call them yourself.
- `main` runs last, after every package it imports has finished its own setup.
- Keep `init` small. Setup that can fail is easier to test and report when it lives in an ordinary function that `main` calls.

</details>
