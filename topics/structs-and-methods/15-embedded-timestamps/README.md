# 15 — Embedding a struct to share its methods

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/15-embedded-timestamps) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/15-embedded-timestamps/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/15-embedded-timestamps/structs_test.go)

## Task

`Post` embeds `Timestamps`, so `Post` gets the fields `CreatedAt` and `UpdatedAt` and the method `Touch` from `Timestamps`. In `structs.go`, implement:

- `(t *Timestamps) Touch(now int64)` — set `UpdatedAt` to `now`.
- `(p Post) Age(now int64) int64` — return `now - CreatedAt`, the number of seconds since the post was created.

Do not change the names or signatures, and do not add fields to `Post`.

## Run the tests

```bash
go test ./topics/structs-and-methods/15-embedded-timestamps
```

The tests fail until you implement the methods.

## Hints

- Inside a method of `Post`, you can write `p.CreatedAt` for `p.Timestamps.CreatedAt`. Promotion works the same way for fields.
- `Touch` changes `Timestamps`, so it needs a pointer receiver. A caller who has a `Post` value can still call it, because the address is taken for them.
- `Age` only reads the post, so a value receiver is enough.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Embedding gives `Post` the fields and methods of `Timestamps` without writing forwarding code. Any type that embeds `Timestamps` gets the same timestamp behaviour.
- `Touch` is promoted with its pointer receiver. `p.Touch(150)` works on an addressable `Post`, because Go passes `&p.Timestamps`.
- `Age` reads `CreatedAt` through the promoted field, so it is correct even though `Post` does not declare that field itself.

```go
func (t *Timestamps) Touch(now int64) {
	t.UpdatedAt = now
}

func (p Post) Age(now int64) int64 {
	return now - p.CreatedAt
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/15-embedded-timestamps`.

</details>
