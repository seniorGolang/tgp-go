// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path"
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive
)

func (r *transportRenderer) RenderTransportJSONRPC() (err error) {

	jsonrpcPath := path.Join(r.outDir, "jsonrpc.go")

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	r.renderJSONRPCImports(&srcFile)
	r.renderJSONRPCTypes(&srcFile)
	r.renderJSONRPCConstants(&srcFile)
	r.renderJSONRPCFunctions(&srcFile)

	return srcFile.Save(jsonrpcPath)
}

func (r *transportRenderer) renderJSONRPCImports(srcFile *GoFile) {

	srcFile.ImportName(PackageFiber, "fiber")
	srcFile.ImportName("io", "io")
	srcFile.ImportName(PackageSync, "sync")
	srcFile.ImportName(PackageBytes, "bytes")
	srcFile.ImportName(PackageStrings, "strings")
	srcFile.ImportName(PackageErrors, "errors")
	srcFile.ImportName(PackageFmt, "fmt")
	srcFile.ImportName(PackageSlog, "slog")
	srcFile.ImportName(PackageStrconv, "strconv")
	jsonPkg := r.getPackageJSON()
	srcFile.ImportName(jsonPkg, keyJSON)
	srcFile.ImportName(PackageContext, "context")
	srcFile.ImportName(r.pkgPath(r.outDir)+"/srvctx", "srvctx")
	srcFile.ImportName(r.pkgPath(r.outDir)+"/stream", "stream")
}

func (r *transportRenderer) renderJSONRPCTypes(srcFile *GoFile) {

	srcFile.Line().Add(r.jsonrpcConstants())
	srcFile.Add(r.idJSONRPC()).Line()
	srcFile.Add(r.baseJSONRPC()).Line()
	srcFile.Add(r.errorJSONRPC()).Line()
	srcFile.Add(r.batchResultType()).Line()
	if !r.jsonRPCNeedsOverlay(nil) {
		return
	}
	srcFile.Line()
	srcFile.Add(r.requestOverlayKeyType()).Line()
	srcFile.Add(r.requestOverlayStructType()).Line()
	srcFile.Add(r.requestOverlayGetMethod()).Line()
	srcFile.Add(r.requestOverlayFromFiberFunc())
}

func (r *transportRenderer) renderJSONRPCConstants(_srcFile *GoFile) {

}

func (r *transportRenderer) renderJSONRPCFunctions(srcFile *GoFile) {

	srcFile.Add(r.sendResponseJSONRPCFunc())
	srcFile.Line()
	srcFile.Add(r.sendJSONRPCResponseFunc())
	srcFile.Line()
	srcFile.Line().Type().Id("methodJsonRPC").
		Func().
		Params(Id(VarNameCtx).Qual(PackageContext, "Context"), Id("requestBase").Id("baseJSONRPC")).
		Params(Id("responseBase").Op("*").Id("baseJSONRPC"))
	srcFile.Line()
	srcFile.Line().Add(r.initJSONRPCFunc())
	srcFile.Line()
	srcFile.Add(r.batchDispatcherType())
	srcFile.Add(r.batchDispatcherHandleFunc())
	srcFile.Add(r.serveMethodJSONRPCFunc())
	srcFile.Add(r.batchFunc())
	srcFile.Add(r.singleBatchFunc())
	srcFile.Line()
	srcFile.Line()
	srcFile.Add(r.validateJSONRPCRequestFunc())
	srcFile.Line()
	srcFile.Add(r.makeErrorResponseJSONRPCFunc())
	srcFile.Line()
	srcFile.Add(r.makeErrorResponseJSONRPCFromErrorFunc())
}

func (r *transportRenderer) jsonrpcConstants() (c Code) {

	return Const().Op("(").
		Line().Id("defaultMaxBatchSize").Op("=").Lit(100).
		Line().Id("defaultMaxParallelBatch").Op("=").Lit(10).
		Line().Id("Version").Op("=").Lit("2.0").
		Line().Id("syncHeader").Op("=").Lit("X-Sync-On").
		Line().Id("parseError").Op("=").Lit(-32700).
		Line().Id("invalidRequestError").Op("=").Lit(-32600).
		Line().Id("methodNotFoundError").Op("=").Lit(-32601).
		Line().Id("invalidParamsError").Op("=").Lit(-32602).
		Line().Id("internalError").Op("=").Lit(-32603).
		Line().Id("serverError").Op("=").Lit(-32000).
		Op(")")
}

func (r *transportRenderer) idJSONRPC() (c Code) {

	jsonPkg := r.getPackageJSON()
	return Type().Id("idJSONRPC").Op("=").Qual(jsonPkg, "RawMessage")
}

