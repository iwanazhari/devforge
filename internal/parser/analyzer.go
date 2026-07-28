package parser

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

type GoAnalyzer struct {
	fset *token.FileSet
}

func NewGoAnalyzer() *GoAnalyzer {
	return &GoAnalyzer{
		fset: token.NewFileSet(),
	}
}

type ParseResult struct {
	FilePath    string
	PackageName string
	Imports     []ImportInfo
	Structs     []StructInfo
	Interfaces  []InterfaceInfo
	Functions   []FunctionInfo
	Methods     []MethodInfo
	Fields      []FieldInfo
}

type ImportInfo struct {
	Name string
	Path string
}

type StructInfo struct {
	Name   string
	Fields []FieldInfo
}

type InterfaceInfo struct {
	Name    string
	Methods []MethodInfo
}

type FunctionInfo struct {
	Name       string
	Params     []FieldInfo
	Returns    []FieldInfo
	IsExported bool
}

type MethodInfo struct {
	Name       string
	Receiver   string
	Params     []FieldInfo
	Returns    []FieldInfo
	IsExported bool
}

type FieldInfo struct {
	Name string
	Type string
}

func (a *GoAnalyzer) ParseFile(filePath string) (*ParseResult, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	file, err := parser.ParseFile(a.fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}

	result := &ParseResult{
		FilePath:    filePath,
		PackageName: file.Name.Name,
	}

	for _, imp := range file.Imports {
		importInfo := ImportInfo{
			Path: strings.Trim(imp.Path.Value, "\""),
		}
		if imp.Name != nil {
			importInfo.Name = imp.Name.Name
		}
		result.Imports = append(result.Imports, importInfo)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeSpec:
			if _, ok := x.Type.(*ast.StructType); ok {
				structInfo := a.parseStruct(x)
				result.Structs = append(result.Structs, structInfo)
			}
			if _, ok := x.Type.(*ast.InterfaceType); ok {
				ifaceInfo := a.parseInterface(x)
				result.Interfaces = append(result.Interfaces, ifaceInfo)
			}
		case *ast.FuncDecl:
			if x.Recv == nil {
				funcInfo := a.parseFunction(x)
				result.Functions = append(result.Functions, funcInfo)
			} else {
				methodInfo := a.parseMethod(x)
				result.Methods = append(result.Methods, methodInfo)
			}
		}
		return true
	})

	return result, nil
}

func (a *GoAnalyzer) parseStruct(typeSpec *ast.TypeSpec) StructInfo {
	structType := typeSpec.Type.(*ast.StructType)
	structInfo := StructInfo{
		Name: typeSpec.Name.Name,
	}

	for _, field := range structType.Fields.List {
		for _, name := range field.Names {
			fieldInfo := FieldInfo{
				Name: name.Name,
				Type: a.exprToString(field.Type),
			}
			structInfo.Fields = append(structInfo.Fields, fieldInfo)
		}
	}

	return structInfo
}

func (a *GoAnalyzer) parseInterface(typeSpec *ast.TypeSpec) InterfaceInfo {
	ifaceType := typeSpec.Type.(*ast.InterfaceType)
	ifaceInfo := InterfaceInfo{
		Name: typeSpec.Name.Name,
	}

	for _, method := range ifaceType.Methods.List {
		if funcType, ok := method.Type.(*ast.FuncType); ok {
			methodInfo := MethodInfo{
				Name:       method.Names[0].Name,
				Params:     a.parseParams(funcType.Params),
				Returns:    a.parseParams(funcType.Results),
				IsExported: method.Names[0].IsExported(),
			}
			ifaceInfo.Methods = append(ifaceInfo.Methods, methodInfo)
		}
	}

	return ifaceInfo
}

func (a *GoAnalyzer) parseFunction(funcDecl *ast.FuncDecl) FunctionInfo {
	funcInfo := FunctionInfo{
		Name:       funcDecl.Name.Name,
		Params:     a.parseParams(funcDecl.Type.Params),
		Returns:    a.parseParams(funcDecl.Type.Results),
		IsExported: funcDecl.Name.IsExported(),
	}

	return funcInfo
}

func (a *GoAnalyzer) parseMethod(funcDecl *ast.FuncDecl) MethodInfo {
	methodInfo := MethodInfo{
		Name:       funcDecl.Name.Name,
		Params:     a.parseParams(funcDecl.Type.Params),
		Returns:    a.parseParams(funcDecl.Type.Results),
		IsExported: funcDecl.Name.IsExported(),
	}

	if funcDecl.Recv != nil && len(funcDecl.Recv.List) > 0 {
		methodInfo.Receiver = a.exprToString(funcDecl.Recv.List[0].Type)
	}

	return methodInfo
}

func (a *GoAnalyzer) parseParams(fieldList *ast.FieldList) []FieldInfo {
	if fieldList == nil {
		return nil
	}

	var params []FieldInfo
	for _, field := range fieldList.List {
		for _, name := range field.Names {
			params = append(params, FieldInfo{
				Name: name.Name,
				Type: a.exprToString(field.Type),
			})
		}
		if len(field.Names) == 0 {
			params = append(params, FieldInfo{
				Type: a.exprToString(field.Type),
			})
		}
	}

	return params
}

func (a *GoAnalyzer) exprToString(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return a.exprToString(x.X) + "." + x.Sel.Name
	case *ast.StarExpr:
		return "*" + a.exprToString(x.X)
	case *ast.ArrayType:
		return "[]" + a.exprToString(x.Elt)
	case *ast.MapType:
		return "map[" + a.exprToString(x.Key) + "]" + a.exprToString(x.Value)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.FuncType:
		return "func"
	default:
		return fmt.Sprintf("%T", expr)
	}
}
