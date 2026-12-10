package lint

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

var assertCheckAnalyzer = &analysis.Analyzer{
	Name: "assertcheck",
	Doc:  "check for consecutive assertions on fields of one struct or entries of one map",
	Run:  runAssertCheck,
}

func runAssertCheck(pass *analysis.Pass) (any, error) {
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

type assertionOwner struct {
	path string
	kind string
}

func checkStatements(pass *analysis.Pass, statements []ast.Stmt) {
	const minChecks = 3
	runs := make(map[assertionOwner]assertionRun)
	for i, statement := range statements {
		reported := false
		for _, arg := range assertionArgs(pass.TypesInfo, statement) {
			for _, owner := range appendAssertionOwners(nil, pass.TypesInfo, arg, true) {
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
						Message: "consider comparing the whole " + owner.kind + " in one assertion",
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
	case "HTTPBodyContains", "HTTPBodyNotContains", "HTTPError", "HTTPRedirect", "HTTPStatusCode", "HTTPSuccess":
		start = 4 // Exclude the handler and the request parameters.
	}
	if sig.Recv() == nil {
		start++ // The first argument is the test context.
	} else if info.TypeOf(call.Fun).(*types.Signature).Params().Len() > sig.Params().Len() {
		start, end = start+1, end+1 // A method expression takes the receiver as its first argument.
	}
	if end <= start || end > len(call.Args) {
		return nil
	}
	return call.Args[start:end]
}

func appendAssertionOwners(
	owners []assertionOwner,
	info *types.Info,
	expr ast.Expr,
	includeFields bool,
) []assertionOwner {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.BinaryExpr:
		owners = appendAssertionOwners(owners, info, expr.X, includeFields)
		return appendAssertionOwners(owners, info, expr.Y, includeFields)
	case *ast.UnaryExpr:
		return appendAssertionOwners(owners, info, expr.X, includeFields)
	case *ast.StarExpr:
		return appendAssertionOwners(owners, info, expr.X, includeFields)
	case *ast.IndexExpr:
		// Only map indexes support the comma-ok form.
		if info.Types[expr].HasOk() {
			owners = appendOwner(owners, expr.X, "map")
		}
		return appendAssertionOwners(owners, info, expr.X, includeFields)
	case *ast.SliceExpr:
		return appendAssertionOwners(owners, info, expr.X, includeFields)
	case *ast.CallExpr:
		builtin, _ := typeutil.Callee(info, expr).(*types.Builtin)
		if info.Types[expr.Fun].IsType() || (builtin != nil && (builtin.Name() == "len" || builtin.Name() == "cap")) {
			return appendAssertionOwners(owners, info, expr.Args[0], includeFields)
		}
	case *ast.SelectorExpr:
		selection := info.Selections[expr]
		if includeFields && selection != nil && selection.Kind() == types.FieldVal {
			owner := ast.Unparen(expr.X)
			if pointer, ok := owner.(*ast.StarExpr); ok {
				owner = pointer.X
			}
			owners = appendOwner(owners, owner, "struct")
		}
		return appendAssertionOwners(owners, info, expr.X, false)
	}
	return owners
}

func appendOwner(owners []assertionOwner, expr ast.Expr, kind string) []assertionOwner {
	if path := valuePath(expr); path != "" {
		return append(owners, assertionOwner{path: path, kind: kind})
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
