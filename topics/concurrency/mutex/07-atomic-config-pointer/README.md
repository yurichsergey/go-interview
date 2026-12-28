# 07 — Replace a config with an atomic pointer

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/07-atomic-config-pointer) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/07-atomic-config-pointer/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/07-atomic-config-pointer/mutex_test.go)

## Task

In `mutex.go`, implement a holder for a config that readers use without a lock. A writer replaces the whole config at once.

- `(h *ConfigHolder) Load() *Config` — return the current config, or `nil` if nothing has been stored yet.
- `(h *ConfigHolder) Replace(c *Config)` — make `c` the current config.

The zero value of `ConfigHolder` is ready to use. Store the pointer in an `atomic.Pointer[Config]`. Readers never see a config that is half old and half new, because each config is written in one step.

Do not change the signatures. The `Config` type is already defined in the stub.

## Run the tests

```bash
go test ./topics/concurrency/mutex/07-atomic-config-pointer
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- `atomic.Pointer[Config]` has `Load()` and `Store(p)`. Both are safe to call from many goroutines at once.
- `Replace` should not change the config it is given. Readers keep using old configs, so a config must never change after it is stored.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- An atomic pointer swap is one indivisible step. A reader gets either the old config or the new one, never a mix.
- Readers take no lock, so they never wait for the writer. This is copy-on-write: the writer builds a new `Config` and publishes it, and the old one stays valid for anyone still holding it.
- The rule that a stored config must not change is what makes this safe. If the writer edited the config after `Replace`, readers could see the edit half way through.

```go
type Config struct {
	Name  string
	Limit int
}

type ConfigHolder struct {
	p atomic.Pointer[Config]
}

func (h *ConfigHolder) Load() *Config {
	return h.p.Load()
}

func (h *ConfigHolder) Replace(c *Config) {
	h.p.Store(c)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/07-atomic-config-pointer`.

</details>
