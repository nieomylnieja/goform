package format

import (
	"cmp"
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

type returnIfsToSwitch struct{}

func (returnIfsToSwitch) edits(s source) []editGroup {
	conditions := switchConditionTypes{importer: importer.Default()}
	var groups []editGroup
	for node := range ast.Preorder(s.tree) {
		var statements []ast.Stmt
		switch node := node.(type) {
		case *ast.BlockStmt:
			statements = node.List
		case *ast.CaseClause:
			statements = node.Body
		case *ast.CommClause:
			statements = node.Body
		}
		for _, candidate := range returnIfRuns(statements) {
			var run []*ast.IfStmt
			flush := func() {
				if len(run) >= 3 {
					start, end := run[0].Pos(), run[len(run)-1].End()
					groups = append(groups, editGroup{
						start: start, end: end,
						edits: []edit{{start: start, end: end, text: rewriteReturnIfs(s, run)}},
					})
				}
				run = nil
			}
			for _, stmt := range candidate {
				if !conditions.returnCondition(s, stmt.Cond) {
					flush()
					continue
				}
				run = append(run, stmt)
			}
			flush()
		}
	}
	// An outer statement list can contain runs that follow candidates in nested lists.
	slices.SortStableFunc(groups, func(a, b editGroup) int { return cmp.Compare(a.start, b.start) })
	return groups
}

func returnIfRuns(statements []ast.Stmt) [][]*ast.IfStmt {
	var runs [][]*ast.IfStmt
	var run []*ast.IfStmt
	for _, statement := range statements {
		stmt, ok := statement.(*ast.IfStmt)
		if ok && endsWithReturn(stmt) && !hasOuterBreak(stmt) {
			run = append(run, stmt)
			continue
		}
		if len(run) >= 3 {
			runs = append(runs, run)
		}
		run = nil
	}
	if len(run) >= 3 {
		runs = append(runs, run)
	}
	return runs
}

func endsWithReturn(stmt *ast.IfStmt) bool {
	if stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) == 0 {
		return false
	}
	_, ok := stmt.Body.List[len(stmt.Body.List)-1].(*ast.ReturnStmt)
	return ok
}

func (c *switchConditionTypes) returnCondition(s source, expr ast.Expr) bool {
	if isUntypedBoolean(expr) {
		return true
	}
	switch expr := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		return expr.Op == token.NOT && c.returnCondition(s, expr.X)
	case *ast.BinaryExpr:
		return (expr.Op == token.LAND || expr.Op == token.LOR) &&
			c.returnCondition(s, expr.X) && c.returnCondition(s, expr.Y)
	case *ast.CallExpr:
		selector, ok := ast.Unparen(expr.Fun).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		name, ok := selector.X.(*ast.Ident)
		if !ok {
			return false
		}
		c.resolve(s)
		if _, ok := c.info.Uses[name].(*types.PkgName); !ok {
			return false
		}
		function, ok := c.info.Uses[selector.Sel].(*types.Func)
		if !ok {
			return false
		}
		signature := function.Type().(*types.Signature)
		return signature.TypeParams().Len() == 0 && signature.Results().Len() == 1 &&
			types.Identical(signature.Results().At(0).Type(), types.Typ[types.Bool])
	default:
		// A sibling file can shadow bool, true, or false and invalidate file-only type inference.
		return false
	}
}

func rewriteReturnIfs(s source, run []*ast.IfStmt) string {
	indent := s.indentation(run[0].Pos())
	lineBreak := s.newline() + indent
	var out strings.Builder
	out.WriteString("switch {")
	for i, stmt := range run {
		if i > 0 {
			writeSwitchComments(&out, s, run[i-1].End(), stmt.Pos(), indent)
		}
		writeSwitchComments(&out, s, stmt.If+2, stmt.Cond.Pos(), indent)
		out.WriteString(lineBreak)
		out.WriteString("case ")
		end := switchConditionEnd(s, stmt)
		out.Write(s.between(stmt.Cond.Pos(), end))
		out.WriteByte(':')
		writeSwitchComments(&out, s, end, stmt.Body.Lbrace, indent)
		writeSwitchBlock(&out, s, stmt.Body, indent+"\t")
	}
	out.WriteString(lineBreak)
	out.WriteByte('}')
	return out.String()
}
