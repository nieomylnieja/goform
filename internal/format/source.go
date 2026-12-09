package format

import (
	"bytes"
	"cmp"
	"go/ast"
	"go/token"
	"slices"
)

type source struct {
	text []byte
	file *token.File
	tree *ast.File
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

func (s source) commentsBetween(start, end token.Pos) []*ast.CommentGroup {
	comments := s.tree.Comments
	first, _ := slices.BinarySearchFunc(comments, start, compareComment)
	last, _ := slices.BinarySearchFunc(comments, end, compareComment)
	return comments[first:last]
}

func compareComment(c *ast.CommentGroup, pos token.Pos) int {
	return cmp.Compare(c.Pos(), pos)
}
