# 10 — A map of functions as a dispatch table

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/10-func-map-dispatch) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/10-func-map-dispatch/main.go)

## Question

```go
func main() {
	ops := map[string]func(int, int) int{
		"add": func(a, b int) int { return a + b },
		"mul": func(a, b int) int { return a * b },
	}

	for _, name := range []string{"add", "mul", "sub"} {
		op, ok := ops[name]
		if !ok {
			fmt.Println(name, "unknown")
			continue
		}
		fmt.Println(name, op(6, 7))
	}
}
```

Predict the three lines. Functions are values, so a map can hold them. What does the `ok` check protect against?

Run it: `go run ./topics/closures-and-functions/10-func-map-dispatch`

<details markdown="1">
<summary>Answer</summary>

```text
add 13
mul 42
sub unknown
```

**Explanation**

- A map value can be a function. Looking up `"add"` gives the function, and calling it with `6` and `7` gives `13`.
- `"sub"` is not in the map. Without the `ok` check, the lookup would give a `nil` function, and calling it would panic.
- The check turns an unknown name into an error message. This is a common way to build command dispatch, such as a CLI with subcommands.

</details>
