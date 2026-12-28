# 20 — Method shadowing and embedding

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/20-method-shadowing) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/20-method-shadowing/main.go)

## Question

```go
type Animal struct{ name string }

func (a Animal) Sound() string    { return a.name + " makes a sound" }
func (a Animal) Describe() string { return "animal " + a.name + ": " + a.Sound() }

type Dog struct{ Animal }

func (Dog) Sound() string { return "Woof" }

type Sounder interface {
	Sound() string
}

func main() {
	d := Dog{Animal{"rex"}}
	fmt.Println(d.Sound())
	fmt.Println(d.Animal.Sound())
	fmt.Println(d.Describe())

	var s Sounder = d
	fmt.Println(s.Sound())

	var a Sounder = d.Animal
	fmt.Println(a.Sound())
}
```

Predict every line the program prints. Why does `d.Describe()` not print `Woof`?

Run it: `go run ./topics/interfaces/20-method-shadowing`

<details markdown="1">
<summary>Answer</summary>

```text
Woof
rex makes a sound
animal rex: rex makes a sound
Woof
rex makes a sound
```

**Explanation**

- `Dog` defines its own `Sound`, which shadows the promoted `Animal.Sound`. `d.Sound()` and `s.Sound()` both reach `Dog.Sound`.
- `Describe` is promoted from `Animal`. Its receiver is the `Animal` inside `d`, and inside its body `a.Sound()` is a static call to `Animal.Sound`.
- Go has no virtual dispatch on embedding. An embedded type does not know about the type that embeds it, so the outer `Sound` is never called from `Animal` code.
- Embedding is composition, not inheritance. If you want `Describe` to use `Dog.Sound`, define it on `Dog`.

</details>
