# 01 — Anagram groups

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/01-lc49-anagram-groups) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/01-lc49-anagram-groups/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/01-lc49-anagram-groups/leetcode_test.go)

## Task

Two words are anagrams when they have the same letters in a different order. In `leetcode.go`, implement:

- `GroupAnagrams(words []string) [][]string` — group the anagrams together. Each group keeps the input order of its words. The groups appear in the order of their first word. For no words, return an empty slice that is not `nil`.

Do not change the function signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/01-lc49-anagram-groups
```

The tests fail until you implement the function.

## Hints

- Give every word a key that is the same for all of its anagrams. Sorting the letters of a word works well: `eat`, `tea` and `ate` all become `aet`.
- Keep a map from key to the position of its group in the result slice, so you can find an existing group in one lookup.
- `[]rune(w)` splits a word into characters, so non-ASCII letters sort correctly.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The sorted letters are the key. Two words get the same key exactly when they are anagrams.
- The map stores the index of each group in `groups`, not a slice of words. Groups are created in the order their first word appears, so the result order matches the spec.
- `sort.Slice` sorts the runes of each word. Converting back with `string(letters)` gives the key.
- `groups` starts as `[][]string{}`, so an empty input returns an empty, non-nil slice.

```go
func GroupAnagrams(words []string) [][]string {
	groups := [][]string{}
	index := make(map[string]int)
	for _, w := range words {
		letters := []rune(w)
		sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
		key := string(letters)

		if i, ok := index[key]; ok {
			groups[i] = append(groups[i], w)
			continue
		}
		index[key] = len(groups)
		groups = append(groups, []string{w})
	}
	return groups
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/01-lc49-anagram-groups`.

</details>
