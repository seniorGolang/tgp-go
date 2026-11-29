// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package parser

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tgp/core/i18n"
	"tgp/internal"
	"tgp/internal/helper"
	"tgp/internal/model"
	"tgp/plugins/astg/parser/utils"
)

type structInfo struct {
	Name   string
	Fields []*ast.Field
	Doc    *ast.CommentGroup
}

func findImplementations(project *model.Project, loader *AutonomousPackageLoader) (err error) {

	for _, contract := range project.Contracts {
		contract.Implementations = make([]*model.ImplementationInfo, 0)
	}

	implementsCache := make(map[string]bool)
	implementsCacheMu := sync.RWMutex{}
	methodSetCache := make(map[string]*types.MethodSet)
	pointerMethodSetCache := make(map[string]*types.MethodSet)
	methodSetCacheMu := sync.RWMutex{}
	contractMethodNames := make(map[string]map[string]bool)
	for _, contract := range project.Contracts {
		methodNames := make(map[string]bool)
		for _, method := range contract.Methods {
			methodNames[method.Name] = true
		}
		contractMethodNames[contract.ID] = methodNames
	}

	packages := make(map[string][]string)

	err = filepath.Walk(internal.ProjectRoot, func(filePath string, info os.FileInfo, walkErr error) error {
		if walkErr == nil && info != nil {
			if info.IsDir() {
				if helper.IsDirNameExcluded(info.Name()) {
					return filepath.SkipDir
				}
				if shouldExcludeDir(filePath, project.ExcludeDirs) {
					return filepath.SkipDir
				}
				return nil
			}

			if !helper.IsRelevantGoFile(info.Name()) {
				return nil
			}

			if isGeneratedFile(filePath) {
				return nil
			}

			if shouldExcludeDir(filepath.Dir(filePath), project.ExcludeDirs) {
				return nil
			}

			pkgDir := filepath.Dir(filePath)
			pkgPath, pkgErr := utils.GetPkgPath(pkgDir, true)
			if pkgErr != nil {
				// В WASM используем альтернативный способ получения пути пакета
				relPath, relErr := filepath.Rel(internal.ProjectRoot, pkgDir)
				if relErr == nil {
					relPath = filepath.ToSlash(relPath)
					relPath = strings.TrimPrefix(relPath, "./")
					if relPath != "" && relPath != "." {
						pkgPath = project.ModulePath + "/" + relPath
					} else {
						pkgPath = project.ModulePath
					}
				} else {
					slog.Debug(i18n.Msg("Failed to get package path"), slog.String("file", filePath), slog.String("error", pkgErr.Error()))
					return nil
				}
			}

			pkgPath = filepath.ToSlash(pkgPath)

			if _, exists := packages[pkgPath]; !exists {
				packages[pkgPath] = make([]string, 0)
			}
			packages[pkgPath] = append(packages[pkgPath], filePath)
		}
		return nil
	})

	if err != nil {
		slog.Debug(i18n.Msg("Failed to walk project directory"), slog.String("error", err.Error()))
		return
	}

	for pkgPath, goFiles := range packages {
		if len(goFiles) == 0 {
			continue
		}

		fset := token.NewFileSet()
		parsedFiles := make([]*ast.File, 0)
		for _, filePath := range goFiles {
			parsedFile, parseErr := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
			if parseErr != nil {
				continue
			}
			parsedFiles = append(parsedFiles, parsedFile)
		}

		if len(parsedFiles) == 0 {
			continue
		}

		mergedFile := mergeAstFiles(parsedFiles)

		structs := findStructsInFile(mergedFile)
		structMethods := buildStructMethodsMap(structs, parsedFiles)

		var implPkgInfo *PackageInfo
		pkgLoaded := false

		for _, structType := range structs {
			structMethodSet := structMethods[structType.Name]
			for _, contract := range project.Contracts {
				methodNames := contractMethodNames[contract.ID]
				hasMethods := len(methodNames) <= len(structMethodSet)
				if hasMethods {
					for methodName := range methodNames {
						if !structMethodSet[methodName] {
							hasMethods = false
							break
						}
					}
				}
				if !hasMethods {
					continue
				}
				if !pkgLoaded {
					pkgDir := filepath.Dir(goFiles[0])
					var lerr error
					if implPkgInfo, lerr = loader.LoadPackageFromFiles(pkgPath, pkgDir, fset, parsedFiles); lerr != nil {
						slog.Debug(i18n.Msg("Failed to load implementation package"),
							slog.String("package", pkgPath),
							slog.Any("error", lerr))
						continue
					}
					pkgLoaded = true
				}

				if implPkgInfo == nil {
					continue
				}

				cacheKey := fmt.Sprintf("%s:%s:%s:%s", pkgPath, structType.Name, contract.PkgPath, contract.Name)
				implementsCacheMu.RLock()
				cached, inCache := implementsCache[cacheKey]
				implementsCacheMu.RUnlock()

				var implementsResult bool
				if inCache {
					if !cached {
						continue
					}
					implementsResult = true
				} else {
					implementsResult = implementsContract(structType, contract, mergedFile, goFiles[0], pkgPath, project, loader, implPkgInfo, methodSetCache, pointerMethodSetCache, &methodSetCacheMu)
					implementsCacheMu.Lock()
					implementsCache[cacheKey] = implementsResult
					implementsCacheMu.Unlock()
				}

				if implementsResult {
					impl := &model.ImplementationInfo{
						PkgPath:    pkgPath,
						StructName: structType.Name,
						MethodsMap: make(map[string]*model.ImplementationMethod),
					}

					structObj := implPkgInfo.Types.Scope().Lookup(structType.Name)
					if structObj == nil {
						continue
					}

					structTypeName, ok := structObj.(*types.TypeName)
					if !ok {
						continue
					}

					namedType := structTypeName.Type()
					pointerType := types.NewPointer(namedType)
					mset := types.NewMethodSet(namedType)
					pointerMset := types.NewMethodSet(pointerType)

					for _, method := range contract.Methods {
						var methodObj *types.Selection
						if sel := mset.Lookup(implPkgInfo.Types, method.Name); sel != nil {
							methodObj = sel
						} else if sel := pointerMset.Lookup(implPkgInfo.Types, method.Name); sel != nil {
							methodObj = sel
						}

						if methodObj == nil {
							continue
						}

						methodAST := findMethodInFile(mergedFile, structType.Name, method.Name)

						implMethod := &model.ImplementationMethod{
							FilePath: makeRelativePath(goFiles[0]),
						}

						if methodAST != nil && methodAST.Body != nil {
							var signature *types.Signature
							if sig, ok := methodObj.Type().(*types.Signature); ok {
								signature = sig
							}
							errorTypes := findErrorTypesInMethodBody(methodAST.Body, signature, implPkgInfo)
							implMethod.ErrorTypes = errorTypes
						}

						impl.MethodsMap[method.Name] = implMethod
					}

					if len(impl.MethodsMap) > 0 {
						contract.Implementations = append(contract.Implementations, impl)
					}
				}
			}
		}
	}

	return
}

