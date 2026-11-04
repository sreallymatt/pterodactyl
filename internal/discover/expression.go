package discover

import "go/ast"

func (e expression) resolve() expression {
	seen := make(map[*ast.Object]bool) //nolint:staticcheck // SA1019: resolution relies on parser object links.
	for {
		if parens, ok := e.node.(*ast.ParenExpr); ok {
			e.node = parens.X
			continue
		}

		id, ok := e.node.(*ast.Ident)
		if !ok || id.Obj == nil || seen[id.Obj] {
			return e
		}

		seen[id.Obj] = true

		var names, values []ast.Expr
		switch decl := id.Obj.Decl.(type) {
		case *ast.AssignStmt:
			names, values = decl.Lhs, decl.Rhs
		case *ast.ValueSpec:
			for _, name := range decl.Names {
				names = append(names, name)
			}
			values = decl.Values
		default:
			return e
		}

		var value ast.Expr
		for i, name := range names {
			if name, ok := name.(*ast.Ident); ok && name.Obj == id.Obj {
				if len(names) == len(values) {
					value = values[i]
				} else if i == 0 && len(values) == 1 {
					value = values[0]
				}
			}
		}

		if value == nil {
			return e
		}

		e.node = value
	}
}

func (f *function) returns(packagePath, name string, pointer bool) bool {
	results := fields(f.decl.Type.Results)
	if len(results) == 0 {
		return false
	}

	result := results[0]
	if pointer {
		star, ok := result.(*ast.StarExpr)
		if !ok {
			return false
		}
		result = star.X
	}

	return f.file.isAPI(result, packagePath, name)
}

func (f *function) returnsFrameworkProvider() bool {
	for _, name := range []string{"Provider", "ProviderWithMetaSchema", "ProviderWithConfigValidators", "ProviderWithValidateConfig", "ProviderWithFunctions", "ProviderWithEphemeralResources", "ProviderWithListResources", "ProviderWithActions"} {
		if f.returns(frameworkProviderPackage, name, false) {
			return true
		}
	}

	return false
}
