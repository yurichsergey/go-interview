# 05 — JSON keys match field names without regard to case

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/05-json-case-insensitive) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/05-json-case-insensitive/main.go)

## Question

```go
type Config struct {
	Name string
	Port int
}

func main() {
	var c Config
	json.Unmarshal([]byte(`{"NAME":"api","port":8080,"extra":1}`), &c)
	fmt.Printf("%+v\n", c)
}
```

Predict the output. The JSON keys are `NAME` and `port`, and the struct has no tags. Are the keys matched to the fields? What happens to `extra`, which has no field?

Run it: `go run ./topics/stdlib-io-and-http/05-json-case-insensitive`

<details markdown="1">
<summary>Answer</summary>

```text
{Name:api Port:8080}
```

**Explanation**

- Without a tag, a field's JSON name is its Go name, and matching ignores case. So `NAME` fills `Name` and `port` fills `Port`.
- `extra` has no matching field, so it is skipped without an error. This is the default, so unknown fields never break decoding.
- The lenient matching is convenient, but it can hide a mistake in a key name. Add explicit tags, and check them, when the format is fixed.
- `json.Decoder` with `DisallowUnknownFields` turns skipped fields into errors, which helps when you want a strict parser.

</details>
