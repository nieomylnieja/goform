package format

import (
	"bytes"
	"cmp"
	"go/ast"
	"go/scanner"
	"go/token"
	"slices"
)

type source struct {
	text     []byte
	file     *token.File
	tree     *ast.File
	selected []bool
}

func (s source) apply(edits []edit) []byte {
	return s.applyBetween(s.file.Pos(0), s.file.End(), edits)
}

func (s source) applyBetween(start, end token.Pos, edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var out bytes.Buffer
	offset := s.file.Offset(start)
	for _, e := range edits {
		out.Write(s.text[offset:s.file.Offset(e.start)])
		out.WriteString(e.text)
		offset = s.file.Offset(e.end)
	}
	out.Write(s.text[offset:s.file.Offset(end)])
	return out.Bytes()
}

func (s source) between(start, end token.Pos) []byte {
	return s.text[s.file.Offset(start):s.file.Offset(end)]
}

func (s source) lineThrough(pos, end token.Pos) []byte {
	line := s.line(pos)
	return s.between(s.file.LineStart(line), min(end, s.lineEnd(line)))
}

func (s source) lineEnd(line int) token.Pos {
	if line < s.file.LineCount() {
		return s.file.LineStart(line+1) - 1
	}
	return s.file.End()
}

func (s source) line(pos token.Pos) int {
	return s.file.PositionFor(pos, false).Line
}

func (s source) indentation(pos token.Pos) string {
	prefix := s.lineThrough(pos, pos)
	return string(prefix[:len(prefix)-len(bytes.TrimLeft(prefix, " \t"))])
}

func (s source) newline() string {
	if first := bytes.IndexByte(s.text, '\n'); first > 0 && s.text[first-1] == '\r' {
		return "\r\n"
	}
	return "\n"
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

func (s source) commentsBetween(start, end token.Pos) []*ast.CommentGroup {
	comments := s.tree.Comments
	first, _ := slices.BinarySearchFunc(comments, start, compareComment)
	last, _ := slices.BinarySearchFunc(comments, end, compareComment)
	return comments[first:last]
}

func compareComment(c *ast.CommentGroup, pos token.Pos) int {
	return cmp.Compare(c.Pos(), pos)
}
