// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
)

func (r *Renderer) renderServer() (err error) {

	info := r.serverInfo()
	source := newSrcFile(r.pkgName)
	source.Type().Id("Server").Struct(
		Id("engine").Op("*").Id("Engine"),
		Id("services").Id("serviceSet"),
	)
	source.Line()
	source.Comment("New создаёт MCP Server (protocol 2026-07-28).")
	source.Func().Id("New").Params(Id("options").Op("...").Id("Option")).Params(Id("server").Op("*").Id("Server")).BlockFunc(func(group *Group) {
		group.Id("server").Op("=").Op("&").Id("Server").Values(Dict{
			Id("engine"): Id("NewEngine").Call(Id("Implementation").Values(Dict{
				Id("Name"):    Lit(info.name),
				Id("Version"): Lit(info.version),
			})),
			Id("services"): Id("serviceSet").Values(),
		})
		group.Id("server").Dot("engine").Dot("Instructions").Op("=").Lit(info.instructions)
		group.Id("server").Dot("engine").Dot("Path").Op("=").Lit(info.path)
		group.Id("server").Dot("engine").Dot("TTLMs").Op("=").Lit(info.ttl)
		group.Id("server").Dot("engine").Dot("CacheScope").Op("=").Lit(info.scope)
		group.For(List(Id("_"), Id("option")).Op(":=").Range().Id("options")).Block(
			Id("option").Call(Id("server")),
		)
		group.Id("server").Dot("engine").Dot("Tools").Op("=").Id("buildTools").Call()
		group.Id("server").Dot("engine").Dot("Resources").Op("=").Id("buildResources").Call()
		group.Id("server").Dot("engine").Dot("Templates").Op("=").Id("buildTemplates").Call()
		group.Id("server").Dot("engine").Dot("Prompts").Op("=").Id("buildPrompts").Call()
		group.Id("server").Dot("engine").Dot("ToolHeaders").Op("=").Id("buildToolHeaders").Call()
		group.Id("server").Dot("engine").Dot("CallTool").Op("=").Id("server").Dot("callTool")
		group.Id("server").Dot("engine").Dot("ReadResource").Op("=").Id("server").Dot("readResource")
		group.Id("server").Dot("engine").Dot("GetPrompt").Op("=").Id("server").Dot("getPrompt")
		if r.hasKind(model.MCPKindComplete) {
			group.Id("server").Dot("engine").Dot("Complete").Op("=").Id("server").Dot("complete")
		}
		if r.hasKind(model.MCPKindResourcesList) {
			group.Id("server").Dot("engine").Dot("ListResources").Op("=").Id("server").Dot("listResources")
		}
		group.Id("server").Dot("engine").Dot("EnsureCapabilities").Call(Lit(info.listChanged))
		r.emitEnableExtensions(group)
		group.Return()
	})
	source.Line()
	if info.httpEnabled {
		source.Comment("Handler возвращает Streamable HTTP handler.")
		source.Func().Params(Id("server").Op("*").Id("Server")).Id("Handler").Params().Params(Id("handler").Qual("net/http", "Handler")).Block(
			Return(Id("server").Dot("engine").Dot("Handler").Call()),
		)
		source.Line()
	}
	if info.stdioEnabled {
		source.Comment("ServeStdio обслуживает MCP поверх stdin/stdout.")
		source.Func().Params(Id("server").Op("*").Id("Server")).Id("ServeStdio").Params(Id("ctx").Qual("context", "Context")).Params(Id("err").Error()).Block(
			Return(Id("server").Dot("engine").Dot("ServeStdio").Call(Id("ctx"), Qual("os", "Stdin"), Qual("os", "Stdout"))),
		)
		source.Line()
	}
	source.Func().Params(Id("server").Op("*").Id("Server")).Id("NotifyToolsChanged").Params().Block(
		Id("server").Dot("engine").Dot("NotifyToolsChanged").Call(),
	)
	source.Line()
	source.Func().Params(Id("server").Op("*").Id("Server")).Id("NotifyPromptsChanged").Params().Block(
		Id("server").Dot("engine").Dot("NotifyPromptsChanged").Call(),
	)
	source.Line()
	source.Func().Params(Id("server").Op("*").Id("Server")).Id("NotifyResourcesChanged").Params().Block(
		Id("server").Dot("engine").Dot("NotifyResourcesChanged").Call(),
	)
	source.Line()
	source.Func().Params(Id("server").Op("*").Id("Server")).Id("NotifyResourceUpdated").Params(Id("uri").String()).Block(
		Id("server").Dot("engine").Dot("NotifyResourceUpdated").Call(Id("uri")),
	)
	source.Line()
	source.Func().Params(Id("server").Op("*").Id("Server")).Id("Engine").Params().Params(Id("engine").Op("*").Id("Engine")).Block(
		Return(Id("server").Dot("engine")),
	)
	return source.Save(filepath.Join(r.outDir, "server.go"))
}

func (r *Renderer) hasKind(kind string) (ok bool) {

	for _, contract := range r.contracts {
		for _, method := range contract.Methods {
			if model.MethodMCPKind(r.project, contract, method) == kind {
				return true
			}
		}
	}
	return false
}
