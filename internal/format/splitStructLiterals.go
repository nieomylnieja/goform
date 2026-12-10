package format

// cspell:ignore Elts

import (
	"go/ast"
	"go/token"
	"go/types"
)

type splitStructLiterals struct{}

func (splitStructLiterals) edits(s source) []editGroup {
	var resolved literalTypes
	var groups []editGroup
	ast.PreorderStack(s.tree, nil, func(node ast.Node, _ []ast.Node) bool {
		lit, ok := node.(*ast.CompositeLit)
		if !ok || len(lit.Elts) == 0 || s.line(lit.Lbrace) == s.line(lit.Rbrace) {
			return true
		}
		list := delimitedList{open: lit.Lbrace, close: lit.Rbrace, items: make([]listItem, len(lit.Elts))}
		for i, elt := range lit.Elts {
			list.items[i] = listItem{start: elt.Pos(), end: elt.End()}
		}
		changes := list.wrap(s)
		if len(changes) == 0 || !resolved.isStruct(s, lit) {
			return true
		}
		groups = append(groups, editGroup{start: lit.Pos(), end: lit.End(), edits: changes})
		return true
	})
	return groups
}

type literalTypes struct {
	info types.Info
}

func (t *literalTypes) isStruct(s source, lit *ast.CompositeLit) bool {
	switch lit.Type.(type) {
	case *ast.StructType:
		return true
	case *ast.ArrayType, *ast.MapType:
		return false
	}
	if t.info.Types == nil {
		files := token.NewFileSet()
		files.AddExistingFiles(s.file)
		t.info.Types = make(map[ast.Expr]types.TypeAndValue)
		// Resolve types from the input file without loading imports. Type errors can leave usable partial information.
		config := types.Config{Error: func(error) {}}
		_, _ = config.Check(s.tree.Name.Name, files, []*ast.File{s.tree}, &t.info)
	}
	if typ := t.info.Types[lit].Type; typ != nil {
		if ptr, ok := typ.Underlying().(*types.Pointer); ok {
			typ = ptr.Elem()
		}
		if param, ok := types.Unalias(typ).(*types.TypeParam); ok {
			return hasStructUnderlyingType(param, param.Constraint(), make(map[types.Type]bool))
		}
		if underlying := typ.Underlying(); underlying != types.Typ[types.Invalid] {
			_, ok := underlying.(*types.Struct)
			return ok
		}
	}
	// Unresolved types can still look like structs when every key is a field name.
	for _, elt := range lit.Elts {
		field, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		if _, ok := field.Key.(*ast.Ident); !ok {
			return false
		}
	}
	return true
}

func hasStructUnderlyingType(param *types.TypeParam, constraint types.Type, seen map[types.Type]bool) bool {
	underlying := constraint.Underlying()
	if seen[underlying] {
		return false
	}
	seen[underlying] = true
	switch typ := underlying.(type) {
	case *types.Struct:
		// A union can mention structs that other parts of the constraint exclude.
		return types.ConvertibleTo(param, typ)
	case *types.Interface:
		for embedded := range typ.EmbeddedTypes() {
			if hasStructUnderlyingType(param, embedded, seen) {
				return true
			}
		}
	case *types.Union:
		for term := range typ.Terms() {
			if hasStructUnderlyingType(param, term.Type(), seen) {
				return true
			}
		}
	}
	return false
}
