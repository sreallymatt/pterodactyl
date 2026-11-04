package discover

import "go/ast"

func (s *source) registrations(fn *function) (sdk, framework []expression) {
	if fn.decl.Body == nil {
		return nil, nil
	}

	ast.Inspect(fn.decl.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.SelectorExpr:
			if n.Sel.Name == "GRPCProvider" {
				e := expression{n.X, fn.file}.resolve()
				if factory := s.constructor(e); factory != nil && factory.returns(sdkSchemaPackage, "Provider", true) {
					sdk = append(sdk, e)
				}
			}
		case *ast.CompositeLit:
			if fn.file.isAPI(n.Type, sdkPluginPackage, "ServeOpts") {
				for _, element := range n.Elts {
					if field, ok := element.(*ast.KeyValueExpr); ok {
						if name, ok := field.Key.(*ast.Ident); ok && name.Name == "ProviderFunc" {
							sdk = append(sdk, expression{field.Value, fn.file}.resolve())
						}
					}
				}
			}
		case *ast.CallExpr:
			if fn.file.isAPI(n.Fun, frameworkServerPackage, "Serve") && len(n.Args) >= 2 {
				framework = append(framework, expression{n.Args[1], fn.file}.resolve())
			}
			if (fn.file.isAPI(n.Fun, frameworkServerPackage, "NewProtocol5") || fn.file.isAPI(n.Fun, frameworkServerPackage, "NewProtocol6")) && len(n.Args) == 1 {
				framework = append(framework, expression{n.Args[0], fn.file}.resolve())
			}
		}
		return true
	})

	return sdk, framework
}
