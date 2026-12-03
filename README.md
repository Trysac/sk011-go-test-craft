# sk011-go-test-craft

Review Go test files and plan missing tests: table-driven subtests, `t.Helper`, `t.Parallel`, fuzz targets and `-race` in CI. Deterministic, offline, stdlib-only Go. It parses your code and never runs it.

## Install

```
go build -o go-test-craft .      # Go 1.22+, no dependencies
```

Lite skill without compiling anything: copy `skill/go-test-craft/` into your skills folder and run `sh scripts/scan.sh <path>`.

## Usage

```
go-test-craft lint ./...                     # all .go files under the current folder
go-test-craft lint internal/config --format json
go-test-craft lint . --min-severity error    # only R03, R06, R10
go-test-craft plan ./internal/config         # exported funcs without tests, parsers without fuzz
```

Example output:

```
# go-test-craft lint

Errors: 0 | Warnings: 2

| file | line | rule | severity | message | fix |
|---|---:|---|---|---|---|
| config/config.go | 7 | SK011-R08 | warn | parser ParseConfig takes text input but has no Fuzz target | add a FuzzXxx target with f.Add seeds that calls the parser |
| worker/sleep_test.go | 10 | SK011-R05 | warn | time.Sleep in a test makes it slow and flaky | wait on a channel, a sync.WaitGroup or a fake clock instead of sleeping |
```

`./...` is accepted as a path for familiarity: pass `.` or any folder; `vendor/`, `testdata/` and hidden folders below it are skipped.

## Rules

| id | severity | detects |
|---|---|---|
| SK011-R01 | warn | three or more sequential checks of the same function without a table |
| SK011-R02 | warn | table loop without `t.Run`, or cases without a name |
| SK011-R03 | error | loop variable captured by a parallel subtest while `go.mod` < 1.22 |
| SK011-R04 | warn | helper with a `testing.T/B/F/TB` parameter that does not call `Helper()` |
| SK011-R05 | warn | `time.Sleep` in a test |
| SK011-R06 | error | test with no check at all |
| SK011-R07 | warn | `reflect.DeepEqual` failure that does not print got and want |
| SK011-R08 | warn | exported parser of `[]byte`/`string` without a Fuzz target |
| SK011-R09 | warn | `sync` or goroutines in a module whose CI recipe never runs `-race` |
| SK011-R10 | error | `t.Fatal`/`FailNow`/`Skip` inside a goroutine |

Details and examples in [docs/rules.md](docs/rules.md).

## Exit codes

0 no findings at or over `--min-severity` (or nothing to plan), 1 findings, 2 usage or input error (bad flag, unreadable path, syntax error).

## More

- [docs/usage.md](docs/usage.md) CLI reference, JSON schema, related repositories
- [docs/rules.md](docs/rules.md) rules with examples
- [docs/process-log.md](docs/process-log.md) how this was built
- [skill/](skill/go-test-craft/) the free lite skill

MIT licensed. No network, no environment reads, analyzed code is never executed.
