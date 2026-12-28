# 18 — Transfer without deadlock

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/18-transfer-lock-order) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/18-transfer-lock-order/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/18-transfer-lock-order/mutex_test.go)

## Task

In `mutex.go`, implement bank accounts where each account has its own lock, and a transfer locks both accounts.

- `NewAccount(id, balance int) *Account` — return an account with a unique `id` and a starting balance.
- `(a *Account) Balance() int` — return the balance, under the account's lock.
- `Transfer(from, to *Account, amount int) bool` — move `amount` from `from` to `to`, and return `true`. If `from` does not have enough money, change nothing and return `false`.

`from` and `to` are different accounts. Transfers in opposite directions can run at the same time, so lock the two accounts in a fixed order: the one with the lower `id` first. If both transfers took the locks in the order `from`, `to`, two goroutines could each hold one lock and wait for the other.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/18-transfer-lock-order
```

The tests fail until you implement the functions. Check your code with the race detector too: `go test -race`.

## Hints

- The `Account` struct already has `id`, `mu`, and `balance` fields. You can add to it, but do not change the constructor's signature.
- Pick the lock order with `if to.id < from.id`, then lock both accounts with `defer` unlocks.
- Check the balance after you hold both locks.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Every transfer takes the lower-numbered account first. Two transfers that touch the same pair of accounts always take the locks in the same order, so one waits for the other, and neither can hold a lock the other needs in a cycle.
- The balance check happens after both locks are taken. Checking it earlier would let another transfer change the balance in between.
- The test runs transfers in both directions at once. With the wrong order (`from` first), the test can hang. The timeout in the test turns that hang into a failure.
- Any consistent order works. Ordering by id is common because it is simple, and it needs no shared state.

```go
type Account struct {
	id      int
	mu      sync.Mutex
	balance int
}

func NewAccount(id, balance int) *Account {
	return &Account{id: id, balance: balance}
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func Transfer(from, to *Account, amount int) bool {
	first, second := from, to
	if to.id < from.id {
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return false
	}
	from.balance -= amount
	to.balance += amount
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/18-transfer-lock-order`.

</details>
