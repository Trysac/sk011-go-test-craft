# Race detector and flaky tests

## When -race is required

Code that imports `sync` or `sync/atomic`, or starts goroutines, should run `go test -race ./...` in the CI recipe (Makefile, task file, pipeline file or script). The race detector finds data races only on code paths the tests actually run.

## Replacing time.Sleep

| Instead of | Use |
|---|---|
| `time.Sleep(100 * time.Millisecond)` before checking | a `done` channel closed by the worker, then `<-done` |
| sleeping until N goroutines finish | `sync.WaitGroup` and `wg.Wait()` |
| waiting for a timer | an injected clock interface with a fake in tests |
| polling | `select` with a channel and a generous timeout that fails the test |

## t.Fatal in goroutines

`t.Fatal`, `t.FailNow` and `t.Skip` must run on the test goroutine. From another goroutine, send the error back:

```go
errc := make(chan error, 1)
go func() { errc <- Run() }()
if err := <-errc; err != nil {
	t.Fatal(err)
}
```

## Flaky test triage

1. Run `go test -race -count=50 -run TestName ./pkg` to reproduce.
2. Look for sleeps, shared globals, map iteration order, real time and network.
3. Fix the cause; do not add retries.
