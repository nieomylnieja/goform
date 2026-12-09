// Package format applies custom formatting rules to Go source files.
package format

import (
	"bytes"
	"go/format"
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
