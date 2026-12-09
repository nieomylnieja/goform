// Package format applies custom formatting rules to Go source files.
package format

import (
	"bytes"
	"cmp"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
)

type source struct {
	text []byte
	file *token.File
	tree *ast.File
}

type edit struct {
	start, end token.Pos
	text       string
}

// A formattingRule returns nonoverlapping edits against the current source positions.
type formattingRule interface {
	edits(source) []edit
}

// Source formats a complete Go source file. It returns an error if src contains invalid Go syntax.
func Source(src []byte) ([]byte, error) {
	rules := []formattingRule{
		wrapFunctionsRule{},
	}
	for _, rule := range rules {
		formatted, err := applyRule(src, rule)
		if err != nil {
			return nil, err
		}
		src = formatted
	}
	return src, nil
}

func applyRule(src []byte, rule formattingRule) ([]byte, error) {
	for formatted := false; ; formatted = true {
		files := token.NewFileSet()
		tree, err := parser.ParseFile(files, "", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		s := source{text: src, file: files.File(tree.Pos()), tree: tree}
		edits := rule.edits(s)
		if len(edits) == 0 && formatted {
			return src, nil
		}
		// Go's printer can move inline comments across commas. Apply the first edits to the original source.
		updated := src
		if len(edits) > 0 {
			updated = s.apply(edits)
		}
		next, err := format.Source(updated)
		if err != nil {
			return nil, err
		}
		if bytes.Equal(src, next) {
			return next, nil
		}
		src = next
	}
}

func (s source) apply(edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var out bytes.Buffer
	var offset int
	for _, e := range edits {
		out.Write(s.text[offset:s.file.Offset(e.start)])
		out.WriteString(e.text)
		offset = s.file.Offset(e.end)
	}
	out.Write(s.text[offset:])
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

func (s source) commentsBetween(start, end token.Pos) []*ast.CommentGroup {
	comments := s.tree.Comments
	first, _ := slices.BinarySearchFunc(comments, start, compareComment)
	last, _ := slices.BinarySearchFunc(comments, end, compareComment)
	return comments[first:last]
}

func compareComment(c *ast.CommentGroup, pos token.Pos) int {
	return cmp.Compare(c.Pos(), pos)
}
