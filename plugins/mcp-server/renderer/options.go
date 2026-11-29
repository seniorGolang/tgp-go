// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
)

func (r *Renderer) renderOptions() (err error) {

	source := newSrcFile(r.pkgName)
	source.Comment("Option конфигурирует Server.")
	source.Type().Id("Option").Func().Params(Id("server").Op("*").Id("Server"))
	source.Line()
	source.Type().Id("serviceSet").StructFunc(func(group *Group) {
		for _, contract := range r.contracts {
			field := lowerFirst(contract.Name)
			group.Id(field).Id(field)
		}
	})
	source.Line()
	source.Type().Id("tokenValidator").Interface(
		Id("Validate").Params(Id("token").String()).Params(Id("err").Error()),
	)
	source.Line()
	source.Comment("WithOriginAllowlist ограничивает Origin для Streamable HTTP.")
	source.Func().Id("WithOriginAllowlist").Params(Id("origins").Op("...").String()).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			If(Id("server").Dot("engine").Dot("OriginAllow").Op("==").Nil()).Block(
				Id("server").Dot("engine").Dot("OriginAllow").Op("=").Map(String()).Struct().Values(),
			),
			For(List(Id("_"), Id("origin")).Op(":=").Range().Id("origins")).Block(
				Id("server").Dot("engine").Dot("OriginAllow").Index(Id("origin")).Op("=").Struct().Values(),
			),
		)),
	)
	source.Line()
	source.Comment("WithRequestStateKey задаёт HMAC-ключ для MRTR requestState.")
	source.Func().Id("WithRequestStateKey").Params(Id("key").Index().Byte()).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("engine").Dot("StateKey").Op("=").Append(Index().Byte().Values(), Id("key").Op("...")),
		)),
	)
	source.Line()
	source.Comment("WithTokenValidator включает проверку Bearer token на HTTP.")
	source.Func().Id("WithTokenValidator").Params(Id("validator").Id("tokenValidator")).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("engine").Dot("Authorize").Op("=").Id("validator").Dot("Validate"),
		)),
	)
	source.Line()
	source.Comment("WithListPageSize задаёт размер страницы tools/prompts/templates/static resources list.")
	source.Func().Id("WithListPageSize").Params(Id("size").Int()).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("engine").Dot("ListPageSize").Op("=").Id("size"),
		)),
	)
	source.Line()
	source.Comment("WithTaskStore задаёт store для Tasks extension (до EnableTasks в New).")
	source.Func().Id("WithTaskStore").Params(Id("store").Id("TaskStore")).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("engine").Dot("tasks").Op("=").Id("store"),
		)),
	)
	source.Line()
	source.Comment("WithProtectedResource задаёт RFC 9728 Protected Resource Metadata.")
	source.Func().Id("WithProtectedResource").Params(Id("meta").Id("ProtectedResource")).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("engine").Dot("SetProtectedResource").Call(Id("meta")),
		)),
	)
	source.Line()
	for _, contract := range r.contracts {
		r.emitContractOption(source, contract)
	}
	return source.Save(filepath.Join(r.outDir, "options.go"))
}

func (r *Renderer) emitContractOption(source *GoFile, contract *model.Contract) {

	field := lowerFirst(contract.Name)
	source.Commentf("%s регистрирует реализацию контракта %s.", contract.Name, contract.Name)
	source.Func().Id(contract.Name).Params(Id("impl").Id(field)).Params(Id("option").Id("Option")).Block(
		Return(Func().Params(Id("server").Op("*").Id("Server")).Block(
			Id("server").Dot("services").Dot(field).Op("=").Id("impl"),
		)),
	)
	source.Line()
}
