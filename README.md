# Go Interview

Practice material for Go interviews.

## Topics

- [Slices](topics/slices/): 28 exercises, from easy to hard. Each one is either "predict the output" or "implement the function". Answers are in collapsible blocks.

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
