# 12 — Deleting while you range

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/12-delete-during-range) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/12-delete-during-range/main.go)

## Question

```go
m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}

for k, v := range m {
	if v%2 == 1 {
		delete(m, k)
	}
}
fmt.Println(len(m), m)
```

Predict the printed line. Is it safe to delete entries inside the loop that is ranging over the map?

Run it: `go run ./topics/maps/12-delete-during-range`

<details markdown="1">
<summary>Answer</summary>

```text
2 map[b:2 d:4]
```

**Explanation**

- The keys with odd values, `a` and `c`, are removed during the loop. The keys with even values, `b` and `d`, stay.
- Deleting the current key or any other key during `range` is safe. The Go spec allows it, and a deleted entry that has not been visited yet is simply skipped.
- Deleting during `range` is the standard way to filter a map in place. You do not need a second map or a list of keys.
- Adding entries during `range` is different. Exercise 13 covers it.

</details>
