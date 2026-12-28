# 05 — A real HTTP server for a test

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/05-httptest-server) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/05-httptest-server/main.go)

## Question

```go
func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "pong")
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(body))
}
```

Predict the output. `httptest.NewServer` starts a real server on a free local port. Does the client need to know the port?

Run it: `go run ./topics/testing-and-benchmarks/05-httptest-server`

<details markdown="1">
<summary>Answer</summary>

```text
200 pong
```

**Explanation**

- `httptest.NewServer` listens on a free port on `127.0.0.1` and stores its address in `srv.URL`. The test uses that URL, so it never needs a fixed port.
- `http.Get` goes through the full HTTP stack, including the client, so this tests more than the handler alone.
- `srv.Close` stops the server. A `defer` closes it even when the test fails early.
- Use the recorder for fast handler tests, and the server when you need the real client or transport behaviour.

</details>
