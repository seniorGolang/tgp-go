// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/content"
	"tgp/internal/model"
	"tgp/plugins/server/renderer/types"
)

func (r *contractRenderer) RenderREST() (err error) {

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	jsonPkg := r.getPackageJSON()
	srcFile.ImportName(PackageFiber, "fiber")
	srcFile.ImportName(r.contract.PkgPath, filepath.Base(r.contract.PkgPath))
	srcFile.ImportName(jsonPkg, keyJSON)
	srcFile.ImportName(PackageReflect, "reflect")
	srcFile.ImportName(PackageFmt, "fmt")
	srcFile.ImportName(PackageStrconv, "strconv")
	srcFile.ImportName(PackageStrings, "strings")
	srcFile.ImportName("io", "io")
	srcFile.ImportName(r.pkgPath(r.outDir)+"/srvctx", "srvctx")
	for _, method := range r.contract.Methods {
		if !r.methodIsHTTP(method) || (!r.methodRequestMultipart(method) && !r.methodResponseMultipart(method)) {
			continue
		}
		srcFile.ImportName(PackageMime, "mime")
		srcFile.ImportName(PackageMimeMultipart, "multipart")
		srcFile.ImportName(PackageBytes, "bytes")
		srcFile.ImportName(PackageNetTextproto, "textproto")
		srcFile.ImportName(PackageErrors, "errors")
		if len(r.methodRequestBodyStreamArgs(method)) > 1 {
			srcFile.ImportName(r.pkgPath(r.outDir)+"/stream", "stream")
		}
	}
	for _, method := range r.contract.Methods {
		if !r.methodIsHTTP(method) {
			continue
		}
		if r.methodRequestBodyStreamArg(method) != nil && !r.methodRequestMultipart(method) {
			srcFile.ImportName(PackageMime, "mime")
			break
		}
	}
	for _, method := range r.contract.Methods {
		if r.methodIsHTTP(method) && model.HTTPAllowsEmptyRequestBody(r.project, r.contract, method) {
			srcFile.ImportName(PackageErrors, "errors")
			break
		}
	}
	kindsUsed := make(map[string]struct{})
	for _, method := range r.contract.Methods {
		if !r.methodIsHTTP(method) {
			continue
		}
		kindsUsed[content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagRequestContentType, "application/json"))] = struct{}{}
		kindsUsed[content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagResponseContentType, "application/json"))] = struct{}{}
	}
	for k := range kindsUsed {
		switch k {
		case content.KindForm:
			srcFile.ImportName(PackageURL, "url")
		case content.KindXML:
			srcFile.ImportName(PackageXML, "xml")
		case content.KindMsgpack:
			srcFile.ImportName(PackageMsgpack, "msgpack")
		case content.KindCBOR:
			srcFile.ImportName(PackageCBOR, "cbor")
		case content.KindYAML:
			srcFile.ImportName(PackageYAML, "yaml")
		}
	}
	typeGen := types.NewGenerator(r.project, &srcFile)

	for _, method := range r.contract.Methods {
		if !r.methodIsHTTP(method) {
			continue
		}
		if handlerValue := model.GetAnnotationValue(r.project, r.contract, method, nil, TagHandler, ""); handlerValue != "" && strings.Contains(handlerValue, ":") {
			continue
		}
		srcFile.Add(r.httpServeMethodFunc(&srcFile, typeGen, method, jsonPkg))
	}

	err = srcFile.Save(path.Join(r.outDir, strings.ToLower(r.contract.Name)+"-rest.go"))
	return
}

