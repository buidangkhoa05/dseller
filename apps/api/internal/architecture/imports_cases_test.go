package architecture_test

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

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
