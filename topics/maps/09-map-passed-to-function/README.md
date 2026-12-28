# 09 — Passing a map to a function

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/09-map-passed-to-function) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/09-map-passed-to-function/main.go)

## Question

```go
func addItem(m map[string]int) {
	m["apple"] = 5
}

func replace(m map[string]int) {
	m = map[string]int{"pear": 1}
	fmt.Println("inside replace:", m)
}

func main() {
	m := map[string]int{}
	addItem(m)
	replace(m)
	fmt.Println(m)

	var nilMap map[string]int
	fmt.Println(nilMap == nil)
}
```

Predict all three lines. Which change does the caller see, and which one does it not?

Run it: `go run ./topics/maps/09-map-passed-to-function`

<details markdown="1">
<summary>Answer</summary>

```text
inside replace: map[pear:1]
map[apple:5]
true
```

**Explanation**

- A map value holds a pointer to the underlying hash table. Passing a map copies that pointer, not the table, so `addItem` writes into the same map the caller has.
- `replace` assigns a new map to its own parameter `m`. That changes only the local variable, so the caller's `m` still refers to the old, empty map.
- To make a function replace a map for the caller, return the new map or pass a pointer to the map (`*map[string]int`). This is rarely needed.
- A `nil` map cannot be written to. `addItem(nil)` would panic at `m["apple"] = 5`.

</details>
