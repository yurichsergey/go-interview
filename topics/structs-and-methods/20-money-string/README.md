# 20 — A money type with a String method

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/20-money-string) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/20-money-string/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/20-money-string/structs_test.go)

## Task

Money is stored as a whole number of cents, so `Cents` is an `int64` type. In `structs.go`, implement `(c Cents) String() string` so that it formats the amount in dollars and cents:

- `105` gives `$1.05`.
- `5` gives `$0.05`, so the cents always have two digits.
- `123456` gives `$1234.56`.
- `0` gives `$0.00`.
- `-250` gives `-$2.50`, with the minus sign before the dollar sign.

Because the method is called `String`, `fmt.Println` and `%v` use it automatically.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/structs-and-methods/20-money-string
```

The tests fail until you implement the method.

## Hints

- Handle the sign first. If the value is negative, remember the minus and work with the absolute value.
- Dollars are `v / 100` and cents are `v % 100`.
- `fmt.Sprintf("%02d", n)` pads a number to two digits, which gives the leading zero for `5` cents.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `String` is an ordinary method, but fmt recognises it through the `fmt.Stringer` interface. Any type with a `String() string` method prints through it.
- Working on the absolute value keeps the arithmetic simple. Then the sign is added once, at the front.
- `%02d` pads the cents to two digits, so `5` cents becomes `05`.
- Integer division and modulo split the amount exactly, so there is no rounding error. This is why money uses cents, not floats.

```go
func (c Cents) String() string {
	sign := ""
	v := int64(c)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s$%d.%02d", sign, v/100, v%100)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/20-money-string`.

</details>
