# 11 — Values or pointers in a map

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/11-pointer-values) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/11-pointer-values/main.go)

## Question

```go
type Counter struct {
	N int
}

byValue := map[string]Counter{"a": {N: 1}}
byPtr := map[string]*Counter{"a": {N: 1}}

v := byValue["a"]
v.N = 50
fmt.Println("copy:", v.N)

p := byPtr["a"]
p.N = 50

shared := byPtr
shared["a"].N++

fmt.Println(byValue["a"].N, byPtr["a"].N)
```

Predict the printed lines. Which changes reach the map, and which ones stay local?

Run it: `go run ./topics/maps/11-pointer-values`

<details markdown="1">
<summary>Answer</summary>

```text
copy: 50
1 51
```

**Explanation**

- `byValue` stores `Counter` values. `v` is a copy, so `v.N = 50` changes only `v`, which is why the first line is `copy: 50`. `byValue["a"].N` is still `1`.
- `byPtr` stores `*Counter`. `p` is the same pointer the map holds, so `p.N = 50` changes the struct the map points to.
- `shared := byPtr` copies the map reference, not the entries. `shared["a"].N++` changes the struct that both names point to, so the value goes from `50` to `51`.
- Rule of thumb: store pointers when you need to update entries in place, and store values when you want each read to be an independent copy.

</details>
