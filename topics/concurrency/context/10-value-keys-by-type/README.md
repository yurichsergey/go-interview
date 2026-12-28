# 10 — Context keys are compared by type

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/10-value-keys-by-type) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/10-value-keys-by-type/main.go)

## Question

```go
type key string

func main() {
	ctx := context.WithValue(context.Background(), key("user"), "ann")
	child := context.WithValue(ctx, key("role"), "admin")

	fmt.Println(child.Value(key("user")))
	fmt.Println(child.Value(key("role")))
	fmt.Println(child.Value("user"))
}
```

Predict every line the program prints. Why does the last lookup find nothing?

Run it: `go run ./topics/concurrency/context/10-value-keys-by-type`

<details markdown="1">
<summary>Answer</summary>

```text
ann
admin
<nil>
```

**Explanation**

- A context key is compared with `==` on both its type and its value. `key("user")` and the plain string `"user"` have different types, so they are different keys.
- The value set on `ctx` is visible in `child`, because values are inherited from the parent. Both lookups through `key(...)` succeed.
- The lookup with a plain `string` returns `nil`. This is why the key should be an unexported type of your own. Then no other package can build the same key by accident. Exercise 08 uses that pattern.

</details>
