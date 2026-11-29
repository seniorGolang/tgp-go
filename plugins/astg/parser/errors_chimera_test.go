// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestFindErrorTypesInMethodBody_skipsFuncLitNonErrorReturn(t *testing.T) {

	const whSrc = `package wh

type Warehouse struct {
	ID int64
}
`

	const supplySrc = `package supply

import wh "example/wh"

type Service struct{}

func (s *Service) GetGoodsIncomeActions() (string, error) {
	_ = func(warehouse wh.Warehouse) (int64, wh.Warehouse) {
		return warehouse.ID, warehouse
	}
	return "", nil
}
`

	pkgInfo, funcDecl := mustLoadMethodBody(t, "example/supply", supplySrc, "GetGoodsIncomeActions", map[string]string{
		"example/wh": whSrc,
	})
	signature := funcSignatureFromDecl(funcDecl, pkgInfo.TypeInfo)

	refs := findErrorTypesInMethodBody(funcDecl.Body, signature, pkgInfo)
	if len(refs) != 0 {
		t.Fatalf("FuncLit non-error return must not produce error refs, got %#v", refs)
	}
}

func TestFindErrorTypesInMethodBody_localErrorUsesSchemaPackage(t *testing.T) {

	const errsSrc = `package errs

type Error struct{}

func (Error) Error() string { return "" }

var NotFound = Error{}
`

	const httpSrc = `package http

import errs "example/errs"

type Service struct{}

func (svc *Service) ReturnsError() error {
	warehouse := errs.NotFound
	return warehouse
}
`

	pkgInfo, funcDecl := mustLoadMethodBody(t, "example/http", httpSrc, "ReturnsError", map[string]string{
		"example/errs": errsSrc,
	})
	signature := funcSignatureFromDecl(funcDecl, pkgInfo.TypeInfo)

	refs := findErrorTypesInMethodBody(funcDecl.Body, signature, pkgInfo)
	if len(refs) != 1 {
		t.Fatalf("unexpected refs count: %#v", refs)
	}
	if refs[0].Name != "warehouse" {
		t.Fatalf("symbol name: got %q want warehouse", refs[0].Name)
	}
	if refs[0].TypeName != "Error" || refs[0].PkgPath != "example/errs" {
		t.Fatalf("schema identity: got pkg=%q type=%q", refs[0].PkgPath, refs[0].TypeName)
	}

	errInfo := errorInfoFromReference(refs[0])
	if errInfo.TypeID != "example/errs:Error" {
		t.Fatalf("TypeID: got %q", errInfo.TypeID)
	}
}

func TestFindErrorTypesInMethodBody_renameChangesOnlySymbolName(t *testing.T) {

	const errsSrc = `package errs

type Error struct{}

func (Error) Error() string { return "" }

var NotFound = Error{}
`

	const httpSrc = `package http

import errs "example/errs"

type Service struct{}

func (svc *Service) ReturnsError() error {
	wh := errs.NotFound
	return wh
}
`

	pkgInfo, funcDecl := mustLoadMethodBody(t, "example/http", httpSrc, "ReturnsError", map[string]string{
		"example/errs": errsSrc,
	})
	signature := funcSignatureFromDecl(funcDecl, pkgInfo.TypeInfo)

	refs := findErrorTypesInMethodBody(funcDecl.Body, signature, pkgInfo)
	if len(refs) != 1 {
		t.Fatalf("unexpected refs: %#v", refs)
	}
	if refs[0].Name != "wh" || refs[0].TypeName != "Error" || refs[0].PkgPath != "example/errs" {
		t.Fatalf("unexpected refs: %#v", refs)
	}
}

func TestAnalyzeMethodErrors_skipsMissingTypeID(t *testing.T) {

	project := &model.Project{
		Contracts: []*model.Contract{
			{
				Name: "Supply",
				Methods: []*model.Method{
					{
						Name:   "Get",
						Errors: nil,
					},
				},
			},
		},
	}
	project.Contracts[0].Methods[0].Annotations = tags.DocTags{
		"500": "example/missing:GhostError",
	}

	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}

	if err = analyzeMethodErrors(project, loader); err != nil {
		t.Fatalf("analyzeMethodErrors must skip missing types, got %v", err)
	}
	if len(project.Contracts[0].Methods[0].Errors) != 1 {
		t.Fatalf("annotation error must remain listed, got %#v", project.Contracts[0].Methods[0].Errors)
	}
}

func TestNamedConcreteErrorType_rejectsNonError(t *testing.T) {

	const src = `package sample

type Warehouse struct{}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	typeInfo := createTypeInfo()
	cfg := &types.Config{Error: func(error) {}}
	pkg, err := cfg.Check("example/sample", fset, []*ast.File{file}, typeInfo)
	if err != nil {
		t.Fatalf("typecheck: %v", err)
	}

	obj := pkg.Scope().Lookup("Warehouse")
	if obj == nil {
		t.Fatal("Warehouse not found")
	}
	if named := namedConcreteErrorType(obj.Type()); named != nil {
		t.Fatalf("non-error named type must be rejected, got %v", named)
	}
}

func mustLoadMethodBody(
	t *testing.T,
	pkgPath string,
	src string,
	methodName string,
	deps map[string]string,
) (pkgInfo *PackageInfo, funcDecl *ast.FuncDecl) {

	t.Helper()

	fset := token.NewFileSet()
	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}

	for depPath, depSrc := range deps {
		depFile, parseErr := parser.ParseFile(fset, depPath+".go", depSrc, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", depPath, parseErr)
		}
		depTypeInfo := createTypeInfo()
		depCfg := &types.Config{Error: func(error) {}}
		depPkg, checkErr := depCfg.Check(depPath, fset, []*ast.File{depFile}, depTypeInfo)
		if checkErr != nil {
			t.Fatalf("typecheck %s: %v", depPath, checkErr)
		}
		loader.mu.Lock()
		loader.cache[depPath] = &PackageInfo{
			PkgPath:  depPath,
			Types:    depPkg,
			TypeInfo: depTypeInfo,
			Fset:     fset,
			Files:    []*ast.File{depFile},
		}
		loader.mu.Unlock()
	}

	file, err := parser.ParseFile(fset, "svc.go", src, 0)
	if err != nil {
		t.Fatalf("parse svc: %v", err)
	}

	pkgInfo, err = loader.LoadPackageFromFiles(pkgPath, "/svc", fset, []*ast.File{file})
	if err != nil {
		t.Fatalf("LoadPackageFromFiles: %v", err)
	}

	funcDecl = findFuncDeclInFiles([]*ast.File{file}, methodName)
	if funcDecl == nil {
		t.Fatalf("method %s not found", methodName)
	}
	return
}
