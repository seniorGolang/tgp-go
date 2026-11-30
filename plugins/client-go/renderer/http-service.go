// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"context"
	"net/http"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/common"
	"tgp/internal/content"
	"tgp/internal/model"
)

func (r *ClientRenderer) httpClientMethodFunc(ctx context.Context, contract *model.Contract, method *model.Method, _outDir string) Code {

	docs := filterDocsComments(method.Docs)
	c := Empty()
	for _, doc := range docs {
		c = c.Comment(doc)
	}
	if len(docs) > 0 {
		c.Line()
	}
	c.Func().Params(Id("cli").Op("*").Id("Client" + contract.Name)).
		Id(method.Name).
		Params(r.clientMethodParams(ctx, contract, method)).Params(r.funcDefinitionParams(ctx, method.Results)).
		BlockFunc(func(bg *Group) {
			bg.Line()
			if r.HasMetrics() && model.IsAnnotationSet(r.project, contract, nil, nil, TagMetrics) {
				bg.Add(r.httpMetricsDefer(contract, method))
			}
			httpMethod := model.GetHTTPMethod(r.project, contract, method)
			successStatusCode := model.GetAnnotationValueInt(r.project, contract, method, nil, model.TagHTTPSuccess, http.StatusOK)
			pathParams := r.argPathMap(contract, method)
			argsMappings := model.HTTPArgQueryMapForRequest(r.project, contract, method)
			cookieMappings := model.HTTPCookieArgMapForRequest(r.project, contract, method)
			headerMappings := model.HTTPHeaderArgMapForRequest(r.project, contract, method)

			fullURLPath := model.MethodHTTPFullPath(r.project, contract, method)
			// Join endpoint mount with declared route; overlapping leading segments collapse.
			bg.Var().Id("baseURL").Op("*").Qual(PackageURL, "URL")
			bg.If(List(Id("baseURL"), Err()).Op("=").Qual(PackageURL, "Parse").Call(Id("cli").Dot("endpoint")).Op(";").Err().Op("!=").Nil()).Block(Return())
			bg.Line()
			// Путь строится сегментами без path.Join: Clean поверх значений
			// параметров превращает "../admin/x" в обход маршрута. Сырые
			// сегменты — в Path, экранированные — в RawPath: String()
			// использует RawPath как есть, двойного кодирования нет.
			pathSegments := strings.Split(fullURLPath, "/")
			rawSegments := make([]Code, 0, len(pathSegments))
			escapedSegments := make([]Code, 0, len(pathSegments))
			for _, seg := range pathSegments {
				if seg == "" {
					continue
				}
				if after, ok := strings.CutPrefix(seg, ":"); ok {
					paramName := after
					paramVar := r.argByPathParamName(contract, method, paramName)
					paramValue := r.varToString(ctx, paramVar)
					rawSegments = append(rawSegments, paramValue)
					escapedSegments = append(escapedSegments, Qual(PackageURL, "PathEscape").Call(paramValue))
				} else {
					rawSegments = append(rawSegments, Lit(seg))
					escapedSegments = append(escapedSegments, Lit(seg))
				}
			}
			bg.Id("routePath").Op(":=").Lit("/").Op("+").Qual(PackageStrings, "Join").Call(Index().String().Values(rawSegments...), Lit("/"))
			bg.Id("escapedPath").Op(":=").Lit("/").Op("+").Qual(PackageStrings, "Join").Call(Index().String().Values(escapedSegments...), Lit("/"))
			bg.Id("baseURL").Dot("Path").Op("=").Id("joinEndpointPath").Call(Id("baseURL").Dot("Path"), Id("routePath"))
			bg.Id("baseURL").Dot("RawPath").Op("=").Id("joinEndpointPath").Call(Id("baseURL").Dot("RawPath"), Id("escapedPath"))
			bg.Id("baseURL").Dot("RawQuery").Op("=").Lit("")
			bg.Line()

			argsForClientSet := make(map[string]struct{})
			for _, a := range r.argsForClient(contract, method) {
				argsForClientSet[a.Name] = struct{}{}
			}
			hasQueryParams := false
			for paramName := range common.SortedPairs(argsMappings) {
				if _, inPath := pathParams[paramName]; inPath {
					continue
				}
				if _, inHeader := headerMappings[paramName]; inHeader {
					continue
				}
				if _, inCookie := cookieMappings[paramName]; inCookie {
					continue
				}
				if _, inArgs := argsForClientSet[paramName]; inArgs {
					hasQueryParams = true
					break
				}
			}
			if hasQueryParams {
				bg.Id("queryValues").Op(":=").Qual(PackageURL, "Values").Values(Dict{})
				for paramName, argName := range common.SortedPairs(argsMappings) {
					if _, inPath := pathParams[paramName]; inPath {
						continue
					}
					if _, inHeader := headerMappings[paramName]; inHeader {
						continue
					}
					if _, inCookie := cookieMappings[paramName]; inCookie {
						continue
					}
					if _, inArgs := argsForClientSet[paramName]; !inArgs {
						continue
					}
					paramVar := r.argByName(method, paramName)
					if paramVar == nil {
						continue
					}
					if paramVar.NumberOfPointers > 0 {
						bg.If(Id(ToLowerCamel(paramName)).Op("!=").Nil()).Block(
							Id("queryValues").Dot("Set").Call(Lit(argName), r.varToString(ctx, paramVar)),
						)
					} else {
						bg.Id("queryValues").Dot("Set").Call(Lit(argName), r.varToString(ctx, paramVar))
					}
				}
				bg.Id("baseURL").Dot("RawQuery").Op("=").Id("queryValues").Dot("Encode").Call()
			}
			bg.Line()

			requestMultipart := r.methodRequestMultipart(contract, method)
			bodyStreamArg := r.methodRequestBodyStreamArg(method)
			responseMultipart := r.methodResponseMultipart(contract, method)
			responseStreamResult := r.methodResponseBodyStreamResult(method)
			argsForBody := r.argsForRequestBody(contract, method)
			hasBody := len(argsForBody) > 0
			switch {
			case requestMultipart:
				bg.Add(r.httpMultipartRequestBody(contract, method))
			case bodyStreamArg != nil:
				bg.Var().Id("httpReq").Op("*").Qual(PackageHTTP, "Request")
				bg.If(List(Id("httpReq"), Err()).Op("=").Qual(PackageHTTP, "NewRequestWithContext").Call(Id(_ctx), Lit(httpMethod), Id("baseURL").Dot("String").Call(), Qual(PackageIO, "NopCloser").Call(Id(ToLowerCamel(bodyStreamArg.Name)))).Op(";").Err().Op("!=").Nil()).Block(Return())
				requestContentType := model.GetAnnotationValue(r.project, contract, method, nil, model.TagRequestContentType, "application/octet-stream")
				bg.Id("httpReq").Dot("Header").Dot("Set").Call(Lit("Content-Type"), Lit(requestContentType))
				bg.Id("httpReq").Dot("Close").Op("=").True()
			case hasBody:
				bg.Var().Id("httpReq").Op("*").Qual(PackageHTTP, "Request")
				bg.Id("_request_").Op(":=").Id(r.requestBodyStructName(contract, method)).Values(DictFunc(func(dict Dict) {
					for _, arg := range argsForBody {
						dict[Id(ToCamel(arg.Name))] = Id(ToLowerCamel(arg.Name))
					}
				}))
				jsonPkg := r.getPackageJSON(contract)
				reqKind := content.Kind(model.GetAnnotationValue(r.project, contract, method, nil, model.TagRequestContentType, "application/json"))
				r.httpRequestBodyEncode(bg, contract, method, r.requestBodyStructName(contract, method), "_request_", jsonPkg, reqKind)
			}

			if !requestMultipart && bodyStreamArg == nil && !hasBody {
				bg.Var().Id("httpReq").Op("*").Qual(PackageHTTP, "Request")
				bg.If(List(Id("httpReq"), Err()).Op("=").Qual(PackageHTTP, "NewRequestWithContext").Call(Id(_ctx), Lit(httpMethod), Id("baseURL").Dot("String").Call(), Nil()).Op(";").Err().Op("!=").Nil()).Block(Return())
			}

			if !requestMultipart && bodyStreamArg == nil {
				acceptType := model.GetAnnotationValue(r.project, contract, method, nil, model.TagResponseContentType, "application/json")
				if responseMultipart {
					acceptType = "multipart/form-data"
				} else if responseStreamResult != nil {
					acceptType = model.GetAnnotationValue(r.project, contract, method, nil, model.TagResponseContentType, "application/octet-stream")
				}
				bg.Id("httpReq").Dot("Header").Dot("Set").Call(Lit("Accept"), Lit(acceptType))
				if hasBody {
					reqCT := model.GetAnnotationValue(r.project, contract, method, nil, model.TagRequestContentType, "application/json")
					bg.Id("httpReq").Dot("Header").Dot("Set").Call(Lit("Content-Type"), Lit(reqCT))
				}
			}
			for _, arg := range r.argsForClient(contract, method) {
				if headerName, ok := headerMappings[arg.Name]; ok {
					bg.Id("httpReq").Dot("Header").Dot("Set").Call(Lit(headerName), r.varToString(ctx, arg))
				}
			}
			for _, arg := range r.argsForClient(contract, method) {
				if cookieName, ok := cookieMappings[arg.Name]; ok {
					bg.Id("httpReq").Dot("AddCookie").Call(Op("&").Qual(PackageHTTP, "Cookie").Values(Dict{
						Id("Name"):  Lit(cookieName),
						Id("Value"): r.varToString(ctx, arg),
					}))
				}
			}

			bg.Var().Id("httpResp").Op("*").Qual(PackageHTTP, "Response")
			bg.If(List(Id("httpResp"), Err()).Op("=").Id("cli").Dot("doRoundTrip").Call(
				Id(_ctx),
				Lit(r.methodNameToLowerCamel(method)),
				Id("httpReq"),
				Lit(successStatusCode),
			).Op(";").Err().Op("!=").Nil()).Block(Return())
			if responseStreamResult == nil && !responseMultipart {
				bg.Add(r.httpDeferBodyClose())
			}

			resultsWithoutErr := r.resultsWithoutError(method)
			fieldsResult := r.fieldsResult(method)
			switch {
			case responseMultipart:
				bg.Add(r.httpMultipartResponseBody(contract, method))
			case responseStreamResult != nil:
				for _, ret := range resultsWithoutErr {
					if ret.TypeID == TypeIDIOReadCloser {
						bg.Id(ToLowerCamel(ret.Name)).Op("=").Id("httpResp").Dot("Body")
					}
				}
				r.httpResponseMergeHeadersAndCookies(ctx, bg, contract, method, true)
				bg.Return()
			case len(resultsWithoutErr) == 1 && model.IsAnnotationSet(r.project, contract, method, nil, model.TagHTTPEnableInlineSingle):
				ret := resultsWithoutErr[0]
				jsonPkg := r.getPackageJSON(contract)
				resKind := content.Kind(model.GetAnnotationValue(r.project, contract, method, nil, model.TagResponseContentType, "application/json"))
				if len(r.resultsForBody(contract, method)) == 1 {
					r.httpResponseDecode(bg, contract, method, jsonPkg, resKind, ToLowerCamel(ret.Name))
				}
				r.httpResponseMergeHeadersAndCookies(ctx, bg, contract, method, true)
				bg.Return()
			default:
				bodyResults := r.resultsForBody(contract, method)
				excludeDefault := r.resultNamesExcludeFromBody(contract, method)
				if len(bodyResults) == 0 && len(excludeDefault) == 0 {
					bg.Return()
					return
				}
				if len(excludeDefault) > 0 {
					if len(bodyResults) > 0 {
						bg.Var().Id("_response_").Id(r.responseBodyStructName(contract, method))
						jsonPkg := r.getPackageJSON(contract)
						resKind := content.Kind(model.GetAnnotationValue(r.project, contract, method, nil, model.TagResponseContentType, "application/json"))
						r.httpResponseDecode(bg, contract, method, jsonPkg, resKind, "_response_")
					}
					r.httpResponseMergeHeadersAndCookies(ctx, bg, contract, method, true)
					fieldsResultBody := r.fieldsResultBody(contract, method)
					for _, ret := range resultsWithoutErr {
						if _, excluded := excludeDefault[ret.Name]; excluded {
							continue
						}
						var field exchangeField
						for i := range fieldsResultBody {
							if fieldsResultBody[i].name == ret.Name {
								field = fieldsResultBody[i]
								break
							}
						}
						if field.name == "" {
							field = exchangeField{
								name:             ret.Name,
								typeID:           ret.TypeID,
								numberOfPointers: ret.NumberOfPointers,
							}
						}
						bg.Id(ToLowerCamel(ret.Name)).Op("=").Add(r.clientRPCResultValue(contract, method, ret, field, "_response_"))
					}
				} else {
					bg.Var().Id("_response_").Id(r.responseStructName(contract, method))
					jsonPkg := r.getPackageJSON(contract)
					resKind := content.Kind(model.GetAnnotationValue(r.project, contract, method, nil, model.TagResponseContentType, "application/json"))
					r.httpResponseDecode(bg, contract, method, jsonPkg, resKind, "_response_")
					r.httpResponseMergeHeadersAndCookies(ctx, bg, contract, method, false)
					for i, ret := range resultsWithoutErr {
						var field exchangeField
						if i < len(fieldsResult) {
							field = fieldsResult[i]
						} else {
							field = exchangeField{
								name:             ret.Name,
								typeID:           ret.TypeID,
								numberOfPointers: ret.NumberOfPointers,
							}
						}
						bg.Id(ToLowerCamel(ret.Name)).Op("=").Add(r.clientRPCResultValue(contract, method, ret, field, "_response_"))
					}
				}
				bg.Return()
			}
		})
	return c
}
