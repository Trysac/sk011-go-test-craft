package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Finding is one rule violation.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

var severities = map[string]string{
	"SK011-R01": "warn", "SK011-R02": "warn", "SK011-R03": "error", "SK011-R04": "warn",
	"SK011-R05": "warn", "SK011-R06": "error", "SK011-R07": "warn", "SK011-R08": "warn",
	"SK011-R09": "warn", "SK011-R10": "error",
}

var fixes = map[string]string{
	"SK011-R01": "move the cases into a table ([]struct{name string; ...}) and loop with t.Run",
	"SK011-R02": "give every case a name field and run it with t.Run(tc.name, ...)",
	"SK011-R03": "rebind the loop variable (tc := tc) before t.Parallel, or raise go.mod to go 1.22+",
	"SK011-R04": "call t.Helper() as the first statement of the helper",
	"SK011-R05": "wait on a channel, a sync.WaitGroup or a fake clock instead of sleeping",
	"SK011-R06": "assert the result with t.Errorf/t.Fatalf or a helper that receives t",
	"SK011-R07": "report got and want (for example t.Errorf(\"got %v, want %v\", got, want)) or print a diff",
	"SK011-R08": "add a FuzzXxx target with f.Add seeds that calls the parser",
	"SK011-R09": "add go test -race ./... to the CI recipe (Makefile, workflow or script)",
	"SK011-R10": "send the error back on a channel and call t.Fatal from the test goroutine",
}

// parserName matches function names treated as parsers for R08.
var parserName = regexp.MustCompile(`^(Parse|Decode|Unmarshal|Lex|Tokenize|Scan)`)

var builtins = map[string]bool{
	"len": true, "cap": true, "append": true, "make": true, "new": true, "copy": true,
	"delete": true, "panic": true, "recover": true, "string": true, "int": true, "byte": true,
	"rune": true, "float64": true, "min": true, "max": true, "clear": true,
}

var checkMethods = map[string]bool{
	"Error": true, "Errorf": true, "Fatal": true, "Fatalf": true, "Fail": true, "FailNow": true,
	"Run": true, "Skip": true, "Skipf": true, "SkipNow": true,
}

var fatalMethods = map[string]bool{
	"Fatal": true, "Fatalf": true, "FailNow": true, "Skip": true, "Skipf": true, "SkipNow": true,
}

type srcFile struct {
	path   string // display path, slash separated
	dir    string
	isTest bool
	ast    *ast.File
	fset   *token.FileSet
}

// collect walks the given paths and parses every .go file. Any unreadable
// path or file with a syntax error is an input error.
func collect(paths []string) ([]*srcFile, error) {
	var names []string
	seen := map[string]bool{}
	for _, p := range paths {
		// accept the go tool pattern "dir/..." as "dir"
		if p == "..." {
			p = "."
		}
		p = strings.TrimSuffix(p, "/...")
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("cannot read %s: %v", p, err)
		}
		if !info.IsDir() {
			if !seen[p] {
				seen[p] = true
				names = append(names, p)
			}
			continue
		}
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				base := d.Name()
				if path != p && (base == "vendor" || base == "testdata" || strings.HasPrefix(base, ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ".go") && !seen[path] {
				seen[path] = true
				names = append(names, path)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("cannot walk %s: %v", p, err)
		}
	}
	sort.Strings(names)
	var files []*srcFile
	for _, n := range names {
		src, err := os.ReadFile(n)
		if err != nil {
			return nil, fmt.Errorf("cannot read %s: %v", n, err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, n, src, 0)
		if err != nil {
			return nil, fmt.Errorf("cannot parse %s: %v", filepath.ToSlash(n), err)
		}
		files = append(files, &srcFile{
			path:   filepath.ToSlash(n),
			dir:    filepath.Dir(n),
			isTest: strings.HasSuffix(n, "_test.go"),
			ast:    f,
			fset:   fset,
		})
	}
	return files, nil
}

// Lint runs every rule over the Go files under paths.
func Lint(paths []string) ([]Finding, error) {
	files, err := collect(paths)
	if err != nil {
		return nil, err
	}
	var out []Finding
	add := func(f *srcFile, pos token.Pos, rule, msg string) {
		out = append(out, Finding{rule, severities[rule], f.path, f.fset.Position(pos).Line, msg, fixes[rule]})
	}
	for _, f := range files {
		if !f.isTest {
			continue
		}
		oldLoop := false
		if v, ok := goVersion(f.dir); ok && versionLess(v, "1.22") {
			oldLoop = true
		}
		structs := namedStructs(f.ast)
		for _, d := range f.ast.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			tname, kind := testingParam(fd)
			name := fd.Name.Name
			switch {
			case kind == "T" && strings.HasPrefix(name, "Test"):
				checkTest(f, fd, tname, structs, oldLoop, add)
			case kind != "" && !hasTestPrefix(name):
				if !callsHelper(fd.Body) {
					add(f, fd.Pos(), "SK011-R04", fmt.Sprintf("helper %s receives testing.%s but does not call Helper()", name, kind))
				}
			}
		}
		checkFileWide(f, add)
	}
	out = append(out, checkFuzz(files)...)
	out = append(out, checkRace(files)...)
	sortFindings(out)
	return out, nil
}

