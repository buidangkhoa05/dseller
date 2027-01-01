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
	"strconv"
	"strings"
	"testing"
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
