# 04 — Fan-in: merge two producers

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/04-fan-in-sorted) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/04-fan-in-sorted/main.go)

## Question

```go
func producer(start, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- start + i
		}
	}()
	return out
}

func main() {
	a := producer(0, 3)
	b := producer(10, 3)

	var got []int
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			got = append(got, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			got = append(got, v)
		}
	}
	sort.Ints(got)
	fmt.Println(got)
}
```

Predict the output. The values from `a` and `b` arrive in an unknown order. Why does the program sort them before printing?

Run it: `go run ./topics/concurrency/patterns/04-fan-in-sorted`

<details markdown="1">
<summary>Answer</summary>

```text
[0 1 2 10 11 12]
```

**Explanation**

- Fan-in reads from several channels into one loop. The `select` takes whichever is ready, so the order between `a` and `b` is not fixed.
- Sorting the result makes the output stable. Without the sort, the printed order could change from run to run, even though the set of values does not.
- A closed input is set to `nil`, so its case stops firing. The loop ends when both are `nil`, which is when both are closed.
- This is the same merge idea as exercise 20 of the select chapter, written out in full.

</details>