func hasTestPrefix(name string) bool {
	for _, p := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// testingParam returns the name and kind (T, B, F, TB) of the first
// parameter whose type comes from the testing package.
func testingParam(fd *ast.FuncDecl) (string, string) {
	if fd.Type.Params == nil {
		return "", ""
	}
	for _, field := range fd.Type.Params.List {
		kind := testingKind(field.Type)
		if kind == "" {
			continue
		}
		name := "_"
		if len(field.Names) > 0 {
			name = field.Names[0].Name
		}
		return name, kind
	}
	return "", ""
}

func testingKind(e ast.Expr) string {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "testing" {
		return ""
	}
	switch sel.Sel.Name {
	case "T", "B", "F", "TB":
		return sel.Sel.Name
	}
	return ""
}

func callsHelper(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Helper" {
				found = true
			}
		}
		return !found
	})
	return found
}

// calleeKey renders a call target as "Fn", "pkg.Fn" or "recv.Method".
func calleeKey(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		if x, ok := v.X.(*ast.Ident); ok {
			return x.Name + "." + v.Sel.Name
		}
		return "?." + v.Sel.Name
	case *ast.IndexExpr:
		return calleeKey(v.X)
	}
	return ""
}

// firstCallee returns the first call in the nodes that is not a method on
// the testing parameter and not a builtin.
func firstCallee(tname string, nodes ...ast.Node) string {
	name := ""
	for _, n := range nodes {
		if n == nil || name != "" {
			continue
		}
		ast.Inspect(n, func(x ast.Node) bool {
			if name != "" {
				return false
			}
			if c, ok := x.(*ast.CallExpr); ok {
				k := calleeKey(c.Fun)
				if k != "" && !strings.HasPrefix(k, tname+".") && !builtins[k] {
					name = k
					return false
				}
			}
			return true
		})
	}
	return name
}

