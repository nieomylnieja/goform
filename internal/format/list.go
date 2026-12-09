package format

import (
	"bytes"
	"go/ast"
	"go/scanner"
	"go/token"
)

type delimitedList struct {
	open, close token.Pos
	items       []listItem
}

type listItem struct {
	start, end token.Pos
	sharedType ast.Expr
}

func (list delimitedList) wrap(s source) []edit {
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
			} else if comma := s.commaEnd(previous, item.start); comma.IsValid() {
				pos = comma
			}
			gap := s.between(pos, item.start)
			spaces := len(gap) - len(bytes.TrimLeft(gap, " \t"))
			edits = append(edits, edit{start: pos, end: pos + token.Pos(spaces), text: newline + itemIndent})
			edits = append(edits, s.reindentLines(item.start, item.end, oldIndent, itemIndent)...)
		} else if start := s.file.LineStart(s.line(item.start)); oldIndent != itemIndent &&
			start+token.Pos(len(oldIndent)) == item.start {
			alignment = append(alignment, edit{start: start, end: item.start, text: itemIndent})
			alignment = append(alignment, s.reindentLines(item.start, item.end, oldIndent, itemIndent)...)
		}
		if item.sharedType != nil {
			typ := s.copyType(item.sharedType, itemIndent)
			edits = append(edits, edit{start: item.end, end: item.end, text: " " + typ})
		}
		previous = item.end
	}
	if s.line(previous) == s.line(list.close) {
		if !s.commaEnd(previous, list.close).IsValid() {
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

func (s source) reindentLines(start, end token.Pos, oldIndent, indent string) []edit {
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
				edits = append(edits, edit{start: lineStart, end: lineStart + token.Pos(len(oldIndent)), text: indent})
			}
		}
		// A line inside a raw string or a block comment is part of the token.
		nextLine = max(nextLine, s.line(max(first, last))+1)
	}
	return edits
}

func (s source) copyType(typ ast.Expr, indent string) string {
	src := s.between(typ.Pos(), typ.End())
	if edits := s.reindentLines(typ.Pos(), typ.End(), s.indentation(typ.Pos()), indent); len(edits) > 0 {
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

func (s source) commaEnd(start, end token.Pos) token.Pos {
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
