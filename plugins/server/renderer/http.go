// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path"
	"path/filepath"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
)

func (r *contractRenderer) RenderHTTP() (err error) {

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	srcFile.ImportName(PackageFiber, "fiber")
	srcFile.ImportName(r.contract.PkgPath, filepath.Base(r.contract.PkgPath))

	r.renderHTTPTypes(&srcFile)
	r.renderHTTPNewFunc(&srcFile)
	r.renderHTTPServiceFunc(&srcFile)
	r.renderHTTPWithFuncs(&srcFile)
	r.renderHTTPSetRoutes(&srcFile)

	return srcFile.Save(path.Join(r.outDir, strings.ToLower(r.contract.Name)+"-http.go"))
}

func (r *contractRenderer) renderHTTPTypes(srcFile *GoFile) {

	fields := []Code{
		Id("errorHandler").Id("ErrorHandler"),
		Id("svc").Op("*").Id("server" + r.contract.Name),
	}
	// base нужен только escape-hatch методам (handler= / http-response=) —
	// в остальных контрактах поле мёртвое.
	if r.contractUsesBase() {
		fields = append(fields, Id("base").Qual(r.contract.PkgPath, r.contract.Name))
	}
	// srv нужен всем контрактам: route-level in-flight (requests_in_flight)
	// читает http.srv.inFlightMiddleware в SetRoutes безусловно.
	fields = append(fields, Id("srv").Op("*").Id("Server"))
	srcFile.Type().Id("http" + r.contract.Name).Struct(fields...)
}

func (r *contractRenderer) renderHTTPNewFunc(srcFile *GoFile) {

	values := Dict{
		Id("svc"): Id("newServer" + r.contract.Name).Call(Id("svc" + r.contract.Name)),
	}
	if r.contractUsesBase() {
		values[Id("base")] = Id("svc" + r.contract.Name)
	}
	srcFile.Line().Func().Id("new"+r.contract.Name).
		Params(Id("svc"+r.contract.Name).Qual(r.contract.PkgPath, r.contract.Name)).
		Params(Id("srv").Op("*").Id("http"+r.contract.Name)).
		Block(
			Line().Id("srv").Op("=").Op("&").Id("http"+r.contract.Name).Values(values),
			Return(),
		)
}

func (r *contractRenderer) renderHTTPServiceFunc(srcFile *GoFile) {

	srcFile.Line().Func().Params(Id("http").Op("*").Id("http" + r.contract.Name)).
		Id("Service").
		Params().
		Params(Op("*").Id("server" + r.contract.Name)).
		Block(
			Return(Id("http").Dot("svc")),
		)
}

func (r *contractRenderer) renderHTTPWithFuncs(srcFile *GoFile) {

	// WithLog/WithTrace/WithMetrics вызываются напрямую на httpX.svc из
	// Server.With* — форвардеры на httpX не генерируются.
	srcFile.Line().Add(r.httpWithErrorHandler())
}

