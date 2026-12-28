# Go Interview

Practice material for Go interviews.

## Topics

- [Slices](topics/slices/README.md): 22 exercises, from easy to hard. Each one is either "predict the output" or "implement the function". Answers are in collapsible blocks.
- [Maps](topics/maps/README.md): 22 exercises, from easy to hard. Same format as slices. Covers nil maps, comma-ok, iteration order, struct and array keys, concurrency, and a sync.Map vs mutex comparison.
- [Interfaces](topics/interfaces/README.md): 25 exercises, from easy to hard. Covers method sets, nil interfaces, type assertions, `any`, `errors.As`, and `io` interfaces.
- [Structs and methods](topics/structs-and-methods/README.md): 20 exercises. Value and pointer receivers, embedding, struct copies, functional options.
- [Errors and defer](topics/errors-and-defer/README.md): 20 exercises. Defer order, panic and recover, wrapping with `%w`, `errors.Is`/`As`, `errors.Join`.
- [Strings, runes and bytes](topics/strings-runes-bytes/README.md): 20 exercises. UTF-8, byte vs rune, `strings.Builder`, `strconv` errors.
- [Generics](topics/generics/README.md): 20 exercises. Type inference, constraints, `comparable` and `~`, generic data structures.
- [Pointers and memory](topics/pointers-and-memory/README.md): 20 exercises. Pointers to locals, `new` vs `make`, slice aliasing, struct padding, linked lists and trees.
- [Closures and functions](topics/closures-and-functions/README.md): 20 exercises. Closure capture (including Go 1.22 loop variables), variadics, method values, `init` order, memoization.
- [Testing and benchmarks](topics/testing-and-benchmarks/README.md): 20 exercises. `httptest`, table tests, subtests, benchmarks, `AllocsPerRun`, fuzzing.
- [Standard library: I/O, JSON, time and HTTP](topics/stdlib-io-and-http/README.md): 20 exercises. `bufio`, `io`, `encoding/json`, time formats and durations, `net/url`, an HTTP client with a timeout.
- [LeetCode-style](topics/leetcode/README.md): 37 algorithm puzzles in three difficulty tiers (easy, medium, hard). Each folder is named with its LeetCode number.
- [Concurrency](topics/concurrency/README.md): nine chapters of 20 exercises each: goroutines, channels, WaitGroup and Once, context, scheduler, mutex, select and timers, patterns, and pitfalls with the memory model. All are done.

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

## Adding an exercise

Each topic is a folder of numbered exercises, `topics/<topic>/NN-kebab-name/`, with a `README.md` index that lists them by difficulty.

- **Predict the output:** a `main.go` in `package main`, and a `README.md` with a `## Question` section, the program, and a collapsible `<details markdown="1">` answer. The answer holds the exact output in a ```` ```text ```` block, then an explanation.
- **Implement:** a `README.md` (Task, Run the tests, Hints, Answer), a stub file with `//go:build !solution` and `// TODO: implement` bodies, a `_test.go` file with no build tag, and a `solution.go` with `//go:build solution`.
- The README header is `# NN — Title`, then `**Difficulty:** X · **Type:** Predict the output` or `Implement`.
- Under the header, add a `**Files:**` line with absolute `https://github.com/...` links on `main` to the folder and to the files you edit: `main.go` for a predict exercise, or the stub and `_test.go` for an implement exercise. Leave out `solution.go`. Relative links do not work on GitHub Pages: the folder link reloads the page, and a `.go` link downloads the file.
- In an index README, link each row to the exercise's `README.md` (`[Title](NN-name/README.md)`), not to the folder. A folder link opens the browser from the Markdown preview in GoLand. Pages strips the `README.md` from the published link, so the site still shows clean folder URLs.

Before you commit a new exercise:

- A predict program prints the same output on every run, and it matches the answer.
- A stub fails the tests, without hanging or panicking.
- The solution passes `go test -race -count=5 -tags solution ./topics/<topic>/...`.
- `gofmt -l` and `go vet` are clean.
- Keep Liquid tags out of Markdown. GitHub Pages runs Liquid on every page, so two opening braces in a row break the site build, even inside code. Put a space between them, as in `Point{ {1, 2} }`.
