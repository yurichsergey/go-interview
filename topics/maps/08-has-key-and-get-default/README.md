# 08 — Has key and get with a default

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/08-has-key-and-get-default) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/08-has-key-and-get-default/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/08-has-key-and-get-default/maps_test.go)

## Task

In `maps.go`, implement:

- `Has(m map[string]int, key string) bool` — `true` if `key` is in `m`. A key whose value is `0` still counts.
- `GetOrDefault(m map[string]int, key string, def int) int` — the value for `key`, or `def` if `key` is not in `m`. A key whose value is `0` returns `0`, not `def`.

Both functions must work on a `nil` map.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/08-has-key-and-get-default
```

The tests fail until you implement the functions.

## Hints

- The comma-ok form (`v, ok := m[key]`) tells you whether the key exists (see exercise 03).
- Reading from a `nil` map is safe, so you do not need a special case for it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Both functions depend on the second value from a map index. `ok` is `true` only when the key is present, whatever its value is.
- Checking `v != 0` instead of `ok` would wrongly treat a stored `0` as missing.
- A `nil` map has no keys, so both functions return the "missing" result without any special case.

```go
func Has(m map[string]int, key string) bool {
	_, ok := m[key]
	return ok
}

func GetOrDefault(m map[string]int, key string, def int) int {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/08-has-key-and-get-default`.

</details>