func callsTesting(n ast.Node, tname string, methods map[string]bool) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok {
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && methods[s.Sel.Name] {
				if id, ok := s.X.(*ast.Ident); ok && id.Name == tname {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

func checkTest(f *srcFile, fd *ast.FuncDecl, tname string, structs map[string]*ast.StructType, oldLoop bool,
	add func(*srcFile, token.Pos, string, string)) {
	body := fd.Body
	// R06: no assertion at all.
	if !hasCheck(body, tname) {
		add(f, fd.Pos(), "SK011-R06", fmt.Sprintf("%s has no assertion (no t.Error/t.Fatal, no t.Run, no helper receiving t)", fd.Name.Name))
	}
	// R01: the same function checked three or more times in sequence.
	hasRange := false
	for _, s := range body.List {
		if _, ok := s.(*ast.RangeStmt); ok {
			hasRange = true
		}
	}
	if !hasRange {
		counts := map[string]int{}
		first := map[string]token.Pos{}
		var order []string
		pending := ""
		var pendingPos token.Pos
		for _, s := range body.List {
			key := ""
			pos := s.Pos()
			switch v := s.(type) {
			case *ast.AssignStmt:
				pending = firstCallee(tname, exprNodes(v.Rhs)...)
				pendingPos = v.Pos()
				continue
			case *ast.IfStmt:
				if !callsTesting(v.Body, tname, checkMethods) {
					break
				}
				key = firstCallee(tname, v.Init, v.Cond)
				if key == "" && pending != "" {
					key, pos = pending, pendingPos
				}
			case *ast.ExprStmt:
				if c, ok := v.X.(*ast.CallExpr); ok && len(c.Args) > 1 {
					if id, ok := c.Args[0].(*ast.Ident); ok && id.Name == tname {
						key = firstCallee(tname, exprNodes(c.Args[1:])...)
						if key == "" {
							key = calleeKey(c.Fun)
						}
					}
				}
			}
			pending = ""
			if key == "" {
				continue
			}
			if counts[key] == 0 {
				first[key] = pos
				order = append(order, key)
			}
			counts[key]++
		}
		best := ""
		for _, k := range order {
			if counts[k] >= 3 && (best == "" || counts[k] > counts[best]) {
				best = k
			}
		}
		if best != "" {
			add(f, first[best], "SK011-R01", fmt.Sprintf("%d sequential cases check %s without a table", counts[best], best))
		}
	}
	// R02 and R03 on range loops.
	tables := tableVars(body, structs)
	ast.Inspect(body, func(n ast.Node) bool {
		rs, ok := n.(*ast.RangeStmt)
		if !ok {
			return true
		}
		named, isTable := rangeTable(rs.X, tables, structs)
		if isTable {
			if !callsTesting(rs.Body, tname, map[string]bool{"Run": true}) {
				add(f, rs.Pos(), "SK011-R02", "table loop does not use t.Run, so failures do not name the case")
			} else if !named {
				add(f, rs.Pos(), "SK011-R02", "table cases have no name field for t.Run")
			}
		}
		if oldLoop {
			if v := capturedParallel(rs, tname); v != "" {
				add(f, rs.Pos(), "SK011-R03", fmt.Sprintf("loop variable %s is captured by a parallel subtest and go.mod is older than 1.22", v))
			}
		}
		return true
	})
}

func exprNodes(es []ast.Expr) []ast.Node {
	out := make([]ast.Node, len(es))
	for i, e := range es {
		out[i] = e
	}
	return out
}

func hasCheck(body *ast.BlockStmt, tname string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); ok && checkMethods[s.Sel.Name] {
			if id, ok := s.X.(*ast.Ident); ok && id.Name == tname {
				found = true
			}
		}
		for _, a := range c.Args {
			if id, ok := a.(*ast.Ident); ok && id.Name == tname {
				found = true
			}
		}
		return !found
	})
	return found
}

// namedStructs maps type names declared in the file to their struct types.
func namedStructs(f *ast.File) map[string]*ast.StructType {
	out := map[string]*ast.StructType{}
	ast.Inspect(f, func(n ast.Node) bool {
		if ts, ok := n.(*ast.TypeSpec); ok {
			if st, ok := ts.Type.(*ast.StructType); ok {
				out[ts.Name.Name] = st
			}
		}
		return true
	})
	return out
}

type tableInfo struct{ named bool }

// tableVars finds variables initialised with a slice or map literal of structs.
func tableVars(body *ast.BlockStmt, structs map[string]*ast.StructType) map[string]tableInfo {
	out := map[string]tableInfo{}
	record := func(name string, e ast.Expr) {
		if named, ok := literalTable(e, structs); ok {
			out[name] = tableInfo{named}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for i, l := range v.Lhs {
				if id, ok := l.(*ast.Ident); ok && i < len(v.Rhs) {
					record(id.Name, v.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			for i, id := range v.Names {
				if i < len(v.Values) {
					record(id.Name, v.Values[i])
				}
			}
		}
		return true
	})
	return out
}

func literalTable(e ast.Expr, structs map[string]*ast.StructType) (named bool, ok bool) {
	cl, isLit := e.(*ast.CompositeLit)
	if !isLit {
		return false, false
	}
	switch t := cl.Type.(type) {
	case *ast.ArrayType:
		st := structOf(t.Elt, structs)
		if st == nil {
			return false, false
		}
		return hasNameField(st), true
	case *ast.MapType:
		if structOf(t.Value, structs) == nil {
			return false, false
		}
		return true, true // map keys name the cases
	}
	return false, false
}

func structOf(e ast.Expr, structs map[string]*ast.StructType) *ast.StructType {
	switch t := e.(type) {
	case *ast.StructType:
		return t
	case *ast.Ident:
		return structs[t.Name]
	case *ast.StarExpr:
		return structOf(t.X, structs)
	}
	return nil
}

func hasNameField(st *ast.StructType) bool {
	for _, fl := range st.Fields.List {
		for _, n := range fl.Names {
			switch strings.ToLower(n.Name) {
			case "name", "desc", "description", "title", "scenario", "case":
				return true
			}
		}
	}
	return false
}

func rangeTable(x ast.Expr, tables map[string]tableInfo, structs map[string]*ast.StructType) (named bool, ok bool) {
	if id, isID := x.(*ast.Ident); isID {
		if ti, found := tables[id.Name]; found {
			return ti.named, true
		}
		return false, false
	}
	return literalTable(x, structs)
}

// capturedParallel returns the loop variable used inside a parallel t.Run
// closure without being rebound first, or "".
func capturedParallel(rs *ast.RangeStmt, tname string) string {
	var vars []string
	for _, e := range []ast.Expr{rs.Key, rs.Value} {
		if id, ok := e.(*ast.Ident); ok && id.Name != "_" {
			vars = append(vars, id.Name)
		}
	}
	if len(vars) == 0 {
		return ""
	}
	rebound := map[string]bool{}
	result := ""
	for _, s := range rs.Body.List {
		if as, ok := s.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
			for i, l := range as.Lhs {
				if id, ok := l.(*ast.Ident); ok && i < len(as.Rhs) {
					if r, ok := as.Rhs[i].(*ast.Ident); ok && r.Name == id.Name {
						rebound[id.Name] = true
					}
				}
			}
		}
		ast.Inspect(s, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || result != "" {
				return result == ""
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Run" || len(c.Args) != 2 {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != tname {
				return true
			}
			lit, ok := c.Args[1].(*ast.FuncLit)
			if !ok {
				return true
			}
			inner := "_"
			if lit.Type.Params != nil && len(lit.Type.Params.List) > 0 && len(lit.Type.Params.List[0].Names) > 0 {
				inner = lit.Type.Params.List[0].Names[0].Name
			}
			if !callsTesting(lit.Body, inner, map[string]bool{"Parallel": true}) {
				return true
			}
			for _, v := range vars {
				if !rebound[v] && usesIdent(lit.Body, v) {
					result = v
					return false
				}
			}
			return true
		})
		if result != "" {
			return result
		}
	}
	return ""
}

