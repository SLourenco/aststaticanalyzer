package golang

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/SLourenco/aststaticanalyzer/domain"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

type staticLoggerRule struct {
	supportedLoggers map[string]bool
}

func (s staticLoggerRule) analyzeNode(pkg *packages.Package, n ast.Node) *domain.Finding {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return nil
	}

	fn, ok := typeutil.Callee(pkg.TypesInfo, call).(*types.Func)
	if !ok {
		return nil
	}
	if !s.findLogger(fn) {
		return nil
	}
	reason, msg := s.evaluateMessage(pkg.TypesInfo, call)
	if reason == "" {
		return nil
	}
	pos := pkg.Fset.Position(msg.Pos())
	return &domain.Finding{
		Language: "go",
		File:     pos.Filename,
		Line:     pos.Line,
		Column:   pos.Column,
		Callee:   fn.FullName(),
		Message:  types.ExprString(msg),
		Reason:   reason,
	}
}

func (s staticLoggerRule) findLogger(fn *types.Func) bool {
	if fn.Pkg() == nil || fn.Pkg().Path() == "testing" {
		return false
	}

	p := fn.Pkg().Path()
	if i := strings.LastIndex(p, "/vendor/"); i >= 0 {
		p = p[i+len("/vendor/"):]
	} else {
		p = strings.TrimPrefix(p, "vendor/")
	}

	_, ok := s.supportedLoggers[p]
	return ok
}

// evaluateMessage checks if all arguments of a message are determined at compile time
func (s staticLoggerRule) evaluateMessage(info *types.Info, call *ast.CallExpr) (string, ast.Expr) {
	if len(call.Args) == 0 {
		// call with no inputs -- invalid call
		return "", nil
	}

	args := call.Args
	static := true
	for _, arg := range args {
		// Value is filled if expression is known at compile time
		expType, ok := info.Types[arg]
		if !ok || expType.Value == nil {
			static = false
		}
	}
	if static {
		return "static log", args[0]
	}
	return "", nil
}

func newStaticLoggerRule() staticLoggerRule {
	return staticLoggerRule{
		supportedLoggers: map[string]bool{
			"log":                           true,
			"log/slog":                      true,
			"go.uber.org/zap":               true,
			"github.com/go-logr/logr":       true,
			"github.com/sirupsen/logrus":    true,
			"github.com/rs/zerolog":         true,
			"k8s.io/klog/v2":                true,
			"k8s.io/klog":                   true,
			"github.com/golang/glog":        true,
			"github.com/hashicorp/go-hclog": true,
		},
	}
}
