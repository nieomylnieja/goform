// Package structassert checks for consecutive field assertions on the same struct.
package structassert

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports runs of at least three Testify field assertions on one struct.
var Analyzer = &analysis.Analyzer{
	Name: "structassert",
	Doc:  "check for consecutive assertions on fields of one struct",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for node := range ast.Preorder(file) {
			switch node := node.(type) {
			case *ast.BlockStmt:
				checkStatements(pass, node.List)
			case *ast.CaseClause:
				checkStatements(pass, node.Body)
			case *ast.CommClause:
				checkStatements(pass, node.Body)
			}
		}
	}
	return nil, nil
}

type assertionRun struct {
	last  int
	count int
	start token.Pos
}

func checkStatements(pass *analysis.Pass, statements []ast.Stmt) {
	const minChecks = 3
	runs := make(map[string]assertionRun)
	for i, statement := range statements {
		reported := false
		for _, arg := range assertionArgs(pass.TypesInfo, statement) {
			for _, owner := range appendFieldOwners(nil, pass.TypesInfo, arg) {
				run := runs[owner]
				if run.count == 0 || run.last < i-1 {
					run = assertionRun{last: i - 1, start: statement.Pos()}
				}
				if run.last == i {
					continue
				}
				run.last = i
				run.count++
				runs[owner] = run
				if run.count == minChecks && !reported {
					pass.Report(analysis.Diagnostic{
						Pos:     run.start,
						Message: "consider comparing the whole struct in one assertion",
					})
					reported = true
				}
			}
		}
	}
}

func assertionArgs(info *types.Info, statement ast.Stmt) []ast.Expr {
	expr, ok := statement.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil {
		return nil
	}
	switch fn.Pkg().Path() {
	case "github.com/stretchr/testify/assert", "github.com/stretchr/testify/require":
	default:
		return nil
	}

	name := strings.TrimSuffix(fn.Name(), "f")
	sig := fn.Signature()
	if !sig.Variadic() || name == "Fail" || name == "FailNow" {
		return nil
	}

	// Testify puts the optional message arguments after the assertion operands.
	start, end := 0, sig.Params().Len()-1
	if name != fn.Name() {
		end--
	}
	switch name {
	case "Eventually", "EventuallyWithT", "Never":
		end -= 2 // Exclude the timeout and polling interval.
	case "InDelta", "InDeltaMapValues", "InDeltaSlice", "InEpsilon", "InEpsilonSlice", "WithinDuration":
		end-- // Exclude the tolerance.
	}
	if sig.Recv() == nil {
		start = 1 // The first argument is the test context.
	} else if info.TypeOf(call.Fun).(*types.Signature).Params().Len() > sig.Params().Len() {
		start, end = 1, end+1 // A method expression takes the receiver as its first argument.
	}
	if end <= start || end > len(call.Args) {
		return nil
	}
	return call.Args[start:end]
}

func appendFieldOwners(owners []string, info *types.Info, expr ast.Expr) []string {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.BinaryExpr:
		owners = appendFieldOwners(owners, info, expr.X)
		return appendFieldOwners(owners, info, expr.Y)
	case *ast.UnaryExpr:
		return appendFieldOwners(owners, info, expr.X)
	case *ast.StarExpr:
		return appendFieldOwners(owners, info, expr.X)
	case *ast.IndexExpr:
		return appendFieldOwners(owners, info, expr.X)
	case *ast.SliceExpr:
		return appendFieldOwners(owners, info, expr.X)
	case *ast.CallExpr:
		builtin, _ := typeutil.Callee(info, expr).(*types.Builtin)
		if info.Types[expr.Fun].IsType() || (builtin != nil && (builtin.Name() == "len" || builtin.Name() == "cap")) {
			return appendFieldOwners(owners, info, expr.Args[0])
		}
	case *ast.SelectorExpr:
		selection := info.Selections[expr]
		if selection == nil || selection.Kind() != types.FieldVal {
			return owners
		}
		owner := ast.Unparen(expr.X)
		if pointer, ok := owner.(*ast.StarExpr); ok {
			owner = pointer.X
		}
		if path := valuePath(owner); path != "" {
			return append(owners, path)
		}
	}
	return owners
}

// valuePath identifies repeated accesses to the same value within one statement list.
func valuePath(expr ast.Expr) string {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.BasicLit:
		return expr.Value
	case *ast.SelectorExpr:
		if base := valuePath(expr.X); base != "" {
			return base + "." + expr.Sel.Name
		}
	case *ast.IndexExpr:
		base, index := valuePath(expr.X), valuePath(expr.Index)
		if base != "" && index != "" {
			return base + "[" + index + "]"
		}
	case *ast.StarExpr:
		if pointer := valuePath(expr.X); pointer != "" {
			return "(*" + pointer + ")"
		}
	}
	return ""
}
