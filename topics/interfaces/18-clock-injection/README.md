# 18 — Inject a clock

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/18-clock-injection) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/18-clock-injection/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/18-clock-injection/interfaces_test.go)

## Task

Code that calls `time.Now()` directly is hard to test, because the result changes every time you run it. The fix is to depend on an interface. In `interfaces.go`, implement:

- `RealClock.Now() time.Time` — return the current time.
- `Greeting(c Clock) string` — use `c.Now().Hour()` to pick a greeting:
  - before 12:00: `"good morning"`
  - before 18:00: `"good afternoon"`
  - otherwise: `"good evening"`

`Greeting` must call `c.Now()` and must not call `time.Now()` itself. The test passes a fake clock.

## Run the tests

```bash
go test ./topics/interfaces/18-clock-injection
```

The tests fail until you implement the functions.

## Hints

- `time.Time` has an `Hour()` method.
- The hour is the one in the location of the time value. The fake clock uses UTC, so the test gets the hour it expects.
- `RealClock` only has to return `time.Now()`, but it must satisfy `Clock`, so it needs the method.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Greeting` depends on `Clock`, not on the clock of the machine. In production you pass `RealClock{}`. In a test you pass a fake whose time you choose.
- This is dependency injection through an interface, and it is the usual way to make time-dependent code testable in Go. The same idea works for random numbers, databases and HTTP clients.
- The `switch` has no tag, so each case is a boolean condition. The cases are checked in order, so the second one only runs when the hour is 12 or later.

```go
func (RealClock) Now() time.Time {
	return time.Now()
}

func Greeting(c Clock) string {
	hour := c.Now().Hour()
	switch {
	case hour < 12:
		return "good morning"
	case hour < 18:
		return "good afternoon"
	default:
		return "good evening"
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/18-clock-injection`.

</details>
