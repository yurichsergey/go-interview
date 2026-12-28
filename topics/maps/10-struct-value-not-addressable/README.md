# 10 — You cannot change a struct field inside a map

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/10-struct-value-not-addressable) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/10-struct-value-not-addressable/main.go)

## Question

```go
type Player struct {
	Name  string
	Score int
}

players := map[string]Player{"ann": {Name: "Ann", Score: 10}}

p := players["ann"]
p.Score += 5
fmt.Println(players["ann"].Score, p.Score)

players["ann"] = p
fmt.Println(players["ann"].Score)
```

Predict both lines. Why does the obvious `players["ann"].Score += 5` not compile?

Run it: `go run ./topics/maps/10-struct-value-not-addressable`

<details markdown="1">
<summary>Answer</summary>

```text
10 15
15
```

**Explanation**

- `players["ann"]` returns a copy of the struct. `p` is another copy, so `p.Score += 5` changes only `p`. The map still holds `10`.
- Writing the copy back with `players["ann"] = p` stores the new value, so the second line prints `15`.
- `players["ann"].Score += 5` does not compile: `cannot assign to struct field players["ann"].Score in map`. Map elements are not addressable, so Go does not let you take a pointer to a field of one.
- If you change structs often, store pointers: `map[string]*Player`. Then `players["ann"].Score += 5` works, because the field is reached through the pointer. Exercise 11 covers the difference.

</details>
