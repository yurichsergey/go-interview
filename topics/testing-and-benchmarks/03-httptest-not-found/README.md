# 03 — The body of http.NotFound

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/03-httptest-not-found) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/03-httptest-not-found/main.go)

## Question

```go
func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	fmt.Println(rec.Code)
	fmt.Printf("%q\n", rec.Body.String())
}
```

Predict the two lines. What status does `http.NotFound` send, and what exactly is in the body? Pay attention to the newline at the end.

Run it: `go run ./topics/testing-and-benchmarks/03-httptest-not-found`

<details markdown="1">
<summary>Answer</summary>

```text
404
"404 page not found\n"
```

**Explanation**

- `http.NotFound` sends status `404` and the text `404 page not found` followed by a newline.
- The `%q` verb quotes the string and shows the `\n`, so the newline is visible. Without it, the trailing newline would be easy to miss in a comparison.
- Tests that compare bodies must include the exact newline, or they fail on a text that looks the same.
- To check a body safely, compare the full string, or use `strings.TrimSpace` on both sides when the newline does not matter.

</details>
