# 07 — Embedded structs and promoted methods

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/07-embedded-promotion) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/07-embedded-promotion/main.go)

## Question

```go
type Animal struct{ Name string }

func (a Animal) Describe() string { return "animal " + a.Name }
func (a Animal) Kind() string     { return "generic" }

type Dog struct {
	Animal
	Breed string
}

func (d Dog) Kind() string { return "dog" }

func main() {
	d := Dog{Animal{Name: "Rex"}, "lab"}
	fmt.Println(d.Name)
	fmt.Println(d.Describe())
	fmt.Println(d.Kind(), d.Animal.Kind())
}
```

Predict the output. `Dog` does not define `Name` or `Describe`. Which receiver does `Describe` get? Which `Kind` does `d.Kind()` call?

Run it: `go run ./topics/structs-and-methods/07-embedded-promotion`

<details markdown="1">
<summary>Answer</summary>

```text
Rex
animal Rex
dog generic
```

**Explanation**

- An embedded field's fields and methods are promoted to the outer struct, so `d.Name` means `d.Animal.Name`.
- `d.Describe()` runs `Animal.Describe` with the receiver `d.Animal`. The method does not know it was called through `Dog`.
- `Dog` defines its own `Kind`, which shadows the promoted one. `d.Kind()` calls `Dog.Kind`. To reach the inner method, write `d.Animal.Kind()`.
- Embedding is not inheritance. The inner method cannot call the outer one, so the outer type cannot change how the inner method behaves.

</details>
