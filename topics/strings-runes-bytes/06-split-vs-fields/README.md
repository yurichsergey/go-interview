# 06 — Split keeps empty pieces, Fields does not

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/06-split-vs-fields) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/06-split-vs-fields/main.go)

## Question

```go
func main() {
	fmt.Printf("%q\n", strings.Split("a,,b", ","))
	fmt.Printf("%q\n", strings.Fields("  a  b \n c "))
	fmt.Printf("%q\n", strings.Split("", ","))
	fmt.Println(len(strings.Split("", ",")), len(strings.Fields("")))
}
```

Predict the four lines. Which function keeps the empty piece between the two commas? What does `Split` return for an empty string?

Run it: `go run ./topics/strings-runes-bytes/06-split-vs-fields`

<details markdown="1">
<summary>Answer</summary>

```text
["a" "" "b"]
["a" "b" "c"]
[""]
1 0
```

**Explanation**

- `strings.Split` cuts at every separator, so two commas next to each other give an empty piece between them.
- `strings.Fields` splits on runs of white space (spaces, tabs, newlines) and drops empty pieces, so the extra spaces and the newline disappear.
- `Split` on an empty string returns one empty piece, `[""]`. `Fields` on an empty string returns no pieces at all.
- Choose `Split` when the separator is significant (such as CSV), and `Fields` when you want words.

</details>
