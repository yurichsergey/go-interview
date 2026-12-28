# 22 — Evaluate an expression tree

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/22-expression-eval) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/22-expression-eval/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/22-expression-eval/interfaces_test.go)

## Task

An expression tree is a value made of nodes, and each node can be a different type. A type switch is a clean way to walk such a tree. In `interfaces.go`, implement:

- `Eval(e any) (int, error)`:
  - `Num` gives its `Value`.
  - `Add` gives the sum of `Left` and `Right`.
  - `Mul` gives the product of `Left` and `Right`.
  - Any other value, including `nil`, is an error. So is an error at any nested node.

The nodes are used as values (`Add{...}`, not `&Add{...}`). Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/22-expression-eval
```

The tests fail until you implement the function.

## Hints

- Use `switch x := e.(type)` and handle `Num`, `Add` and `Mul`. The `default` case returns the error.
- Evaluate each child by calling `Eval` again. This is recursion.
- Return the first error from a child right away. Do not keep going with a zero value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- This is the "visitor" idea written in Go with a type switch. The tree is made of `any` values, so the switch is the only place that knows the node types. Adding a node type means adding one `case`.
- `Left` and `Right` are `any`, so their types are only known at run time. A child that is not a node produces an error. A static type would catch this at compile time, but then the tree could only hold one kind of node.
- Errors are propagated from the children, so a bad node deep in the tree is found and reported.

```go
func Eval(e any) (int, error) {
	switch x := e.(type) {
	case Num:
		return x.Value, nil
	case Add:
		l, r, err := evalPair(x.Left, x.Right)
		return l + r, err
	case Mul:
		l, r, err := evalPair(x.Left, x.Right)
		return l * r, err
	default:
		return 0, fmt.Errorf("unknown expression %T", e)
	}
}
```

The reference solution also has a helper, `evalPair`, which evaluates both children and returns the first error. Your version does not need a helper, but it can help to avoid repeating the error check.

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/22-expression-eval`.

</details>
