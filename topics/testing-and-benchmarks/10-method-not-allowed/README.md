# 10 — Test the method branch of a handler

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/10-method-not-allowed) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/10-method-not-allowed/main.go)

## Question

```go
func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, "got it")
		default:
			http.Error(w, "nope", http.StatusMethodNotAllowed)
		}
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	fmt.Println(rec.Code)
	fmt.Printf("%q\n", rec.Body.String())
}
```

Predict the two lines. The request is a `POST`, so which case runs? What does `http.Error` write to the body?

Run it: `go run ./topics/testing-and-benchmarks/10-method-not-allowed`

<details markdown="1">
<summary>Answer</summary>

```text
405
"nope\n"
```

**Explanation**

- The request method is `POST`, which does not match `GET`, so the `default` branch runs.
- `http.Error` sets the status to `405 Method Not Allowed` and writes its message followed by a newline.
- A table test covers each method once: a good method gives its normal response, and a bad one gives the error. Testing the bad cases is what finds missing branches.
- Real code should also set an `Allow` header on a `405`. That header is not in this example, so it is not checked here.

</details>
