package format

import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/scanner"
	"go/token"
	"go/types"
	"strings"
)

type ifElseToSwitchRule struct{}

func (ifElseToSwitchRule) edits(s source) []edit {
	var conditions switchConditionTypes
	var edits []edit
	var measureFrom token.Pos
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		if node.Pos() < measureFrom {
			return false
		}
		stmt, ok := node.(*ast.IfStmt)
		if !ok || stmt.Else == nil || hasOuterBreak(stmt) {
			return true
		}
		if parent, ok := stack[len(stack)-1].(*ast.IfStmt); ok && parent.Else == stmt {
			return true
		}
		if !conditions.canSwitch(s, stmt) {
			return true
		}
		edits = append(
			edits,
			edit{start: stmt.Pos(), end: stmt.End(), text: rewriteIfElse(s, stmt, conditions.tag(s, stmt))},
		)
		measureFrom = s.lineEnd(s.line(stmt.End())) + 1
		return false
	})
	return edits
}

func hasOuterBreak(stmt *ast.IfStmt) bool {
	var found bool
	ast.PreorderStack(stmt, nil, func(node ast.Node, stack []ast.Node) bool {
		if found {
			return false
		}
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		branch, ok := node.(*ast.BranchStmt)
		if !ok || branch.Tok != token.BREAK || branch.Label != nil {
			return true
		}
		for _, parent := range stack {
			switch parent.(type) {
			case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
				return true
			}
		}
		// A new switch would capture this break instead of its enclosing loop, switch, or select.
		found = true
		return false
	})
	return found
}

func rewriteIfElse(s source, stmt *ast.IfStmt, tag switchTag) string {
	indent := s.indentation(stmt.Pos())
	newline := s.newline()
	lineBreak := newline + indent
	var out strings.Builder
	out.WriteString("switch")
	header := s.between(stmt.If+2, stmt.Cond.Pos())
	out.Write(header)
	if tag.value != nil {
		if len(header) == 0 {
			out.WriteByte(' ')
		}
		out.Write(s.between(tag.value.Pos(), tag.value.End()))
		out.WriteByte(' ')
	}
	out.WriteByte('{')
	for {
		out.WriteString(lineBreak)
		out.WriteString("case ")
		condition := stmt.Cond
		if value := tag.cases[stmt]; value != nil {
			condition = value
		}
		out.Write(s.between(condition.Pos(), switchExpressionEnd(s, condition, stmt.Body.Lbrace)))
		out.WriteByte(':')
		writeSwitchComments(&out, s, switchConditionEnd(s, stmt), stmt.Body.Lbrace, indent)
		writeSwitchBlock(&out, s, stmt.Body, indent+"\t")
		if stmt.Else == nil {
			break
		}
		writeSwitchComments(&out, s, stmt.Body.Rbrace+1, stmt.Else.Pos(), indent)
		switch next := stmt.Else.(type) {
		case *ast.IfStmt:
			if next.Init == nil {
				writeSwitchComments(&out, s, next.If+2, next.Cond.Pos(), indent)
				stmt = next
				continue
			}
			// An else-if initializer must run only after the preceding conditions fail.
			out.WriteString(lineBreak)
			out.WriteString("default:")
			writeSwitchBody(&out, s, next.Pos(), next.End(), s.indentation(next.Pos()), indent+"\t")
		case *ast.BlockStmt:
			out.WriteString(lineBreak)
			out.WriteString("default:")
			writeSwitchBlock(&out, s, next, indent+"\t")
		}
		break
	}
	out.WriteString(lineBreak)
	out.WriteByte('}')
	return out.String()
}

type switchConditionTypes struct {
	info types.Info
}

func (c *switchConditionTypes) resolve(s source) {
	if c.info.Types != nil {
		return
	}
	files := token.NewFileSet()
	files.AddExistingFiles(s.file)
	c.info.Types = make(map[ast.Expr]types.TypeAndValue)
	c.info.Uses = make(map[*ast.Ident]types.Object)
	config := types.Config{Error: func(error) {}}
	_, _ = config.Check(s.tree.Name.Name, files, []*ast.File{s.tree}, &c.info)
}

func (c *switchConditionTypes) canSwitch(s source, stmt *ast.IfStmt) bool {
	for {
		if !isUntypedBoolean(stmt.Cond) {
			c.resolve(s)
			typ := c.info.TypeOf(stmt.Cond)
			// A defined boolean cannot be used directly as a case in an expressionless switch.
			if !types.Identical(typ, types.Typ[types.Bool]) && !types.Identical(typ, types.Typ[types.UntypedBool]) {
				return false
			}
		}
		next, ok := stmt.Else.(*ast.IfStmt)
		if !ok {
			return true
		}
		stmt = next
	}
}

type switchTag struct {
	value *ast.Ident
	cases map[*ast.IfStmt]ast.Expr
}

