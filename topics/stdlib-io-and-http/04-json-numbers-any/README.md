# 04 — JSON numbers decode as float64 into any

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/04-json-numbers-any) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/04-json-numbers-any/main.go)

## Question

```go
func main() {
	var v map[string]any
	json.Unmarshal([]byte(`{"n": 1, "s": "x", "ok": true}`), &v)

	fmt.Printf("%T %v\n", v["n"], v["n"])
	fmt.Println(len(v))
}
```

Predict the two lines. The JSON says `1`, which looks like an integer. What type does `encoding/json` choose when the target is `any`?

Run it: `go run ./topics/stdlib-io-and-http/04-json-numbers-any`

<details markdown="1">
<summary>Answer</summary>

```text
float64 1
3
```

**Explanation**

- When the target is `any`, `encoding/json` decodes every number as a `float64`, even `1`.
- `%v` prints `1` for `1.0`, so the value looks the same as an integer. Only `%T` reveals the type.
- The map has three keys, one for each field in the JSON.
- Large integers lose precision in a `float64`, past 2^53. Decode into a typed struct with `int64`, or use `json.Decoder` with `UseNumber` to keep the exact text.

</details>
