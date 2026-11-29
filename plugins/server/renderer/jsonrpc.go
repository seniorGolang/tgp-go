// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
	"tgp/plugins/server/renderer/types"
)

func (r *contractRenderer) RenderJSONRPC() (err error) {

	if err = r.pkgRenderTo("srvctx", r.outDir, r.srvctxTemplateData()); err != nil {
		return fmt.Errorf("render srvctx package: %w", err)
	}

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	jsonPkg := r.getPackageJSON()
	srcFile.ImportName(PackageFiber, "fiber")
	srcFile.ImportName(PackageErrors, "errors")
	srcFile.ImportName("io", "io")
	srcFile.ImportName(PackageSlog, "slog")
	srcFile.ImportName(PackageSync, "sync")
	srcFile.ImportName(PackageBytes, "bytes")
	srcFile.ImportName(PackageTime, "time")
	srcFile.ImportName(r.contract.PkgPath, filepath.Base(r.contract.PkgPath))
	srcFile.ImportName(jsonPkg, keyJSON)
	srcFile.ImportName(PackageReflect, "reflect")
	srcFile.ImportName(PackageContext, "context")
	srcFile.ImportName(r.pkgPath(r.outDir)+"/srvctx", "srvctx")
	srcFile.ImportName(r.pkgPath(r.outDir)+"/stream", "stream")

	typeGen := types.NewGenerator(r.project, &srcFile)

	for _, method := range r.contract.Methods {
		if !r.methodIsJSONRPC(method) {
			continue
		}
		methodName := strings.ToLower(method.Name)
		srcFile.Func().Params(Id("http").Op("*").Id("http" + r.contract.Name)).
			Id("serve" + method.Name).
			Params(Id(VarNameFtx).Qual(PackageFiber, "Ctx")).
			Params(Err().Error()).
			Block(
				Return().Id("http").Dot("srv").Dot("serveMethodJsonRPC").Call(Id(VarNameFtx), Lit(methodName), Id("http").Dot(toLowerCamel(method.Name)+"WithContext")),
			)
		srcFile.Add(r.rpcMethodFuncWithContext(&srcFile, typeGen, method, jsonPkg))
	}

	err = srcFile.Save(path.Join(r.outDir, strings.ToLower(r.contract.Name)+"-jsonrpc.go"))
	return
}

func (r *contractRenderer) rpcMethodFuncWithContext(srcFile *GoFile, typeGen *types.Generator, method *model.Method, jsonPkg string) (c Code) {

	return Func().Params(Id("http").Op("*").Id("http"+r.contract.Name)).
		Id(toLowerCamel(method.Name)+"WithContext").
		Params(Id(VarNameCtx).Qual(PackageContext, "Context"), Id("requestBase").Id("baseJSONRPC")).
		Params(Id("responseBase").Op("*").Id("baseJSONRPC")).
		BlockFunc(func(bg *Group) {
			bg.Line()
			bg.Id(VarNameCtx).Op("=").Id("withMethodLogger").Call(Id(VarNameCtx), Lit(toLowerCamel(r.contract.Name)), Lit(toLowerCamel(method.Name)))
			bg.Line()
			bg.Var().Err().Error()
			bg.Var().Id("request").Id(requestStructName(r.contract.Name, method.Name))
			bg.Var().Id("response").Id(responseStructName(r.contract.Name, method.Name))
			bg.Line()
			bg.If(Id("requestBase").Dot("Params").Op("!=").Nil()).BlockFunc(func(ig *Group) {
				ig.If(Err().Op("=").Qual(jsonPkg, "Unmarshal").Call(Id("requestBase").Dot("Params"), Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(func(eg *Group) {
					eg.Return(Id("makeErrorResponseJsonRPC").Call(Id("requestBase").Dot("ID"), Id("invalidParamsError"), Lit("invalid params: ").Op("+").Err().Dot("Error").Call(), Nil()))
				})
			})
			bg.Add(r.applyOverlayFromContext(srcFile, typeGen, method, r.jsonRPCArgErrReturn(), true))
			bg.Line()
			bg.ListFunc(func(lg *Group) {
				for _, target := range r.responseAssignmentTargets(method, "response") {
					lg.Add(target)
				}
				lg.Err()
			}).Op("=").Id("http").Dot("svc").Dot(toLowerCamel(method.Name)).CallFunc(func(cg *Group) {
				cg.Id(VarNameCtx)
				for _, arg := range argsWithoutContext(method) {
					argCode := Id("request").Dot(r.requestStructFieldName(method, arg))
					if arg.IsEllipsis {
						argCode.Op("...")
					}
					cg.Add(argCode)
				}
			})
			bg.If(Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
				ig.If(Id("http").Dot("errorHandler").Op("!=").Nil()).Block(
					Err().Op("=").Id("http").Dot("errorHandler").Call(Err()),
				)
				ig.Return(Id("makeErrorResponseJsonRPCFromError").Call(Id(VarNameCtx), Id("requestBase").Dot("ID"), Err()))
			})
			bg.Id("responseBase").Op("=").Op("&").Id("baseJSONRPC").Values(Dict{
				Id("ID"):      Id("requestBase").Dot("ID"),
				Id("Version"): Id("Version"),
			})
			if len(r.resultNamesExcludeFromBody(method)) > 0 {
				bg.Id("resultForMarshal").Op(":=").Add(r.resultForMarshalValues(method, "response"))
				bg.If(List(Id("responseBase").Dot("Result"), Err()).Op("=").Qual(jsonPkg, "Marshal").Call(Op("&").Id("resultForMarshal")).Op(";").Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
					ig.If(Id("logger").Op(":=").Qual(r.pkgPath(r.outDir)+"/srvctx", "FromCtx").Types(Op("*").Qual(PackageSlog, "Logger")).Call(Id(VarNameCtx)).Op(";").Id("logger").Op("!=").Nil()).Block(
						Id("logger").Dot("Error").Call(Lit("JSON-RPC response marshal error"), Qual(PackageSlog, "Any").Call(Lit("error"), Err())),
					)
					ig.Return(Id("makeErrorResponseJsonRPC").Call(Id("requestBase").Dot("ID"), Id("internalError"), Lit("response body could not be encoded: ").Op("+").Err().Dot("Error").Call(), Nil()))
				})
			} else {
				bg.If(List(Id("responseBase").Dot("Result"), Err()).Op("=").Qual(jsonPkg, "Marshal").Call(r.responseMarshalArg(method, "response")).Op(";").Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
					ig.If(Id("logger").Op(":=").Qual(r.pkgPath(r.outDir)+"/srvctx", "FromCtx").Types(Op("*").Qual(PackageSlog, "Logger")).Call(Id(VarNameCtx)).Op(";").Id("logger").Op("!=").Nil()).Block(
						Id("logger").Dot("Error").Call(Lit("JSON-RPC response marshal error"), Qual(PackageSlog, "Any").Call(Lit("error"), Err())),
					)
					ig.Return(Id("makeErrorResponseJsonRPC").Call(Id("requestBase").Dot("ID"), Id("internalError"), Lit("response body could not be encoded: ").Op("+").Err().Dot("Error").Call(), Nil()))
				})
			}
			bg.Line()
			bg.Return()
		})
}

func (r *contractRenderer) jsonRPCArgErrReturn() func(arg, header string) []Code {

	return func(_arg, _header string) []Code {
		return []Code{
			Return(Id("makeErrorResponseJsonRPC").Call(Id("requestBase").Dot("ID"), Id("invalidParamsError"), Lit("http header could not be decoded: ").Op("+").Err().Dot("Error").Call(), Nil())),
		}
	}
}
