// Package architecture_test checks the module rules in docs/product/architecture.md.
package architecture_test

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	apiRoot = "../.."

	// programDir may import everything. The packages below it may not: other
	// packages could import them, and reach a module that way.
	programDir = "cmd/server"

	modulesReason = "only modules and cmd/server (not the packages below it) may import a module; " +
		"internal/platform never does"
	marketplaceReason = "only cmd/server (not the packages below it) may import marketplace; " +
		"another module defines the interface it needs, and cmd/server passes in the implementation"
)

// importRule says that only the target itself, with its subfolders, and programDir
// may import the target.
type importRule struct {
	target string
	reason string
}

var rules = []importRule{
	{target: "internal/modules", reason: modulesReason},
	{target: "internal/modules/marketplace", reason: marketplaceReason},
}

// Only the plain form is accepted, so that a path that is read wrongly cannot
// switch the check off. \x60 is a backquote.
var moduleLine = regexp.MustCompile(`(?m)^module[ \t]+([^\s"()\x60]+)\s*$`)

func TestCodeFollowsTheModuleRules(t *testing.T) {
	source := os.DirFS(apiRoot)

	for _, rule := range rules {
		info, err := fs.Stat(source, rule.target)
		if err != nil || !info.IsDir() {
			t.Errorf("rule target %s is not a folder; update the rules (%v)", rule.target, err)
		}
	}

	violations, err := findViolations(source)
	if err != nil {
		t.Fatal(err)
	}

	for _, violation := range violations {
		t.Error(violation)
	}
}

func TestForbiddenImports(t *testing.T) {
	tests := map[string]struct {
		file     string
		imported string
		reasons  []string
	}{
		"platform to a module": {
			file:     "internal/platform/config/config.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"platform to marketplace breaks both rules": {
			file:     "internal/platform/config/config.go",
			imported: "internal/modules/marketplace/shopee",
			reasons:  []string{modulesReason, marketplaceReason},
		},
		"helper package": {
			file:     "internal/shared/shared.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"package below cmd/server": {
			file:     "cmd/server/wiring/wiring.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"second program": {
			file:     "cmd/worker/main.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"name that starts like platform": {
			file:     "internal/platformfoo/foo.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"name that starts like modules": {
			file:     "internal/modulesfoo/foo.go",
			imported: "internal/modules/catalog",
			reasons:  []string{modulesReason},
		},
		"neutral module to marketplace": {
			file:     "internal/modules/catalog/catalog.go",
			imported: "internal/modules/marketplace/shopee",
			reasons:  []string{marketplaceReason},
		},
		"marketplace package itself": {
			file:     "internal/modules/catalog/catalog.go",
			imported: "internal/modules/marketplace",
			reasons:  []string{marketplaceReason},
		},
		"new module, deep package": {
			file:     "internal/modules/billing/internal/store/sql/sql.go",
			imported: "internal/modules/marketplace/tiktokshop",
			reasons:  []string{marketplaceReason},
		},
		"name that starts like marketplace": {
			file:     "internal/modules/marketplacefoo/foo.go",
			imported: "internal/modules/marketplace/shopee",
			reasons:  []string{marketplaceReason},
		},
		"testdata": {
			file:     "internal/modules/catalog/testdata/example.go",
			imported: "internal/modules/marketplace/shopee",
			reasons:  []string{marketplaceReason},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var want []string
			for _, reason := range test.reasons {
				want = append(want, fmt.Sprintf("%s:3:8: %s imports %s: %s",
					test.file, path.Dir(test.file), test.imported, reason))
			}

			source := newSource(map[string]string{test.file: importing(test.imported)})

			expectViolations(t, source, want...)
		})
	}
}