func (c *switchConditionTypes) tag(s source, stmt *ast.IfStmt) switchTag {
	var tag switchTag
	var variable types.Object
	seen := make(map[string][]types.Type)
	for {
		equal, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
		if !ok || equal.Op != token.EQL || len(s.commentsBetween(stmt.Cond.Pos(), stmt.Body.Lbrace)) > 0 {
			return switchTag{}
		}
		c.resolve(s)
		name, value := c.equalityValue(equal.X, equal.Y)
		if name == nil {
			name, value = c.equalityValue(equal.Y, equal.X)
		}
		if name == nil {
			return switchTag{}
		}
		obj := c.info.Uses[name]
		if tag.value == nil {
			tag.value = name
			tag.cases = make(map[*ast.IfStmt]ast.Expr)
			variable = obj
		} else if obj != variable {
			return switchTag{}
		}
		caseValue := c.info.Types[value]
		key := caseValue.Value
		if number := constant.ToComplex(key); number.Kind() != constant.Unknown {
			key = number
		}
		// Equal constants can be legal in an if chain but duplicate cases can make a switch invalid.
		caseKey := key.ExactString()
		caseType := variable.Type()
		if _, ok := variable.Type().Underlying().(*types.Interface); ok {
			caseType = types.Default(caseValue.Type)
		}
		for _, seenType := range seen[caseKey] {
			if types.Identical(caseType, seenType) {
				return switchTag{}
			}
		}
		seen[caseKey] = append(seen[caseKey], caseType)
		tag.cases[stmt] = value
		next, ok := stmt.Else.(*ast.IfStmt)
		if !ok || next.Init != nil {
			return tag
		}
		stmt = next
	}
}

func (c *switchConditionTypes) equalityValue(variable, value ast.Expr) (*ast.Ident, ast.Expr) {
	name, ok := ast.Unparen(variable).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	obj, ok := c.info.Uses[name].(*types.Var)
	if !ok || obj.Type().Underlying() == types.Typ[types.Invalid] ||
		!types.Comparable(obj.Type()) || c.info.Types[value].Value == nil {
		return nil, nil
	}
	for node := range ast.Preorder(value) {
		if _, ok := node.(*ast.CallExpr); ok {
			// A builtin inferred from this file can be a function with side effects in another file.
			return nil, nil
		}
	}
	// Constant cases cannot change the variable between comparisons. Calls and other reads stay expressionless.
	return name, value
}

func isUntypedBoolean(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.BinaryExpr:
		switch expr.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return true
		case token.LAND, token.LOR:
			return isUntypedBoolean(expr.X) && isUntypedBoolean(expr.Y)
		default:
			return false
		}
	case *ast.ParenExpr:
		return isUntypedBoolean(expr.X)
	case *ast.UnaryExpr:
		return expr.Op == token.NOT && isUntypedBoolean(expr.X)
	}
	return false
}

func switchConditionEnd(s source, stmt *ast.IfStmt) token.Pos {
	return switchExpressionEnd(s, stmt.Cond, stmt.Body.Lbrace)
}

func switchExpressionEnd(s source, expr ast.Expr, limit token.Pos) token.Pos {
	switch expr := expr.(type) {
	case *ast.BinaryExpr:
		return switchExpressionEnd(s, expr.Y, limit)
	case *ast.UnaryExpr:
		return switchExpressionEnd(s, expr.X, limit)
	case *ast.BasicLit:
		if expr.Kind != token.STRING || !strings.HasPrefix(expr.Value, "`") {
			return expr.End()
		}
	default:
		return expr.End()
	}
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(s.between(expr.Pos(), limit)))
	scan.Init(file, s.between(expr.Pos(), limit), nil, 0)
	scan.Scan()
	// AST token ends omit carriage returns inside raw strings.
	return expr.Pos() + token.Pos(file.Offset(scan.End()))
}

func writeSwitchBlock(out *strings.Builder, s source, block *ast.BlockStmt, indent string) {
	if len(block.List) > 0 {
		last := block.List[len(block.List)-1]
		for {
			label, ok := last.(*ast.LabeledStmt)
			if !ok {
				break
			}
			last = label.Stmt
		}
		if empty, ok := last.(*ast.EmptyStmt); ok && empty.Implicit {
			// A trailing label needs the closing brace to supply its empty statement.
			writeSwitchBody(out, s, block.Pos(), block.End(), s.indentation(block.Pos()), indent)
			return
		}
	}
	writeSwitchBody(out, s, block.Lbrace+1, block.Rbrace, s.indentation(block.Lbrace)+"\t", indent)
}

func writeSwitchBody(out *strings.Builder, s source, start, end token.Pos, oldIndent, indent string) {
	text := s.between(start, end)
	trimmed := bytes.Trim(text, " \t\r\n")
	if len(trimmed) == 0 {
		return
	}
	start += token.Pos(len(text) - len(bytes.TrimLeft(text, " \t\r\n")))
	end = start + token.Pos(len(trimmed))
	out.WriteString(s.newline())
	if !columnOneComment(s, start) {
		out.WriteString(indent)
	}
	out.Write(s.applyBetween(start, end, s.reindentLines(start, end, oldIndent, indent)))
}

func writeSwitchComments(out *strings.Builder, s source, start, end token.Pos, indent string) {
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(s.between(start, end)))
	scan.Init(file, s.between(start, end), nil, scanner.ScanComments)
	for pos, tok, _ := scan.Scan(); tok != token.EOF; pos, tok, _ = scan.Scan() {
		if tok != token.COMMENT {
			continue
		}
		first := start + token.Pos(file.Offset(pos))
		last := start + token.Pos(file.Offset(scan.End()))
		out.WriteString(s.newline())
		if !columnOneComment(s, first) {
			if indent == "" {
				// Do not activate a directive that originally appeared after another token.
				out.WriteByte(' ')
			} else {
				out.WriteString(indent)
			}
		}
		text := s.between(first, last)
		if bytes.HasPrefix(text, []byte("//")) && last < s.file.End() && s.between(last, last+1)[0] == '\n' {
			text = bytes.TrimSuffix(text, []byte{'\r'})
		}
		out.Write(text)
	}
}

func columnOneComment(s source, pos token.Pos) bool {
	return pos == s.file.LineStart(s.line(pos)) &&
		bytes.HasPrefix(s.between(pos, min(pos+2, s.file.End())), []byte{'/'})
}
