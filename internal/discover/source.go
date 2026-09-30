package discover

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// TODO: clean up adn refactor

type source struct {
	dir      string
	module   string
	packages map[string]map[string]*function
}

type sourceFile struct {
	packagePath string
	packageName string
	imports     map[string]string
}

type function struct {
	decl *ast.FuncDecl
	file *sourceFile
}

type expression struct {
	node ast.Expr
	file *sourceFile
}

func newSource(dir string) *source {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil
	}

	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Fields(line)
		if len(parts) >= 2 && parts[0] == "module" {
			return &source{
				dir:      dir,
				module:   strings.Trim(parts[1], "\""),
				packages: make(map[string]map[string]*function),
			}
		}
	}

	return nil
}

func (s *source) function(packagePath, name string) *function {
	if packagePath != s.module && !strings.HasPrefix(packagePath, s.module+"/") {
		return nil
	}

	if functions, ok := s.packages[packagePath]; ok {
		return functions[name]
	}

	s.packages[packagePath] = make(map[string]*function)

	relative := strings.TrimPrefix(strings.TrimPrefix(packagePath, s.module), "/")
	dir := filepath.Join(s.dir, filepath.FromSlash(relative))

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}

		if match, err := build.Default.MatchFile(dir, entry.Name()); err != nil || !match {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, 0)
		if err != nil {
			continue
		}

		info := &sourceFile{
			packagePath: packagePath,
			packageName: file.Name.Name,
			imports:     make(map[string]string),
		}

		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}

			alias := filepath.Base(path)
			if spec.Name != nil {
				alias = spec.Name.Name
			}

			if alias != "_" && alias != "." {
				info.imports[alias] = path
			}
		}

		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
				s.packages[packagePath][fn.Name.Name] = &function{decl: fn, file: info}
			}
		}
	}

	return s.packages[packagePath][name]
}

func (s *source) callee(e expression) *function {
	e = e.resolve()

	switch n := e.node.(type) {
	case *ast.Ident:
		return s.function(e.file.packagePath, n.Name)
	case *ast.SelectorExpr:
		if alias, ok := n.X.(*ast.Ident); ok && alias.Obj == nil {
			return s.function(e.file.imports[alias.Name], n.Sel.Name)
		}
	}

	return nil
}

func (f *sourceFile) isAPI(e ast.Expr, packagePath, name string) bool {
	selector, ok := e.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return false
	}

	alias, ok := selector.X.(*ast.Ident)
	return ok && alias.Obj == nil && f.imports[alias.Name] == packagePath
}

func (e expression) resolve() expression {
	seen := make(map[*ast.Object]bool)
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

func (f *function) isServerHelper() bool {
	if f.decl.Type.Results == nil {
		return true
	}

	server := false

	ast.Inspect(f.decl.Type.Results, func(node ast.Node) bool {
		if e, ok := node.(ast.Expr); ok {
			for _, protocol := range []string{"tfprotov5", "tfprotov6"} {
				if f.file.isAPI(e, "github.com/hashicorp/terraform-plugin-go/"+protocol, "ProviderServer") {
					server = true
				}
			}
		}

		return true
	})

	return server
}
