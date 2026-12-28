# 20 — A generic memoizer

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/20-memoize) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/20-memoize/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/20-memoize/generics_test.go)

## Task

Memoization saves results so that a slow function runs once per input. In `generics.go`, implement `Memoize[K comparable, V any](f func(K) V) func(K) V`:

- Return a new function with the same signature as `f`.
- The first call with a key calls `f` and stores the result.
- A later call with the same key returns the stored result and does not call `f`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/20-memoize
```

The tests fail until you implement the function. The tests count how often `f` runs, so a function that never caches will fail them.

## Hints

- The returned function captures a `map[K]V` cache. Create the map in `Memoize`, outside the returned function, so all calls share it.
- Use the two-value form to check for a cached result: `if v, ok := cache[k]; ok`.
- `K` must be `comparable` because it is a map key.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The map is created once, when `Memoize` runs. Each call of the returned function then reads or writes the same map, because the closure captures it.
- The `ok` check is needed because the zero value of `V` could be a valid result. A stored `0` must still be returned without calling `f` again.
- `K comparable` is needed for the map key, and `V any` holds whatever `f` returns. This is one of the most useful generic functions to know.

```go
func Memoize[K comparable, V any](f func(K) V) func(K) V {
	cache := make(map[K]V)
	return func(k K) V {
		if v, ok := cache[k]; ok {
			return v
		}
		v := f(k)
		cache[k] = v
		return v
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/20-memoize`.

</details>
