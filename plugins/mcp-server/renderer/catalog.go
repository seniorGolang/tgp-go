// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/mcp/runtime"
	"tgp/internal/model"
	"tgp/internal/tags"
)

func (r *Renderer) renderCatalog() (err error) {

	source := newSrcFile(r.pkgName)
	builder := newSchemaBuilder(r.project)

	source.Func().Id("buildTools").Params().Params(Id("tools").Index().Id("Tool")).BlockFunc(func(group *Group) {
		group.Id("tools").Op("=").Index().Id("Tool").Values()
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindTool {
					continue
				}
				name := model.MethodMCPName(r.project, contract, method)
				title := model.MethodMCPTitle(r.project, contract, method)
				desc := methodDescription(r.project, contract, method)
				if desc == "" {
					desc = title
				}
				inputSchema := builder.inputSchemaForMethod(method)
				outputSchema := builder.outputSchemaForMethod(method)
				annotations := parseAnnotations(model.MethodMCPAnnotationsRaw(r.project, contract, method))
				dict := Dict{
					Id("Name"):        Lit(name),
					Id("Title"):       Lit(title),
					Id("Description"): Lit(desc),
					Id("InputSchema"): schemaExpr(inputSchema),
				}
				if outputSchema != nil {
					dict[Id("OutputSchema")] = Op("&").Add(schemaExpr(*outputSchema))
				}
				if len(annotations) > 0 {
					dict[Id("Annotations")] = mapExpr(annotations)
				}
				if icons := parseIcons(model.MethodMCPIconsRaw(r.project, contract, method)); len(icons) > 0 {
					dict[Id("Icons")] = Index().Id("ToolIcon").ValuesFunc(func(values *Group) {
						for _, icon := range icons {
							iconCopy := icon
							values.Add(Id("ToolIcon").Values(Dict{
								Id("Src"):      Lit(iconCopy.Src),
								Id("MimeType"): Lit(iconCopy.MimeType),
								Id("Sizes"): Index().String().ValuesFunc(func(sizes *Group) {
									for _, size := range iconCopy.Sizes {
										sizes.Lit(size)
									}
								}),
							}))
						}
					})
				}
				if uiURI := model.MethodMCPUI(r.project, contract, method); uiURI != "" {
					dict[Id("Meta")] = Id("ToolUIMeta").Call(Lit(uiURI), Index().String().ValuesFunc(func(values *Group) {
						for _, item := range model.MethodMCPUIVisibility(r.project, contract, method) {
							values.Lit(item)
						}
					}))
				}
				group.Id("tools").Op("=").Append(Id("tools"), Id("Tool").Values(dict))
			}
		}
		group.Return()
	})
	source.Line()

	source.Func().Id("buildResources").Params().Params(Id("resources").Index().Id("Resource")).BlockFunc(func(group *Group) {
		group.Id("resources").Op("=").Index().Id("Resource").Values()
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindResource {
					continue
				}
				uri := model.MethodMCPURI(r.project, contract, method)
				title := model.MethodMCPTitle(r.project, contract, method)
				desc := methodDescription(r.project, contract, method)
				mime := model.MethodMCPMime(r.project, contract, method)
				resourceDict := Dict{
					Id("URI"):         Lit(uri),
					Id("Name"):        Lit(model.MethodMCPName(r.project, contract, method)),
					Id("Title"):       Lit(title),
					Id("Description"): Lit(desc),
					Id("MimeType"):    Lit(mime),
				}
				if strings.HasPrefix(uri, "ui://") && mime == "" {
					resourceDict[Id("MimeType")] = Lit("text/html;profile=mcp-app")
				}
				group.Id("resources").Op("=").Append(Id("resources"), Id("Resource").Values(resourceDict))
			}
		}
		group.Return()
	})
	source.Line()

	source.Func().Id("buildTemplates").Params().Params(Id("templates").Index().Id("ResourceTemplate")).BlockFunc(func(group *Group) {
		group.Id("templates").Op("=").Index().Id("ResourceTemplate").Values()
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindTemplate {
					continue
				}
				uri := model.MethodMCPURI(r.project, contract, method)
				title := model.MethodMCPTitle(r.project, contract, method)
				desc := methodDescription(r.project, contract, method)
				group.Id("templates").Op("=").Append(Id("templates"), Id("ResourceTemplate").Values(Dict{
					Id("URITemplate"): Lit(uri),
					Id("Name"):        Lit(model.MethodMCPName(r.project, contract, method)),
					Id("Title"):       Lit(title),
					Id("Description"): Lit(desc),
					Id("MimeType"):    Lit(model.MethodMCPMime(r.project, contract, method)),
				}))
			}
		}
		group.Return()
	})
	source.Line()

	source.Func().Id("buildPrompts").Params().Params(Id("prompts").Index().Id("Prompt")).BlockFunc(func(group *Group) {
		group.Id("prompts").Op("=").Index().Id("Prompt").Values()
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindPrompt {
					continue
				}
				name := model.MethodMCPName(r.project, contract, method)
				title := model.MethodMCPTitle(r.project, contract, method)
				desc := methodDescription(r.project, contract, method)
				methodRef := method
				group.Id("prompts").Op("=").Append(Id("prompts"), Id("Prompt").Values(Dict{
					Id("Name"):        Lit(name),
					Id("Title"):       Lit(title),
					Id("Description"): Lit(desc),
					Id("Arguments"): Index().Id("PromptArgument").ValuesFunc(func(values *Group) {
						args := nonContextArgs(methodRef)
						if len(args) == 1 {
							if typ := r.project.Types[args[0].TypeID]; typ != nil && typ.Kind == model.TypeKindStruct {
								for _, field := range typ.StructFields {
									jsonName, _ := tags.StructFieldJSONName(field.Tags, field.Name)
									if jsonName == "" || jsonName == "-" {
										continue
									}
									fieldDesc := strings.TrimSpace(field.Annotations.Value("desc", ""))
									values.Add(Id("PromptArgument").Values(Dict{
										Id("Name"):        Lit(jsonName),
										Id("Description"): Lit(fieldDesc),
										Id("Required"):    Lit(fieldRequired(field)),
									}))
								}
								return
							}
						}
						for _, arg := range args {
							argDesc := strings.TrimSpace(model.GetAnnotationValue(r.project, contract, methodRef, arg, "desc", ""))
							values.Add(Id("PromptArgument").Values(Dict{
								Id("Name"):        Lit(arg.Name),
								Id("Description"): Lit(argDesc),
								Id("Required"):    Lit(argRequired(r.project, contract, methodRef, arg)),
							}))
						}
					}),
				}))
			}
		}
		group.Return()
	})
	source.Line()

	source.Func().Id("buildToolHeaders").Params().Params(Id("headers").Map(String()).Map(String()).String()).BlockFunc(func(group *Group) {
		group.Id("headers").Op("=").Map(String()).Map(String()).String().Values()
		for _, contract := range r.contracts {
			for _, method := range contract.Methods {
				if model.MethodMCPKind(r.project, contract, method) != model.MCPKindTool {
					continue
				}
				toolName := model.MethodMCPName(r.project, contract, method)
				paths := map[string]string{}
				collectHeaderPaths(r.project, method, paths)
				if len(paths) == 0 {
					continue
				}
				keys := make([]string, 0, len(paths))
				for pathKey := range paths {
					keys = append(keys, pathKey)
				}
				sort.Strings(keys)
				group.Id("headers").Index(Lit(toolName)).Op("=").Map(String()).String().Values(DictFunc(func(dict Dict) {
					for _, pathKey := range keys {
						dict[Lit(pathKey)] = Lit(paths[pathKey])
					}
				}))
			}
		}
		group.Return()
	})
	return source.Save(filepath.Join(r.outDir, "catalog.go"))
}

