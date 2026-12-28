# 04 — `delete` and `len`

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/04-delete-and-len) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/04-delete-and-len/main.go)

## Question

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

delete(m, "b")
delete(m, "zzz")
m["a"] = 10
fmt.Println(len(m), m)

delete(m, "c")
delete(m, "a")
fmt.Println(len(m), m)
```

Predict both lines. What happens when you `delete` a key that is not there?

Run it: `go run ./topics/maps/04-delete-and-len`

<details markdown="1">
<summary>Answer</summary>

```text
2 map[a:10 c:3]
0 map[]
```

**Explanation**

- `delete(m, key)` removes the key and its value. If the key is not in the map, nothing happens and there is no panic.
- Assigning to an existing key replaces its value and does not change `len`.
- `fmt.Println` prints a map with its keys in sorted order, so the output is always `map[a:10 c:3]` and not in insertion order.
- After every key is deleted, `len` is `0` and the map prints as `map[]`. The map is still usable, so you can insert again.

</details>
