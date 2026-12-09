package format

import (
	"bytes"
	"go/ast"
	"go/scanner"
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
				changes = r.wrapList(s, args)
			}
		}
		if len(changes) == 0 {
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
		if edits := r.wrapList(s, params); len(edits) > 0 {
			return edits
		}
	}
	if width > 0 && width <= lineLimit {
		return []edit{inline}
	}
	if r.needsWrap(s, results, end) {
		return r.wrapList(s, results)
	}
	return nil
}

func (r wrapFunctionsRule) compactResults(
	s source,
	fields *ast.FieldList,
	list argumentList,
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

type argumentList struct {
	open, close token.Pos
	items       []argument
}

type argument struct {
	start, end token.Pos
	sharedType ast.Expr
}

func (wrapFunctionsRule) callArguments(call *ast.CallExpr) argumentList {
	list := argumentList{open: call.Lparen, close: call.Rparen, items: make([]argument, len(call.Args))}
	for i, arg := range call.Args {
		list.items[i] = argument{start: arg.Pos(), end: arg.End()}
	}
	if call.Ellipsis.IsValid() {
		list.items[len(list.items)-1].end = call.Ellipsis + 3
	}
	return list
}

func (wrapFunctionsRule) signatureFields(fields *ast.FieldList) argumentList {
	if fields == nil || !fields.Opening.IsValid() {
		return argumentList{}
	}
	list := argumentList{open: fields.Opening, close: fields.Closing, items: make(
		[]argument,
		0,
		fields.NumFields(),
	)}
	for _, field := range fields.List {
		for i, name := range field.Names {
			if i == len(field.Names)-1 {
				list.items = append(list.items, argument{start: name.Pos(), end: field.End()})
			} else {
				list.items = append(
					list.items,
					argument{start: name.Pos(), end: name.End(), sharedType: field.Type},
				)
			}
		}
		if len(field.Names) == 0 {
			list.items = append(list.items, argument{start: field.Pos(), end: field.End()})
		}
	}
	return list
}

func (wrapFunctionsRule) hasLineBreaks(s source, list argumentList) bool {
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

func (r wrapFunctionsRule) needsWrap(s source, list argumentList, end token.Pos) bool {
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

func (r wrapFunctionsRule) wrapList(s source, list argumentList) []edit {
	if len(list.items) == 0 {
		return nil
	}
	indent := s.indentation(list.open)
	itemIndent := indent + "\t"
	newline := s.newline()
	var edits, alignment []edit
	previous := list.open
	for i, item := range list.items {
		oldIndent := s.indentation(item.start)
		if s.line(previous) == s.line(item.start) {
			pos := item.start
			if i == 0 {
				pos = list.open + 1
			} else if comma := r.commaEnd(s, previous, item.start); comma.IsValid() {
				pos = comma
			}
			gap := s.between(pos, item.start)
			spaces := len(gap) - len(bytes.TrimLeft(gap, " \t"))
			edits = append(
				edits,
				edit{start: pos, end: pos + token.Pos(spaces), text: newline + itemIndent},
			)
			edits = append(edits, r.reindentLines(s, item.start, item.end, oldIndent, itemIndent)...)
		} else if start := s.file.LineStart(s.line(item.start)); oldIndent != itemIndent &&
			start+token.Pos(len(oldIndent)) == item.start {
			alignment = append(alignment, edit{start: start, end: item.start, text: itemIndent})
			alignment = append(
				alignment,
				r.reindentLines(s, item.start, item.end, oldIndent, itemIndent)...,
			)
		}
		if item.sharedType != nil {
			typ := r.copyType(s, item.sharedType, itemIndent)
			edits = append(edits, edit{start: item.end, end: item.end, text: " " + typ})
		}
		previous = item.end
	}
	if s.line(previous) == s.line(list.close) {
		if !r.commaEnd(s, previous, list.close).IsValid() {
			edits = append(edits, edit{start: previous, end: previous, text: ","})
		}
		gap := s.between(previous, list.close)
		spaces := len(gap) - len(bytes.TrimRight(gap, " \t"))
		start := list.close - token.Pos(spaces)
		edits = append(edits, edit{start: start, end: list.close, text: newline + indent})
	}
	if len(edits) == 0 {
		return nil
	}
	return append(edits, alignment...)
}

func (wrapFunctionsRule) reindentLines(s source, start, end token.Pos, oldIndent, indent string) []edit {
	if oldIndent == indent || s.line(start) == s.line(end) {
		return nil
	}
	src := s.between(start, end)
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(src))
	scan.Init(file, src, nil, scanner.ScanComments)

	var edits []edit
	nextLine := s.line(start) + 1
	for pos, tok, _ := scan.Scan(); tok != token.EOF; pos, tok, _ = scan.Scan() {
		first := start + token.Pos(file.Offset(pos))
		last := start + token.Pos(file.Offset(scan.End())) - 1
		if line := s.line(first); line >= nextLine {
			lineStart := s.file.LineStart(line)
			// A column-one comment may be a directive.
			if (tok != token.COMMENT || first != lineStart) &&
				bytes.HasPrefix(s.between(lineStart, first), []byte(oldIndent)) {
				edits = append(
					edits,
					edit{start: lineStart, end: lineStart + token.Pos(
						len(oldIndent),
					), text: indent},
				)
			}
		}
		// A line inside a raw string or a block comment is part of the token.
		nextLine = max(nextLine, s.line(max(first, last))+1)
	}
	return edits
}

func (r wrapFunctionsRule) copyType(s source, typ ast.Expr, indent string) string {
	src := s.between(typ.Pos(), typ.End())
	if edits := r.reindentLines(s, typ.Pos(), typ.End(), s.indentation(typ.Pos()), indent); len(edits) > 0 {
		src = s.applyBetween(typ.Pos(), typ.End(), edits)
	}
	if len(s.commentsBetween(typ.Pos(), typ.End())) == 0 {
		return string(src)
	}
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(src))
	scan.Init(file, src, nil, scanner.ScanComments)

	var text bytes.Buffer
	var offset int
	for pos, tok, _ := scan.Scan(); tok != token.EOF; pos, tok, _ = scan.Scan() {
		if tok != token.COMMENT {
			continue
		}
		start, end := file.Offset(pos), file.Offset(scan.End())
		text.Write(src[offset:start])
		offset = end
		if breakAt := bytes.IndexByte(src[end:], '\n'); breakAt >= 0 &&
			len(bytes.TrimSpace(src[end:end+breakAt])) == 0 {
			text.Truncate(len(bytes.TrimRight(text.Bytes(), " \t")))
			lineEnd := end + breakAt
			if bytes.HasSuffix(text.Bytes(), []byte{'\n'}) {
				offset = lineEnd + 1
				continue
			}
			offset = lineEnd
			if src[offset-1] == '\r' {
				offset--
			}
			continue
		}
		if bytes.ContainsRune(src[start:end], '\n') {
			text.Truncate(len(bytes.TrimRight(text.Bytes(), " \t")))
			text.WriteString(s.newline())
			lastLine := src[bytes.LastIndexByte(src[:end], '\n')+1 : end]
			text.Write(lastLine[:len(lastLine)-len(bytes.TrimLeft(lastLine, " \t"))])
			offset = len(src) - len(bytes.TrimLeft(src[end:], " \t"))
			continue
		}
		if len(bytes.TrimRight(text.Bytes(), " \t")) == text.Len() &&
			len(bytes.TrimLeft(src[end:], " \t")) == len(src)-end {
			text.WriteByte(' ')
		}
	}
	text.Write(src[offset:])
	return text.String()
}

func (wrapFunctionsRule) commaEnd(s source, start, end token.Pos) token.Pos {
	gap := s.between(start, end)
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(gap))
	scan.Init(file, gap, nil, 0)
	_, tok, _ := scan.Scan()
	if tok != token.COMMA {
		return token.NoPos
	}
	return start + token.Pos(file.Offset(scan.End()))
}

func (wrapFunctionsRule) columns(line []byte) int {
	line = bytes.TrimSuffix(line, []byte{'\r'})
	return utf8.RuneCount(line) + 7*bytes.Count(line, []byte{'\t'})
}
