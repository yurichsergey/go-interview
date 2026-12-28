# 17 — Read a query parameter in a handler

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/17-greet-handler) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/17-greet-handler/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/17-greet-handler/stdlib_test.go)

## Task

In `stdlib.go`, implement the handler `Greet(w http.ResponseWriter, r *http.Request)`:

- Read the `name` query parameter. For `/greet?name=Ann%20Lee` it is `Ann Lee`, because the query is decoded for you.
- If `name` is set, write status `200` and the body `Hello, <name>!`.
- If `name` is missing or empty, write status `400 Bad Request` with the message `name required`.

Use `fmt.Fprintf` or `w.Write` to write the greeting. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/17-greet-handler
```

The tests fail until you implement the handler.

## Hints

- `r.URL.Query()` parses the query string, and `.Get("name")` returns the first value or `""`.
- An empty result covers both a missing key and an empty value, so one check handles both.
- `http.Error` writes the status and the message together.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `r.URL.Query()` decodes the escapes, so `Ann%20Lee` becomes `Ann Lee` without any extra work.
- `Get` returns `""` for both a missing key and an empty value, so `?name=` is treated like no name at all.
- `http.Error` sets the status and writes the message, the usual way to send a plain error.

```go
func Greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/17-greet-handler`.

</details>
