package domain

import (
	"context"
	"fmt"
)

// Finding represents a finding of the tool
type Finding struct {
	Language string // e.g. "go"
	File     string // relative to the analysed root
	Line     int
	Column   int
	Callee   string // fully qualified function, e.g. "(*go.uber.org/zap.Logger).Info"
	Message  string // source text of the offending message expression
	Reason   string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d:%d: [%s] %s: %s: %s", f.File, f.Line, f.Column, f.Language, f.Callee, f.Reason, f.Message)
}

// LanguageParser defines a language parser
type LanguageParser interface {
	Name() string
	// CanParse reports whether root contains code this parser can parse
	CanParse(root string) bool
	// Analyze for all files under root
	Analyze(ctx context.Context, root string) ([]Finding, error)
}
