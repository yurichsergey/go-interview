# 08 — LRU cache

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/08-lc146-lru-cache) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/08-lc146-lru-cache/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/08-lc146-lru-cache/leetcode_test.go)

## Task

A least-recently-used (LRU) cache holds a fixed number of entries. When it is full and a new key arrives, it drops the entry that was used least recently. In `leetcode.go`, implement:

- `NewLRUCache(capacity int) *LRUCache` — an empty cache that holds at most `capacity` entries.
- `(*LRUCache) Get(key int) (int, bool)` — return the value and `true` if the key is present. A successful `Get` marks the key as most recently used. If the key is missing, return `0, false`.
- `(*LRUCache) Put(key, value int)` — store the value. If the key is new and the cache is full, evict the least recently used entry first. Updating an existing key also makes it most recently used. With capacity `0`, `Put` does nothing.

Get and Put should both take constant time.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/leetcode/medium/08-lc146-lru-cache
```

The tests fail until you implement the methods.

## Hints

- A map from key to `*list.Element` gives O(1) lookup. `container/list` is a doubly linked list that gives O(1) moves and removals.
- Keep the most recently used element at the front of the list and the least recently used at the back.
- Each list element can hold a small struct with the key and the value. The key is needed to delete the map entry when the element is evicted.
- `list.MoveToFront`, `list.PushFront`, `list.Back` and `list.Remove` are the methods you need.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The map answers "is this key cached, and where is it in the list?" in O(1). The list answers "which entry is oldest?" in O(1).
- `Get` moves the element to the front. `Put` on an existing key updates it and also moves it to the front.
- When the cache is full, the oldest element is at the back. The code removes it from the list, then deletes its key from the map. Storing the key in the element is what makes that delete possible.
- A `capacity` of `0` returns early, so the list is never written to.

```go
type entry struct {
	key, value int
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		items:    make(map[int]*list.Element),
		order:    list.New(),
	}
}

func (c *LRUCache) Get(key int) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

func (c *LRUCache) Put(key, value int) {
	if c.capacity == 0 {
		return
	}
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.order.MoveToFront(el)
		return
	}
	if c.order.Len() == c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
	c.items[key] = c.order.PushFront(&entry{key: key, value: value})
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/08-lc146-lru-cache`.

</details>
