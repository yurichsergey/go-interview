# 08 — Course schedule

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/08-lc207-course-schedule) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/08-lc207-course-schedule/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/08-lc207-course-schedule/leetcode_test.go)

## Task

In `leetcode.go`, implement `CanFinish(numCourses int, prerequisites [][2]int) bool`. Courses are numbered `0` to `numCourses-1`. The pair `[a, b]` means course `b` must be taken before course `a`. Return `true` when every course can be taken, which means the prerequisites have no cycle.

- `CanFinish(2, [[1 0]])` is `true`: take `0`, then `1`.
- `CanFinish(2, [[1 0] [0 1]])` is `false`: each needs the other.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/08-lc207-course-schedule
```

The tests fail until you implement the function.

## Hints

- This is a graph problem: each pair is an edge from `b` to `a`.
- Count how many prerequisites each course has. Start with the courses that have none.
- Taking a course removes an edge from each course that depends on it. A course whose count reaches `0` is ready.
- If you can take every course this way, there is no cycle.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The method is Kahn's topological sort. It repeatedly takes a course whose prerequisites are all done.
- A cycle means some courses can never reach zero prerequisites, so they are never taken and the count falls short.
- Each edge is processed once, so the time is O(courses + prerequisites).

```go
func CanFinish(numCourses int, prerequisites [][2]int) bool {
	indegree := make([]int, numCourses)
	next := make([][]int, numCourses)
	for _, p := range prerequisites {
		a, b := p[0], p[1]
		next[b] = append(next[b], a)
		indegree[a]++
	}

	var ready []int
	for c := range numCourses {
		if indegree[c] == 0 {
			ready = append(ready, c)
		}
	}

	taken := 0
	for len(ready) > 0 {
		c := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		taken++
		for _, a := range next[c] {
			indegree[a]--
			if indegree[a] == 0 {
				ready = append(ready, a)
			}
		}
	}
	return taken == numCourses
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/08-lc207-course-schedule`.

</details>
