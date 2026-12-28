# 20 — Write a table test for a parser

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/20-slugify) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/20-slugify/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/20-slugify/tests_test.go)

## Task

In `tests.go`, implement `Slugify(title string) string`, which turns a title into a URL slug:

- ASCII letters become lowercase, and ASCII digits stay as they are.
- Every run of other characters becomes a single `-`.
- No `-` appears at the start or the end.

For example, `"Hello, World! 2024"` becomes `"hello-world-2024"`. A non-ASCII letter counts as "other", so `"café au lait"` becomes `"caf-au-lait"`.

The test has eight named cases. Read them: they are the list of inputs that a good test should cover. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/20-slugify
```

The tests fail until you implement the function.

## Hints

- Loop over the bytes. `c >= 'A' && c <= 'Z'` finds uppercase letters, and adding `'a' - 'A'` lowercases one.
- Track whether the last character written was a dash. Write a dash only when it is not already one, and only when something has been written.
- At the end, remove one trailing `-` if there is one. `strings.TrimSuffix` does that.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Working on bytes is safe here, because only ASCII characters are kept. Every byte of a non-ASCII character is treated as a separator, which is what the test expects for `é`.
- The `dash` flag stops a run of separators from producing more than one dash.
- The `sb.Len() > 0` check stops a leading dash. The trailing one is removed at the end, so the output never begins or ends with `-`.
- A table test with names for each row documents the rules as well as checking them. Read the case names as a specification.

```go
func Slugify(title string) string {
	var sb strings.Builder
	dash := false
	for i := 0; i < len(title); i++ {
		c := title[i]
		switch {
		case c >= 'A' && c <= 'Z':
			sb.WriteByte(c + ('a' - 'A'))
			dash = false
		case (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			sb.WriteByte(c)
			dash = false
		default:
			if !dash && sb.Len() > 0 {
				sb.WriteByte('-')
			}
			dash = true
		}
	}
	return strings.TrimSuffix(sb.String(), "-")
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/20-slugify`.

</details>