func (r *transportRenderer) baseJSONRPC() (c Code) {

	jsonPkg := r.getPackageJSON()
	return Type().Id("baseJSONRPC").StructFunc(func(tg *Group) {
		tg.Id("ID").Id("idJSONRPC").Tag(map[string]string{keyJSON: "id"})
		tg.Id("Version").Id(typeString).Tag(map[string]string{keyJSON: "jsonrpc"})
		tg.Id("Method").Id(typeString).Tag(map[string]string{keyJSON: "method,omitempty"})
		tg.Id("Error").Op("*").Id("errorJSONRPC").Tag(map[string]string{keyJSON: "error,omitempty"})
		tg.Id("Params").Qual(jsonPkg, "RawMessage").Tag(map[string]string{keyJSON: "params,omitempty"})
		tg.Id("Result").Qual(jsonPkg, "RawMessage").Tag(map[string]string{keyJSON: "result,omitempty"})
	})
}

func (r *transportRenderer) errorJSONRPC() (c Code) {

	return Type().Id("errorJSONRPC").Struct(
		Id("Code").Id("int").Tag(map[string]string{keyJSON: "code"}),
		Id("Message").Id(typeString).Tag(map[string]string{keyJSON: "message"}),
		Id("Data").Id("any").Tag(map[string]string{keyJSON: "data,omitempty"}),
	).Line().Func().Params(Err().Id("errorJSONRPC")).
		Id("Error").
		Params().
		Params(String()).
		Block(
			Return(Err().Dot("Message")),
		)
}

func (r *transportRenderer) batchResultType() (c Code) {

	return Type().Id("batchResult").Struct(
		Id("idx").Int(),
		Id("response").Op("*").Id("baseJSONRPC"),
	)
}

func (r *transportRenderer) requestOverlayKeyType() (c Code) {

	return Line().
		Type().Id("requestOverlayKey").Struct().Line().
		Var().Id("keyRequestOverlay").Op("=").Id("requestOverlayKey").Values()
}

func (r *transportRenderer) requestOverlayStructType() (c Code) {

	headerNames, cookieNames := r.jsonRPCUsedOverlayKeys()
	return Type().Id("requestOverlay").StructFunc(func(tg *Group) {
		for _, name := range headerNames {
			tg.Id(overlayKeyToFieldName(name)).String()
		}
		for _, name := range cookieNames {
			tg.Id(overlayKeyToFieldName(name)).String()
		}
	})
}

func (r *transportRenderer) requestOverlayGetMethod() (c Code) {

	headerNames, cookieNames := r.jsonRPCUsedOverlayKeys()
	cases := make([]Code, 0, len(headerNames)+len(cookieNames)+1)
	for _, name := range headerNames {
		cases = append(cases, Case(Lit(name)).Block(Return(Id("o").Dot(overlayKeyToFieldName(name)))))
	}
	for _, name := range cookieNames {
		cases = append(cases, Case(Lit(name)).Block(Return(Id("o").Dot(overlayKeyToFieldName(name)))))
	}
	cases = append(cases, Default().Block(Return(Lit(""))))
	return Func().Params(Id("o").Id("requestOverlay")).Id("Get").Params(Id("key").String()).Params(String()).Block(
		Switch(Id("key")).Block(cases...),
	)
}

func (r *transportRenderer) requestOverlayFromFiberFunc() (c Code) {

	headerNames, cookieNames := r.jsonRPCUsedOverlayKeys()
	return Line().Func().Id("requestOverlayFromFiber").
		Params(Id(VarNameFtx).Qual(PackageFiber, "Ctx")).
		Params(Id("overlay").Id("requestOverlay")).
		BlockFunc(func(block *Group) {
			for _, name := range headerNames {
				block.Id("overlay").Dot(overlayKeyToFieldName(name)).Op("=").Id(VarNameFtx).Dot("Get").Call(Lit(name))
			}
			for _, name := range cookieNames {
				block.Id("overlay").Dot(overlayKeyToFieldName(name)).Op("=").Id(VarNameFtx).Dot("Cookies").Call(Lit(name))
			}
			block.Return()
		})
}

func setRequestOverlayContext() (c Code) {

	return Id(VarNameFtx).Dot("SetContext").Call(
		Qual(PackageContext, "WithValue").Call(
			Id(VarNameFtx).Dot("Context").Call(),
			Id("keyRequestOverlay"),
			Id("requestOverlayFromFiber").Call(Id(VarNameFtx)),
		),
	)
}

// makeErrorResponseJSONRPCFromErrorFunc — единственная точка решения вида ошибки:
// пара внутренняя/внешняя распознаётся структурно — внутренняя форма остаётся
// в call-логе, внешняя уходит клиенту; код проводки берётся из Code() ошибки,
// уходящей в проводку, транспортные дефолты применяются только без переопределения:
// wireInternal без пары — internalError, остальное — serverError.
func (r *transportRenderer) makeErrorResponseJSONRPCFromErrorFunc() (c Code) {

	return Func().Id("makeErrorResponseJsonRPCFromError").
		Params(Id(VarNameCtx).Qual(PackageContext, "Context"), Id("id").Id("idJSONRPC"), Err().Error()).
		Params(Id("response").Op("*").Id("baseJSONRPC")).
		BlockFunc(func(bg *Group) {
			bg.Var().Id("dual").Id("wireExternal")
			bg.Var().Id("marked").Id("wireInternal")
			bg.Var().Id("coder").Id("withErrorCode")
			bg.Id("code").Op(":=").Id("serverError")
			bg.If(Qual(PackageErrors, "As").Call(Err(), Op("&").Id("dual"))).Block(
				Err().Op("=").Id("dual").Dot("ExternalError").Call(),
			).Else().If(
				Qual(PackageErrors, "As").Call(Err(), Op("&").Id("marked")).Op("&&").Id("marked").Dot("WireInternal").Call(),
			).Block(
				Id("code").Op("=").Id("internalError"),
			)
			bg.If(Qual(PackageErrors, "As").Call(Err(), Op("&").Id("coder"))).Block(
				Id("code").Op("=").Id("coder").Dot("Code").Call(),
			)
			bg.Return(Id("makeErrorResponseJsonRPC").Call(Id("id"), Id("code"), Err().Dot("Error").Call(), Err()))
		})
}