func findAllReceiverMethodNames(file *ast.File, structName string) (methodNames map[string]bool) {

	methodNames = make(map[string]bool)
	if file == nil {
		return
	}
	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Recv == nil || len(funcDecl.Recv.List) == 0 {
			continue
		}
		recv := funcDecl.Recv.List[0]
		var recvTypeName string
		switch rt := recv.Type.(type) {
		case *ast.Ident:
			recvTypeName = rt.Name
		case *ast.StarExpr:
			if ident, ok := rt.X.(*ast.Ident); ok {
				recvTypeName = ident.Name
			}
		}
		if recvTypeName != structName {
			continue
		}
		if funcDecl.Name != nil {
			methodNames[funcDecl.Name.Name] = true
		}
	}
	return
}

func buildStructMethodsMap(structs []structInfo, parsedFiles []*ast.File) (structMethods map[string]map[string]bool) {

	structMethods = make(map[string]map[string]bool, len(structs))
	for _, st := range structs {
		allMethods := make(map[string]bool)
		for _, file := range parsedFiles {
			for name := range findAllReceiverMethodNames(file, st.Name) {
				allMethods[name] = true
			}
		}
		structMethods[st.Name] = allMethods
	}
	return
}

func mergeAstFiles(files []*ast.File) (merged *ast.File) {

	seenImport := make(map[string]bool)
	var importSpecs []ast.Spec
	var decls []ast.Decl

	for _, f := range files {
		for _, d := range f.Decls {
			genDecl, ok := d.(*ast.GenDecl)
			if ok && genDecl.Tok == token.IMPORT {
				for _, spec := range genDecl.Specs {
					importSpec, ok := spec.(*ast.ImportSpec)
					if !ok {
						continue
					}
					path := importSpec.Path.Value
					if seenImport[path] {
						continue
					}
					seenImport[path] = true
					importSpecs = append(importSpecs, spec)
				}
				continue
			}
			decls = append(decls, d)
		}
	}

	if len(importSpecs) > 0 {
		importDecl := &ast.GenDecl{Tok: token.IMPORT, Specs: importSpecs}
		decls = append([]ast.Decl{importDecl}, decls...)
	}

	merged = &ast.File{
		Name:  files[0].Name,
		Decls: decls,
	}
	return
}

func findStructsInFile(file *ast.File) (structs []structInfo) {

	structs = make([]structInfo, 0)
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			structs = append(structs, structInfo{
				Name:   typeSpec.Name.Name,
				Fields: structType.Fields.List,
				Doc:    genDecl.Doc,
			})
		}
	}
	return
}