func TestForbiddenImportInEveryFormAndFile(t *testing.T) {
	const dir = "internal/modules/catalog"

	tests := map[string]struct {
		file     string
		content  string
		position string
	}{
		"alias": {
			file:     "a.go",
			content:  "package a\n\nimport shop \"example.com/shop/internal/modules/marketplace/shopee\"\n",
			position: "3:8",
		},
		"blank": {
			file:     "a.go",
			content:  "package a\n\nimport _ \"example.com/shop/internal/modules/marketplace/shopee\"\n",
			position: "3:8",
		},
		"dot": {
			file:     "a.go",
			content:  "package a\n\nimport . \"example.com/shop/internal/modules/marketplace/shopee\"\n",
			position: "3:8",
		},
		"backquotes": {
			file:     "a.go",
			content:  "package a\n\nimport `example.com/shop/internal/modules/marketplace/shopee`\n",
			position: "3:8",
		},
		"import block": {
			file: "a.go",
			content: "package a\n\nimport (\n\t\"fmt\"\n\n" +
				"\t\"example.com/shop/internal/modules/marketplace/shopee\"\n)\n",
			position: "6:2",
		},
		"test file": {
			file:     "a_test.go",
			content:  importing("internal/modules/marketplace/shopee"),
			position: "3:8",
		},
		"file for another operating system": {
			file:     "a_windows.go",
			content:  importing("internal/modules/marketplace/shopee"),
			position: "3:8",
		},
		"integration tag": {
			file:     "a_test.go",
			content:  "//go:build integration\n\n" + importing("internal/modules/marketplace/shopee"),
			position: "5:8",
		},
		"ignore tag": {
			file:     "a.go",
			content:  "//go:build ignore\n\n" + importing("internal/modules/marketplace/shopee"),
			position: "5:8",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			file := path.Join(dir, test.file)
			want := fmt.Sprintf("%s:%s: %s imports internal/modules/marketplace/shopee: %s",
				file, test.position, dir, marketplaceReason)

			expectViolations(t, newSource(map[string]string{file: test.content}), want)
		})
	}
}

func TestAllowedImports(t *testing.T) {
	tests := map[string]struct {
		file    string
		content string
	}{
		"cmd/server to a module": {
			file:    "cmd/server/main.go",
			content: importing("internal/modules/catalog"),
		},
		"cmd/server to marketplace": {
			file:    "cmd/server/main.go",
			content: importing("internal/modules/marketplace/shopee"),
		},
		"module to module": {
			file:    "internal/modules/importer/importer.go",
			content: importing("internal/modules/catalog"),
		},
		"inside marketplace": {
			file:    "internal/modules/marketplace/shopee/shopee.go",
			content: importing("internal/modules/marketplace"),
		},
		"module to platform": {
			file:    "internal/modules/catalog/catalog.go",
			content: importing("internal/platform/database"),
		},
		"module whose name starts like marketplace": {
			file:    "internal/modules/catalog/catalog.go",
			content: importing("internal/modules/marketplacefoo"),
		},
		"another repository": {
			file:    "internal/platform/config/config.go",
			content: "package a\n\nimport \"example.com/other/internal/modules/catalog\"\n",
		},
		"another repository whose name starts the same": {
			file:    "internal/platform/config/config.go",
			content: "package a\n\nimport \"example.com/shopping/internal/modules/catalog\"\n",
		},
		"comment and string": {
			file: "internal/platform/config/config.go",
			content: "package a\n\n// import \"example.com/shop/internal/modules/catalog\"\n\n" +
				"const text = `import \"example.com/shop/internal/modules/catalog\"`\n",
		},
		"not a Go file": {
			file:    "internal/platform/config/notes.txt",
			content: importing("internal/modules/catalog"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			expectViolations(t, newSource(map[string]string{test.file: test.content}))
		})
	}
}

// The messages are written out here, because a developer must understand them
// without opening this file.
func TestAllViolationsAreReportedTogether(t *testing.T) {
	source := newSource(map[string]string{
		"internal/modules/catalog/doc.go":    importing("internal/modules/marketplace/shopee"),
		"internal/platform/config/config.go": importing("internal/modules/pricing"),
	})

	expectViolations(t, source,
		"internal/modules/catalog/doc.go:3:8: "+
			"internal/modules/catalog imports internal/modules/marketplace/shopee: "+
			"only cmd/server (not the packages below it) may import marketplace; "+
			"another module defines the interface it needs, and cmd/server passes in the implementation",
		"internal/platform/config/config.go:3:8: "+
			"internal/platform/config imports internal/modules/pricing: "+
			"only modules and cmd/server (not the packages below it) may import a module; "+
			"internal/platform never does",
	)
}

func TestWindowsLineEndings(t *testing.T) {
	source := newSource(map[string]string{
		"go.mod":                      "module example.com/shop\r\n\r\ngo 1.26\r\n",
		"internal/platform/a/file.go": "package a\r\n\r\nimport \"example.com/shop/internal/modules/catalog\"\r\n",
	})

	expectViolations(t, source, "internal/platform/a/file.go:3:8: "+
		"internal/platform/a imports internal/modules/catalog: "+modulesReason)
}

