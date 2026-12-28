# 07 — time.Duration prints as a duration

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/07-duration-print) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/07-duration-print/main.go)

## Question

```go
func main() {
	d := 90 * time.Second
	fmt.Println(d, d.Minutes(), time.Duration(1500)*time.Millisecond)
}
```

Predict the three values. A `time.Duration` is an `int64` count of nanoseconds, but it has a `String` method. How does it print? What does `Minutes` return?

Run it: `go run ./topics/stdlib-io-and-http/07-duration-print`

<details markdown="1">
<summary>Answer</summary>

```text
1m30s 1.5 1.5s
```

**Explanation**

- `time.Duration` is `int64` nanoseconds, and its `String` method prints a readable form such as `1m30s`. `fmt` uses that method.
- `Minutes` returns a `float64`, so `90` seconds is `1.5` minutes.
- `time.Duration(1500) * time.Millisecond` is 1,500 milliseconds, which prints as `1.5s`.
- Multiply a constant by a unit, such as `90 * time.Second`, rather than writing the nanoseconds by hand. The unit makes the code readable.

</details>
