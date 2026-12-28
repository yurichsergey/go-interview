# 05 — Map iteration order

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/05-iteration-order) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/05-iteration-order/main.go)

## Question

```go
m := map[string]int{"b": 2, "a": 1, "c": 3}
fmt.Println(m)

keys := []string{}
for k := range m {
	keys = append(keys, k)
}
fmt.Println(len(keys))
```

Predict both lines. Does `fmt.Println(m)` show the keys in the order they were inserted? What order does `range` use?

Run it: `go run ./topics/maps/05-iteration-order`

<details markdown="1">
<summary>Answer</summary>

```text
map[a:1 b:2 c:3]
3
```

**Explanation**

- `fmt` prints maps with the keys sorted, so the first line is always `map[a:1 b:2 c:3]`. This is only a printing feature.
- `range` over a map has no defined order. The Go runtime randomises the starting point, so the loop can visit `a`, `b` and `c` in any order, and the order can change between runs.
- Code that needs a stable order must collect the keys and sort them: `sort.Strings(keys)`. Exercise 07 asks you to write this.
- The `len(keys)` line is `3` in every run, because the loop visits every key exactly once.

</details>
