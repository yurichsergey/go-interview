# 01 — A missing key gives the zero value

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/01-missing-key-zero-value) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/01-missing-key-zero-value/main.go)

## Question

```go
m := map[string]int{"a": 1}
fmt.Println(m["a"], m["missing"], len(m))
```

What does the program print? Does reading `m["missing"]` add a key to the map?

Run it: `go run ./topics/maps/01-missing-key-zero-value`

<details markdown="1">
<summary>Answer</summary>

```text
1 0 1
```

**Explanation**

- Reading a key that is not in the map returns the zero value of the value type. For `int` that is `0`. The program does not panic.
- The read does not insert anything, so `len(m)` is still `1`.
- The same holds for any value type. For `map[string][]int` a missing key gives a `nil` slice.
- A zero value cannot tell "missing" from "stored as zero". Exercise 03 shows how to tell them apart.

</details>
