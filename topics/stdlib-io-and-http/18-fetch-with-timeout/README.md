# 18 — An HTTP client with a timeout and a context

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/18-fetch-with-timeout) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/18-fetch-with-timeout/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/18-fetch-with-timeout/stdlib_test.go)

## Task

A network call can hang, so a client needs a timeout and a way to cancel. In `stdlib.go`, implement `FetchBody(ctx context.Context, url string) (string, error)`:

- Build the request with `http.NewRequestWithContext`, so it stops when `ctx` is cancelled.
- Use an `http.Client` with `Timeout` set to 2 seconds.
- A response with a status outside `200` to `299` is an error. Its message includes the status code, for example `status 500`.
- Otherwise return the body as a string. Return any other error as it is.
- Close the response body when the function returns.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/18-fetch-with-timeout
```

The tests start a local server with `httptest.NewServer`, and they fail until you implement the function.

## Hints

- `http.NewRequestWithContext(ctx, http.MethodGet, url, nil)` builds the request. It returns an error for a bad URL.
- `client.Do(req)` sends it. Always `defer resp.Body.Close()` once `Do` has succeeded.
- `io.ReadAll(resp.Body)` reads the body. Convert it with `string(...)`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The context and the client timeout are two different limits. The context is set by the caller, and the timeout is a safety net for every call.
- Checking the status before reading the body means an error page is never returned as if it were data.
- `defer resp.Body.Close()` releases the connection. Forgetting it leaks connections, which a long-running program eventually runs out of.
- A cancelled context makes `Do` return an error before any response arrives, which the test checks.

```go
func FetchBody(ctx context.Context, url string) (string, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/18-fetch-with-timeout`.

</details>
