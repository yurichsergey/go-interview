# 04 — Setting a request header in a test

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/04-httptest-request-header) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/04-httptest-request-header/main.go)

## Question

```go
func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello %s", r.Header.Get("X-Name"))
	}

	req := httptest.NewRequest(http.MethodGet, "/greet", nil)
	req.Header.Set("X-Name", "ann")

	rec := httptest.NewRecorder()
	h(rec, req)
	fmt.Println(rec.Body.String())
}
```

Predict the output. The test builds the request before the handler runs, so the handler sees whatever the test put in. What does `Header.Get` return?

Run it: `go run ./topics/testing-and-benchmarks/04-httptest-request-header`

<details markdown="1">
<summary>Answer</summary>

```text
hello ann
```

**Explanation**

- `httptest.NewRequest` returns an ordinary `*http.Request`, so its headers can be set before the handler is called.
- The handler reads `X-Name` from the request, which is `ann`, and writes it into the body.
- Tests use this to cover the inputs a handler reads: headers, query strings, cookies and the body. Change one input per test case, so a failure points at the cause.

</details>
