# 17 — Test an HTTP handler with a table of methods

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/17-health-handler) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/17-health-handler/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/17-health-handler/tests_test.go)

## Task

In `tests.go`, implement the handler `Health(w http.ResponseWriter, r *http.Request)`:

- A `GET` request gets status `200` and the body `ok`.
- Any other method gets status `405 Method Not Allowed`, with an `Allow` header set to `GET`.

The test file calls the handler with `httptest.NewRecorder` and `httptest.NewRequest`, and runs one subtest per method. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/17-health-handler
```

The tests fail until you implement the handler.

## Hints

- Check `r.Method` first. For the error case, set the `Allow` header before you write the status.
- `http.Error` writes the status and a message. Setting a header after the status is written has no effect.
- For `200`, `w.WriteHeader(http.StatusOK)` and then a write of `"ok"` is enough.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The method check comes first, so a non-`GET` request never reaches the normal path.
- The `Allow` header is set before `http.Error`, because `http.Error` writes the status. Headers set after that are ignored.
- The subtest per method uses the method name as its label, so a failure names the method that broke.

```go
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/17-health-handler`.

</details>
