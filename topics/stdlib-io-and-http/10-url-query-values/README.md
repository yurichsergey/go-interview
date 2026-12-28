# 10 — A query string can repeat a key

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/10-url-query-values) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/10-url-query-values/main.go)

## Question

```go
func main() {
	u, _ := url.Parse("https://example.com/search?q=go&q=1&page=2")
	fmt.Println(u.Query().Get("q"), u.Query()["q"], u.Query().Get("page"))
	fmt.Println(u.Host, u.Path)
}
```

Predict the two lines. The key `q` appears twice. What does `Get` return for a repeated key, and what does indexing the map return?

Run it: `go run ./topics/stdlib-io-and-http/10-url-query-values`

<details markdown="1">
<summary>Answer</summary>

```text
go [go 1] 2
example.com /search
```

**Explanation**

- `url.Values` is a `map[string][]string`, because one key can have several values.
- `Get` returns only the first value, `go`. Indexing the map with `["q"]` gives the whole slice, `[go 1]`.
- `Query()` parses the query each time it is called. Store the result in a variable when you use it more than once.
- `Host` and `Path` are the parts of the URL before the `?`. The query is in `RawQuery`.

</details>
