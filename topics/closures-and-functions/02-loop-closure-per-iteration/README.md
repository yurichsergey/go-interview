# 02 — A closure in a loop, with Go 1.22

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/02-loop-closure-per-iteration) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/02-loop-closure-per-iteration/main.go)

## Question

```go
func main() {
	var fs []func() int
	for i := range 3 {
		fs = append(fs, func() int { return i * 10 })
	}
	for _, f := range fs {
		fmt.Println(f())
	}
}
```

Predict the three lines. Each closure captures `i`. Do the three closures see the same `i`, or a different one each?

Run it: `go run ./topics/closures-and-functions/02-loop-closure-per-iteration`

<details markdown="1">
<summary>Answer</summary>

```text
0
10
20
```

**Explanation**

- Since Go 1.22, each iteration of a loop has a new `i`. The first closure captures the `i` of iteration 0, and so on.
- The closures are called after the loop ends. Each one still sees its own `i`, so the results are `0`, `10` and `20`.
- Before Go 1.22, all three closures shared one `i`, which was `3` after the loop, so all three returned `30`. This is the classic loop-closure bug.
- The change applies to `for` loops with a loop variable declared in the header. A module whose `go.mod` says `go 1.21` or earlier still gets the old behaviour.

</details>
