package renderer

import (
	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/content"
	"tgp/internal/model"
)

// sendBadRequestOnDecodeError — колбэк декодеров запроса: причина — только в
// лог, клиенту — фиксированное тело 400 через sendBadRequest.
func (r *contractRenderer) sendBadRequestOnDecodeError() (onErr func(_arg, _header string) []Code) {

	return func(_arg, _header string) []Code {
		return []Code{
			Return().Id("sendBadRequest").Call(Id(VarNameFtx), Id("clientID"), Err()),
		}
	}
}

func (r *contractRenderer) httpServeRequestBodyDecode(bg *Group, jsonPkg string, method *model.Method, reqKind string) {

	allowEmpty := model.HTTPAllowsEmptyRequestBody(r.project, r.contract, method)

	writeBadRequest := func(ig *Group) {

		ig.If(Qual(PackageErrors, "Is").Call(Err(), Id("errBodyTooLarge"))).Block(
			Id("countErrorResponse").Call(Id(VarNameFtx), Id("clientID"), Lit("rest"), Qual(PackageFiber, "StatusRequestEntityTooLarge")),
			Id(VarNameFtx).Dot("Response").Call().Dot("SetStatusCode").Call(Qual(PackageFiber, "StatusRequestEntityTooLarge")),
			List(Id("_"), Err()).Op("=").Id(VarNameFtx).Dot("WriteString").Call(Lit("request body too large")),
			Return(),
		)
		ig.Return().Id("sendBadRequest").Call(Id(VarNameFtx), Id("clientID"), Err())
	}

	// requestContentType задан явно — несоответствие media type отклоняется (415).
	if reqKind != content.KindJSON {
		bg.If(Op("!").Id("contentTypeIs").CallFunc(func(cg *Group) {
			cg.Id(VarNameFtx)
			for _, mime := range content.MIMEs(reqKind) {
				cg.Lit(mime)
			}
		})).Block(
			Return().Id("sendUnsupportedMediaType").Call(Id(VarNameFtx), Id("clientID")),
		)
	}

	switch reqKind {
	case content.KindForm:
		bg.If(Id("cl").Op(":=").Int64().Call(Id(VarNameFtx).Dot("Request").Call().Dot("Header").Dot("ContentLength").Call()).Op(";").Id("cl").Op(">").Id("bodyLimit").Call(Id(VarNameFtx))).Block(
			Err().Op("=").Id("errBodyTooLarge"),
		).Else().If(Err().Op("=").Id(VarNameFtx).Dot("Bind").Call().Dot("Body").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).Block()
		bg.If(Err().Op("!=").Nil()).BlockFunc(writeBadRequest)
	case content.KindXML:
		bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
		bg.If(Err().Op("=").Qual(PackageXML, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(writeBadRequest)
	case content.KindMsgpack:
		bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
		bg.If(Err().Op("=").Qual(PackageMsgpack, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(writeBadRequest)
	case content.KindCBOR:
		bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
		bg.If(Err().Op("=").Qual(PackageCBOR, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(writeBadRequest)
	case content.KindYAML:
		bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
		bg.If(Err().Op("=").Qual(PackageYAML, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Err().Op("!=").Nil()).BlockFunc(writeBadRequest)
	default:
		bg.Id("bodyStream").Op(":=").Id("decodeBodyReader").Call(Id(VarNameFtx))
		decodeErr := Err().Op("!=").Nil()
		if allowEmpty {
			decodeErr = Err().Op("!=").Nil().Op("&&").Op("!").Qual(PackageErrors, "Is").Call(Err(), Qual("io", "EOF"))
		}
		bg.If(Err().Op("=").Qual(jsonPkg, "NewDecoder").Call(Id("bodyStream")).Dot("Decode").Call(Op("&").Id("request")).Op(";").Add(decodeErr)).BlockFunc(writeBadRequest)
	}
}

func (r *contractRenderer) httpServeResponseEncode(grp *Group, method *model.Method, resKind string, responseVar string, inlineValue bool) {

	srvctxPkgPath := r.pkgPath(r.outDir) + "/srvctx"
	// writeErrBody — тело обработки ошибки записи: операторы добавляются прямо
	// в группу вызова, без обёрток if/блоков (T-17).
	writeErrBody := func(ig *Group) {
		ig.If(Id("logger").Op(":=").Qual(srvctxPkgPath, "FromCtx").Types(Op("*").Qual(PackageSlog, "Logger")).Call(Id(VarNameFtx).Dot("Context").Call()).Op(";").Id("logger").Op("!=").Nil()).Block(
			Id("logger").Dot("Error").Call(Lit("response encode error"), Qual(PackageSlog, "Any").Call(Lit("error"), Err())),
		)
		ig.Id(VarNameFtx).Dot("Status").Call(Qual(PackageFiber, "StatusInternalServerError"))
		ig.Return(Err())
	}
	writeErr := func() *Statement {
		return If(Err().Op("!=").Nil()).BlockFunc(writeErrBody)
	}

	bodyWriter := Id(VarNameFtx).Dot("Response").Call().Dot("BodyWriter").Call()
	var respArg Code
	if inlineValue {
		respArg = Id(responseVar).Dot(r.responseStructFieldName(method, resultsWithoutError(method)[0]))
	} else {
		respArg = Id(responseVar)
	}

	switch resKind {
	case content.KindForm:
		r.httpServeResponseEncodeForm(grp, method, bodyWriter, responseVar, respArg, inlineValue, writeErr)
		return
	case content.KindXML:
		grp.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(content.CanonicalMIME(content.KindXML)))
		grp.If(Err().Op("=").Qual(PackageXML, "NewEncoder").Call(bodyWriter).Dot("Encode").Call(respArg).Op(";").Err().Op("!=").Nil()).BlockFunc(writeErrBody)
		grp.Return(Nil())
	case content.KindMsgpack:
		grp.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(content.CanonicalMIME(content.KindMsgpack)))
		grp.If(Err().Op("=").Qual(PackageMsgpack, "NewEncoder").Call(bodyWriter).Dot("Encode").Call(respArg).Op(";").Err().Op("!=").Nil()).BlockFunc(writeErrBody)
		grp.Return(Nil())
	case content.KindCBOR:
		grp.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(content.CanonicalMIME(content.KindCBOR)))
		grp.If(Err().Op("=").Qual(PackageCBOR, "NewEncoder").Call(bodyWriter).Dot("Encode").Call(respArg).Op(";").Err().Op("!=").Nil()).BlockFunc(writeErrBody)
		grp.Return(Nil())
	case content.KindYAML:
		grp.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(content.CanonicalMIME(content.KindYAML)))
		grp.If(Err().Op("=").Qual(PackageYAML, "NewEncoder").Call(bodyWriter).Dot("Encode").Call(respArg).Op(";").Err().Op("!=").Nil()).BlockFunc(writeErrBody)
		grp.Return(Nil())
	default:
		grp.Return(Id("sendResponse").Call(Id(VarNameFtx), respArg))
	}
}

func (r *contractRenderer) httpServeResponseEncodeForm(grp *Group, method *model.Method, bodyWriter Code, responseVar string, respArg Code, inlineValue bool, writeErr func() *Statement) {

	fields := r.fieldsResult(method)
	formKey := func(f exchangeField) string {
		if k := f.tags["form"]; k != "" {
			return k
		}
		return toLowerCamel(f.name)
	}

	grp.Id(VarNameFtx).Dot("Response").Call().Dot("Header").Dot("SetContentType").Call(Lit(content.CanonicalMIME(content.KindForm)))
	grp.Id("v").Op(":=").Make(Qual(PackageURL, "Values"))
	for _, f := range fields {
		key := formKey(f)
		var value Code
		if inlineValue && len(fields) == 1 {
			value = respArg
		} else {
			value = Id(responseVar).Dot(toCamel(f.name))
		}
		grp.Id("v").Dot("Set").Call(Lit(key), Qual(PackageFmt, "Sprint").Call(value))
	}
	grp.List(Id("_"), Err()).Op("=").Qual("io", "WriteString").Call(bodyWriter, Id("v").Dot("Encode").Call())
	grp.Add(writeErr())
	grp.Return(Nil())
}
