# 03 — The comma-ok idiom

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/03-comma-ok) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/03-comma-ok/main.go)

## Question

```go
m := map[string]int{"zero": 0}

v1, ok1 := m["zero"]
v2, ok2 := m["none"]

fmt.Println(v1, ok1)
fmt.Println(v2, ok2)
```

Predict both lines. Why can't `v == 0` alone tell you whether a key exists?

Run it: `go run ./topics/maps/03-comma-ok`

<details markdown="1">
<summary>Answer</summary>

```text
0 true
0 false
```

**Explanation**

- A map index can return two values: the value, and a `bool` that says whether the key was present.
- `"zero"` is in the map with the value `0`, so `ok1` is `true`. `"none"` is not in the map, so `v2` is the zero value and `ok2` is `false`.
- Checking `v == 0` would wrongly treat both cases as "missing". Always use the two-value form when a zero value is a valid answer.
- Exercise 08 uses this idiom to write `Has` and `GetOrDefault`.

</details>
