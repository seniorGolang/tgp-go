// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
	"tgp/internal/tags"
)

func (r *Renderer) renderDispatch() (err error) {

	source := newSrcFile(r.pkgName)
	r.emitCallTool(source)
	source.Line()
	r.emitReadResource(source)
	source.Line()
	r.emitGetPrompt(source)
	source.Line()
	r.emitComplete(source)
	source.Line()
	r.emitListResources(source)
	if r.hasKind(model.MCPKindSkillsList) {
		source.Line()
		r.emitListSkills(source)
	}
	if r.hasKind(model.MCPKindSkillGet) {
		source.Line()
		r.emitGetSkill(source)
	}
	if r.hasKind(model.MCPKindDirectory) {
		source.Line()
		r.emitListDirectory(source)
	}
	return source.Save(filepath.Join(r.outDir, "dispatch.go"))
}

func (r *Renderer) emitCallTool(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("callTool").Params(
		Id("ctx").Qual("context", "Context"),
		Id("name").String(),
		Id("arguments").Qual("encoding/json", "RawMessage"),
		Id("meta").Id("RequestMeta"),
	).Params(Id("result").Id("CallToolResult"), Id("err").Error()).BlockFunc(func(group *Group) {
		group.Id("_").Op("=").Id("meta")
		group.Switch(Id("name")).BlockFunc(func(sw *Group) {
			for _, contract := range r.contracts {
				for _, method := range contract.Methods {
					if model.MethodMCPKind(r.project, contract, method) != model.MCPKindTool {
						continue
					}
					toolName := model.MethodMCPName(r.project, contract, method)
					contentMode := model.MethodMCPContent(r.project, contract, method)
					field := lowerFirst(contract.Name)
					sw.Case(Lit(toolName)).BlockFunc(func(c *Group) {
						c.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
							Return(Id("ToolResultFromError").Call(Lit("service not registered")), Nil()),
						)
						r.emitToolCallBody(c, contract, method, field, contentMode)
					})
				}
			}
			sw.Default().Block(
				Return(Id("result"), Id("InvalidParams").Call(Lit("Unknown tool: ").Op("+").Id("name"), Nil())),
			)
		})
	})
}

