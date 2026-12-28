# 16 — Parse key=value lines

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/16-parse-kv) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/16-parse-kv/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/16-parse-kv/strings_test.go)

## Task

Config files often hold lines like `name = Ann`. In `strings.go`, implement `ParseKV(line string) (key, value string, ok bool)`:

- Split `line` at the first `=`. The part after it may contain more `=` signs, so `"a=b=c"` gives the key `a` and the value `b=c`.
- Trim the spaces from both the key and the value.
- If there is no `=`, or the key is empty after trimming, return `"", "", false`.
- Otherwise return the key, the value and `true`. An empty value is allowed, so `"k="` gives `"k"`, `""`, `true`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/16-parse-kv
```

The tests fail until you implement the function.

## Hints

- `strings.Cut(s, sep)` splits at the first `sep` and reports whether it was found. It is the right tool here.
- `strings.TrimSpace` removes spaces from both ends of a string.
- Check `found` and the trimmed key before you return a success.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `strings.Cut` splits once, at the first separator. Using it instead of `strings.Split` keeps any later `=` in the value.
- The key and value are trimmed separately, so spaces on either side of the `=` disappear.
- An empty key is treated as an error, because `= x` has nothing to name.

```go
func ParseKV(line string) (key, value string, ok bool) {
	before, after, found := strings.Cut(line, "=")
	key = strings.TrimSpace(before)
	value = strings.TrimSpace(after)
	if !found || key == "" {
		return "", "", false
	}
	return key, value, true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/16-parse-kv`.

</details>
