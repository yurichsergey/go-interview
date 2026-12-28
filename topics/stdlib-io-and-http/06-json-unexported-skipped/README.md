# 06 — Unexported fields are never encoded

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/06-json-unexported-skipped) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/06-json-unexported-skipped/main.go)

## Question

```go
type Secret struct {
	Public  string
	private string
}

func main() {
	b, _ := json.Marshal(Secret{"a", "b"})
	fmt.Println(string(b))
}
```

Predict the output. `private` has a value, `"b"`. Does it appear in the JSON?

Run it: `go run ./topics/stdlib-io-and-http/06-json-unexported-skipped`

<details markdown="1">
<summary>Answer</summary>

```text
{"Public":"a"}
```

**Explanation**

- The `encoding/json` package can only read exported fields, which start with a capital letter. An unexported field is invisible to it.
- So `private` is dropped, even though it holds data. The output has only `Public`.
- This is a useful protection: fields that hold secrets, such as a password hash, are safe by default when the name is lowercase.
- If you need such a field in JSON, export it and give it a tag, such as `json:"-"` to hide it again.

</details>
