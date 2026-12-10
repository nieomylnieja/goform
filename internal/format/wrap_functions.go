package format

import (
	"bytes"
	"go/ast"
	"go/token"
	"slices"
	"strings"
	"unicode/utf8"
)

const lineLimit = 120

type wrapFunctionsRule struct{}

func (r wrapFunctionsRule) edits(s source) []edit {
	var inlineCallStarts []token.Pos
	for node := range ast.Preorder(s.tree) {
		// A later call can shorten its opening line only when an argument starts on that line.
		if call, ok := node.(*ast.CallExpr); ok && len(call.Args) > 0 &&
			s.line(call.Pos()) == s.line(call.Args[0].Pos()) {
			inlineCallStarts = append(inlineCallStarts, call.Pos())
		}
	}
	slices.Sort(inlineCallStarts)

	var edits []edit
	var measureFrom token.Pos
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		if node.Pos() < measureFrom {
			return false
		}
		var changes []edit
		switch n := node.(type) {
		case *ast.FuncDecl:
			changes = r.wrapSignature(s, n.Type, n.Body)
		case *ast.FuncLit:
			changes = r.wrapSignature(s, n.Type, n.Body)
		case *ast.FuncType:
			switch stack[len(stack)-1].(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				return true
			}
			changes = r.wrapSignature(s, n, nil)
		case *ast.CallExpr:
			args := r.callArguments(n)
			if r.needsWrap(s, args, r.callLineEnd(s, n.End(), inlineCallStarts)) {
				changes = args.wrap(s)
			}
		}
		if len(changes) == 0 || !s.allows(changes) {
			return true
		}
		edits = append(edits, changes...)
		// Measure nested and neighboring lists after the current line moves.
		measureFrom = s.lineEnd(s.line(node.End())) + 1
		return false
	})
	return edits
}

func (wrapFunctionsRule) callLineEnd(s source, callEnd token.Pos, callStarts []token.Pos) token.Pos {
	end := s.lineEnd(s.line(callEnd))
	if next, _ := slices.BinarySearch(callStarts, callEnd); next < len(callStarts) {
		end = min(end, callStarts[next])
	}
	for _, comment := range slices.Backward(s.commentsBetween(callEnd, end)) {
		if comment.End() > end || len(bytes.TrimSpace(s.between(comment.End(), end))) > 0 {
			break
		}
		end = comment.Pos()
	}
	return callEnd + token.Pos(len(bytes.TrimRight(s.between(callEnd, end), " \t\r\n")))
}

func (r wrapFunctionsRule) wrapSignature(s source, sig *ast.FuncType, body *ast.BlockStmt) []edit {
	end := sig.End()
	if body != nil && s.line(body.Lbrace) == s.line(end) {
		end = body.Lbrace + 1
	}
	params := r.signatureFields(sig.Params)
	results := r.signatureFields(sig.Results)
	inline, width := r.compactResults(s, sig.Results, results, end)
	if r.needsWrap(s, params, end) || width > lineLimit {
		if edits := params.wrap(s); len(edits) > 0 {
			return edits
		}
	}
	if width > 0 && width <= lineLimit {
		return []edit{inline}
	}
	if r.needsWrap(s, results, end) {
		return results.wrap(s)
	}
	return nil
}

func (r wrapFunctionsRule) compactResults(
	s source,
	fields *ast.FieldList,
	list delimitedList,
	end token.Pos,
) (change edit, width int) {
	if !r.hasLineBreaks(s, list) || len(s.commentsBetween(list.open, list.close)) > 0 {
		return edit{}, 0
	}
	parts := make([]string, 0, len(fields.List))
	for _, field := range fields.List {
		if s.line(field.Pos()) != s.line(field.End()) {
			return edit{}, 0
		}
		parts = append(parts, string(s.between(field.Pos(), field.End())))
	}
	text := strings.Join(parts, ", ")
	width = r.columns(s.lineThrough(list.open, list.open+1)) + r.columns([]byte(text)) +
		r.columns(s.between(list.close, end))
	return edit{start: list.open + 1, end: list.close, text: text}, width
}

func (wrapFunctionsRule) callArguments(call *ast.CallExpr) delimitedList {
	list := delimitedList{open: call.Lparen, close: call.Rparen, items: make([]listItem, len(call.Args))}
	for i, arg := range call.Args {
		list.items[i] = listItem{start: arg.Pos(), end: arg.End()}
	}
	if call.Ellipsis.IsValid() {
		list.items[len(list.items)-1].end = call.Ellipsis + 3
	}
	return list
}

func (wrapFunctionsRule) signatureFields(fields *ast.FieldList) delimitedList {
	if fields == nil || !fields.Opening.IsValid() {
		return delimitedList{}
	}
	list := delimitedList{open: fields.Opening, close: fields.Closing, items: make([]listItem, 0, fields.NumFields())}
	for _, field := range fields.List {
		for i, name := range field.Names {
			if i == len(field.Names)-1 {
				list.items = append(list.items, listItem{start: name.Pos(), end: field.End()})
			} else {
				list.items = append(list.items, listItem{start: name.Pos(), end: name.End(), sharedType: field.Type})
			}
		}
		if len(field.Names) == 0 {
			list.items = append(list.items, listItem{start: field.Pos(), end: field.End()})
		}
	}
	return list
}

func (wrapFunctionsRule) hasLineBreaks(s source, list delimitedList) bool {
	if len(list.items) == 0 {
		return false
	}
	previous := list.open
	for _, item := range list.items {
		if s.line(previous) != s.line(item.start) {
			return true
		}
		previous = item.end
	}
	return s.line(previous) != s.line(list.close)
}

func (r wrapFunctionsRule) needsWrap(s source, list delimitedList, end token.Pos) bool {
	if r.hasLineBreaks(s, list) {
		return true
	}
	for _, item := range list.items {
		if r.columns(s.lineThrough(item.start, end)) > lineLimit ||
			r.columns(s.lineThrough(item.end, end)) > lineLimit {
			return true
		}
	}
	return false
}

func (wrapFunctionsRule) columns(line []byte) int {
	line = bytes.TrimSuffix(line, []byte{'\r'})
	return utf8.RuneCount(line) + 7*bytes.Count(line, []byte{'\t'})
}
