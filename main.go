// Command go-test-craft lints Go test files and plans missing tests.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "0.1.0"

const usage = `go-test-craft: review and plan idiomatic Go tests

Usage:
  go-test-craft lint [paths...] [--format json|md] [--min-severity warn|error]
  go-test-craft plan <path> [--format json|md]
  go-test-craft --version | --help

Exit codes: 0 no findings, 1 findings, 2 usage or input error.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type options struct {
	format      string
	minSeverity string
	paths       []string
}

func parseOptions(args []string) (options, error) {
	o := options{format: "md", minSeverity: "warn"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		switch name {
		case "--format", "--min-severity":
			if !hasVal {
				if i+1 >= len(args) {
					return o, fmt.Errorf("%s needs a value", name)
				}
				i++
				val = args[i]
			}
			if name == "--format" {
				if val != "json" && val != "md" {
					return o, fmt.Errorf("--format must be json or md, got %q", val)
				}
				o.format = val
			} else {
				if val != "warn" && val != "error" {
					return o, fmt.Errorf("--min-severity must be warn or error, got %q", val)
				}
				o.minSeverity = val
			}
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf("unknown flag %q", a)
			}
			o.paths = append(o.paths, a)
		}
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintf(stdout, "go-test-craft %s\n", version)
		return 0
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "lint", "plan":
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
	o, err := parseOptions(args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if args[0] == "lint" {
		if len(o.paths) == 0 {
			o.paths = []string{"."}
		}
		findings, err := Lint(o.paths)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		findings = filterSeverity(findings, o.minSeverity)
		writeLint(stdout, findings, o.format)
		if len(findings) > 0 {
			return 1
		}
		return 0
	}
	if len(o.paths) != 1 {
		fmt.Fprintf(stderr, "error: plan needs exactly one path\n")
		return 2
	}
	items, err := Plan(o.paths[0])
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	writePlan(stdout, items, o.format)
	if len(items) > 0 {
		return 1
	}
	return 0
}
