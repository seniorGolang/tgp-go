// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path"
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive
)

func (r *transportRenderer) RenderTransportErrors() (err error) {

	errorsPath := path.Join(r.outDir, "errors.go")

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	srcFile.ImportName(PackageSlog, "slog")
	srcFile.ImportName(PackageFiber, "fiber")

	srcFile.Line().Add(r.withErrorCodeInterface())
	srcFile.Line().Add(r.wireExternalType())
	srcFile.Line().Add(r.wireInternalType())
	if r.hasHTTPServerContracts() {
		srcFile.Line().Add(r.withRedirectInterface())
		srcFile.Line().Add(r.errValidationType())
		srcFile.Line().Add(r.errBadRequestDataFunc())
		srcFile.Line().Add(r.errUnsupportedMediaTypeFunc())
	}
	srcFile.Line().Add(r.exitOnErrorFunc())

	return srcFile.Save(errorsPath)
}

func (r *transportRenderer) errValidationType() (c Code) {

	return Line().
		Type().Id("errValidation").Struct(
		Id("TrKey").String().Tag(map[string]string{keyJSON: "trKey"}),
		Id("Data").String().Tag(map[string]string{keyJSON: "data,omitempty"}),
		Id("code").Int(),
	).
		Line().
		Func().Params(Id("e").Op("*").Id("errValidation")).Id("Error").Params().String().
		Block(Return(Id("e").Dot("Data"))).
		Line().
		Func().Params(Id("e").Op("*").Id("errValidation")).Id("Code").Params().Int().
		Block(Return(Id("e").Dot("code")))
}

func (r *transportRenderer) errBadRequestDataFunc() (c Code) {

	return Func().Id("errBadRequestData").Params(Id("data").String()).Op("*").Id("errValidation").
		Block(
			Return(Op("&").Id("errValidation").Values(Dict{
				Id("TrKey"): Lit("badRequest"),
				Id("Data"):  Id("data"),
				Id("code"):  Lit(400),
			})),
		)
}

func (r *transportRenderer) errUnsupportedMediaTypeFunc() (c Code) {

	return Func().Id("errUnsupportedMediaType").Params().Op("*").Id("errValidation").
		Block(
			Return(Op("&").Id("errValidation").Values(Dict{
				Id("TrKey"): Lit("badRequest"),
				Id("Data"):  Lit("unsupported request Content-Type"),
				Id("code"):  Qual(PackageFiber, "StatusUnsupportedMediaType"),
			})),
		)
}

// wireExternalType — пара внутренняя/внешняя задаётся разработчиком структурным
// соответствием интерфейсу: сама ошибка с её цепочкой уходит только в лог
// (call-лог), ExternalError() — клиенту. Реализация не требует импорта.
func (r *transportRenderer) wireExternalType() (c Code) {

	return Type().Id("wireExternal").Interface(
		Id("ExternalError").Params().Error(),
	)
}

// wireInternalType — структурный признак внутренней ошибки: содержимое такой
// ошибки на провод не уходит, транспорт отдаёт маскированный internalError.
// Реализация не требует импорта.
func (r *transportRenderer) wireInternalType() (c Code) {

	return Type().Id("wireInternal").Interface(
		Id("WireInternal").Params().Bool(),
	)
}

func (r *transportRenderer) withErrorCodeInterface() (c Code) {

	return Type().Id("withErrorCode").Interface(
		Id("Code").Params().Int(),
	)
}

func (r *transportRenderer) withRedirectInterface() (c Code) {

	return Type().Id("withRedirect").Interface(
		Id("RedirectTo").Params().String(),
	)
}

func (r *transportRenderer) exitOnErrorFunc() (c Code) {

	return Func().Id("ExitOnError").
		Params(Id("log").Op("*").Qual(PackageSlog, "Logger"), Id("err").Error(), Id("msg").String()).
		Block(
			If(Id("err").Op("!=").Nil()).Block(
				Id("log").Dot("Error").Call(Id("msg"), Qual(PackageSlog, "Any").Call(Lit("error"), Id("err").Dot("Error").Call())),
				Panic(Err()),
			),
		)
}
