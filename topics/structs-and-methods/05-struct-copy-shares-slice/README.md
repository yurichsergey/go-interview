# 05 — A struct copy and the slice inside it

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/05-struct-copy-shares-slice) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/05-struct-copy-shares-slice/main.go)

## Question

```go
type Team struct {
	Name    string
	Members []string
}

func main() {
	a := Team{Name: "core", Members: []string{"ann", "bob"}}
	b := a
	b.Name = "web"
	b.Members[0] = "cy"
	b.Members = append(b.Members, "dee")

	fmt.Println(a.Name, a.Members)
	fmt.Println(b.Name, b.Members)
}
```

Predict the output. Assigning `b := a` copies the struct. Does it also copy the array behind the slice? Which changes reach `a`?

Run it: `go run ./topics/structs-and-methods/05-struct-copy-shares-slice`

<details markdown="1">
<summary>Answer</summary>

```text
core [cy bob]
web [cy bob dee]
```

**Explanation**

- `b := a` copies the fields. `Name` is a string, so `b.Name` is a new value. `Members` is a slice header (pointer, length and capacity), so the copy points at the same array.
- `b.Members[0] = "cy"` writes into the shared array, so `a.Members[0]` is also `"cy"`.
- `append` on `b.Members` has no spare capacity, so Go allocates a new array for `b`. After that, `b` and `a` no longer share memory, so the later appends do not reach `a`.
- A copy of a struct is shallow. Slices, maps and pointers inside it stay shared. Exercise 19 shows how to copy the slice too.

</details>
