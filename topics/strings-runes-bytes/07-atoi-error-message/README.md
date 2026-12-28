# 07 — What strconv errors say

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/07-atoi-error-message) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/07-atoi-error-message/main.go)

## Question

```go
func main() {
	n, err := strconv.Atoi("12a")
	fmt.Println(n, err)

	_, err = strconv.Atoi("99999999999999999999")
	fmt.Println(err)
}
```

Predict the two lines. What is the value of `n` when parsing fails? Is the second error about syntax or about size?

Run it: `go run ./topics/strings-runes-bytes/07-atoi-error-message`

<details markdown="1">
<summary>Answer</summary>

```text
0 strconv.Atoi: parsing "12a": invalid syntax
strconv.Atoi: parsing "99999999999999999999": value out of range
```

**Explanation**

- `strconv.Atoi` returns `0` when parsing fails. Always check `err` before you use the number.
- The first error is a syntax error, because `a` is not a digit. The message names the function, the input and the problem.
- The second error is a range error. The digits are valid, but the number does not fit in an `int`.
- The error is a `*strconv.NumError`, and it wraps `strconv.ErrSyntax` or `strconv.ErrRange`. Test with `errors.Is`, not by comparing the text.

</details>
