# 18 — Interface keys and NaN keys

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/18-interface-and-nan-keys) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/18-interface-and-nan-keys/main.go)

## Question

```go
m := map[any]string{}
m[1] = "int"
m["1"] = "string"
fmt.Println(len(m), m[1], m["1"])

f := map[float64]int{}
nan := math.NaN()
f[nan] = 1
f[nan] = 2
_, ok := f[nan]
fmt.Println(len(f), ok)

func() {
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	m[[]int{1, 2}] = "slice"
}()
```

Predict the three printed lines. Why does the last insert panic, even though `map[any]string` compiles?

Run it: `go run ./topics/maps/18-interface-and-nan-keys`

<details markdown="1">
<summary>Answer</summary>

```text
2 int string
2 false
recovered: runtime error: hash of unhashable type []int
```

**Explanation**

- An `any` key can hold any type, so `1` and `"1"` are different keys even though they print alike. Both are stored, and `len` is `2`.
- `NaN` is never equal to itself. Every `f[nan] = ...` adds a new entry, so there are two entries. A lookup with `nan` never finds them, so `ok` is `false`.
- The compiler accepts `map[any]string`, but the key type is checked at run time. A `[]int` inside an `any` is not hashable, so the insert panics with `hash of unhashable type []int`.
- To look up a `NaN` value you cannot use the key at all. Use `math.IsNaN` to check values before inserting them, or skip NaN keys.

</details>
