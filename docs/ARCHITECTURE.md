# Architecture

## Overview

`go-test-craft` (`sk011`) is a zero-dependency Go command-line tool. Review Go test files and plan missing tests: table-driven subtests, `t.Helper`, `t.Parallel`, fuzz targets and `-race` in CI. Deterministic, offline, stdlib-only Go. It parses your code and never runs it.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `lint.go`, `main.go`, `plan.go`, `report.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK011-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
