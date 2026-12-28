# 03 — JSON tags: omitempty, "-" and unexported fields

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/03-json-omitempty) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/03-json-omitempty/main.go)

## Question

```go
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   int    `json:"-"`
	admin bool
}

func main() {
	b, _ := json.Marshal(User{Name: "ann", Age: 30, admin: true})
	fmt.Println(string(b))
}
```

Predict the output. `Email` is empty, `Age` has the tag `"-"`, and `admin` is not exported. Which fields appear in the JSON?

Run it: `go run ./topics/stdlib-io-and-http/03-json-omitempty`

<details markdown="1">
<summary>Answer</summary>

```text
{"name":"ann"}
```

**Explanation**

- `omitempty` leaves out a field whose value is empty, such as `""`, `0`, `false` or `nil`. `Email` is empty, so it is not written.
- The tag `json:"-"` removes a field from the output entirely. `Age` is set to `30`, but it does not appear.
- `json` ignores unexported fields, such as `admin`, so they are never written, whatever their tags say.
- Tags are a common source of surprises. Check the output of `json.Marshal` in a test, rather than trusting the struct definition.

</details>
