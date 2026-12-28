# 09 — Comparing strings

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/09-fold-and-compare) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/09-fold-and-compare/main.go)

## Question

```go
func main() {
	fmt.Println(strings.EqualFold("Go", "GO"), "apple" < "banana", "Z" < "a")
	fmt.Println(strings.Compare("a", "b"), strings.ToUpper("héllo"))
}
```

Predict the two lines. How does `<` order strings? Is `"Z"` before or after `"a"`? What does `Compare` return for a smaller first argument?

Run it: `go run ./topics/strings-runes-bytes/09-fold-and-compare`

<details markdown="1">
<summary>Answer</summary>

```text
true true true
-1 HÉLLO
```

**Explanation**

- `<` compares strings byte by byte, so the order follows the bytes. `"Z"` is `90` and `"a"` is `97`, so `"Z" < "a"` is `true`. This is not the same as dictionary order that ignores case.
- `strings.EqualFold` compares with Unicode case folding, so `"Go"` and `"GO"` are equal without changing either string.
- `strings.Compare` returns `-1`, `0` or `1`. Use it when you need a three-way result, for example in a sort function.
- `strings.ToUpper` handles non-ASCII letters too, so `é` becomes `É`.

</details>
