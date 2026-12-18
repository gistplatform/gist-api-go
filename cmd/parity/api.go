package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// resolveOperations type-checks the root gist package and verifies every
// contract operation is reachable as an exported method through exported
// fields on gist.Client. It returns operation -> "gist.Client.<selector>".
func resolveOperations(dir string, operations []string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read root package directory: %w", err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		matches, matchErr := build.Default.MatchFile(dir, name)
		if matchErr != nil {
			return nil, fmt.Errorf("check build constraints for %s: %w", name, matchErr)
		}
		if !matches {
			continue
		}
		file, parseErr := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if parseErr != nil {
			return nil, fmt.Errorf("parse root package file %s: %w", name, parseErr)
		}
		if file.Name.Name != "gist" {
			return nil, fmt.Errorf("root package file %s has package %q, want gist", name, file.Name.Name)
		}
		files = append(files, file)
		names = append(names, name)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no gist package source files found in %s", dir)
	}

	conf := types.Config{
		Importer:         newFallbackImporter(fset),
		IgnoreFuncBodies: true,
	}
	pkg, err := conf.Check("github.com/gistplatform/gist-api-go", fset, files, nil)
	if err != nil {
		return nil, fmt.Errorf("type-check root package (%s): %w", strings.Join(names, ", "), err)
	}
	clientObj := pkg.Scope().Lookup("Client")
	if clientObj == nil {
		return nil, fmt.Errorf("root package gist has no exported type Client")
	}
	clientNamed, ok := namedType(clientObj.Type())
	if !ok {
		return nil, fmt.Errorf("root package gist.Client is not a named type")
	}
	if _, ok := clientNamed.Underlying().(*types.Struct); !ok {
		return nil, fmt.Errorf("root package gist.Client is not a struct type")
	}

	resolved := make(map[string]string, len(operations))
	var problems []string
	expectedMethods := map[string]map[string]bool{}
	resourceTypes := map[string]*types.Named{}
	prefixes := map[string]bool{}

	for _, op := range operations {
		path, err := operationSelector(op)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		symbol, prefix, resourceType, err := resolveOperation(pkg, clientNamed, op, path)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		resolved[op] = symbol
		if prefix != "" {
			if expectedMethods[prefix] == nil {
				expectedMethods[prefix] = map[string]bool{}
			}
			expectedMethods[prefix][path[len(path)-1]] = true
			resourceTypes[prefix] = resourceType
			prefixes[prefix] = true
		}
	}

	prefixList := make([]string, 0, len(prefixes))
	for prefix := range prefixes {
		prefixList = append(prefixList, prefix)
	}
	sort.Strings(prefixList)
	for _, prefix := range prefixList {
		named := resourceTypes[prefix]
		if named == nil {
			continue
		}
		for i := 0; i < named.NumMethods(); i++ {
			method := named.Method(i)
			if !method.Exported() {
				continue
			}
			if !expectedMethods[prefix][method.Name()] {
				problems = append(problems, fmt.Sprintf("unexpected exported operation gist.Client.%s.%s", prefix, method.Name()))
			}
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return resolved, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return resolved, nil
}

func resolveOperation(pkg *types.Package, clientNamed *types.Named, op string, path []string) (symbol, prefix string, resourceType *types.Named, err error) {
	clientPtr := types.NewPointer(clientNamed)
	if len(path) == 1 {
		obj, _, _ := types.LookupFieldOrMethod(clientPtr, true, pkg, path[0])
		selector := "gist.Client." + path[0]
		if obj == nil {
			return "", "", nil, fmt.Errorf("operation %s: missing exported method %s", op, selector)
		}
		fn, ok := obj.(*types.Func)
		if !ok {
			return "", "", nil, fmt.Errorf("operation %s: %s is not a method", op, selector)
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Recv() == nil {
			return "", "", nil, fmt.Errorf("operation %s: %s is not a method", op, selector)
		}
		if !obj.Exported() {
			return "", "", nil, fmt.Errorf("operation %s: missing exported method %s", op, selector)
		}
		return selector, "", nil, nil
	}

	current := clientPtr
	var currentPrefix []string
	for _, segment := range path[:len(path)-1] {
		obj, _, _ := types.LookupFieldOrMethod(current, true, pkg, segment)
		prefixPath := "gist.Client." + strings.Join(append(append([]string(nil), currentPrefix...), segment), ".")
		if obj == nil {
			return "", "", nil, fmt.Errorf("operation %s: missing resource field %s", op, prefixPath)
		}
		if fn, ok := obj.(*types.Func); ok {
			if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
				return "", "", nil, fmt.Errorf("operation %s: %s is not a resource field", op, prefixPath)
			}
		}
		field, ok := obj.(*types.Var)
		if !ok || !field.Exported() {
			return "", "", nil, fmt.Errorf("operation %s: missing resource field %s", op, prefixPath)
		}
		named, ok := namedType(field.Type())
		if !ok {
			return "", "", nil, fmt.Errorf("operation %s: resource field %s is not a named type", op, prefixPath)
		}
		currentPrefix = append(currentPrefix, segment)
		current = types.NewPointer(named)
		prefix = strings.Join(currentPrefix, ".")
		resourceType = named
	}

	methodName := path[len(path)-1]
	selector := "gist.Client." + strings.Join(path, ".")
	obj, _, _ := types.LookupFieldOrMethod(current, true, pkg, methodName)
	if obj == nil {
		return "", "", nil, fmt.Errorf("operation %s: missing exported method %s", op, selector)
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return "", "", nil, fmt.Errorf("operation %s: %s is not a method", op, selector)
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return "", "", nil, fmt.Errorf("operation %s: %s is not a method", op, selector)
	}
	if !obj.Exported() {
		return "", "", nil, fmt.Errorf("operation %s: missing exported method %s", op, selector)
	}
	return selector, prefix, resourceType, nil
}

func namedType(t types.Type) (*types.Named, bool) {
	for {
		t = types.Unalias(t)
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
			continue
		}
		named, ok := t.(*types.Named)
		return named, ok
	}
}

// newFallbackImporter keeps parity stdlib-only and offline. The gc importer
// works when export data is available; the source importer reads GOROOT/src
// on Go versions where the stdlib has no precompiled export data.
type fallbackImporter struct {
	primary   types.Importer
	secondary types.Importer
	cache     map[string]*types.Package
}

func newFallbackImporter(fset *token.FileSet) *fallbackImporter {
	return &fallbackImporter{
		primary:   importer.Default(),
		secondary: importer.ForCompiler(fset, "source", nil),
		cache:     map[string]*types.Package{},
	}
}

func (f *fallbackImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := f.cache[path]; ok {
		return pkg, nil
	}
	pkg, err := f.primary.Import(path)
	if err != nil {
		pkg, err = f.secondary.Import(path)
	}
	if err == nil {
		f.cache[path] = pkg
	}
	return pkg, err
}
