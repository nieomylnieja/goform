package format

import "go/ast"

type wrapFunctions struct{}

func (r wrapFunctions) edits(s source) []editGroup {
	var groups []editGroup
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		var changes []edit
		switch n := node.(type) {
		case *ast.FuncDecl:
			changes = r.wrapSignature(s, n.Type)
		case *ast.FuncLit:
			changes = r.wrapSignature(s, n.Type)
		case *ast.FuncType:
			switch stack[len(stack)-1].(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				return true
			}
			changes = r.wrapSignature(s, n)
		case *ast.CallExpr:
			args := r.callArguments(n)
			if r.hasLineBreaks(s, args) {
				changes = args.wrap(s)
			}
		}
		if len(changes) == 0 {
			return true
		}
		groups = append(groups, editGroup{start: node.Pos(), end: node.End(), edits: changes})
		return true
	})
	return groups
}

func (r wrapFunctions) wrapSignature(s source, sig *ast.FuncType) []edit {
	params := r.signatureFields(sig.Params)
	results := r.signatureFields(sig.Results)
	if r.hasLineBreaks(s, params) {
		if edits := params.wrap(s); len(edits) > 0 {
			return edits
		}
	}
	if r.hasLineBreaks(s, results) {
		return results.wrap(s)
	}
	return nil
}

func (wrapFunctions) callArguments(call *ast.CallExpr) delimitedList {
	list := delimitedList{open: call.Lparen, close: call.Rparen, items: make([]listItem, len(call.Args))}
	for i, arg := range call.Args {
		list.items[i] = listItem{start: arg.Pos(), end: arg.End()}
	}
	if call.Ellipsis.IsValid() {
		list.items[len(list.items)-1].end = call.Ellipsis + 3
	}
	return list
}

func (wrapFunctions) signatureFields(fields *ast.FieldList) delimitedList {
	if fields == nil || !fields.Opening.IsValid() {
		return delimitedList{}
	}
	list := delimitedList{open: fields.Opening, close: fields.Closing, items: make([]listItem, 0, fields.NumFields())}
	for _, field := range fields.List {
		for i, name := range field.Names {
			if i == len(field.Names)-1 {
				list.items = append(list.items, listItem{start: name.Pos(), end: field.End()})
			} else {
				list.items = append(list.items, listItem{start: name.Pos(), end: name.End(), sharedType: field.Type})
			}
		}
		if len(field.Names) == 0 {
			list.items = append(list.items, listItem{start: field.Pos(), end: field.End()})
		}
	}
	return list
}

func (wrapFunctions) hasLineBreaks(s source, list delimitedList) bool {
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
