# Usage

## Commands

```
go-test-craft lint [paths...] [--format json|md] [--min-severity warn|error]
go-test-craft plan <path> [--format json|md]
go-test-craft --version | --help
```

- `lint` parses every `.go` file under the paths (default `.`) and applies SK011-R01 to R10. Flags may appear before or after the paths, as `--flag value` or `--flag=value`.
- `plan` lists exported functions and methods of exported types that no test in the same folder references, and parser functions (`Parse*`, `Decode*`, `Unmarshal*`, `Lex*`, `Tokenize*`, `Scan*` with a `[]byte` or `string` parameter) without a Fuzz target.
- A path may be a file or a folder. `dir/...` is read as `dir`. Below each folder, `vendor/`, `testdata/` and hidden folders are skipped.
- `--min-severity error` keeps only R03, R06 and R10.

## Exit codes

| code | meaning |
|---|---|
| 0 | no findings at or over the threshold; for `plan`, nothing to add |
| 1 | findings (lint) or gaps (plan) |
| 2 | usage error, unreadable path or Go syntax error |

## JSON: lint

```json
{
  "tool": "go-test-craft",
  "version": "0.1.0",
  "findings": [
    {
      "rule": "SK011-R05",
      "severity": "warn",
      "file": "worker/sleep_test.go",
      "line": 10,
      "message": "time.Sleep in a test makes it slow and flaky",
      "fix": "wait on a channel, a sync.WaitGroup or a fake clock instead of sleeping"
    }
  ],
  "summary": {"error": 0, "warn": 1}
}
```

Findings are sorted by file, line and rule. Paths use `/` and are relative to the paths you passed. Two runs on the same input produce identical bytes.

## JSON: plan

```json
{
  "tool": "go-test-craft",
  "version": "0.1.0",
  "items": [
    {
      "file": "lib/lib.go",
      "line": 10,
      "func": "ParseList",
      "tested": false,
      "fuzz_candidate": true,
      "has_fuzz": false,
      "suggestion": "add a table-driven TestParseList with t.Run and a FuzzParseList target"
    }
  ],
  "summary": {"untested": 1, "fuzz_missing": 1}
}
```

"Tested" means the function name appears as an identifier in a `_test.go` file of the same folder. It is a reference check, not coverage.

## How R03 and R09 read the module

- R03 reads the `go` directive of the nearest `go.mod` above the test file. Without a `go.mod`, R03 stays silent.
- R09 groups files by the nearest `go.mod`. It looks for the text `-race` in `Makefile`, `makefile`, `GNUmakefile`, `Taskfile.yml`, `Taskfile.yaml`, `justfile`, `.gitlab-ci.yml`, `.circleci/config.yml`, `.github/workflows/*.yml|yaml` and `scripts/*.sh` at the module root. It reports once per module, at the first `sync` import or `go` statement.

## Examples

```
go-test-craft lint ./... --format json > findings.json
go-test-craft lint pkg/a pkg/b --min-severity=error
go-test-craft plan ./internal/parser --format md
```

## Related repositories

- u085-affected-tests selects which Python tests to run for a change; sk011 reviews how Go tests are written.
- u083-repo-health scores test presence as one health signal; sk011 checks test quality rule by rule.
- u029-skill-linter shares the linter idea (rule ids, JSON findings) for SKILL.md files.
- sk017 covers property-based and mutation testing; sk011 stays with table-driven, fuzz and race checks.
