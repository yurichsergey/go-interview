# 09 — Counting calls with a memo

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/09-memo-fib-calls) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/09-memo-fib-calls/main.go)

## Question

```go
var calls int

func fib(n int, memo map[int]int) int {
	calls++
	if n < 2 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	v := fib(n-1, memo) + fib(n-2, memo)
	memo[n] = v
	return v
}

func main() {
	memo := map[int]int{}
	fmt.Println(fib(30, memo), calls)

	calls = 0
	fmt.Println(fib(30, memo), calls)
}
```

Predict the two lines. `fib(30)` is `832040`. How many calls does the first run make, when each result is saved after it is first worked out? And how many does the second run make?

Run it: `go run ./topics/closures-and-functions/09-memo-fib-calls`

<details markdown="1">
<summary>Answer</summary>

```text
832040 59
832040 1
```

**Explanation**

- In the first run, each value from `fib(2)` to `fib(30)` is worked out once and saved in `memo`. Every call to `fib(n-2)` after that finds the saved value, but it still counts as one call.
- Counting the calls gives `2n - 1` for each `n >= 2`, because each step makes one call for `n - 1`, which covers the chain below it, plus one call for `n - 2`. So `fib(30)` makes `59` calls.
- The second run finds `memo[30]` already saved, so it makes one call and returns straight away.
- Memoization turns the exponential recursion into a linear one, and the call count shows the difference clearly.

</details>
