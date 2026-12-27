package arch

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/sirin-interact/gopher/"

var allowed = map[string][]string{
	"internal/domain":   {"internal/domain"},
	"internal/platform": {"internal/platform"},
	"internal/app":      {"internal/app", "internal/domain", "internal/platform"},
	"internal/adapter":  {"internal/adapter", "internal/app", "internal/domain", "internal/platform"},
}

func layerOf(pkg string) string {
	for layer := range allowed {
		if pkg == layer || strings.HasPrefix(pkg, layer+"/") {
			return layer
		}
	}
	return ""
}

func TestDependencyDirection(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		pkg := path.Dir(filepath.ToSlash(rel))
		layer := layerOf(pkg)
		if layer == "" {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range f.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if local, ok := strings.CutPrefix(imp, module); ok {
				if !permits(layer, local) {
					t.Errorf("%s must not import %s", pkg, local)
				}
			} else if layer == "internal/domain" && strings.Contains(strings.Split(imp, "/")[0], ".") {
				t.Errorf("%s must not import third-party package %s", pkg, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func permits(layer, imp string) bool {
	for _, prefix := range allowed[layer] {
		if imp == prefix || strings.HasPrefix(imp, prefix+"/") {
			return true
		}
	}
	return false
}
