// Package format applies custom formatting rules to Go source files.
package format

import (
	"go/parser"
	"go/token"

	"github.com/nieomylnieja/goform/internal/gitdiff"
)

type edit struct {
	start, end token.Pos
	text       string
}

// An editGroup is one atomic transformation with nonoverlapping edits.
// Its range covers the syntax whose layout informed the edits.
type editGroup struct {
	start, end token.Pos
	edits      []edit
}

// A formattingRule proposes groups in source order against the current positions.
// Groups may overlap, including nested candidates. The engine batches groups on separate lines.
type formattingRule interface {
	edits(source) []editGroup
}

// Format applies custom formatting rules to a complete Go source file.
// It returns an error if src contains invalid Go syntax.
func Format(src []byte) ([]byte, error) {
	return formatLines(src, nil)
}

func formatLines(src []byte, ranges []gitdiff.Range) ([]byte, error) {
	selected := selectLines(src, ranges)
	rules := []formattingRule{
		ifElseToSwitch{},
		returnIfsToSwitch{},
		splitStructLiterals{},
		wrapFunctions{},
		splitBooleanExpressions{},
	}
	for {
		files := token.NewFileSet()
		tree, err := parser.ParseFile(files, "", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		s := source{text: src, file: files.File(tree.Pos()), tree: tree}
		// A later rule can introduce line breaks that an earlier rule needs to handle.
		var edits []edit
		for _, rule := range rules {
			var throughLine int
			for _, group := range rule.edits(s) {
				if s.line(group.start) <= throughLine || len(group.edits) == 0 || !selected.allows(s, group.edits) {
					continue
				}
				edits = append(edits, group.edits...)
				// Nested and same-line candidates need the new layout before measurement.
				throughLine = s.line(group.end)
			}
			if len(edits) > 0 {
				break
			}
		}
		if len(edits) == 0 {
			return src, nil
		}
		src = s.apply(edits)
		selected = selected.after(s, edits, len(src))
	}
}
