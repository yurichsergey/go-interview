# Go Interview

Practice material for Go interviews.

## Topics

- [Slices](topics/slices/): 22 exercises, from easy to hard. Each one is either "predict the output" or "implement the function". Answers are in collapsible blocks.
- [Maps](topics/maps/): 22 exercises, from easy to hard. Same format as slices. Covers nil maps, comma-ok, iteration order, struct and array keys, concurrency, and a sync.Map vs mutex comparison.
- [Interfaces](topics/interfaces/): 25 exercises, from easy to hard. Covers method sets, nil interfaces, type assertions, `any`, `errors.As`, and `io` interfaces.
- [LeetCode-style](topics/leetcode/): 13 algorithm puzzles in three difficulty tiers (easy, medium, hard). Each folder is named with its LeetCode number.
- [Concurrency](topics/concurrency/): chapters on goroutines, channels, WaitGroup, context, the scheduler and mutex. Goroutines, channels, WaitGroup and Once, and context (20 exercises each) are done; the scheduler and mutex chapters are in progress.

## Running the exercises

You need Go 1.22 or newer.

```bash
git clone <repo-url>
cd go-interview

# predict-the-output exercise
go run ./topics/slices/01-len-and-cap

# implement exercise (tests fail until you write the code)
go test ./topics/slices/06-sum-and-max
```
