package discover

import (
	"go/ast"
	"go/token"

	"github.com/sreallymatt/pterodactyl/internal/config"
)

const (
	frameworkServerPackage   = "github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkProviderPackage = "github.com/hashicorp/terraform-plugin-framework/provider"
	sdkPluginPackage         = "github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	sdkSchemaPackage         = "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Run attempts to discover constructors from SDK/Framework registrations reachable from main.
func Run(dir, providerType string) *config.IntegrationConfig {
	s := newSource(dir)
	if s == nil {
		return nil
	}

	main := s.function(s.module, "main")
	if main == nil {
		return nil
	}

	var sdkExpressions, frameworkExpressions []expression
	visited := make(map[*ast.FuncDecl]bool)

	var visit func(*function)
	visit = func(fn *function) {
		if visited[fn.decl] || fn.decl.Body == nil {
			return
		}
		visited[fn.decl] = true
		ast.Inspect(fn.decl.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.SelectorExpr:
				if n.Sel.Name == "GRPCProvider" {
					// Confirm the receiver is an SDK provider before accepting the method.
					e := expression{n.X, fn.file}.resolve()
					if factory := s.constructor(e); factory != nil && factory.returns(sdkSchemaPackage, "Provider", true) {
						sdkExpressions = append(sdkExpressions, e)
					}
				}
			case *ast.CompositeLit:
				if fn.file.isAPI(n.Type, sdkPluginPackage, "ServeOpts") {
					for _, element := range n.Elts {
						if field, ok := element.(*ast.KeyValueExpr); ok {
							if name, ok := field.Key.(*ast.Ident); ok && name.Name == "ProviderFunc" {
								sdkExpressions = append(sdkExpressions, expression{field.Value, fn.file}.resolve())
							}
						}
					}
				}
			case *ast.CallExpr:
				if fn.file.isAPI(n.Fun, frameworkServerPackage, "Serve") && len(n.Args) >= 2 {
					frameworkExpressions = append(frameworkExpressions, expression{n.Args[1], fn.file}.resolve())
				}
				if (fn.file.isAPI(n.Fun, frameworkServerPackage, "NewProtocol5") || fn.file.isAPI(n.Fun, frameworkServerPackage, "NewProtocol6")) && len(n.Args) == 1 {
					frameworkExpressions = append(frameworkExpressions, expression{n.Args[0], fn.file}.resolve())
				}
			}
			return true
		})
	}
	visit(main)

	result := &config.IntegrationConfig{}

	var sdkExpression expression
	var sdkAmbiguous, frameworkAmbiguous bool

	for _, e := range sdkExpressions {
		factory := s.factory(e, false, expression{})
		if factory == nil {
			continue
		}
		if result.SDKv2 != nil && !sameFactory(result.SDKv2, factory) {
			sdkAmbiguous = true
		}
		result.SDKv2, sdkExpression = factory, e
	}

	if sdkAmbiguous {
		result.SDKv2, sdkExpression = nil, expression{}
	}

	for _, e := range frameworkExpressions {
		factory := s.factory(e, true, sdkExpression)
		if factory == nil {
			continue
		}
		if result.Framework != nil && !sameFactory(result.Framework, factory) {
			frameworkAmbiguous = true
		}
		result.Framework = factory
	}

	if frameworkAmbiguous {
		result.Framework = nil
	}

	switch providerType {
	case config.ProviderTypeSDKv2:
		result.Framework = nil
	case config.ProviderTypeFramework:
		result.SDKv2 = nil
		if result.Framework != nil && len(result.Framework.Arguments) != 0 {
			result.Framework = nil // SDK dependency requires mux.
		}
	case config.ProviderTypeMux:
	default:
		return nil
	}

	if result.SDKv2 == nil && result.Framework == nil {
		return nil
	}

	return result
}

func (s *source) constructor(e expression) *function {
	e = e.resolve()
	if call, ok := e.node.(*ast.CallExpr); ok {
		e.node = call.Fun
	}
	return s.callee(e)
}

func (s *source) factory(e expression, framework bool, sdk expression) *config.FactoryConfig {
	e = e.resolve()
	fn := s.constructor(e)

	if fn == nil || !ast.IsExported(fn.decl.Name.Name) || fn.file.packageName == "main" {
		return nil
	}

	if framework {
		if !fn.returnsFrameworkProvider() {
			return nil
		}
	} else if !fn.returns(sdkSchemaPackage, "Provider", true) {
		return nil
	}

	result := &config.FactoryConfig{
		Package: fn.file.packagePath,
		Factory: fn.decl.Name.Name,
	}

	params := fields(fn.decl.Type.Params)
	results := fields(fn.decl.Type.Results)

	if len(params) > 0 && fn.file.isAPI(params[0], "context", "RequireContext") {
		result.RequireContext = true
		params = params[1:]
	}

	if result.RequireContext {
		if len(results) != 2 || !isIdent(results[1], "error") {
			return nil
		}
	} else if len(results) != 1 {
		return nil
	}

	call, called := e.node.(*ast.CallExpr)
	if !called {
		if len(params) != 0 || result.RequireContext {
			return nil
		}
		return result
	}

	args := call.Args
	if len(args) != len(fields(fn.decl.Type.Params)) || call.Ellipsis != token.NoPos {
		return nil
	}

	if result.RequireContext {
		args = args[1:]
	}

	if len(params) == 0 {
		return result
	}

	if !framework || len(params) != 1 || sdk.node == nil {
		return nil
	}

	argument := expression{args[0], e.file}.resolve()
	if argument.node != sdk.node || argument.file != sdk.file {
		return nil
	}

	result.Arguments = []string{"sdkv2"}
	return result
}

// TODO: should this go to config as an `Equals` receiver func?
func sameFactory(a, b *config.FactoryConfig) bool {
	if a.Package != b.Package || a.Factory != b.Factory || a.RequireContext != b.RequireContext || len(a.Arguments) != len(b.Arguments) {
		return false
	}

	for i := range a.Arguments {
		if a.Arguments[i] != b.Arguments[i] {
			return false
		}
	}

	return true
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func fields(list *ast.FieldList) []ast.Expr {
	var result []ast.Expr

	if list != nil {
		for _, field := range list.List {
			count := max(1, len(field.Names))
			for range count {
				result = append(result, field.Type)
			}
		}
	}

	return result
}
