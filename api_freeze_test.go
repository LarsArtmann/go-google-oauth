package googleoauth_test

// The freeze test pins the exported surface of both packages: a change to
// the pinned list is a change to the public API and needs a CHANGELOG entry
// plus adapter work in the three private consumer services.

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
// exported declaration, sorted, googletest lines prefixed "googletest/ ".
const exportedSurfaceOracle = `field Grant.OnPersistFailure
field SignIn.AuthURL
field SignIn.CallbackURL
field SignIn.State
field SignInOptions.CallbackURL
field SignInOptions.LoginHint
field SignInOptions.Scopes
field SignInRecord.RedirectURI
field SignInRecord.State
field SignInRecord.Verifier
func GrantRevoked
func IsLoopbackHost
func LoadClient
func MatchesSignIn
func NewFileStore
func ParseRedirect
googletest/ field Exchange.Code
googletest/ field Exchange.RedirectURI
googletest/ field Exchange.Verifier
googletest/ field IssuedAuth.Challenge
googletest/ field IssuedAuth.RedirectURI
googletest/ field IssuedAuth.State
googletest/ field Refresh.RefreshToken
googletest/ field TokenServer.HTTP
googletest/ func NewTokenServer
googletest/ func ParseAuthURL
googletest/ func RedirectURL
googletest/ func WriteCredentials
googletest/ method (*TokenServer) BindCode
googletest/ method (*TokenServer) Endpoint
googletest/ method (*TokenServer) Exchanges
googletest/ method (*TokenServer) FailWith
googletest/ method (*TokenServer) Issued
googletest/ method (*TokenServer) Refreshes
googletest/ method (*TokenServer) Revoke
googletest/ method (*TokenServer) WithholdRefreshToken
googletest/ method (*TokenServer) WriteCredentials
googletest/ type Exchange
googletest/ type IssuedAuth
googletest/ type Refresh
googletest/ type TokenServer
iface Store.ClearSignIn
iface Store.LoadGrant
iface Store.LoadSignIn
iface Store.SaveGrant
iface Store.SaveSignIn
method (Client) BeginSignIn
method (Client) CallbackFor
method (Client) CompleteSignIn
method (Client) CompleteSignInWithCode
method (Client) LoadGrant
method (Client) RunLoopbackSignIn
method (FileStore) ClearSignIn
method (FileStore) LoadGrant
method (FileStore) LoadSignIn
method (FileStore) SaveGrant
method (FileStore) SaveSignIn
method (Grant) HTTPClient
method (Grant) TokenSource
type Client
type FileStore
type Grant
type SignIn
type SignInOptions
type SignInRecord
type Store
var ErrExchange
var ErrGrantRevoked
var ErrNoCredentials
var ErrNoGrant
var ErrNoRedirectURI
var ErrNoRefreshToken
var ErrNoScopes
var ErrNoSignIn
var ErrRedirectNoCode
var ErrRedirectNoState
var ErrStaleSignIn
var ErrStoreWrite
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

Removed from the API: %s
Added to the API: %s

Complete actual list (paste it into exportedSurfaceOracle to re-freeze):

%s

The public API is a compatibility contract; a change needs a CHANGELOG entry and adapter work in the three consumer services.`,
		renderList(removed), renderList(added), renderList(actual))
}

// collectExportedSurface parses every non-test .go file of dir and renders it.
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

		path := filepath.Join(dir, name)

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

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
	}

	return lines
}

// genDeclLines renders the exported names of one declaration, one line each.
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

// funcDeclLine renders a public function or a method of an exported type.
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

// surfaceDiff walks the two sorted lists and returns the one-sided lines.
func surfaceDiff(expected, actual []string) (removed, added []string) {
	i, j := 0, 0

	for i < len(expected) || j < len(actual) {
		switch {
		case i == len(expected) || (j < len(actual) && actual[j] < expected[i]):
			added = append(added, actual[j])
			j++
		case j == len(actual) || expected[i] < actual[j]:
			removed = append(removed, expected[i])
			i++
		default:
			i++
			j++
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

// renderList renders lines as a list, or "(none)" when empty.
func renderList(lines []string) string {
	if len(lines) == 0 {
		return "(none)"
	}

	return strings.Join(lines, "\n")
}
