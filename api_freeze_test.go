package googleoauth_test

// The freeze test pins the exported surface of both packages as a
// compatibility contract: a change to the list below is a change to the
// public API and needs a CHANGELOG entry plus adapter work in the three
// consumers (InboxClean, pim-sync, crm).

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// exportedSurfaceOracle is the frozen public surface: one rendered line per
// exported declaration, sorted, with googletest lines prefixed
// "googletest/ ". The collector below renders the same format from the
// sources, so an update is one paste of the printed actual list.
const exportedSurfaceOracle = `PLACEHOLDER
`

// TestExportedSurfaceIsFrozen renders every exported declaration of both
// packages with go/parser and go/ast only, and compares it to the oracle.
func TestExportedSurfaceIsFrozen(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate this test file")
	}

	root := filepath.Dir(thisFile)

	var actual []string

	actual = append(actual, collectExportedSurface(t, root)...)
	actual = append(actual, prefixEach(collectExportedSurface(t, filepath.Join(root, "googletest")), "googletest/ ")...)
	sort.Strings(actual)

	expected := strings.Split(strings.TrimSpace(exportedSurfaceOracle), "\n")
	sort.Strings(expected)

	if strings.Join(actual, "\n") == strings.Join(expected, "\n") {
		return
	}

	removed, added := surfaceDiff(expected, actual)

	t.Fatalf(`the exported surface drifted from the frozen oracle.

Removed from the API (still in the oracle):
%s

Added to the API (missing from the oracle):
%s

Complete actual list (paste it into exportedSurfaceOracle to re-freeze):

%s

The public API is a compatibility contract (ADR-022 in InboxClean); a change needs a CHANGELOG entry and the three consumer adapters.`,
		renderList(removed), renderList(added), renderList(actual))
}

// collectExportedSurface parses every non-test .go file of dir and renders
// its exported declarations.
func collectExportedSurface(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}

	var lines []string

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		lines = append(lines, exportedLinesOfFile(t, filepath.Join(dir, name))...)
	}

	return lines
}

// exportedLinesOfFile parses one file and renders its top-level exported
// declarations.
func exportedLinesOfFile(t *testing.T, path string) []string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	var lines []string

	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			lines = append(lines, genDeclLines(decl)...)
		case *ast.FuncDecl:
			if line, ok := funcDeclLine(decl); ok {
				lines = append(lines, line)
			}
		}
	}

	return lines
}

// genDeclLines renders the exported names of one type, var or const
// declaration, one line per name.
func genDeclLines(decl *ast.GenDecl) []string {
	var lines []string

	kind := "var"
	if decl.Tok == token.CONST {
		kind = "const"
	}

	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			lines = append(lines, typeSpecLines(spec)...)
		case *ast.ValueSpec:
			for _, name := range spec.Names {
				if name.IsExported() {
					lines = append(lines, kind+" "+name.Name)
				}
			}
		}
	}

	return lines
}

// typeSpecLines renders an exported type, its exported struct fields and its
// exported interface methods.
func typeSpecLines(spec *ast.TypeSpec) []string {
	name := spec.Name
	if !name.IsExported() {
		return nil
	}

	lines := []string{"type " + name.Name}

	switch body := spec.Type.(type) {
	case *ast.StructType:
		for _, field := range body.Fields.List {
			for _, fieldName := range field.Names {
				if fieldName.IsExported() {
					lines = append(lines, "field "+name.Name+"."+fieldName.Name)
				}
			}
		}
	case *ast.InterfaceType:
		for _, method := range body.Methods.List {
			for _, methodName := range method.Names {
				if methodName.IsExported() {
					lines = append(lines, "iface "+name.Name+"."+methodName.Name)
				}
			}
		}
	}

	return lines
}

// funcDeclLine renders a package-level function or a method of an exported
// receiver type; methods of unexported types are not public API.
func funcDeclLine(decl *ast.FuncDecl) (string, bool) {
	if !decl.Name.IsExported() {
		return "", false
	}

	if decl.Recv == nil {
		return "func " + decl.Name.Name, true
	}

	receiver := decl.Recv.List[0].Type

	pointer := ""
	if star, isStar := receiver.(*ast.StarExpr); isStar {
		pointer = "*"
		receiver = star.X
	}

	ident, isIdent := receiver.(*ast.Ident)
	if !isIdent || !ident.IsExported() {
		return "", false
	}

	return "method (" + pointer + ident.Name + ") " + decl.Name.Name, true
}

// surfaceDiff returns the lines only in expected and the lines only in
// actual, both sorted.
func surfaceDiff(expected, actual []string) (removed, added []string) {
	expectedSet := make(map[string]bool, len(expected))
	for _, line := range expected {
		expectedSet[line] = true
	}

	actualSet := make(map[string]bool, len(actual))
	for _, line := range actual {
		actualSet[line] = true
	}

	for _, line := range expected {
		if !actualSet[line] {
			removed = append(removed, line)
		}
	}

	for _, line := range actual {
		if !expectedSet[line] {
			added = append(added, line)
		}
	}

	return removed, added
}

// prefixEach prefixes every line with prefix.
func prefixEach(lines []string, prefix string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = prefix + line
	}

	return out
}

// renderList renders lines as an indented list, or a placeholder when empty.
func renderList(lines []string) string {
	if len(lines) == 0 {
		return "(none)"
	}

	return strings.Join(lines, "\n")
}
