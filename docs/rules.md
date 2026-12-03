# Rules

Fixtures: `testdata/rNN/pos` fires the rule, `testdata/rNN/neg` does not.

## SK011-R01 sequential cases without a table (warn)

Detects three or more top-level statements in one test that check the same function (an `if` that calls it and reports with `t.Error*`/`t.Fatal*`, or an assignment followed by such an `if`), in a test with no top-level `range` loop.
Why: copied cases drift apart, and adding a case means copying more code.

```go
if Add(1, 2) != 3 { t.Error("1+2") }   // fires: three of these
if Add(2, 2) != 4 { t.Error("2+2") }
if Add(0, 0) != 0 { t.Error("0+0") }
```

Does not fire: the same cases in a `[]struct{name string; ...}` with `t.Run`. Fix: move the cases into a table.

## SK011-R02 table without t.Run or case names (warn)

Detects a `range` over a slice or map literal of structs (or a variable holding one) whose body never calls `t.Run`, or whose struct has no `name`, `desc`, `description`, `title`, `scenario` or `case` field. Map tables count as named.
Why: a failure in case 7 of 20 should say which case.

Fires: `for _, tc := range tests { if got := Add(tc.a, tc.b); ... }`. Does not fire: `t.Run(tc.name, func(t *testing.T) {...})` with a `name` field. Fix: add the field and the subtest.

## SK011-R03 loop variable captured by a parallel subtest before Go 1.22 (error)

Detects, when the nearest `go.mod` says `go 1.21` or older, a `t.Run` closure that calls `t.Parallel()` and uses the loop variable without a previous `tc := tc`.
Why: before Go 1.22 all iterations share one variable, so every parallel subtest sees the last case.

Fires with `go 1.21`; the same file with `go 1.22` does not. Fix: rebind (`tc := tc`) or raise the `go` directive.

## SK011-R04 helper without t.Helper (warn)

Detects a function in a `_test.go` file, not named `Test*`, `Benchmark*`, `Fuzz*` or `Example*`, with a `*testing.T`, `*testing.B`, `*testing.F` or `testing.TB` parameter, that never calls `Helper()`.
Why: without it, failures point at the helper line instead of the caller.

Fires: `func assertEqual(t *testing.T, got, want int) { if got != want { t.Errorf(...) } }`. Does not fire: the same with `t.Helper()` first. Fix: call `t.Helper()`.

## SK011-R05 time.Sleep in a test (warn)

Detects any `time.Sleep` call in a `_test.go` file.
Why: sleeps make tests slow on fast machines and flaky on slow ones.

Fires: `time.Sleep(100 * time.Millisecond)` before checking a worker. Does not fire: `<-w.Done()`. Fix: wait on a channel, a `sync.WaitGroup` or a fake clock.

## SK011-R06 test without any check (error)

Detects a `Test*` function with a `*testing.T` parameter whose body never calls `Error`, `Errorf`, `Fatal`, `Fatalf`, `Fail`, `FailNow`, `Run`, `Skip`, `Skipf` or `SkipNow` on it, and never passes it to another call.
Why: such a test passes whatever the code does.

Fires: `func TestAdd(t *testing.T) { _ = Add(1, 2) }`. Does not fire: `if got := Add(1, 2); got != 3 { t.Fatalf(...) }`. Fix: assert the result.

## SK011-R07 reflect.DeepEqual without got and want (warn)

Detects an `if` whose condition calls `reflect.DeepEqual` and whose body has no call that prints values: `Errorf`/`Fatalf`/`Logf` with two or more verbs and arguments, `Error`/`Fatal`/`Log` with two or more arguments, or a call whose name contains `diff`.
Why: "mismatch" alone forces a rerun with prints.

Fires: `t.Error("split mismatch")`. Does not fire: `t.Errorf("Split() = %v, want %v", got, want)`. Fix: print both values or a diff.

## SK011-R08 parser without a Fuzz target (warn)

Detects an exported top-level function named `Parse*`, `Decode*`, `Unmarshal*`, `Lex*`, `Tokenize*` or `Scan*` with a `[]byte` or `string` parameter, when no `Fuzz*` function in a test file of the same folder is named after it or references it.
Why: parsers of untrusted input are where fuzzing finds panics.

Fires: `func ParseConfig(data []byte) (Config, error)` alone. Does not fire: with `FuzzParseConfig`. Fix: add a Fuzz target with seeds.

## SK011-R09 sync or goroutines without -race in CI (warn)

Detects, per module (nearest `go.mod`), an import of `sync` or `sync/atomic` or a `go` statement, when no CI recipe at the module root contains `-race` (see docs/usage.md for the files read).
Why: data races stay invisible until production without the race detector.

Fires: a `sync.Mutex` cache with no recipe. Does not fire: the same module with a Makefile running `go test -race ./...`. Fix: add `-race` to the recipe.

## SK011-R10 t.Fatal inside a goroutine (error)

Detects a `go func() {...}()` in a test file whose body calls `Fatal`, `Fatalf`, `FailNow`, `Skip`, `Skipf` or `SkipNow`.
Why: `FailNow` only stops the goroutine it runs in; the test keeps going or hangs.

Fires: `go func() { if err := Run(); err != nil { t.Fatal(err) } }()`. Does not fire: sending the error on a channel and calling `t.Fatal` from the test. Fix: report back to the test goroutine.
