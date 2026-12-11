package format

import (
	"bytes"
	"go/ast"
	"go/token"
)

type splitBooleanExpressions struct{}

func (splitBooleanExpressions) edits(s source) []editGroup {
	var groups []editGroup
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		expr, ok := booleanBinary(node)
		if !ok || s.line(expr.Pos()) == s.line(expr.End()) {
			return true
		}
		if parent, parentIsBoolean := booleanBinary(stack[len(stack)-1]); parentIsBoolean && parent.Op == expr.Op {
			return true
		}
		changes := splitBooleanExpression(s, expr)
		if len(changes) == 0 {
			return true
		}
		groups = append(groups, editGroup{start: expr.Pos(), end: expr.End(), edits: changes})
		return true
	})
	return groups
}

type booleanOperand struct {
	expr        ast.Expr
	operatorEnd token.Pos
}

func splitBooleanExpression(s source, expr *ast.BinaryExpr) []edit {
	operands := appendBooleanOperands(nil, expr, token.NoPos, expr.Op)
	indent := s.indentation(expr.Pos()) + "\t"
	for _, operand := range operands {
		if s.line(operand.operatorEnd) != s.line(operand.expr.Pos()) {
			indent = s.indentation(operand.expr.Pos())
			break
		}
	}
	lineBreak := s.newline() + indent
	var edits []edit
	for _, operand := range operands {
		start := operand.expr.Pos()
		if s.line(operand.operatorEnd) != s.line(start) {
			continue
		}
		gap := s.between(operand.operatorEnd, start)
		spaces := len(gap) - len(bytes.TrimLeft(gap, " \t"))
		edits = append(
			edits,
			edit{start: operand.operatorEnd, end: operand.operatorEnd + token.Pos(spaces), text: lineBreak},
		)
		edits = append(edits, s.reindentLines(start, operand.expr.End(), s.indentation(start), indent)...)
	}
	return edits
}

func appendBooleanOperands(
	operands []booleanOperand,
	expr ast.Expr,
	operatorEnd token.Pos,
	operator token.Token,
) []booleanOperand {
	if binary, ok := booleanBinary(expr); ok && binary.Op == operator {
		operands = appendBooleanOperands(operands, binary.X, operatorEnd, operator)
		return appendBooleanOperands(operands, binary.Y, binary.OpPos+2, operator)
	}
	if operatorEnd.IsValid() {
		return append(operands, booleanOperand{expr: expr, operatorEnd: operatorEnd})
	}
	return operands
}

func booleanBinary(node ast.Node) (*ast.BinaryExpr, bool) {
	expr, ok := node.(*ast.BinaryExpr)
	return expr, ok && (expr.Op == token.LAND || expr.Op == token.LOR)
}
