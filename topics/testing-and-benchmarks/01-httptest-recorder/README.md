# 01 — Test a handler with httptest.NewRecorder

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/01-httptest-recorder) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/01-httptest-recorder/main.go)

## Question

```go
func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "created")
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/items", nil))
	fmt.Println(rec.Code, rec.Body.String())
}
```

Predict the output. `httptest.NewRecorder` is a `ResponseWriter` that stores what the handler writes, so a test can inspect it without a network. What does `rec.Code` hold?

Run it: `go run ./topics/testing-and-benchmarks/01-httptest-recorder`

<details markdown="1">
<summary>Answer</summary>

```text
201 created
```

**Explanation**

- `httptest.NewRecorder` records the status code and the body. Tests call the handler directly, so no server or port is needed.
- `httptest.NewRequest` builds a request for the test. The handler receives it like a real request.
- `WriteHeader(201)` sets the status, and the body is what `fmt.Fprint` wrote.
- This is the usual way to unit-test a handler in Go. A table of requests, each checked against `rec.Code` and `rec.Body`, covers most cases.

</details>