func usesIdent(n ast.Node, name string) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// checkFileWide runs R05, R07 and R10 over a whole test file.
func checkFileWide(f *srcFile, add func(*srcFile, token.Pos, string, string)) {
	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CallExpr:
			if calleeKey(v.Fun) == "time.Sleep" {
				add(f, v.Pos(), "SK011-R05", "time.Sleep in a test makes it slow and flaky")
			}
		case *ast.IfStmt:
			if containsCall(v.Cond, "reflect.DeepEqual") && !reportsDiff(v.Body) {
				add(f, v.Pos(), "SK011-R07", "reflect.DeepEqual failure does not report got and want")
			}
		case *ast.GoStmt:
			if lit, ok := v.Call.Fun.(*ast.FuncLit); ok && fatalInside(lit.Body) {
				add(f, v.Pos(), "SK011-R10", "t.Fatal/FailNow called inside a goroutine does not stop the test")
			}
		}
		return true
	})
}

func containsCall(n ast.Node, key string) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok && calleeKey(c.Fun) == key {
			found = true
		}
		return !found
	})
	return found
}

func reportsDiff(body *ast.BlockStmt) bool {
	ok := false
	ast.Inspect(body, func(n ast.Node) bool {
		c, isCall := n.(*ast.CallExpr)
		if !isCall {
			return !ok
		}
		key := calleeKey(c.Fun)
		if strings.Contains(strings.ToLower(key), "diff") {
			ok = true
			return false
		}
		sel, isSel := c.Fun.(*ast.SelectorExpr)
		if !isSel {
			return true
		}
		switch sel.Sel.Name {
		case "Errorf", "Fatalf", "Logf":
			if len(c.Args) >= 3 {
				if lit, isLit := c.Args[0].(*ast.BasicLit); isLit {
					if s, err := strconv.Unquote(lit.Value); err == nil && strings.Count(s, "%")-2*strings.Count(s, "%%") >= 2 {
						ok = true
					}
				}
			}
		case "Error", "Fatal", "Log":
			if len(c.Args) >= 2 {
				ok = true
			}
		}
		return !ok
	})
	return ok
}

