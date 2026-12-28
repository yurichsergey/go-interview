# 10 — Pointers are equal only when they point to the same thing

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/10-pointer-equality) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/10-pointer-equality/main.go)

## Question

```go
type Point struct{ X, Y int }

func main() {
	a := Point{1, 2}
	b := Point{1, 2}
	pa, pb := &a, &b
	fmt.Println(a == b, pa == pb, *pa == *pb)

	pc := pa
	fmt.Println(pc == pa)

	p2 := &Point{1, 2}
	p3 := &Point{1, 2}
	fmt.Println(p2 == p3, *p2 == *p3)
}
```

Predict the three lines. `==` on pointers compares addresses, and `==` on structs compares fields. Which comparison looks at which?

Run it: `go run ./topics/pointers-and-memory/10-pointer-equality`

<details markdown="1">
<summary>Answer</summary>

```text
true false true
true
false true
```

**Explanation**

- `a == b` compares the fields, so it is `true`. `pa == pb` compares addresses, and `a` and `b` are different variables, so it is `false`. `*pa == *pb` compares the structs again, so it is `true`.
- `pc := pa` copies the pointer, so both point to `a`, and `pc == pa` is `true`.
- `&Point{1, 2}` creates two new values. Their fields match, but their addresses do not, so `p2 == p3` is `false`.
- Compare pointers when you care about identity, and compare the pointed-to values when you care about content.

</details>
