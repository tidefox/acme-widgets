package widgets

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// TestReadmeListsTheAPI runs in CI only, so that a draft is not held up by its documentation.
func TestReadmeListsTheAPI(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("runs in CI only")
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	notTest := func(f fs.FileInfo) bool { return !strings.HasSuffix(f.Name(), "_test.go") }
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", notTest, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if ok && f.Name.IsExported() && !strings.Contains(string(readme), "`"+f.Name.Name+"`") {
					t.Errorf("README.md does not list `%s` under API: add a line for it", f.Name.Name)
				}
			}
		}
	}
}
