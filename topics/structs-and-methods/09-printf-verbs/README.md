# 09 — How fmt prints structs

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/09-printf-verbs) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/09-printf-verbs/main.go)

## Question

```go
type Inner struct{ A int }

type Outer struct {
	Name string
	In   Inner
	Ptr  *Inner
}

func main() {
	o := Outer{Name: "x", In: Inner{A: 1}, Ptr: &Inner{A: 2}}
	fmt.Printf("%v\n", o.In)
	fmt.Printf("%+v\n", o.In)
	fmt.Printf("%#v\n", o.In)
	fmt.Printf("%v\n", Outer{Name: "y"}.Ptr == nil)
	fmt.Printf("%+v\n", Outer{Name: "y"})
}
```

Predict the five lines. Which verb shows field names? Which one shows the Go type? What does a nil pointer field print as?

Run it: `go run ./topics/structs-and-methods/09-printf-verbs`

<details markdown="1">
<summary>Answer</summary>

```text
{1}
{A:1}
main.Inner{A:1}
true
{Name:y In:{A:0} Ptr:<nil>}
```

**Explanation**

- `%v` prints the field values inside braces, with no names.
- `%+v` adds the field names. Use it when debugging.
- `%#v` prints Go syntax, including the package name and the type. It is useful for tests and logs when the type matters.
- A nil pointer prints as `<nil>`, not as an address. A non-nil pointer to a struct prints as its contents at the top level, but inside another struct it prints as an address, so avoid printing pointers in test output.

</details>