func (r *contractRenderer) renderHTTPSetRoutes(srcFile *GoFile) {

	// routeArgs — (путь, [in-flight], хендлер): in-flight живёт на уровне
	// маршрута, где ftx.Route() уже сопоставлен; на app-level Use путь —
	// псевдо-маршрут самого Use (fiber v3), лейбл был неверным.
	routeArgs := func(path Code, handler Code) (args []Code) {
		args = []Code{path}
		if r.hasMetrics() {
			args = append(args, Id("inFlight"))
		}
		args = append(args, handler)
		return args
	}
	srcFile.Line().Func().Params(Id("http").Op("*").Id("http" + r.contract.Name)).
		Id("SetRoutes").
		Params(Id("route").Op("*").Qual(PackageFiber, "App")).
		BlockFunc(func(bg *Group) {
			if r.hasMetrics() {
				// Привязка метода к nil-получателю допустима: без сервера метрика пропускается.
				bg.Id("inFlight").Op(":=").Id("http").Dot("srv").Dot("inFlightMiddleware")
			}
			if model.IsAnnotationSet(r.project, r.contract, nil, nil, model.TagServerJSONRPC) && r.contractHasJSONRPCMethods(r.contract) {
				// Диспетчер batch-пути собран в initJSONRPC до wire — здесь только связка.
				// Контракт без jsonrpc-методов не регистрирует ни диспетчер, ни живой
				// маршрут, вечно отвечающий -32601.
				bg.Id("route").Dot("Post").Call(routeArgs(Lit(r.batchPath()), Id("http").Dot("srv").Dot("jsonRPCBatch").Index(Lit(r.batchPath())).Dot("handle"))...)
				for _, method := range r.contract.Methods {
					if !r.methodIsJSONRPC(method) {
						continue
					}
					bg.Id("route").Dot("Post").Call(routeArgs(Lit(r.methodJSONRPCPath(method)), Id("http").Dot("serve"+method.Name))...)
				}
			}
			if model.IsAnnotationSet(r.project, r.contract, nil, nil, model.TagServerHTTP) {
				for _, method := range r.contract.Methods {
					if !r.methodIsHTTP(method) {
						continue
					}
					if handlerValue := model.GetAnnotationValue(r.project, r.contract, method, nil, TagHandler, ""); handlerValue != "" && strings.Contains(handlerValue, ":") {
						handlerQual := r.methodHandlerQual(srcFile, method)
						bg.Id("route").Dot(toCamel(r.methodHTTPMethod(method))).
							Call(routeArgs(Lit(r.methodHTTPPath(method)), Func().Params(Id(VarNameFtx).Qual(PackageFiber, "Ctx")).Params(Err().Error()).Block(
								Return(handlerQual.Call(Id(VarNameFtx), Id("http").Dot("base"))),
							))...)
						continue
					}
					bg.Id("route").Dot(toCamel(r.methodHTTPMethod(method))).
						Call(routeArgs(Lit(r.methodHTTPPath(method)), Id("http").Dot("serve"+method.Name))...)
				}
			}
			if model.ContractHasWS(r.project, r.contract) {
				wsPath := model.ContractWSPath(r.project, r.contract)
				bg.Id("route").Dot("Use").Call(Lit(wsPath), Func().Params(Id(VarNameFtx).Qual(PackageFiber, "Ctx")).Params(Err().Error()).Block(
					If(Op("!").Qual(PackageFiberWebsocket, "IsWebSocketUpgrade").Call(Id(VarNameFtx))).Block(
						Return(Qual(PackageFiber, "ErrUpgradeRequired")),
					),
					// CSWSH до апгрейда: непустой Origin не из этого хоста — 403.
					If(Id("http").Dot("srv").Op("!=").Nil().Op("&&").Id("http").Dot("srv").Dot("wsOriginSame")).BlockFunc(func(og *Group) {
						og.Id("origin").Op(":=").Id(VarNameFtx).Dot("Get").Call(Lit("Origin"))
						og.If(Id("origin").Op("!=").Lit("").Op("&&").Op("!").Id("wsOriginMatches").Call(Id("origin"), Id(VarNameFtx).Dot("Hostname").Call())).Block(
							Return(Qual(PackageFiber, "ErrForbidden")),
						)
					}),
					If(Id("http").Dot("srv").Op("!=").Nil()).Block(
						If(Op("!").Id("http").Dot("srv").Dot("acquireWS").Call()).Block(
							Return(Qual(PackageFiber, "NewError").Call(Qual(PackageFiber, "StatusServiceUnavailable"), Lit("too many WS connections"))),
						),
					),
					Id(VarNameFtx).Dot("Locals").Call(Lit("wsCtx"), Id(VarNameFtx).Dot("Context").Call()),
					If(Err().Op("=").Id(VarNameFtx).Dot("Next").Call().Op(";").Err().Op("!=").Nil()).Block(
						If(Id("http").Dot("srv").Op("!=").Nil()).Block(
							Id("http").Dot("srv").Dot("releaseWS").Call(),
						),
						Return(),
					),
					Return(),
				))
				bg.Id("route").Dot("Get").Call(routeArgs(Lit(wsPath), Qual(PackageFiberWebsocket, "New").Call(Id("http").Dot("serveWS")))...)
			}
			if model.ContractHasSSE(r.project, r.contract) {
				for _, method := range r.contract.Methods {
					if model.MethodIsSSE(r.project, r.contract, method) {
						bg.Id("route").Dot("Post").Call(routeArgs(Lit(model.MethodSSEPath(r.project, r.contract, method)), Id("http").Dot("serveSSE"+method.Name))...)
					}
				}
			}
		})
}

func (r *contractRenderer) httpWithErrorHandler() (c Code) {

	return Func().Params(Id("http").Op("*").Id("http" + r.contract.Name)).
		Id("WithErrorHandler").
		Params(Id("handler").Id("ErrorHandler")).
		Params(Op("*").Id("http" + r.contract.Name)).
		BlockFunc(func(bg *Group) {
			bg.Id("http").Dot("errorHandler").Op("=").Id("handler")
			bg.Return(Id("http"))
		})
}
