# 09 — The typed nil in an error

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/09-typed-nil-error) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/09-typed-nil-error/main.go)

## Question

```go
type MyErr struct{ msg string }

func (e *MyErr) Error() string { return e.msg }

func find(ok bool) error {
	var p *MyErr
	if ok {
		return nil
	}
	return p
}

func main() {
	err := find(true)
	fmt.Println(err == nil)

	err = find(false)
	fmt.Println(err == nil)
	fmt.Printf("%T\n", err)
}
```

Predict every line the program prints. Why is the second value not `nil`?

Run it: `go run ./topics/interfaces/09-typed-nil-error`

<details markdown="1">
<summary>Answer</summary>

```text
true
false
*main.MyErr
```

**Explanation**

- An interface is `nil` only when both its dynamic type and its value are `nil`.
- `return p` stores a `*MyErr` with a `nil` pointer inside the `error`. The type is set, so the interface is not `nil`.
- This is one of the most common Go bugs. The fix is to return the untyped `nil` literal when there is no error, as in exercise 10.

</details>