func (r *contractRenderer) httpServeMethodFunc(srcFile *GoFile, typeGen *types.Generator, method *model.Method, jsonPkg string) (c Code) {

	srvctxPkgPath := r.pkgPath(r.outDir) + "/srvctx"
	return Func().Params(Id("http").Op("*").Id("http" + r.contract.Name)).
		Id("serve" + method.Name).
		Params(Id(VarNameFtx).Qual(PackageFiber, "Ctx")).
		Params(Err().Error()).
		BlockFunc(func(bg *Group) {
			bg.Line()
			bg.Id("clientID").Op(":=").Qual(srvctxPkgPath, "GetClientID").Call(Id(VarNameFtx).Dot("Context").Call())
			bg.If(Id("done").Op(":=").Id("observeEntry").Call(Id(VarNameFtx), Id("clientID"), Lit("rest")).Op(";").Id("done").Op("!=").Nil()).Block(
				Defer().Id("done").Call(Op("&").Err()),
			)
			// request живёт только пока его кто-то читает: svc-аргументы,
			// декодирование тела или биндинг заголовков/query/params.
			if len(argsWithoutContext(method)) > 0 {
				bg.Var().Id("request").Id(requestStructName(r.contract.Name, method.Name))
			}
			if successCodeStr := model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagHTTPSuccess, ""); successCodeStr != "" {
				if successCode, err := strconv.Atoi(successCodeStr); err == nil && successCode != 0 {
					bg.Id(VarNameFtx).Dot("Response").Call().Dot("SetStatusCode").Call(Lit(successCode))
				}
			}
			requestMultipart := r.methodRequestMultipart(method)
			bodyStreamArg := r.methodRequestBodyStreamArg(method)
			if requestMultipart {
				bg.Add(r.httpServeMultipartRequest(method))
			} else if bodyStreamArg == nil && model.HTTPNeedsRequestBodyDecode(r.project, r.contract, method) {
				reqKind := content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagRequestContentType, "application/json"))
				r.httpServeRequestBodyDecode(bg, jsonPkg, method, reqKind)
				bg.Add(r.httpArgHeadersBodyMode(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
				bg.Add(r.httpCookiesBodyMode(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
			}
			if !requestMultipart && bodyStreamArg != nil {
				bg.Add(r.httpServePipeRequestContentTypeCheck(method))
				bg.Id("request").Dot(r.requestStructFieldName(method, bodyStreamArg)).Op("=").Id("streamBodyReader").Call(Id(VarNameFtx))
			}
			bg.Add(r.urlArgs(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
			bg.Add(r.urlParams(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
			bg.Add(r.httpArgHeaders(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
			bg.Add(r.httpCookies(srcFile, typeGen, method, r.sendBadRequestOnDecodeError()))
			if responseMethod := model.GetAnnotationValue(r.project, r.contract, method, nil, TagHTTPResponse, ""); responseMethod != "" {
				args := argsWithoutContext(method)
				callArgs := make([]Code, 0, len(args)+2)
				callArgs = append(callArgs, Id(VarNameFtx), Id("http").Dot("base"))
				for _, arg := range args {
					callArgs = append(callArgs, Id("request").Dot(r.requestStructFieldName(method, arg)))
				}
				bg.Return(toIDWithImport(responseMethod, srcFile).Call(callArgs...))
			} else {
				responseStreamResult := r.methodResponseBodyStreamResult(method)
				bg.Var().Id("response").Id(responseStructName(r.contract.Name, method.Name))
				// Единый слой вызова: метод-логгер, svc через middleware-поле и
				// errorHandler — без промежуточной обёртки над каждым методом.
				bg.Id(VarNameCtx).Op(":=").Id("withMethodLogger").Call(Id(VarNameFtx).Dot("Context").Call(), Lit(toLowerCamel(r.contract.Name)), Lit(toLowerCamel(method.Name)))
				bg.If(ListFunc(func(lg *Group) {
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
				}).Op(";").Err().Op("!=").Nil()).BlockFunc(func(ig *Group) {
					ig.If(Id("http").Dot("errorHandler").Op("!=").Nil()).Block(
						Err().Op("=").Id("http").Dot("errorHandler").Call(Err()),
					)
				})
				if r.methodResponseMultipart(method) {
					bg.Add(r.httpServeMultipartResponseDefers(method))
					bg.Line()
				} else if responseStreamResult != nil {
					fieldName := r.responseStructFieldName(method, responseStreamResult)
					bg.If(Id("response").Dot(fieldName).Op("!=").Nil()).Block(
						Defer().Func().Params().Block(
							Id("_").Op("=").Id("response").Dot(fieldName).Dot("Close").Call(),
						).Call(),
					)
				}
				bg.If(Err().Op("==").Nil()).BlockFunc(func(bf *Group) {
					var ex Statement
					ex.Add(r.httpRetCookies(method))
					ex.Add(r.httpRetHeaders(method))
					bf.If(List(Id("redirect"), Id("ok")).Op(":=").Id("any").Call(Id("response")).Op(".").Call(Id("withRedirect")).Op(";").Id("ok")).Block(
						Return().Id(VarNameFtx).Dot("Redirect").Call().Dot("To").Call(Id("redirect").Dot("RedirectTo").Call()),
					)
					if len(ex) > 0 {
						bf.Add(&ex)
					}
					switch {
					case r.methodResponseMultipart(method):
						bf.Add(r.httpServeMultipartResponse(method))
						bf.Return()
					case responseStreamResult != nil:
						contentType := model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagResponseContentType, "application/octet-stream")
						bf.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(contentType))
						bf.List(Id("_"), Err()).Op("=").Qual("io", "Copy").Call(Id(VarNameFtx).Dot("Response").Call().Dot("BodyWriter").Call(), Id("response").Dot(r.responseStructFieldName(method, responseStreamResult)))
						bf.Return()
					case len(resultsWithoutError(method)) == 1 && model.IsAnnotationSet(r.project, r.contract, method, nil, model.TagHTTPEnableInlineSingle):
						r.httpServeResponseEncode(bf, method, content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagResponseContentType, "application/json")), "response", true)
					default:
						if len(r.resultNamesExcludeFromBody(method)) > 0 {
							bodyFields := r.resultsForBody(method)
							bodyDict := DictFunc(func(d Dict) {
								for _, res := range bodyFields {
									d[Id(toCamel(res.Name))] = Id("response").Dot(r.responseStructFieldName(method, res))
								}
							})
							bf.Id("responseBody").Op(":=").Id(responseBodyStructName(r.contract.Name, method.Name)).Values(bodyDict)
							inlineBody := len(bodyFields) == 1 && model.IsAnnotationSet(r.project, r.contract, method, nil, model.TagHTTPEnableInlineSingle)
							r.httpServeResponseEncode(bf, method, content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagResponseContentType, "application/json")), "responseBody", inlineBody)
						} else {
							r.httpServeResponseEncode(bf, method, content.Kind(model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagResponseContentType, "application/json")), "response", false)
						}
					}
				})
				bg.Return().Id("restErrorResponse").Call(Id(VarNameFtx), Id("clientID"), Err())
			}
		})
}

func (r *contractRenderer) httpServePipeRequestContentTypeCheck(method *model.Method) (c Code) {

	expectedCT := model.GetAnnotationValue(r.project, r.contract, method, nil, model.TagRequestContentType, "application/octet-stream")
	expectedMT := strings.TrimSpace(strings.Split(expectedCT, ";")[0])
	return Line().If(
		List(Id("gotMT"), Id("_"), Id("parseErr")).
			Op(":=").
			Qual(PackageMime, "ParseMediaType").
			Call(Id(VarNameFtx).Dot("Get").Call(Lit("Content-Type"))).
			Op(";").
			Id("parseErr").Op("!=").Nil().
			Op("||").
			Id("gotMT").Op("!=").Lit(expectedMT),
	).Block(
		Return().Id("sendUnsupportedMediaType").Call(Id(VarNameFtx), Id("clientID")),
	)
}