// serveMethodJSONRPCFunc — единый single-диспетчер всех JSON-RPC сервисов:
// пустой method — -32601 (T-7), невалидный запрос — error-ответ с id null (T-12).
func (r *transportRenderer) serveMethodJSONRPCFunc() (c Code) {

	jsonPkg := r.getPackageJSON()
	srvctxPkgPath := r.pkgPath(r.outDir) + "/srvctx"
	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("serveMethodJsonRPC").
		ParamsFunc(func(pg *Group) {
			pg.Id(VarNameFtx).Qual(PackageFiber, "Ctx")
			pg.Id("methodName").String()
			pg.Id("methodHandler").Id("methodJsonRPC")
		}).
		Params(Err().Error()).
		BlockFunc(func(bg *Group) {
			bg.Line()
			if r.jsonRPCNeedsOverlay(nil) {
				bg.Add(setRequestOverlayContext())
			}
			bg.Id("methodHTTP").Op(":=").Id(VarNameFtx).Dot("Method").Call()
			bg.If(Id("methodHTTP").Op("!=").Qual(PackageFiber, "MethodPost")).BlockFunc(func(ig *Group) {
				ig.Id(VarNameFtx).Dot("Response").Call().Dot("SetStatusCode").Call(Qual(PackageFiber, "StatusMethodNotAllowed"))
				ig.If(List(Id("_"), Err()).Op("=").Id(VarNameFtx).Dot("WriteString").Call(Lit("only POST method supported")).Op(";").Err().Op("!=").Nil()).Block(
					Return(),
				)
				ig.Return()
			})
			bg.Var().Id("request").Id("baseJSONRPC")
			bg.Var().Id("response").Op("*").Id("baseJSONRPC")
			bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
			bg.If(Err().Op("=").Qual(jsonPkg, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
				ig.If(Qual(PackageErrors, "Is").Call(Err(), Id("errBodyTooLarge"))).Block(
					Return().Id("sendHTTPError").Call(Id(VarNameFtx), Qual(PackageFiber, "StatusRequestEntityTooLarge"), Lit("request body too large")),
				)
				// Сырая причина декодирования — только в лог: клиенту фиксированный текст.
				ig.If(Id("logger").Op(":=").Qual(srvctxPkgPath, "FromCtx").Types(Op("*").Qual(PackageSlog, "Logger")).Call(Id(VarNameFtx).Dot("Context").Call()).Op(";").Id("logger").Op("!=").Nil()).Block(
					Id("logger").Dot("Error").Call(Lit("json-rpc request body could not be decoded"), Qual(PackageSlog, "Any").Call(Lit("error"), Err())),
				)
				ig.Return().Id("sendHTTPError").Call(Id(VarNameFtx), Qual(PackageFiber, "StatusBadRequest"), Lit("request body could not be decoded"))
			})
			bg.If(Err().Op("=").Id("validateJsonRPCRequest").Call(Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
				ig.Id(VarNameFtx).Dot("Status").Call(Qual(PackageFiber, "StatusBadRequest"))
				ig.Return(Id("sendResponse").Call(Id(VarNameFtx), Id("makeErrorResponseJsonRPC").Call(Id("request").Dot("ID"), Id("invalidRequestError"), Lit("invalid JSON-RPC request: ").Op("+").Err().Dot("Error").Call(), Nil())))
			})
			bg.Id("methodNameOrigin").Op(":=").Id("request").Dot("Method")
			bg.Id("method").Op(":=").Qual(PackageStrings, "ToLower").Call(Id("request").Dot("Method"))
			bg.If(Id("method").Op("!=").Id("methodName")).BlockFunc(func(ig *Group) {
				ig.Return().Id("sendJSONRPCResponse").Call(Id(VarNameFtx), Id("request").Dot("ID"), Id("makeErrorResponseJsonRPC").Call(Id("request").Dot("ID"), Id("methodNotFoundError"), Lit("invalid method ").Op("+").Id("methodNameOrigin"), Nil()))
			})
			bg.Id("response").Op("=").Id("methodHandler").Call(Id(VarNameFtx).Dot("Context").Call(), Id("request"))
			bg.If(Id("response").Op("!=").Nil()).Block(
				Return().Id("sendJSONRPCResponse").Call(Id(VarNameFtx), Id("request").Dot("ID"), Id("response")),
			)
			bg.Return()
		})
}