func (r *Renderer) emitToolCallBody(group *Group, _contract *model.Contract, method *model.Method, field string, contentMode string) {

	args := nonContextArgs(method)
	results := nonErrorResults(method)
	params := []Code{Id("ctx")}
	reserved := []string{"result", "err", "ctx", "name", "arguments", "meta", "payload", "raw", "ok", "encoded", "requiredArgs"}
	if keys := toolRequiredKeys(r.project, method); len(keys) > 0 {
		group.Var().Id("requiredArgs").Map(String()).Qual("encoding/json", "RawMessage")
		group.If(Len(Id("arguments")).Op(">").Lit(0)).Block(
			If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("arguments"), Op("&").Id("requiredArgs")), Id("err").Op("!=").Nil()).Block(
				Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
			),
		)
		for _, key := range keys {
			group.If(List(Id("_"), Id("ok")).Op(":=").Id("requiredArgs").Index(Lit(key)), Op("!").Id("ok")).Block(
				Return(Id("result"), Id("InvalidParams").Call(Lit("missing required argument: "+key), Nil())),
			)
		}
	}
	switch {
	case len(args) == 1:
		arg := args[0]
		local := dispatchLocal(arg.Name, reserved...)
		group.Var().Id(local).Add(r.typeCode(&arg.TypeRef))
		if arg.TypeID == "string" || strings.HasPrefix(arg.TypeID, "int") || arg.TypeID == "bool" || strings.HasPrefix(arg.TypeID, "float") {
			group.Var().Id("payload").Map(String()).Any()
			group.If(Len(Id("arguments")).Op(">").Lit(0)).Block(
				If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("arguments"), Op("&").Id("payload")), Id("err").Op("!=").Nil()).Block(
					Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
				),
				If(List(Id("raw"), Id("ok")).Op(":=").Id("payload").Index(Lit(arg.Name)), Id("ok")).Block(
					Id("encoded").Op(",").Id("_").Op(":=").Qual("encoding/json", "Marshal").Call(Id("raw")),
					If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("encoded"), Op("&").Id(local)), Id("err").Op("!=").Nil()).Block(
						Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
					),
				),
			)
		} else {
			group.If(Len(Id("arguments")).Op(">").Lit(0)).Block(
				Id("decoder").Op(":=").Qual("encoding/json", "NewDecoder").Call(Qual("bytes", "NewReader").Call(Id("arguments"))),
				Id("decoder").Dot("DisallowUnknownFields").Call(),
				If(Id("err").Op("=").Id("decoder").Dot("Decode").Call(Op("&").Id(local)), Id("err").Op("!=").Nil()).Block(
					Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
				),
			)
		}
		params = append(params, Id(local))
	case len(args) > 1:
		group.Var().Id("payload").Map(String()).Qual("encoding/json", "RawMessage")
		group.If(Len(Id("arguments")).Op(">").Lit(0)).Block(
			If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("arguments"), Op("&").Id("payload")), Id("err").Op("!=").Nil()).Block(
				Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
			),
		)
		for _, arg := range args {
			local := dispatchLocal(arg.Name, reserved...)
			group.Var().Id(local).Add(r.typeCode(&arg.TypeRef))
			group.If(List(Id("raw"), Id("ok")).Op(":=").Id("payload").Index(Lit(arg.Name)), Id("ok")).Block(
				If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("raw"), Op("&").Id(local)), Id("err").Op("!=").Nil()).Block(
					Return(Id("ToolResultFromError").Call(Lit("invalid arguments")), Nil()),
				),
			)
			params = append(params, Id(local))
		}
	}

	call := Id("server").Dot("services").Dot(field).Dot(method.Name).Call(params...)
	if len(results) == 0 {
		group.If(Id("err").Op("=").Add(call), Id("err").Op("!=").Nil()).Block(
			If(List(Id("_"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
				Return(Id("result"), Id("err")),
			),
			Qual("log/slog", "Error").Call(Lit("tool call failed"), Qual("log/slog", "String").Call(Lit("tool"), Id("name")), Qual("log/slog", "Any").Call(Lit("error"), Err())),
			Return(Id("ToolResultFromError").Call(Lit("internal error")), Nil()),
		)
		group.Return(Id("ToolResultFromValue").Call(Map(String()).Any().Values(), Lit(contentMode), False()))
		return
	}
	if len(results) == 1 {
		local := dispatchLocal(results[0].Name, "result", "err", "ctx", "name", "arguments", "meta", "payload", "raw", "ok")
		group.Var().Id(local).Add(r.typeCode(&results[0].TypeRef))
		group.If(List(Id(local), Id("err")).Op("=").Add(call), Id("err").Op("!=").Nil()).Block(
			If(List(Id("_"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
				Return(Id("result"), Id("err")),
			),
			Qual("log/slog", "Error").Call(Lit("tool call failed"), Qual("log/slog", "String").Call(Lit("tool"), Id("name")), Qual("log/slog", "Any").Call(Lit("error"), Err())),
			Return(Id("ToolResultFromError").Call(Lit("internal error")), Nil()),
		)
		group.Return(Id(toolResultHelper(r.project, results[0])).Call(Id(local), Lit(contentMode), False()))
		return
	}
	assign := make([]Code, 0, len(results)+1)
	locals := make([]string, 0, len(results))
	for index, res := range results {
		local := "out" + strconv.Itoa(index)
		locals = append(locals, local)
		group.Var().Id(local).Add(r.typeCode(&res.TypeRef))
		assign = append(assign, Id(local))
	}
	assign = append(assign, Id("err"))
	group.If(List(assign...).Op("=").Add(call), Id("err").Op("!=").Nil()).Block(
		If(List(Id("_"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
			Return(Id("result"), Id("err")),
		),
		Return(Id("ToolResultFromError").Call(Id("internalMessage")), Nil()),
	)
	dict := Dict{}
	for index, res := range results {
		dict[Lit(res.Name)] = Id(locals[index])
	}
	group.Return(Id("ToolResultFromValue").Call(Map(String()).Any().Values(dict), Lit(contentMode), False()))
}

// toolResultHelper выбирает ToolResultFromAny только когда нужен детект content-blocks.
func toolResultHelper(project *model.Project, result *model.Variable) (name string) {

	if needsToolResultFromAny(project, result) {
		return "ToolResultFromAny"
	}
	return "ToolResultFromValue"
}

func needsToolResultFromAny(project *model.Project, result *model.Variable) (needed bool) {

	if result == nil {
		return false
	}
	if typ := project.Types[result.TypeID]; typ != nil {
		if typ.TypeName == "CallToolResult" || typ.TypeName == "Content" {
			return true
		}
	}
	if _, name, ok := strings.Cut(result.TypeID, ":"); ok {
		if name == "CallToolResult" || name == "Content" {
			return true
		}
	}
	return false
}

func dispatchLocal(name string, reserved ...string) (local string) {

	if slices.Contains(reserved, name) {
		return "v_" + name
	}
	return name
}

func (r *Renderer) emitReadResource(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("readResource").Params(
		Id("ctx").Qual("context", "Context"),
		Id("uri").String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("contents").Index().Id("ResourceContents"), Id("err").Error()).BlockFunc(func(group *Group) {
		group.Id("_").Op("=").Id("meta")
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				kind := model.MethodMCPKind(r.project, contract, method)
				if kind != model.MCPKindResource && kind != model.MCPKindTemplate {
					continue
				}
				field := lowerFirst(contract.Name)
				uriTpl := model.MethodMCPURI(r.project, contract, method)
				mime := model.MethodMCPMime(r.project, contract, method)
				if kind == model.MCPKindResource {
					group.If(Id("uri").Op("==").Lit(uriTpl)).BlockFunc(func(match *Group) {
						match.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
							Return(Nil(), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
						)
						r.emitResourceInvoke(match, contract, method, field, uriTpl, mime, false)
					})
					continue
				}
				group.If(List(Id("vars"), Id("ok")).Op(":=").Id("MatchURITemplate").Call(Lit(uriTpl), Id("uri")), Id("ok")).BlockFunc(func(match *Group) {
					match.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
						Return(Nil(), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
					)
					r.emitResourceInvoke(match, contract, method, field, uriTpl, mime, true)
				})
			}
		}
		group.Return(Nil(), Id("InvalidParams").Call(Lit("Resource not found"), Map(String()).Any().Values(Dict{Lit("uri"): Id("uri")})))
	})
}

func (r *Renderer) emitResourceInvoke(group *Group, _contract *model.Contract, method *model.Method, field string, _uri string, mime string, templated bool) {

	args := nonContextArgs(method)
	results := nonErrorResults(method)
	params := []Code{Id("ctx")}
	if templated {
		for _, arg := range args {
			group.Id(arg.Name).Op(":=").Id("vars").Index(Lit(arg.Name))
			params = append(params, Id(arg.Name))
		}
	} else {
		for _, arg := range args {
			params = append(params, Id(arg.Name))
			group.Var().Id(arg.Name).Add(r.typeCode(&arg.TypeRef))
		}
	}
	call := Id("server").Dot("services").Dot(field).Dot(method.Name).Call(params...)
	if len(results) == 0 {
		group.If(Id("err").Op("=").Add(call), Id("err").Op("!=").Nil()).Block(
			If(List(Id("required"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
				Return(Nil(), Id("required")),
			),
			Return(Nil(), Id("err")),
		)
		group.Return(Index().Id("ResourceContents").Values(), Nil())
		return
	}
	outName := dispatchLocal(results[0].Name, "contents", "err", "ctx", "uri", "meta", "raw", "encodeErr", "required", "ok")
	group.Var().Id(outName).Add(r.typeCode(&results[0].TypeRef))
	group.If(List(Id(outName), Id("err")).Op("=").Add(call), Id("err").Op("!=").Nil()).Block(
		If(List(Id("required"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
			Return(Nil(), Id("required")),
		),
		Return(Nil(), Id("err")),
	)
	if results[0].IsSlice && results[0].TypeID == "byte" {
		mimeLit := mimeValue(mime)
		if mime == "" {
			mimeLit = "application/octet-stream"
		}
		group.Return(Index().Id("ResourceContents").Values(Id("ResourceContentsBlob").Call(Id("uri"), Lit(mimeLit), Id(outName))), Nil())
		return
	}
	group.List(Id("raw"), Id("encodeErr")).Op(":=").Qual("encoding/json", "Marshal").Call(Id(outName))
	group.If(Id("encodeErr").Op("!=").Nil()).Block(Return(Nil(), Id("encodeErr")))
	group.Return(Index().Id("ResourceContents").Values(Id("ResourceContentsText").Call(Id("uri"), Lit(mimeValue(mime)), Id("string").Call(Id("raw")))), Nil())
}

func mimeValue(mime string) (value string) {

	if mime == "" {
		return "application/json"
	}
	return mime
}

func (r *Renderer) emitGetPrompt(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("getPrompt").Params(
		Id("ctx").Qual("context", "Context"),
		Id("name").String(),
		Id("arguments").Map(String()).String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("description").String(), Id("messages").Index().Id("PromptMessage"), Id("err").Error()).BlockFunc(func(group *Group) {
		group.Id("_").Op("=").Id("meta")
		group.Switch(Id("name")).BlockFunc(func(sw *Group) {
			for _, contract := range r.contracts {
				for _, method := range contract.Methods {
					if model.MethodMCPKind(r.project, contract, method) != model.MCPKindPrompt {
						continue
					}
					promptName := model.MethodMCPName(r.project, contract, method)
					desc := methodDescription(r.project, contract, method)
					field := lowerFirst(contract.Name)
					sw.Case(Lit(promptName)).BlockFunc(func(c *Group) {
						c.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
							Return(Lit(""), Nil(), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
						)
						args := nonContextArgs(method)
						params := []Code{Id("ctx")}
						if len(args) == 1 {
							arg := args[0]
							if arg.TypeID == "string" {
								c.Id(arg.Name).Op(":=").Id("arguments").Index(Lit(arg.Name))
							} else {
								c.Var().Id(arg.Name).Add(r.typeCode(&arg.TypeRef))
								c.Id("encoded").Op(",").Id("_").Op(":=").Qual("encoding/json", "Marshal").Call(Id("arguments"))
								c.If(Id("err").Op("=").Qual("encoding/json", "Unmarshal").Call(Id("encoded"), Op("&").Id(arg.Name)), Id("err").Op("!=").Nil()).Block(
									Return(Lit(""), Nil(), Id("InvalidParams").Call(Id("err").Dot("Error").Call(), Nil())),
								)
							}
							params = append(params, Id(arg.Name))
						} else {
							for _, arg := range args {
								if arg.TypeID == "string" {
									c.Id(arg.Name).Op(":=").Id("arguments").Index(Lit(arg.Name))
								} else {
									c.Var().Id(arg.Name).Add(r.typeCode(&arg.TypeRef))
								}
								params = append(params, Id(arg.Name))
							}
						}
						results := nonErrorResults(method)
						if len(results) == 0 {
							c.If(Id("err").Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(params...), Id("err").Op("!=").Nil()).Block(
								Return(Lit(""), Nil(), Id("err")),
							)
							c.Return(Lit(desc), Index().Id("PromptMessage").Values(), Nil())
							return
						}
						c.Var().Id("payload").Add(r.typeCode(&results[0].TypeRef))
						c.If(List(Id("payload"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(params...), Id("err").Op("!=").Nil()).Block(
							If(List(Id("required"), Id("ok")).Op(":=").Id("AsInputRequired").Call(Id("err")), Id("ok")).Block(
								Return(Lit(""), Nil(), Id("required")),
							),
							Return(Lit(""), Nil(), Id("err")),
						)
						c.If(List(Id("messages"), Id("err")).Op("=").Id("PromptMessagesFromValue").Call(Id("payload")), Id("err").Op("!=").Nil()).Block(
							Return(Lit(""), Nil(), Id("err")),
						)
						c.Return(Lit(desc), Id("messages"), Nil())
					})
				}
			}
			sw.Default().Block(Return(Lit(""), Nil(), Id("InvalidParams").Call(Lit("Unknown prompt: ").Op("+").Id("name"), Nil())))
		})
	})
}

func (r *Renderer) emitComplete(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("complete").Params(
		Id("ctx").Qual("context", "Context"),
		Id("refKey").String(),
		Id("ref").Id("CompletionRef"),
		Id("argument").Id("CompleteArgument"),
		Id("completeCtx").Id("CompleteContext"),
		Id("meta").Id("RequestMeta"),
	).Params(Id("completion").Id("Completion"), Id("err").Error()).BlockFunc(func(group *Group) {
		group.Id("_").Op("=").Id("meta")
		has := false
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindComplete {
					continue
				}
				has = true
			}
		}
		if !has {
			group.Return(Id("Completion").Values(), Id("MethodNotFound").Call(Lit("completion/complete")))
			return
		}
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindComplete {
					continue
				}
				field := lowerFirst(contract.Name)
				refValue := model.MethodMCPRef(r.project, contract, method)
				group.If(Id("refKey").Op("==").Lit(refValue)).BlockFunc(func(inner *Group) {
					inner.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
						Return(Id("Completion").Values(), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
					)
					inner.List(Id("completion"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(Id("ctx"), Id("ref"), Id("argument"), Id("completeCtx"))
					inner.Return()
				})
			}
		}
		group.Return(Id("Completion").Values(), Id("InvalidParams").Call(Lit("unknown completion ref"), Id("ref")))
	})
}

func (r *Renderer) emitListResources(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("listResources").Params(
		Id("ctx").Qual("context", "Context"),
		Id("cursor").String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("resources").Index().Id("Resource"), Id("nextCursor").String(), Id("err").Error()).BlockFunc(func(group *Group) {
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindResourcesList {
					continue
				}
				field := lowerFirst(contract.Name)
				group.Id("_").Op("=").Id("meta")
				group.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
					Return(Nil(), Lit(""), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
				)
				results := nonErrorResults(method)
				if len(results) < 2 {
					continue
				}
				group.Var().Id("listed").Add(r.typeCode(&results[0].TypeRef))
				group.Var().Id("cursorOut").String()
				group.If(List(Id("listed"), Id("cursorOut"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(Id("ctx"), Id("cursor")), Id("err").Op("!=").Nil()).Block(
					Return(),
				)
				r.emitResourcesConvert(group, results[0])
				group.Id("nextCursor").Op("=").Id("cursorOut")
				group.Return()
				return
			}
		}
		group.Id("_").Op("=").Id("ctx")
		group.Id("_").Op("=").Id("cursor")
		group.Id("_").Op("=").Id("meta")
		group.Return(Append(Index().Id("Resource").Values(), Id("server").Dot("engine").Dot("Resources").Op("...")), Lit(""), Nil())
	})
}

func (r *Renderer) emitListSkills(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("listSkills").Params(
		Id("ctx").Qual("context", "Context"),
		Id("cursor").String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("skills").Index().Id("Skill"), Id("nextCursor").String(), Id("err").Error()).BlockFunc(func(group *Group) {
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindSkillsList {
					continue
				}
				field := lowerFirst(contract.Name)
				group.Id("_").Op("=").Id("meta")
				group.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
					Return(Nil(), Lit(""), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
				)
				group.List(Id("skills"), Id("nextCursor"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(Id("ctx"), Id("cursor"))
				group.Return()
				return
			}
		}
		group.Id("_").Op("=").Id("ctx")
		group.Id("_").Op("=").Id("cursor")
		group.Id("_").Op("=").Id("meta")
		group.Return(Nil(), Lit(""), Id("MethodNotFound").Call(Lit("skills/list")))
	})
}

func (r *Renderer) emitGetSkill(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("getSkill").Params(
		Id("ctx").Qual("context", "Context"),
		Id("uri").String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("skill").Id("Skill"), Id("err").Error()).BlockFunc(func(group *Group) {
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindSkillGet {
					continue
				}
				field := lowerFirst(contract.Name)
				group.Id("_").Op("=").Id("meta")
				group.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
					Return(Id("skill"), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
				)
				group.List(Id("skill"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(Id("ctx"), Id("uri"))
				group.Return()
				return
			}
		}
		group.Id("_").Op("=").Id("ctx")
		group.Id("_").Op("=").Id("uri")
		group.Id("_").Op("=").Id("meta")
		group.Return(Id("skill"), Id("MethodNotFound").Call(Lit("skills/get")))
	})
}

func (r *Renderer) emitListDirectory(source *GoFile) {

	source.Func().Params(Id("server").Op("*").Id("Server")).Id("listDirectory").Params(
		Id("ctx").Qual("context", "Context"),
		Id("uri").String(),
		Id("cursor").String(),
		Id("meta").Id("RequestMeta"),
	).Params(Id("resources").Index().Id("Resource"), Id("nextCursor").String(), Id("err").Error()).BlockFunc(func(group *Group) {
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindDirectory {
					continue
				}
				field := lowerFirst(contract.Name)
				group.Id("_").Op("=").Id("meta")
				group.If(Id("server").Dot("services").Dot(field).Op("==").Nil()).Block(
					Return(Nil(), Lit(""), Id("InvalidParams").Call(Lit("service not registered"), Nil())),
				)
				group.List(Id("resources"), Id("nextCursor"), Id("err")).Op("=").Id("server").Dot("services").Dot(field).Dot(method.Name).Call(Id("ctx"), Id("uri"), Id("cursor"))
				group.Return()
				return
			}
		}
		group.Id("_").Op("=").Id("ctx")
		group.Id("_").Op("=").Id("uri")
		group.Id("_").Op("=").Id("cursor")
		group.Id("_").Op("=").Id("meta")
		group.Return(Nil(), Lit(""), Id("MethodNotFound").Call(Lit("resources/directory/read")))
	})
}

func (r *Renderer) emitResourcesConvert(group *Group, result *model.Variable) {

	dictFor := func(index Code) (dict Dict) {
		dict = Dict{}
		elem := r.project.Types[result.TypeID]
		if elem == nil || elem.Kind != model.TypeKindStruct {
			dict[Id("URI")] = Id("listed").Index(index).Dot("URI")
			dict[Id("Name")] = Id("listed").Index(index).Dot("Name")
			dict[Id("Title")] = Id("listed").Index(index).Dot("Title")
			dict[Id("Description")] = Id("listed").Index(index).Dot("Description")
			dict[Id("MimeType")] = Id("listed").Index(index).Dot("MimeType")
			return dict
		}
		for _, field := range elem.StructFields {
			jsonName, _ := tags.StructFieldJSONName(field.Tags, field.Name)
			switch jsonName {
			case "uri":
				dict[Id("URI")] = Id("listed").Index(index).Dot(field.Name)
			case "name":
				dict[Id("Name")] = Id("listed").Index(index).Dot(field.Name)
			case "title":
				dict[Id("Title")] = Id("listed").Index(index).Dot(field.Name)
			case "description":
				dict[Id("Description")] = Id("listed").Index(index).Dot(field.Name)
			case "mimeType":
				dict[Id("MimeType")] = Id("listed").Index(index).Dot(field.Name)
			case "size":
				dict[Id("Size")] = Id("listed").Index(index).Dot(field.Name)
			}
		}
		return dict
	}
	group.Id("resources").Op("=").Make(Index().Id("Resource"), Len(Id("listed")))
	group.For(Id("i").Op(":=").Range().Id("listed")).Block(
		Id("resources").Index(Id("i")).Op("=").Id("Resource").Values(dictFor(Id("i"))),
	)
}

func methodDescription(project *model.Project, contract *model.Contract, method *model.Method) (desc string) {

	// Метод-level аннотации приоритетны: desc/summary контракта не должны
	// затирать собственные описания методов (M-8).
	desc = strings.TrimSpace(method.Annotations["desc"])
	if desc == "" {
		desc = strings.TrimSpace(method.Annotations["summary"])
	}
	if desc == "" {
		desc = strings.TrimSpace(model.GetAnnotationValue(project, contract, method, nil, "desc", ""))
	}
	return desc
}
