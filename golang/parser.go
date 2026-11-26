package golang

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"io/fs"
	"path/filepath"

	"github.com/SLourenco/aststaticanalyzer/domain"
	"github.com/SLourenco/aststaticanalyzer/utils"
	"golang.org/x/tools/go/packages"
)

var skipDirs = []string{"vendor", "node_modules", "testdata"}

type parser struct {
	rules []rule
}

func (g parser) Name() string {
	return "golang-parser"
}

func (g parser) CanParse(root string) bool {
	found := false
	err := utils.WalkFiles(root, func(path string, d fs.DirEntry) error {
		if d.Name() == "go.mod" {
			found = true
			return fs.SkipAll
		}
		return nil
	}, skipDirs...)
	if err != nil {
		fmt.Printf("could not parse folder: %v", err)
	}
	return found
}

func (g parser) Analyze(ctx context.Context, root string) ([]domain.Finding, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var modules []string
	err = utils.WalkFiles(root, func(path string, d fs.DirEntry) error {
		if d.Name() == "go.mod" {
			modules = append(modules, filepath.Dir(path))
		}
		return nil
	}, skipDirs...)
	if err != nil {
		return nil, err
	}

	var findings []domain.Finding
	var errs []error
	for _, mod := range modules {
		f, modErr := g.analyzeModule(ctx, mod)
		if modErr != nil {
			errs = append(errs, modErr)
			continue
		}
		findings = append(findings, f...)
	}

	return findings, errors.Join(errs...)
}

func (g parser) analyzeModule(ctx context.Context, root string) ([]domain.Finding, error) {
	var findings []domain.Finding
	seenFinding := map[string]bool{}
	seenWarn := map[string]bool{}
	pkgs, err := packages.Load(&packages.Config{
		Context: ctx,
		Dir:     root,
		Mode:    packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Tests:   true,
	}, "./...")
	if err != nil {
		return nil, fmt.Errorf("could not load packages in %s: %w", root, err)
	}
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			if msg := e.Error(); !seenWarn[msg] {
				seenWarn[msg] = true
				fmt.Printf("warning: %s", msg)
			}
		}
		if pkg.TypesInfo == nil {
			continue
		}

		for _, f := range g.parsePackage(pkg) {
			if rel, err := filepath.Rel(root, f.File); err == nil {
				f.File = rel
			}
			key := fmt.Sprintf("%s:%d:%d", f.File, f.Line, f.Column)
			if seenFinding[key] {
				continue
			}
			seenFinding[key] = true
			findings = append(findings, f)
		}
	}
	return findings, nil
}

func (g parser) parsePackage(pkg *packages.Package) []domain.Finding {
	var findings []domain.Finding
	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			for _, r := range g.rules {
				if f := r.analyzeNode(pkg, n); f != nil {
					findings = append(findings, *f)
				}
			}
			return true
		})
	}
	return findings
}

func NewParser() domain.LanguageParser {
	return parser{
		rules: []rule{
			newStaticLoggerRule(),
		},
	}
}
