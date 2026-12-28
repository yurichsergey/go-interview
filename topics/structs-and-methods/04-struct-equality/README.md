# 04 — Comparing structs with ==

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/04-struct-equality) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/04-struct-equality/main.go)

## Question

```go
type Version struct {
	Major, Minor int
	Tag          string
}

type Config struct {
	Name  string
	Ports [2]int
}

func main() {
	a := Version{1, 2, "rc"}
	b := Version{Major: 1, Minor: 2, Tag: "rc"}
	c := Version{1, 2, ""}
	fmt.Println(a == b, a == c)

	x := Config{"api", [2]int{80, 443}}
	y := Config{"api", [2]int{80, 443}}
	y.Ports[1] = 8443
	fmt.Println(x == y, x != y)
	fmt.Println(x.Ports == [2]int{80, 443})
}
```

Predict the output. Two structs are equal when every field is equal. Does that include arrays inside a struct?

Run it: `go run ./topics/structs-and-methods/04-struct-equality`

<details markdown="1">
<summary>Answer</summary>

```text
true false
false true
true
```

**Explanation**

- `==` compares struct values field by field. `a` and `b` set the same fields, one by position and one by name, so they are equal.
- `c` has an empty `Tag`, so it differs from `a`.
- An array is a value too. `Ports` is compared element by element, so changing `y.Ports[1]` makes `x != y`.
- A struct can be a map key only when all its fields are comparable. A field of type slice, map or function makes the struct not comparable, and `==` on it does not compile.

</details>
