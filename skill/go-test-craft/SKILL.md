---
name: go-test-craft
description: "Generate and review idiomatic Go tests: table-driven subtests, t.Helper, t.Parallel, fuzz targets and -race checks. Use when writing, reviewing or fixing *_test.go files, or when Go tests are flaky."
metadata:
  version: "1.0.0"
---

# Go Test Craft

Write Go tests that name every case, fail with a useful message, fuzz the parsers and run under the race detector.

## When to use

- "Write tests for this Go function" or "make these tests table-driven".
- "Fuzz this parser."
- "Run the tests with -race" or "this test is flaky".
- Reviewing a change that touches `*_test.go`.

## When NOT to use

- Judging whether generated tests actually assert anything: use ai-test-reviewer.
- Pinning legacy behaviour before a refactor: use characterization-tests (Java) or record golden files by hand; this skill writes tests for intended behaviour.
- Mutation testing or property-based testing beyond Go fuzz targets: use property-mutation-testing.
- Measuring coverage, generating mocks or running the suite automatically: the skill never does these; run `go test -cover -race ./...` yourself.
- Code that is not `gofmt` formatted: the line-based scan expects gofmt output, so format first.

## Flow

1. Find the package and read the `go` directive in `go.mod`. Below 1.22, a loop variable captured by a parallel subtest is shared: rebind it (`tc := tc`).
2. List what needs tests: exported functions with no test in the same package, and every exported `Parse*`, `Decode*`, `Unmarshal*`, `Lex*`, `Tokenize*` or `Scan*` function that takes `[]byte` or `string`.
3. Write table-driven tests: a slice of structs with a `name` field, one `t.Run(tc.name, ...)` per case, failures that print got and want. See `references/table-driven.md`.
4. Add a `FuzzXxx` target with `f.Add` seeds for each parser. See `references/fuzz.md`.
5. Run `go test -race ./...` and record the result. If the project's CI recipe never passes `-race` and the code uses `sync` or goroutines, say so. See `references/race.md`.
6. Run `sh scripts/scan.sh <path>` and fix every finding.
7. Report: tests added or changed, findings fixed, risks left (for example a goroutine that still calls `t.Fatal`).

## Rules to apply while writing

| id | severity | rule |
|---|---|---|
| SK011-R01 | warn | Three or more sequential cases checking the same function: use a table. |
| SK011-R02 | warn | A table loop must use `t.Run` and every case needs a name. |
| SK011-R03 | error | Before Go 1.22, rebind the loop variable before `t.Parallel()`. |
| SK011-R04 | warn | A helper that receives `*testing.T` calls `t.Helper()` first. |
| SK011-R05 | warn | No `time.Sleep` in tests: wait on a channel or use a fake clock. |
| SK011-R06 | error | Every test checks something (`t.Error`, `t.Fatal`, `t.Run` or a helper given `t`). |
| SK011-R07 | warn | A `reflect.DeepEqual` failure prints got and want, or a diff. |
| SK011-R08 | warn | Every parser of `[]byte` or `string` has a Fuzz target. |
| SK011-R09 | warn | Code that uses `sync` or goroutines runs `go test -race` in CI. |
| SK011-R10 | error | Never call `t.Fatal`/`t.FailNow` from a goroutine other than the test's. |

## Scripts

`sh scripts/scan.sh <path> [path...]` checks R04, R05 and R08 with plain sh and awk, without compiling anything. It skips `vendor/`, `testdata/` and hidden folders below each path.

```
$ sh scripts/scan.sh ./internal/config
internal/config/config.go:7: SK011-R08 warn parser ParseConfig takes text input but has no Fuzz target
internal/config/config_test.go:5: SK011-R04 warn helper assertEqual does not call t.Helper()
```

Exit codes: 0 no findings, 1 findings, 2 usage error or unreadable path. Output is sorted and identical across runs.

## Output format for the report

```
## Go tests: <package>
- Added: TestParseConfig (6 cases), FuzzParseConfig (3 seeds)
- Fixed: SK011-R04 assertEqual, SK011-R05 worker_test.go:10
- go test -race ./...: ok
- Risks left: <none | list>
```

## Limits

- The scan is line based: it reads top-level `func` lines and `}` at column 0, so it expects `gofmt` formatting.
- R01, R02, R03, R06, R07, R09 and R10 need the full parser; apply them by reading the code with the table above.
- The skill never runs the tests by itself, never measures coverage and never generates mocks.
