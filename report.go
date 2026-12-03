package main

import (
	"encoding/json"
	"fmt"
	"io"
)

type lintReport struct {
	Tool     string         `json:"tool"`
	Version  string         `json:"version"`
	Findings []Finding      `json:"findings"`
	Summary  map[string]int `json:"summary"`
}

type planReport struct {
	Tool    string         `json:"tool"`
	Version string         `json:"version"`
	Items   []PlanItem     `json:"items"`
	Summary map[string]int `json:"summary"`
}

func lintSummary(fs []Finding) map[string]int {
	s := map[string]int{"error": 0, "warn": 0}
	for _, f := range fs {
		s[f.Severity]++
	}
	return s
}

func writeLint(w io.Writer, fs []Finding, format string) {
	if fs == nil {
		fs = []Finding{}
	}
	sum := lintSummary(fs)
	if format == "json" {
		b, _ := json.MarshalIndent(lintReport{"go-test-craft", version, fs, sum}, "", "  ")
		fmt.Fprintf(w, "%s\n", b)
		return
	}
	fmt.Fprintf(w, "# go-test-craft lint\n\nErrors: %d | Warnings: %d\n", sum["error"], sum["warn"])
	if len(fs) == 0 {
		fmt.Fprint(w, "\nNo findings.\n")
		return
	}
	fmt.Fprint(w, "\n| file | line | rule | severity | message | fix |\n|---|---:|---|---|---|---|\n")
	for _, f := range fs {
		fmt.Fprintf(w, "| %s | %d | %s | %s | %s | %s |\n", f.File, f.Line, f.Rule, f.Severity, f.Message, f.Fix)
	}
}

func writePlan(w io.Writer, items []PlanItem, format string) {
	if items == nil {
		items = []PlanItem{}
	}
	sum := map[string]int{"untested": 0, "fuzz_missing": 0}
	for _, it := range items {
		if !it.Tested {
			sum["untested"]++
		}
		if it.FuzzCandidate && !it.HasFuzz {
			sum["fuzz_missing"]++
		}
	}
	if format == "json" {
		b, _ := json.MarshalIndent(planReport{"go-test-craft", version, items, sum}, "", "  ")
		fmt.Fprintf(w, "%s\n", b)
		return
	}
	fmt.Fprintf(w, "# go-test-craft plan\n\nUntested: %d | Fuzz targets missing: %d\n", sum["untested"], sum["fuzz_missing"])
	if len(items) == 0 {
		fmt.Fprint(w, "\nNothing to add.\n")
		return
	}
	fmt.Fprint(w, "\n| file | line | function | tested | fuzz candidate | suggestion |\n|---|---:|---|---|---|---|\n")
	for _, it := range items {
		fmt.Fprintf(w, "| %s | %d | %s | %t | %t | %s |\n", it.File, it.Line, it.Func, it.Tested, it.FuzzCandidate, it.Suggestion)
	}
}
