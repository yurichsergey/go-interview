# 11 — Reverse a string by characters

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/11-reverse-runes) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/11-reverse-runes/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/11-reverse-runes/strings_test.go)

## Task

In `strings.go`, implement `Reverse(s string) string`. It returns `s` with its characters in reverse order.

Reverse characters, not bytes. Reversing the bytes of `"héllo"` would break the `é` into two invalid bytes. The result of `Reverse("héllo")` is `"olléh"`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/11-reverse-runes
```

The tests fail until you implement the function.

## Hints

- Convert the string to `[]rune`, swap elements from both ends, and convert back to a string.
- Compare with the reverse loop from the slices topic: `for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1`.
- Do not reverse the bytes with `[]byte(s)`, because that splits multi-byte characters.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `[]rune(s)` decodes the string into characters, so each `é` or `日` is one element. Swapping those elements keeps every character whole.
- Converting back with `string(r)` encodes the runes as UTF-8 again.
- Reversing bytes would be fast but wrong for any text that is not plain ASCII. Choose the unit (byte or rune) to match what the text means.

```go
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/11-reverse-runes`.

</details>