func implementsContract(structType structInfo, contract *model.Contract, _file *ast.File, _filePath string, pkgPath string, _project *model.Project, loader *AutonomousPackageLoader, implPkgInfo *PackageInfo, methodSetCache map[string]*types.MethodSet, pointerMethodSetCache map[string]*types.MethodSet, methodSetCacheMu *sync.RWMutex) (implements bool) {

	var ok bool
	var contractPkgInfo *PackageInfo
	if contractPkgInfo, ok = loader.GetPackage(contract.PkgPath); !ok {
		var lerr error
		if contractPkgInfo, lerr = loader.LoadPackageLazy(contract.PkgPath); lerr != nil {
			slog.Debug(i18n.Msg("Failed to load contract package"),
				slog.String("package", contract.PkgPath),
				slog.String("error", lerr.Error()))
			return
		}
	}
	if contractPkgInfo == nil || contractPkgInfo.Types == nil {
		return
	}

	contractIfaceObj := contractPkgInfo.Types.Scope().Lookup(contract.Name)

	if contractIfaceObj == nil {
		slog.Debug(i18n.Msg("Contract interface not found"),
			slog.String("contract", contract.Name),
			slog.String("package", contract.PkgPath))
		return
	}

	var contractTypeName *types.TypeName
	if contractTypeName, ok = contractIfaceObj.(*types.TypeName); !ok {
		return
	}

	var contractIface *types.Interface
	if contractIface, ok = contractTypeName.Type().Underlying().(*types.Interface); !ok {
		return
	}

	structObj := implPkgInfo.Types.Scope().Lookup(structType.Name)
	if structObj == nil {
		return
	}

	var structTypeName *types.TypeName
	if structTypeName, ok = structObj.(*types.TypeName); !ok {
		return
	}

	namedType := structTypeName.Type()
	methodSetKey := fmt.Sprintf("%s:%s", pkgPath, structType.Name)

	methodSetCacheMu.RLock()
	mset, hasMset := methodSetCache[methodSetKey]
	pointerMset, hasPointerMset := pointerMethodSetCache[methodSetKey]
	methodSetCacheMu.RUnlock()

	if !hasMset || !hasPointerMset {
		mset = types.NewMethodSet(namedType)
		pointerType := types.NewPointer(namedType)
		pointerMset = types.NewMethodSet(pointerType)

		methodSetCacheMu.Lock()
		methodSetCache[methodSetKey] = mset
		pointerMethodSetCache[methodSetKey] = pointerMset
		methodSetCacheMu.Unlock()
	}

	contractMethodCount := contractIface.NumMethods()
	if contractMethodCount == 0 {
		implements = true
		return
	}
	for i := range contractMethodCount {
		method := contractIface.Method(i)
		methodName := method.Name()
		var found *types.Selection
		if sel := mset.Lookup(implPkgInfo.Types, methodName); sel != nil {
			found = sel
		} else if sel := pointerMset.Lookup(implPkgInfo.Types, methodName); sel != nil {
			found = sel
		}
		if found == nil {
			if sel := mset.Lookup(nil, methodName); sel != nil {
				found = sel
			} else if sel := pointerMset.Lookup(nil, methodName); sel != nil {
				found = sel
			}
		}

		if found == nil {
			return
		}

		foundMethod, ok := found.Obj().(*types.Func)
		if !ok {
			return
		}
		foundSig, ok := foundMethod.Type().(*types.Signature)
		if !ok {
			return
		}
		contractSig, ok := method.Type().(*types.Signature)
		if !ok {
			return
		}

		if !types.Identical(foundSig.Params(), contractSig.Params()) {
			foundParams := foundSig.Params()
			contractParams := contractSig.Params()
			if foundParams.Len() != contractParams.Len() {
				return
			}
			for i := range foundParams.Len() {
				if foundParams.At(i).Type().String() != contractParams.At(i).Type().String() {
					return
				}
			}
		}

		if !types.Identical(foundSig.Results(), contractSig.Results()) {
			foundResults := foundSig.Results()
			contractResults := contractSig.Results()
			if foundResults.Len() != contractResults.Len() {
				return
			}
			for i := range foundResults.Len() {
				if foundResults.At(i).Type().String() != contractResults.At(i).Type().String() {
					return
				}
			}
		}
	}

	implements = true
	return
}

func findMethodInFile(file *ast.File, structName string, methodName string) (method *ast.FuncDecl) {

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if funcDecl.Name == nil {
			continue
		}
		if funcDecl.Name.Name != methodName {
			continue
		}
		if funcDecl.Recv == nil || len(funcDecl.Recv.List) == 0 {
			continue
		}
		recvType := funcDecl.Recv.List[0].Type
		if isReceiverForStruct(recvType, structName) {
			method = funcDecl
			return
		}
	}
	return
}
