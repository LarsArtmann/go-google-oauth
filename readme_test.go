package googleoauth_test

// The README gate keeps the documented code honest: every fenced Go block of
// README.md must be, verbatim, the body of one Example function across the
// package's example files, so the documentation is compiled by the Go
// toolchain and cannot drift from code that type checks.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestReadmeCodeBlocksCompileVerbatim asserts that every fenced Go block of
// README.md appears verbatim as an Example function body in the package's
// example files, and that no Example function exists without its README
// block.
func TestReadmeCodeBlocksCompileVerbatim(t *testing.T) {
	t.Parallel()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate this test file")
	}

	root := filepath.Dir(thisFile)

	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}

	blocks := fencedGoBlocks(string(readme))
	if len(blocks) == 0 {
		t.Fatal("README.md holds no fenced Go block; the usage section is missing")
	}

	sources, err := filepath.Glob(filepath.Join(root, "*_test.go"))
	if err != nil {
		t.Fatalf("glob the example files: %v", err)
	}

	bodies := map[string]string{}

	for _, path := range sources {
		source, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("read %s: %v", path, readErr)
		}

		for name, body := range exampleBodies(t, source) {
			bodies[name] = body
		}
	}

	if len(bodies) != len(blocks) {
		t.Fatalf("the example files declare %d Example functions but README.md holds %d Go blocks; "+
			"keep the two in lockstep", len(bodies), len(blocks))
	}

	for i, block := range blocks {
		trimmed := strings.TrimSpace(block)

		found := ""

		for name, body := range bodies {
			if strings.TrimSpace(body) == trimmed {
				found = name

				break
			}
		}

		if found == "" {
			t.Errorf("README.md Go block %d is not the body of any Example function in example_test.go\n"+
				"block text:\n%s", i+1, trimmed)
		} else {
			t.Logf("README.md Go block %d is the body of %s", i+1, found)
		}
	}
}

// fencedGoBlocks returns the contents of the fenced Go blocks of a markdown
// document, in order, without the fence lines.
func fencedGoBlocks(markdown string) []string {
	var blocks []string

	var current strings.Builder

	inGo := false

	for line := range strings.SplitSeq(markdown, "\n") {
		trimmed := strings.TrimSpace(line)

		if !inGo {
			if strings.HasPrefix(trimmed, "```go") {
				inGo = true

				current.Reset()
			}

			continue
		}

		if strings.HasPrefix(trimmed, "```") {
			inGo = false

			blocks = append(blocks, strings.TrimSuffix(current.String(), "\n"))

			continue
		}

		_, _ = current.WriteString(line + "\n")
	}

	return blocks
}

// exampleBodies maps every Example function of one example file to its body
// text, dedented by the one tab gofmt applies inside a function.
func exampleBodies(t *testing.T, source []byte) map[string]string {
	t.Helper()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "example.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse the example file: %v", err)
	}

	bodies := make(map[string]string)

	for _, decl := range file.Decls {
		fn, isFunc := decl.(*ast.FuncDecl)
		if !isFunc || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Example") {
			continue
		}

		openOffset := fset.Position(fn.Body.Lbrace).Offset
		closeOffset := fset.Position(fn.Body.Rbrace).Offset

		bodies[fn.Name.Name] = dedent(string(source[openOffset+1 : closeOffset]))
	}

	return bodies
}

// dedent removes one leading tab from every line of a gofmt function body.
func dedent(body string) string {
	lines := strings.Split(body, "\n")

	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, "\t")
	}

	return strings.Join(lines, "\n")
}
