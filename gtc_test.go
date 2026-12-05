package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRuleFixtures checks that every rule fires on its positive fixture and
// stays silent on its negative fixture.
func TestRuleFixtures(t *testing.T) {
	for i := 1; i <= 10; i++ {
		rule := "SK011-R" + pad(i)
		dir := filepath.Join("testdata", "r"+pad(i))
		t.Run(rule+"/pos", func(t *testing.T) {
			fs, err := Lint([]string{filepath.Join(dir, "pos")})
			if err != nil {
				t.Fatalf("Lint: %v", err)
			}
			if got := rules(fs); got != rule {
				t.Errorf("rules = %q, want %q", got, rule)
			}
		})
		t.Run(rule+"/neg", func(t *testing.T) {
			fs, err := Lint([]string{filepath.Join(dir, "neg")})
			if err != nil {
				t.Fatalf("Lint: %v", err)
			}
			if len(fs) != 0 {
				t.Errorf("findings = %v, want none", fs)
			}
		})
	}
}

func pad(i int) string {
	if i < 10 {
		return "0" + string(rune('0'+i))
	}
	return "10"
}

func rules(fs []Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return strings.Join(out, ",")
}

func TestSeverities(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{"R03 is error", "testdata/r03/pos", "error"},
		{"R05 is warn", "testdata/r05/pos", "warn"},
		{"R06 is error", "testdata/r06/pos", "error"},
		{"R10 is error", "testdata/r10/pos", "error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fs, err := Lint([]string{tc.dir})
			if err != nil || len(fs) != 1 {
				t.Fatalf("Lint = %v, %v; want one finding", fs, err)
			}
			if fs[0].Severity != tc.want {
				t.Errorf("severity = %s, want %s", fs[0].Severity, tc.want)
			}
		})
	}
}

func TestFilterSeverity(t *testing.T) {
	fs := []Finding{{Rule: "a", Severity: "warn"}, {Rule: "b", Severity: "error"}}
	if got := rules(filterSeverity(fs, "error")); got != "b" {
		t.Errorf("error filter = %q, want b", got)
	}
	if got := rules(filterSeverity(fs, "warn")); got != "a,b" {
		t.Errorf("warn filter = %q, want a,b", got)
	}
}

func TestVersionLess(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"older minor", "1.21", "1.22", true},
		{"equal", "1.22", "1.22", false},
		{"patch ignored", "1.22.3", "1.22", false},
		{"numeric not lexical", "1.9", "1.22", true},
		{"newer major", "2.0", "1.22", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := versionLess(tc.a, tc.b); got != tc.want {
				t.Errorf("versionLess(%s, %s) = %t, want %t", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestPlan(t *testing.T) {
	items, err := Plan("testdata/plan")
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	var names []string
	for _, it := range items {
		names = append(names, it.Func)
	}
	if got := strings.Join(names, ","); got != "Sub,ParseList" {
		t.Errorf("plan funcs = %q, want Sub,ParseList", got)
	}
	if !items[1].FuzzCandidate || items[1].HasFuzz {
		t.Errorf("ParseList item = %+v, want fuzz candidate without fuzz", items[1])
	}
}

// runCLI runs the command in process and returns exit code, stdout, stderr.
func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestCLIExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"clean file exits 0", []string{"lint", "testdata/clean"}, 0},
		{"go pattern dir/... is accepted", []string{"lint", "testdata/r05/pos/..."}, 1},
		{"sleep fixture exits 1", []string{"lint", "testdata/r05/pos/sleep_test.go"}, 1},
		{"warn below error threshold exits 0", []string{"lint", "testdata/r05/pos", "--min-severity", "error"}, 0},
		{"error at threshold exits 1", []string{"lint", "testdata/r06/pos", "--min-severity=error"}, 1},
		{"missing path exits 2", []string{"lint", "testdata/does-not-exist"}, 2},
		{"bad format exits 2", []string{"lint", "--format", "xml"}, 2},
		{"unknown flag exits 2", []string{"lint", "--fast"}, 2},
		{"unknown command exits 2", []string{"test"}, 2},
		{"no args exits 2", nil, 2},
		{"plan needs one path", []string{"plan"}, 2},
		{"plan with gaps exits 1", []string{"plan", "testdata/plan"}, 1},
		{"plan without gaps exits 0", []string{"plan", "testdata/clean"}, 0},
		{"version exits 0", []string{"--version"}, 0},
		{"help exits 0", []string{"--help"}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if code, _, stderr := runCLI(tc.args...); code != tc.want {
				t.Errorf("exit = %d, want %d (stderr %q)", code, tc.want, stderr)
			}
		})
	}
}

func TestUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x_test.go")
	if err := os.WriteFile(p, []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI("lint", p); code != 2 {
		t.Errorf("exit = %d, want 2 for an unreadable file", code)
	}
}

func TestCLIJSONShape(t *testing.T) {
	code, out, _ := runCLI("lint", "testdata/r01/pos", "testdata/r08/pos", "--format", "json")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	var r struct {
		Tool     string           `json:"tool"`
		Version  string           `json:"version"`
		Findings []map[string]any `json:"findings"`
		Summary  map[string]int   `json:"summary"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if r.Tool != "go-test-craft" || r.Version != version {
		t.Errorf("tool/version = %s/%s", r.Tool, r.Version)
	}
	if len(r.Findings) != 2 || r.Summary["warn"] != 2 || r.Summary["error"] != 0 {
		t.Errorf("findings = %d, summary = %v; want 2 warnings", len(r.Findings), r.Summary)
	}
	for _, k := range []string{"rule", "severity", "file", "line", "message", "fix"} {
		if _, ok := r.Findings[0][k]; !ok {
			t.Errorf("finding lacks key %q", k)
		}
	}
	if f := r.Findings[0]["file"].(string); strings.Contains(f, `\`) {
		t.Errorf("file path %q uses backslashes", f)
	}
}

func TestCLIDeterministic(t *testing.T) {
	args := []string{"lint", "--format", "json"}
	for i := 1; i <= 10; i++ {
		args = append(args, "testdata/r"+pad(i)+"/pos")
	}
	code, a, _ := runCLI(args...)
	_, b, _ := runCLI(args...)
	if code != 1 || !strings.Contains(a, "SK011-R10") {
		t.Fatalf("exit = %d, output lacks R10", code)
	}
	if a != b {
		t.Error("two JSON runs differ")
	}
}

func TestCLIMarkdown(t *testing.T) {
	_, out, _ := runCLI("lint", "testdata/r04/pos")
	if !strings.Contains(out, "| testdata/r04/pos/helper_test.go | 5 | SK011-R04 | warn |") {
		t.Errorf("markdown row missing:\n%s", out)
	}
	_, out, _ = runCLI("plan", "testdata/plan", "--format", "md")
	if !strings.Contains(out, "Untested: 2 | Fuzz targets missing: 1") {
		t.Errorf("plan summary missing:\n%s", out)
	}
}

// TestBrokenFileExits2 writes the unparsable fixture at run time, so the
// repository itself stays gofmt-clean.
func TestBrokenFileExits2(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte("package broken\n\nfunc TestX(t *testing.T {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runCLI("lint", dir); code != 2 {
		t.Errorf("exit = %d, want 2 (stderr %q)", code, stderr)
	}
}
