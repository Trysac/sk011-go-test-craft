package main

import (
	"go/ast"
	"sort"
)

// PlanItem is one gap: an exported function without a test, or a parser
// without a Fuzz target.
type PlanItem struct {
	File          string `json:"file"`
	Line          int    `json:"line"`
	Func          string `json:"func"`
	Tested        bool   `json:"tested"`
	FuzzCandidate bool   `json:"fuzz_candidate"`
	HasFuzz       bool   `json:"has_fuzz"`
	Suggestion    string `json:"suggestion"`
}

// Plan lists exported functions that no test in the same directory calls,
// and parser functions that lack a Fuzz target.
func Plan(path string) ([]PlanItem, error) {
	files, err := collect([]string{path})
	if err != nil {
		return nil, err
	}
	used := map[string]map[string]bool{}
	for _, f := range files {
		if !f.isTest {
			continue
		}
		if used[f.dir] == nil {
			used[f.dir] = map[string]bool{}
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.Ident:
				used[f.dir][v.Name] = true
			case *ast.SelectorExpr:
				used[f.dir][v.Sel.Name] = true
			}
			return true
		})
	}
	fuzz := fuzzTargets(files)
	var items []PlanItem
	for _, f := range files {
		if f.isTest {
			continue
		}
		for _, d := range f.ast.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || !fd.Name.IsExported() {
				continue
			}
			name := fd.Name.Name
			display := name
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				recv := calleeKey(recvType(fd.Recv.List[0].Type))
				if recv == "" || !ast.IsExported(recv) {
					continue
				}
				display = recv + "." + name
			}
			tested := used[f.dir][name]
			candidate := fd.Recv == nil && parserName.MatchString(name) && hasTextParam(fd)
			hasFuzz := candidate && fuzz[f.dir][name]
			if tested && (!candidate || hasFuzz) {
				continue
			}
			sugg := ""
			switch {
			case !tested && candidate:
				sugg = "add a table-driven Test" + name + " with t.Run and a Fuzz" + name + " target"
			case !tested:
				sugg = "add a table-driven Test" + name + " with t.Run"
			default:
				sugg = "add a Fuzz" + name + " target with f.Add seeds"
			}
			items = append(items, PlanItem{f.path, f.fset.Position(fd.Pos()).Line, display, tested, candidate, hasFuzz, sugg})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].File != items[j].File {
			return items[i].File < items[j].File
		}
		return items[i].Line < items[j].Line
	})
	return items, nil
}

func recvType(e ast.Expr) ast.Expr {
	switch v := e.(type) {
	case *ast.StarExpr:
		return recvType(v.X)
	case *ast.IndexExpr:
		return recvType(v.X)
	case *ast.IndexListExpr:
		return recvType(v.X)
	}
	return e
}
