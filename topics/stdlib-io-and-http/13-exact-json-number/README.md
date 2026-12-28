# 13 — Keep a JSON number exactly

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/13-exact-json-number) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/13-exact-json-number/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/13-exact-json-number/stdlib_test.go)

## Task

In `stdlib.go`, implement `ExactTotal(data []byte) (string, error)`. It reads the `total` value from a JSON object and returns it as the exact text from the input.

- `{"total": 12345678901234567890}` gives `"12345678901234567890"`. That number is larger than 2^53, so a `float64` would round it.
- `{"total": 19.90}` gives `"19.90"`, with the trailing zero kept.
- If there is no `total` key, return `""` and a `nil` error.
- If `data` is not valid JSON, return the error.

Use a `json.Decoder` with `UseNumber`, and a `json.Number` field. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/13-exact-json-number
```

The tests fail until you implement the function.

## Hints

- `json.NewDecoder(bytes.NewReader(data))` reads from a byte slice.
- Call `dec.UseNumber()` before `Decode`. Without it, numbers become `float64`.
- A struct field of type `json.Number` holds the number as a string. Return that string.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `UseNumber` tells the decoder to keep numbers as text. Without it, a number in a field of type `json.Number` still works, but a number in an `any` value becomes a `float64`.
- A `json.Number` holds the exact characters from the input, so `19.90` keeps its trailing zero.
- A missing key leaves the field empty, which gives `""` with no error, the behaviour the task asks for.

```go
func ExactTotal(data []byte) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v struct {
		Total json.Number `json:"total"`
	}
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	return v.Total.String(), nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/13-exact-json-number`.

</details>
