# 04 — `range` gives you a copy of each element

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/04-range-copies-values) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/04-range-copies-values/main.go)

## Question

```go
type User struct {
	Name string
}

nums := []int{1, 2, 3}
for _, v := range nums {
	v *= 10
}
fmt.Println(nums)

for i := range nums {
	nums[i] *= 10
}
fmt.Println(nums)

users := []User{
	{Name: "Ann"},
	{Name: "Bob"},
}
for _, u := range users {
	u.Name = "changed"
}
fmt.Println(users)
```

Predict the three printed lines.

Run it: `go run ./topics/slices/04-range-copies-values`

<details markdown="1">
<summary>Answer</summary>

```text
[1 2 3]
[10 20 30]
[{Ann} {Bob}]
```

**Explanation**

- In `for _, v := range nums`, `v` is a **copy** of each element. Changing `v` does not change `nums`.
- To change elements, index the slice: `nums[i] *= 10`.
- The same rule applies to structs. `u` is a copy of the struct, so `u.Name = "changed"` is lost.
- Fix: `for i := range users { users[i].Name = "changed" }`, or use a slice of pointers (`[]*User`).

</details>
