# 02 — select with default does not wait

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/02-select-default) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/02-select-default/main.go)

## Question

```go
func main() {
	ch := make(chan int)
	select {
	case v := <-ch:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing ready")
	}
}
```

Predict the output. Nothing sends to `ch`. Does `select` wait for a value, or does it run the `default` branch?

Run it: `go run ./topics/concurrency/select-and-timers/02-select-default`

<details markdown="1">
<summary>Answer</summary>

```text
nothing ready
```

**Explanation**

- A `select` with a `default` branch never blocks. If no case can proceed right now, `default` runs.
- The receive from `ch` cannot proceed, because nothing is sending, so `default` is chosen.
- Without `default`, this program would block forever and the runtime would report a deadlock.
- Use `default` for a polling check, such as "take a value if one is waiting, otherwise carry on".

</details>
