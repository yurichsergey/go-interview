# 03 — The go statement evaluates its arguments at once

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/03-go-evaluates-arguments-now) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/03-go-evaluates-arguments-now/main.go)

## Question

```go
func show(label string, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println(label, n)
}

func main() {
	var wg sync.WaitGroup
	n := 1

	wg.Add(1)
	go show("arg", n, &wg)
	n = 2

	wg.Wait()
	fmt.Println("n is", n)
}
```

Predict every line the program prints. Which value of `n` does `show` print?

Run it: `go run ./topics/concurrency/goroutines/03-go-evaluates-arguments-now`

<details markdown="1">
<summary>Answer</summary>

```text
arg 1
n is 2
```

**Explanation**

- In `go show("arg", n, &wg)`, the arguments are evaluated before the new goroutine starts. `show` receives `n == 1`, even though `n` becomes `2` on the next line.
- The goroutine runs later, but its arguments are already fixed.
- The same rule applies to the receiver of a method call (see exercise 09).

</details>
