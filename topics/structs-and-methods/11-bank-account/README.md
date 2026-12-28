# 11 — A bank account with a usable zero value

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/11-bank-account) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/11-bank-account/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/11-bank-account/structs_test.go)

## Task

In `structs.go`, implement the three methods of `Account`. The balance is in cents.

- `(a *Account) Deposit(amount int64)` — add `amount`. An amount of 0 or less does nothing.
- `(a *Account) Withdraw(amount int64) error` — take `amount` out. If the balance is too low, return `ErrInsufficientFunds` and change nothing. An amount of 0 or less does nothing and returns `nil`.
- `(a Account) Balance() int64` — return the balance.

`var a Account` must work without a constructor. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/11-bank-account
```

The tests fail until you implement the methods.

## Hints

- The zero value of `balance` is `0`, so you do not need to initialise anything.
- Deposits and withdrawals change the struct, so they need pointer receivers. `Balance` only reads it, so a value receiver is enough.
- Check the balance before you subtract, so a failed withdrawal leaves it unchanged.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The zero value of `Account` is an empty account, so no constructor is needed. A field that is not set has a sensible zero value.
- `Deposit` and `Withdraw` change the struct, so they take a pointer receiver. `Balance` only reads, so it takes a value receiver.
- `Withdraw` checks the balance before it subtracts. A failed call returns the sentinel error and leaves the balance as it was.

```go
func (a *Account) Deposit(amount int64) {
	if amount <= 0 {
		return
	}
	a.balance += amount
}

func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return nil
	}
	if amount > a.balance {
		return ErrInsufficientFunds
	}
	a.balance -= amount
	return nil
}

func (a Account) Balance() int64 {
	return a.balance
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/11-bank-account`.

</details>
