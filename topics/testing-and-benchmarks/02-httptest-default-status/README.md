# 02 — The status and type a handler gets by default

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/02-httptest-default-status) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/02-httptest-default-status/main.go)

## Question

```go
func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello")
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"))
}
```

Predict the output. The handler never calls `WriteHeader`, and it never sets `Content-Type`. What status and content type does the response have?

Run it: `go run ./topics/testing-and-benchmarks/02-httptest-default-status`

<details markdown="1">
<summary>Answer</summary>

```text
200 text/plain; charset=utf-8
```

**Explanation**

- If a handler writes a body without calling `WriteHeader`, the response status is `200 OK`.
- The first write sets `Content-Type` by sniffing the bytes. Plain text with no markup becomes `text/plain; charset=utf-8`.
- Tests that check headers should check what the handler sets on purpose, and leave the sniffed values alone unless they matter.
- Calling `WriteHeader` after the body has been written has no effect on the status, so set the status first.

</details>