func fatalInside(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && fatalMethods[s.Sel.Name] {
				if _, ok := s.X.(*ast.Ident); ok {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// parserFuncs lists exported parser-like functions with a []byte or string parameter.
func parserFuncs(f *srcFile) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, d := range f.ast.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || !fd.Name.IsExported() || !parserName.MatchString(fd.Name.Name) {
			continue
		}
		if hasTextParam(fd) {
			out = append(out, fd)
		}
	}
	return out
}

func hasTextParam(fd *ast.FuncDecl) bool {
	for _, field := range fd.Type.Params.List {
		switch t := field.Type.(type) {
		case *ast.Ident:
			if t.Name == "string" {
				return true
			}
		case *ast.ArrayType:
			if id, ok := t.Elt.(*ast.Ident); ok && t.Len == nil && id.Name == "byte" {
				return true
			}
		}
	}
	return false
}

// fuzzTargets returns, per directory, the set of names that Fuzz targets cover.
func fuzzTargets(files []*srcFile) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, f := range files {
		if !f.isTest {
			continue
		}
		for _, d := range f.ast.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || !strings.HasPrefix(fd.Name.Name, "Fuzz") || fd.Body == nil {
				continue
			}
			if out[f.dir] == nil {
				out[f.dir] = map[string]bool{}
			}
			out[f.dir][strings.TrimPrefix(fd.Name.Name, "Fuzz")] = true
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					out[f.dir][id.Name] = true
				}
				return true
			})
		}
	}
	return out
}

func checkFuzz(files []*srcFile) []Finding {
	targets := fuzzTargets(files)
	var out []Finding
	for _, f := range files {
		if f.isTest {
			continue
		}
		for _, fd := range parserFuncs(f) {
			if !targets[f.dir][fd.Name.Name] {
				out = append(out, Finding{"SK011-R08", severities["SK011-R08"], f.path, f.fset.Position(fd.Pos()).Line,
					fmt.Sprintf("parser %s takes text input but has no Fuzz target", fd.Name.Name), fixes["SK011-R08"]})
			}
		}
	}
	return out
}

// checkRace reports one R09 per module that uses sync or goroutines while its
// CI recipe never runs the race detector.
func checkRace(files []*srcFile) []Finding {
	type hit struct {
		f   *srcFile
		pos token.Pos
	}
	firstHit := map[string]hit{}
	var roots []string
	for _, f := range files {
		root := moduleRoot(f.dir)
		if _, done := firstHit[root]; done {
			continue
		}
		pos := concurrencyUse(f.ast)
		if pos.IsValid() {
			firstHit[root] = hit{f, pos}
			roots = append(roots, root)
		}
	}
	var out []Finding
	for _, r := range roots {
		if raceInRecipe(r) {
			continue
		}
		h := firstHit[r]
		out = append(out, Finding{"SK011-R09", severities["SK011-R09"], h.f.path, h.f.fset.Position(h.pos).Line,
			"code uses sync or goroutines but no CI recipe runs go test -race", fixes["SK011-R09"]})
	}
	return out
}

func concurrencyUse(f *ast.File) token.Pos {
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p == "sync" || p == "sync/atomic" {
			return im.Pos()
		}
	}
	var pos token.Pos
	ast.Inspect(f, func(n ast.Node) bool {
		if g, ok := n.(*ast.GoStmt); ok && !pos.IsValid() {
			pos = g.Pos()
		}
		return !pos.IsValid()
	})
	return pos
}

var recipeFiles = []string{"Makefile", "makefile", "GNUmakefile", "Taskfile.yml", "Taskfile.yaml", "justfile", ".gitlab-ci.yml", ".circleci/config.yml"}

func raceInRecipe(root string) bool {
	candidates := []string{}
	for _, r := range recipeFiles {
		candidates = append(candidates, filepath.Join(root, r))
	}
	for _, pattern := range []string{".github/workflows/*.yml", ".github/workflows/*.yaml", "scripts/*.sh"} {
		m, _ := filepath.Glob(filepath.Join(root, pattern))
		candidates = append(candidates, m...)
	}
	for _, c := range candidates {
		b, err := os.ReadFile(c)
		if err == nil && strings.Contains(string(b), "-race") {
			return true
		}
	}
	return false
}

// moduleRoot walks up from dir to the nearest directory holding go.mod; it
// falls back to dir itself.
func moduleRoot(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return abs
		}
	}
}

// goVersion returns the go directive of the nearest go.mod.
func goVersion(dir string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(moduleRoot(dir), "go.mod"))
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "go" {
			return fields[1], true
		}
	}
	return "", false
}

func versionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 2; i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x < y
		}
	}
	return false
}

func sortFindings(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].File != fs[j].File {
			return fs[i].File < fs[j].File
		}
		if fs[i].Line != fs[j].Line {
			return fs[i].Line < fs[j].Line
		}
		return fs[i].Rule < fs[j].Rule
	})
}

func filterSeverity(fs []Finding, min string) []Finding {
	if min != "error" {
		return fs
	}
	var out []Finding
	for _, f := range fs {
		if f.Severity == "error" {
			out = append(out, f)
		}
	}
	return out
}
