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

// A formattingRule returns nonoverlapping edits against the current source positions.
type formattingRule interface {
	edits(source) []edit
}

// Format applies custom formatting rules to a complete Go source file.
// It returns an error if src contains invalid Go syntax.
func Format(src []byte) ([]byte, error) {
	return formatLines(src, nil)
}

func formatLines(src []byte, ranges []gitdiff.Range) ([]byte, error) {
	selected := selectLines(src, ranges)
	rules := []formattingRule{
		ifElseToSwitchRule{},
		splitStructLiteralsRule{},
		wrapFunctionsRule{},
		splitBooleanExpressionsRule{},
	}
	for {
		files := token.NewFileSet()
		tree, err := parser.ParseFile(files, "", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		s := source{text: src, file: files.File(tree.Pos()), tree: tree, selected: selected}
		// A later rule can introduce line breaks that an earlier rule needs to handle.
		var edits []edit
		for _, rule := range rules {
			edits = rule.edits(s)
			if len(edits) > 0 {
				break
			}
		}
		if len(edits) == 0 {
			return src, nil
		}
		src = s.apply(edits)
		selected = s.selectionAfter(edits, len(src))
	}
}
