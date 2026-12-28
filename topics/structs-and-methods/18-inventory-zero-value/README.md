# 18 — An inventory with a lazy map

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/18-inventory-zero-value) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/18-inventory-zero-value/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/18-inventory-zero-value/structs_test.go)

## Task

`Inventory` keeps counts in a map. In `structs.go`, implement the three methods. `var inv Inventory` must work with no constructor, so the map may still be `nil` when the first item is added.

- `(inv *Inventory) Add(name string, qty int)` — add `qty` of `name`. A `qty` of 0 or less does nothing.
- `(inv *Inventory) Remove(name string, qty int) error` — take `qty` out. If there is not enough, return `ErrNotEnough` and change nothing. A `qty` of 0 or less does nothing and returns `nil`.
- `(inv Inventory) Count(name string) int` — return how many are in stock. Unknown names give `0`.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/18-inventory-zero-value
```

The tests fail until you implement the methods.

## Hints

- Writing to a nil map panics, so create the map inside `Add` the first time it is needed.
- Reading from a nil map is safe and returns the zero value. That means `Count` and `Remove` work on an empty inventory without any setup.
- `Add` and `Remove` change the struct, so they need a pointer receiver. `Count` only reads, so a value receiver is fine.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A nil map cannot be written to, but it can be read. `Count` and the check in `Remove` read `inv.counts[name]`, and a nil map gives `0`, so they need no special case.
- `Add` creates the map on first use. This is the lazy initialisation that lets `var inv Inventory` be a working value.
- `Remove` checks the stock before it subtracts, so a failed call changes nothing.
- The methods mix receiver kinds on purpose: the methods that change the struct take a pointer, and the one that only reads takes a value.

```go
func (inv *Inventory) Add(name string, qty int) {
	if qty <= 0 {
		return
	}
	if inv.counts == nil {
		inv.counts = make(map[string]int)
	}
	inv.counts[name] += qty
}

func (inv *Inventory) Remove(name string, qty int) error {
	if qty <= 0 {
		return nil
	}
	if inv.counts[name] < qty {
		return ErrNotEnough
	}
	inv.counts[name] -= qty
	return nil
}

func (inv Inventory) Count(name string) int {
	return inv.counts[name]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/18-inventory-zero-value`.

</details>
