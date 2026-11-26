package golang

import (
	"go/ast"

	"github.com/SLourenco/aststaticanalyzer/domain"
	"golang.org/x/tools/go/packages"
)

type rule interface {
	analyzeNode(pkg *packages.Package, n ast.Node) *domain.Finding
}
