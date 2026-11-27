package golang

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/SLourenco/aststaticanalyzer/domain"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

var (
	heuristicLoggerFnNames = []string{"Trace", "Debug", "Info", "Warn", "Error"}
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

	if _, ok := s.supportedLoggers[fmt.Sprintf("%s.%s", p, fn.Name())]; ok {
		return ok
	}

	// Try to detect custom loggers
	return strings.Contains(p, "/logger") && slices.Contains(heuristicLoggerFnNames, fn.Name())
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
	loggers := map[string]bool{}
	addLogger := func(pkg string, functions ...string) {
		for _, f := range functions {
			loggers[fmt.Sprintf("%s.%s", pkg, f)] = true
		}
	}

	addLogger("fmt", "Print", "Println", "Printf", "Fprint", "Fprintln", "Fprintf")
	addLogger("log", "Print", "Println", "Fatal", "Fatalln", "Panic", "Panicln", "Printf", "Fatalf", "Panicf")
	addLogger("log/slog", "Debug", "Info", "Warn", "Error", "DebugContext", "InfoContext", "WarnContext", "ErrorContext", "Log", "LogAttrs")
	addLogger("go.uber.org/zap", "Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal")
	addLogger("github.com/go-logr/logr", "Info", "Error")
	addLogger("github.com/sirupsen/logrus", "Trace", "Debug", "Info", "Print", "Warn", "Warning", "Error", "Fatal", "Panic")
	addLogger("github.com/rs/zerolog", "Msg", "Msgf")
	addLogger("k8s.io/klog/v2", "Info", "Warning", "Error", "Fatal", "Exit", "InfoS", "ErrorS")
	addLogger("k8s.io/klog", "Info", "Warning", "Error", "Fatal", "Exit", "InfoS", "ErrorS")
	addLogger("github.com/golang/glog", "Info", "Warning", "Error", "Fatal", "Exit", "InfoS", "ErrorS")
	addLogger("github.com/hashicorp/go-hclog", "Trace", "Debug", "Info", "Warn", "Error")

	return staticLoggerRule{
		supportedLoggers: loggers,
	}
}
