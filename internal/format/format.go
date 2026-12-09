// Package format applies custom formatting rules to Go source files.
package format

import (
	"go/parser"
	"go/token"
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
	rules := []formattingRule{
		splitStructLiteralsRule{},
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
	for {
		files := token.NewFileSet()
		tree, err := parser.ParseFile(files, "", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		s := source{text: src, file: files.File(tree.Pos()), tree: tree}
		edits := rule.edits(s)
		if len(edits) == 0 {
			return src, nil
		}
		src = s.apply(edits)
	}
}
