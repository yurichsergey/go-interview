# 01 — A type satisfies an interface implicitly

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/01-satisfy-implicitly) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/01-satisfy-implicitly/main.go)

## Question

```go
type Animal interface {
	Sound() string
}

type Dog struct{ name string }

func (d Dog) Sound() string { return d.name + " says woof" }

type Cat struct{}

func (Cat) Sound() string { return "meow" }

func main() {
	animals := []Animal{Dog{"Rex"}, Cat{}}
	for _, a := range animals {
		fmt.Println(a.Sound())
	}

	var a Animal = Cat{}
	fmt.Printf("%T %v\n", a, a)

	_, isDog := a.(Dog)
	fmt.Println(isDog)
}
```

Predict every line the program prints. Which type is stored in the interface value `a`?

Run it: `go run ./topics/interfaces/01-satisfy-implicitly`

<details markdown="1">
<summary>Answer</summary>

```text
Rex says woof
meow
main.Cat {}
false
```

**Explanation**

- Go has no `implements` keyword. `Dog` and `Cat` satisfy `Animal` because they have a `Sound() string` method.
- An interface value stores two things: the dynamic type and the value. `%T` shows the dynamic type (`main.Cat`), and `%v` shows the value (`{}`).
- The type assertion `a.(Dog)` checks the dynamic type. Since `a` holds a `Cat`, the comma-ok form returns `false` and does not panic.

</details>
