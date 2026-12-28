# 13 — Adding to a map while you range

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/13-insert-during-range) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/13-insert-during-range/main.go)

## Question

```go
m := map[string]int{"a": 1, "b": 2}

for k := range m {
	if k == "a" {
		m["z"] = 99
	}
}
fmt.Println(len(m), m["z"])
```

Predict the printed line. Will the loop visit the new key `"z"`?

Run it: `go run ./topics/maps/13-insert-during-range`

<details markdown="1">
<summary>Answer</summary>

```text
3 99
```

**Explanation**

- The new key `"z"` is inserted once, when `k == "a"`. After the loop, the map has three entries, so `len(m)` is `3` and `m["z"]` is `99`. These results are the same in every run.
- Whether the loop visits `"z"` is not defined by the spec. It may be visited or skipped, and the choice can change between runs. The body only acts on `"a"`, so the output does not depend on that choice.
- If the loop body could insert a new key that triggers more inserts, the number of iterations would be unpredictable. Collect the new keys and insert them after the loop instead.

</details>