func TestUnreadableSourceIsAnError(t *testing.T) {
	const noPlainModuleLine = "go.mod has no plain \"module <path>\" line"

	tests := map[string]struct {
		file    string
		content string
		want    string
	}{
		"Go file": {
			file:    "internal/modules/catalog/catalog.go",
			content: "package catalog\n\nimport fmt\n",
			want:    "internal/modules/catalog/catalog.go:3:11",
		},
		"go.mod without a module line": {
			file:    "go.mod",
			content: "go 1.26\n",
			want:    noPlainModuleLine,
		},
		"quoted module path": {
			file:    "go.mod",
			content: "module \"example.com/shop\"\n",
			want:    noPlainModuleLine,
		},
		"module block": {
			file:    "go.mod",
			content: "module (\n\texample.com/shop\n)\n",
			want:    noPlainModuleLine,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := findViolations(newSource(map[string]string{test.file: test.content}))

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got error %v, want one containing %q", err, test.want)
			}
		})
	}
}

func TestMissingGoModIsAnError(t *testing.T) {
	_, err := findViolations(fstest.MapFS{})

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got error %v, want %v", err, fs.ErrNotExist)
	}
}

// newSource returns a source tree with a go.mod for the module example.com/shop
// and the given files, which may replace the go.mod.
func newSource(files map[string]string) fstest.MapFS {
	source := fstest.MapFS{"go.mod": {Data: []byte("module example.com/shop\n\ngo 1.26\n")}}
	for name, content := range files {
		source[name] = &fstest.MapFile{Data: []byte(content)}
	}

	return source
}

// importing returns a Go file that imports a package of the module example.com/shop.
func importing(dir string) string {
	return fmt.Sprintf("package a\n\nimport %q\n", "example.com/shop/"+dir)
}

func expectViolations(t *testing.T, source fs.FS, want ...string) {
	t.Helper()

	got, err := findViolations(source)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("got violations:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// findViolations parses the files instead of building them, so that it also sees
// test files and files behind any build tag or operating system.
func findViolations(source fs.FS) ([]string, error) {
	modulePath, err := readModulePath(source)
	if err != nil {
		return nil, err
	}

	var violations []string
	err = fs.WalkDir(source, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || path.Ext(file) != ".go" {
			return nil
		}

		found, err := checkFile(source, modulePath, file)
		violations = append(violations, found...)

		return err
	})

	return violations, err
}

func readModulePath(source fs.FS) (string, error) {
	content, err := fs.ReadFile(source, "go.mod")
	if err != nil {
		return "", fmt.Errorf("read the module path: %w", err)
	}

	match := moduleLine.FindSubmatch(content)
	if match == nil {
		return "", errors.New(`go.mod has no plain "module <path>" line`)
	}

	return string(match[1]), nil
}

func checkFile(source fs.FS, modulePath, file string) ([]string, error) {
	content, err := fs.ReadFile(source, file)
	if err != nil {
		return nil, err
	}

	positions := token.NewFileSet()
	parsed, err := parser.ParseFile(positions, file, content, parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("read imports: %w", err)
	}

	importer := path.Dir(file)

	var violations []string
	for _, spec := range parsed.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("read import in %s: %w", file, err)
		}

		imported, isOwn := strings.CutPrefix(importPath, modulePath+"/")
		if !isOwn {
			continue
		}

		for _, reason := range brokenRules(importer, imported) {
			violations = append(violations, fmt.Sprintf("%s: %s imports %s: %s",
				positions.Position(spec.Pos()), importer, imported, reason))
		}
	}

	return violations, nil
}

// brokenRules returns the reason of every rule that forbids the import.
func brokenRules(importer, imported string) []string {
	if importer == programDir {
		return nil
	}

	var reasons []string
	for _, rule := range rules {
		if isWithin(imported, rule.target) && !isWithin(importer, rule.target) {
			reasons = append(reasons, rule.reason)
		}
	}

	return reasons
}

// isWithin reports whether dir is parent or a folder below it.
func isWithin(dir, parent string) bool {
	return dir == parent || strings.HasPrefix(dir, parent+"/")
}
