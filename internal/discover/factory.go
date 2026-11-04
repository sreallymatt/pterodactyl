package discover

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/sreallymatt/pterodactyl/internal/config"
)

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
	if len(params) > 0 && fn.file.isAPI(params[0], "context", "Context") {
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

func sameFactory(a, b *config.FactoryConfig) bool {
	return a.Package == b.Package && a.Factory == b.Factory &&
		a.RequireContext == b.RequireContext && slices.Equal(a.Arguments, b.Arguments)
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
