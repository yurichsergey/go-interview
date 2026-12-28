# 21 — A plugin registry

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/21-plugin-registry) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/21-plugin-registry/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/21-plugin-registry/interfaces_test.go)

## Task

A registry lets code add behaviour at run time without knowing the concrete types. Each plugin is an interface value stored under its name. In `interfaces.go`, implement:

- `NewRegistry() *Registry` — return a registry that is ready to use.
- `(*Registry).Register(p Plugin) error` — store `p` under `p.Name()`. If the name is already taken, return an error and keep the old plugin.
- `(*Registry).Run(name, input string) (string, error)` — run the plugin with that name and return its result. If there is no such plugin, return an error.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/interfaces/21-plugin-registry
```

The tests fail until you implement the methods.

## Hints

- `NewRegistry` must create the map. A nil map panics when you write to it (see maps exercise 02).
- Look up a name with the comma-ok form, `p, ok := r.plugins[name]`.
- `fmt.Errorf` builds the error messages.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The registry stores `Plugin` interface values, so it works with any type that has `Name` and `Run` methods. The types can be defined anywhere, which is the reason to use an interface here.
- `NewRegistry` creates the map. Without it, `Register` would write to a nil map and panic.
- The duplicate check runs before the write, so a failed `Register` does not replace the existing plugin.

```go
func NewRegistry() *Registry {
	return &Registry{plugins: make(map[string]Plugin)}
}

func (r *Registry) Register(p Plugin) error {
	if _, ok := r.plugins[p.Name()]; ok {
		return fmt.Errorf("plugin %q already registered", p.Name())
	}
	r.plugins[p.Name()] = p
	return nil
}

func (r *Registry) Run(name, input string) (string, error) {
	p, ok := r.plugins[name]
	if !ok {
		return "", fmt.Errorf("unknown plugin %q", name)
	}
	return p.Run(input), nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/21-plugin-registry`.

</details>