// schemaExpr — compile-time JSONSchema литерал без json.Unmarshal на старте.
func schemaExpr(schema runtime.JSONSchema) (code Code) {

	dict := Dict{}
	if schema.Type != "" {
		dict[Id("Type")] = Lit(schema.Type)
	}
	if schema.Description != "" {
		dict[Id("Description")] = Lit(schema.Description)
	}
	if schema.Header != "" {
		dict[Id("Header")] = Lit(schema.Header)
	}
	if len(schema.Properties) > 0 {
		keys := make([]string, 0, len(schema.Properties))
		for key := range schema.Properties {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		dict[Id("Properties")] = Map(String()).Id("JSONSchema").Values(DictFunc(func(props Dict) {
			for _, key := range keys {
				props[Lit(key)] = schemaExpr(schema.Properties[key])
			}
		}))
	}
	if len(schema.Required) > 0 {
		dict[Id("Required")] = Index().String().ValuesFunc(func(values *Group) {
			for _, item := range schema.Required {
				values.Lit(item)
			}
		})
	}
	if schema.Items != nil {
		dict[Id("Items")] = Op("&").Add(schemaExpr(*schema.Items))
	}
	if schema.AdditionalProperties != nil {
		dict[Id("AdditionalProperties")] = additionalPropertiesExpr(schema.AdditionalProperties)
	}
	return Id("JSONSchema").Values(dict)
}

func additionalPropertiesExpr(value any) (code Code) {

	switch typed := value.(type) {
	case bool:
		return Lit(typed)
	case runtime.JSONSchema:
		return schemaExpr(typed)
	case *runtime.JSONSchema:
		if typed == nil {
			return Nil()
		}
		return schemaExpr(*typed)
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			panic(err)
		}
		return Lit(string(raw))
	}
}

