# 15 — Fuzz a round trip

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/15-fuzz-rle) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/15-fuzz-rle/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/15-fuzz-rle/tests_test.go)

## Task

Run-length encoding replaces a run of one letter with its length and the letter. In `tests.go`, implement two functions:

- `RLE(s string) string` — encode `s`, which holds only the letters `a` to `z`. `"aaab"` becomes `"3a1b"`, and twelve `a`s become `"12a"`, so the count can have several digits.
- `UnRLE(s string) (string, error)` — decode the output of `RLE`. If a count is missing, or the input ends in the middle of a pair, return `ErrMalformed`.

The test file has a table test, and a fuzz test named `FuzzRLE`. A plain `go test` runs only the seed values in the fuzz test. A fuzz test with `go test -fuzz FuzzRLE` searches for inputs that break the round trip. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/15-fuzz-rle
```

The tests fail until you implement the functions. To search for a failing input after your code passes, run `go test -fuzz FuzzRLE -fuzztime 10s ./topics/testing-and-benchmarks/15-fuzz-rle`.

## Hints

- `RLE` walks the string. For each run, count the matching bytes, then write the count and the byte.
- `strconv.Itoa` turns a count into digits.
- `UnRLE` reads digits into a count, and when a letter arrives, writes that letter `count` times. A letter with no count before it is malformed.
- Repeating a letter: `strings.Repeat(string(c), count)`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `RLE` finds the end of each run with an inner loop, then writes the count and the letter. Counts above 9 just produce more digits.
- `UnRLE` builds the count one digit at a time, so `12a` gives the count `12`. A letter with no digits in front of it is an error, and so is a count at the end of the input.
- The fuzz test checks the round trip: encode then decode must give the original. A fuzzer tries many inputs, so it finds edge cases such as a long run or an empty string.
- Fuzzing is good at finding the inputs that a hand-written table misses. Keep the fuzz seeds that found a bug in the table too, so the bug stays fixed.

```go
func RLE(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		sb.WriteString(strconv.Itoa(j - i))
		sb.WriteByte(s[i])
		i = j
	}
	return sb.String()
}

func UnRLE(s string) (string, error) {
	var sb strings.Builder
	count := 0
	hasCount := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			count = count*10 + int(c-'0')
			hasCount = true
			continue
		}
		if !hasCount {
			return "", ErrMalformed
		}
		sb.WriteString(strings.Repeat(string(c), count))
		count = 0
		hasCount = false
	}
	if hasCount {
		return "", ErrMalformed
	}
	return sb.String(), nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/15-fuzz-rle`.

</details>
