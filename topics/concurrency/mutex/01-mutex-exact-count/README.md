# 01 — Many goroutines, one mutex

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/01-mutex-exact-count) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/01-mutex-exact-count/main.go)

## Question

```go
func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	counter := 0

	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
```

Predict the output. Ten goroutines each add 1 to `counter` a thousand times. What would change if the `Lock` and `Unlock` calls were removed?

Run it: `go run ./topics/concurrency/mutex/01-mutex-exact-count`

<details markdown="1">
<summary>Answer</summary>

```text
10000
```

**Explanation**

- `counter++` is not one step. It reads the value, adds 1, and writes it back. Two goroutines can read the same value, and then one increment is lost.
- The mutex makes each read-add-write happen while no other goroutine is inside the same critical section. So no increment is lost, and the total is always exact.
- Without the lock, the same program can print less than 10000, and it changes from run to run. `go run -race` reports the data race.
- The WaitGroup makes sure `main` reads `counter` only after every goroutine has finished.

</details>
