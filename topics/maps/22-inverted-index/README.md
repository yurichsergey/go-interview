# 22 — An inverted index

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/22-inverted-index) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/22-inverted-index/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/22-inverted-index/maps_test.go)

## Task

A search engine stores, for each word, the documents that contain it. This is an inverted index. In `maps.go`, implement:

- `NewIndex() *Index` — an empty index.
- `(*Index) Add(docID int, text string)` — index the words in `text` under `docID`. Split on spaces and ignore case.
- `(*Index) Search(query string) []int` — the ids of the documents that contain **every** word in `query`, in ascending order. Ignore case. Return `nil` if nothing matches or the query has no words.

Store the data in a field named `postings`, a `map[string]map[int]struct{}` from word to the set of document ids. Using a set for the inner value means adding the same word twice in one document does not create a duplicate.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/22-inverted-index
```

The tests fail until you implement the methods.

## Hints

- `strings.ToLower` and `strings.Fields` handle case and splitting.
- In `Add`, create the inner set the first time a word appears (see exercise 14 for the same "create on first use" idea).
- In `Search`, start from the documents for the first word, then keep only the ids that are in the set for every other word. A missing word gives a `nil` map, and reading a `nil` map is safe.
- `sort.Ints` sorts the result. Map iteration order is random.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Add` lowercases the text, splits it into words, and adds `docID` to each word's set. Writing the same id twice to a set is harmless.
- `Search` is an intersection. It starts from the documents for the first word and removes any that lack another word. The inner lookup `x.postings[w][id]` is safe even when `w` is missing, because the result is a `nil` map.
- The result is built in map order, so `sort.Ints` makes it ascending.
- A query with no words returns early with `nil`, and so does an empty result, because `result` is only allocated by `append`.

```go
type Index struct {
	postings map[string]map[int]struct{}
}

func NewIndex() *Index {
	return &Index{postings: make(map[string]map[int]struct{})}
}

func (x *Index) Add(docID int, text string) {
	for _, w := range strings.Fields(strings.ToLower(text)) {
		ids, ok := x.postings[w]
		if !ok {
			ids = make(map[int]struct{})
			x.postings[w] = ids
		}
		ids[docID] = struct{}{}
	}
}

func (x *Index) Search(query string) []int {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil
	}

	var result []int
	for id := range x.postings[words[0]] {
		all := true
		for _, w := range words[1:] {
			if _, ok := x.postings[w][id]; !ok {
				all = false
				break
			}
		}
		if all {
			result = append(result, id)
		}
	}
	sort.Ints(result)
	return result
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/22-inverted-index`.

</details>