// mapExpr — литерал открытого map[string]any (annotations, frontmatter).
func mapExpr(value map[string]any) (code Code) {

	if value == nil {
		return Nil()
	}
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return Map(String()).Any().Values(DictFunc(func(dict Dict) {
		for _, key := range keys {
			dict[Lit(key)] = literalExpr(value[key])
		}
	}))
}

func literalExpr(value any) (code Code) {

	switch typed := value.(type) {
	case nil:
		return Nil()
	case map[string]any:
		return mapExpr(typed)
	case []string:
		return Index().String().ValuesFunc(func(values *Group) {
			for _, item := range typed {
				values.Lit(item)
			}
		})
	case []any:
		return Index().Any().ValuesFunc(func(values *Group) {
			for _, item := range typed {
				values.Add(literalExpr(item))
			}
		})
	case string:
		return Lit(typed)
	case bool:
		return Lit(typed)
	case int:
		return Lit(typed)
	case int64:
		return Lit(typed)
	case float64:
		if typed == float64(int64(typed)) {
			return Lit(int64(typed))
		}
		return Lit(typed)
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			panic(err)
		}
		return Lit(string(raw))
	}
}

type catalogIcon struct {
	Src      string   `json:"src"`
	MimeType string   `json:"mimeType"`
	Sizes    []string `json:"sizes"`
}

func parseIcons(raw string) (icons []catalogIcon) {

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), &icons); err != nil {
		return nil
	}
	return icons
}

func collectHeaderPaths(project *model.Project, method *model.Method, out map[string]string) {

	args := nonContextArgs(method)
	if len(args) == 1 {
		if typ := project.Types[args[0].TypeID]; typ != nil && typ.Kind == model.TypeKindStruct {
			for _, field := range typ.StructFields {
				jsonName, _ := tags.StructFieldJSONName(field.Tags, field.Name)
				if jsonName == "" || jsonName == "-" {
					continue
				}
				header := strings.TrimSpace(field.Annotations.Value(model.TagMCPHeader, ""))
				if header == "" {
					continue
				}
				out[jsonName] = header
			}
			return
		}
	}
	for _, arg := range args {
		header := model.VariableMCPHeader(project, nil, method, arg)
		if header == "" {
			continue
		}
		out[arg.Name] = header
	}
}
