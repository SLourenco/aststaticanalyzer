package aststaticanalyzer

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/SLourenco/aststaticanalyzer/domain"
	"github.com/SLourenco/aststaticanalyzer/golang"
)

type Analyzer struct {
	Parsers []domain.LanguageParser
}

func New() Analyzer {
	return Analyzer{
		Parsers: []domain.LanguageParser{
			golang.NewParser(),
		},
	}
}

// Analyze runs the analyzer in the root dir and subfolders
func (a Analyzer) Analyze(ctx context.Context, root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("could not stat %q: %w", root, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", root)
	}

	var findings []domain.Finding
	var matched bool
	for _, parser := range a.Parsers {
		if !parser.CanParse(root) {
			continue
		}
		matched = true
		f, err := parser.Analyze(ctx, root)
		if err != nil {
			fmt.Printf("analyse %s: %v", parser.Name(), err)
			continue
		}
		findings = append(findings, f...)
	}
	if !matched {
		return fmt.Errorf("no supported language found in %q", root)
	}
	slices.SortFunc(findings, func(a, b domain.Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})

	for _, f := range findings {
		if _, err := fmt.Println(f); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d findings from static analyzer", len(findings))
	}
	return nil
}
