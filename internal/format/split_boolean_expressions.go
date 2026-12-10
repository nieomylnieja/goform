package format

import (
	"bytes"
	"go/ast"
	"go/token"
)

type splitBooleanExpressionsRule struct{}

func (splitBooleanExpressionsRule) edits(s source) []edit {
	var edits []edit
	var measureFrom token.Pos
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		if node.Pos() < measureFrom {
			return false
		}
		expr, ok := booleanBinary(node)
		if !ok || s.line(expr.Pos()) == s.line(expr.End()) {
			return true
		}
		if _, parentIsBoolean := booleanBinary(stack[len(stack)-1]); parentIsBoolean {
			return true
		}
		changes := splitBooleanExpression(s, expr)
		if len(changes) == 0 || !s.allows(changes) {
			return true
		}
		edits = append(edits, changes...)
		// Measure nested and neighboring expressions after their lines move.
		measureFrom = s.lineEnd(s.line(expr.End())) + 1
		return false
	})
	return edits
}

type booleanOperand struct {
	expr        ast.Expr
	operatorEnd token.Pos
}

func splitBooleanExpression(s source, expr *ast.BinaryExpr) []edit {
	operands := appendBooleanOperands(nil, expr, token.NoPos)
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

func appendBooleanOperands(operands []booleanOperand, expr ast.Expr, operatorEnd token.Pos) []booleanOperand {
	if binary, ok := booleanBinary(expr); ok {
		operands = appendBooleanOperands(operands, binary.X, operatorEnd)
		return appendBooleanOperands(operands, binary.Y, binary.OpPos+2)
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
