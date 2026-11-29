// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"maps"
	"strings"

	"tgp/internal/mcp/runtime"
	"tgp/internal/model"
	"tgp/internal/tags"
)

// SchemaBuilder строит inline JSON Schema 2020-12 из model.TypeRef.
type SchemaBuilder struct {
	project *model.Project
	seen    map[string]bool
}

func newSchemaBuilder(project *model.Project) (builder *SchemaBuilder) {

	return &SchemaBuilder{project: project, seen: map[string]bool{}}
}

func (b *SchemaBuilder) fromVariable(variable *model.Variable) (schema runtime.JSONSchema) {

	if variable == nil {
		return runtime.JSONSchema{Type: "object"}
	}
	schema = b.fromTypeRef(&variable.TypeRef)
	if desc := strings.TrimSpace(variable.Annotations.Value("desc", "")); desc != "" {
		schema.Description = desc
	}
	if header := strings.TrimSpace(variable.Annotations.Value(model.TagMCPHeader, "")); header != "" {
		schema.Header = header
	}
	return schema
}

func (b *SchemaBuilder) fromTypeRef(ref *model.TypeRef) (schema runtime.JSONSchema) {

	if ref == nil {
		return runtime.JSONSchema{}
	}
	if ref.IsSlice || ref.IsEllipsis || ref.ArrayLen > 0 {
		item := &model.TypeRef{TypeID: ref.TypeID, NumberOfPointers: ref.ElementPointers}
		itemSchema := b.fromTypeRef(item)
		return runtime.JSONSchema{Type: "array", Items: &itemSchema}
	}
	if ref.MapKey != nil && ref.MapValue != nil {
		return runtime.JSONSchema{Type: "object", AdditionalProperties: b.fromTypeRef(ref.MapValue)}
	}
	switch ref.TypeID {
	case "string":
		return runtime.JSONSchema{Type: "string"}
	case "bool":
		return runtime.JSONSchema{Type: "boolean"}
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "byte", "rune":
		return runtime.JSONSchema{Type: "integer"}
	case "float32", "float64":
		return runtime.JSONSchema{Type: "number"}
	case "any":
		return runtime.JSONSchema{}
	}
	typ := b.project.Types[ref.TypeID]
	if typ == nil {
		return runtime.JSONSchema{Type: "object"}
	}
	if typ.Kind == model.TypeKindAlias && typ.UnderlyingTypeID != "" {
		return b.fromTypeRef(&model.TypeRef{TypeID: typ.UnderlyingTypeID})
	}
	if typ.Kind != model.TypeKindStruct {
		return b.basicFromKind(typ.Kind)
	}
	if b.seen[ref.TypeID] {
		return runtime.JSONSchema{Type: "object"}
	}
	b.seen[ref.TypeID] = true
	defer delete(b.seen, ref.TypeID)
	properties := map[string]runtime.JSONSchema{}
	var required []string
	for _, field := range typ.StructFields {
		jsonName, inline := tags.StructFieldJSONName(field.Tags, field.Name)
		if jsonName == "-" {
			continue
		}
		if model.StructFieldEmbedded(b.project, field) || inline {
			embedded := b.fromTypeRef(&field.TypeRef)
			maps.Copy(properties, embedded.Properties)
			required = append(required, embedded.Required...)
			continue
		}
		if jsonName == "" {
			continue
		}
		fieldVar := &model.Variable{TypeRef: field.TypeRef, Name: field.Name, Annotations: field.Annotations, Docs: field.Docs}
		properties[jsonName] = b.fromVariable(fieldVar)
		if fieldRequired(field) {
			required = append(required, jsonName)
		}
	}
	schema = runtime.JSONSchema{Type: "object", Properties: properties}
	if len(required) > 0 {
		schema.Required = required
	}
	return schema
}

func (b *SchemaBuilder) basicFromKind(kind model.TypeKind) (schema runtime.JSONSchema) {

	switch kind {
	case model.TypeKindString:
		return runtime.JSONSchema{Type: "string"}
	case model.TypeKindBool:
		return runtime.JSONSchema{Type: "boolean"}
	case model.TypeKindFloat32, model.TypeKindFloat64:
		return runtime.JSONSchema{Type: "number"}
	case model.TypeKindInt, model.TypeKindInt8, model.TypeKindInt16, model.TypeKindInt32, model.TypeKindInt64,
		model.TypeKindUint, model.TypeKindUint8, model.TypeKindUint16, model.TypeKindUint32, model.TypeKindUint64,
		model.TypeKindByte, model.TypeKindRune:
		return runtime.JSONSchema{Type: "integer"}
	default:
		return runtime.JSONSchema{Type: "object"}
	}
}

func (b *SchemaBuilder) inputSchemaForMethod(method *model.Method) (schema runtime.JSONSchema) {

	args := nonContextArgs(method)
	if len(args) == 0 {
		return runtime.JSONSchema{Type: "object", AdditionalProperties: false}
	}
	if len(args) == 1 {
		arg := args[0]
		typ := b.project.Types[arg.TypeID]
		if typ != nil && typ.Kind == model.TypeKindStruct && !arg.IsSlice && arg.MapKey == nil {
			schema = b.fromVariable(arg)
			if schema.Type == "" {
				schema.Type = "object"
			}
			schema.AdditionalProperties = false
			return schema
		}
	}
	properties := map[string]runtime.JSONSchema{}
	var required []string
	for _, arg := range args {
		name := arg.Name
		prop := b.fromVariable(arg)
		if header := model.VariableMCPHeader(b.project, nil, method, arg); header != "" {
			prop.Header = header
		}
		if desc := model.GetAnnotationValue(b.project, nil, method, arg, "desc", ""); desc != "" {
			prop.Description = desc
		}
		properties[name] = prop
		if argRequired(b.project, nil, method, arg) {
			required = append(required, name)
		}
	}
	schema = runtime.JSONSchema{Type: "object", Properties: properties, AdditionalProperties: false}
	if len(required) > 0 {
		schema.Required = required
	}
	return schema
}

func (b *SchemaBuilder) outputSchemaForMethod(method *model.Method) (schema *runtime.JSONSchema) {

	results := nonErrorResults(method)
	if len(results) == 0 {
		return nil
	}
	if len(results) == 1 {
		out := b.fromVariable(results[0])
		return &out
	}
	properties := map[string]runtime.JSONSchema{}
	var required []string
	for _, result := range results {
		properties[result.Name] = b.fromVariable(result)
		required = append(required, result.Name)
	}
	out := runtime.JSONSchema{Type: "object", Properties: properties, Required: required}
	return &out
}

func nonContextArgs(method *model.Method) (args []*model.Variable) {

	for _, arg := range method.Args {
		if arg.TypeID == "context:Context" {
			continue
		}
		args = append(args, arg)
	}
	return args
}

func nonErrorResults(method *model.Method) (results []*model.Variable) {

	for _, result := range method.Results {
		if result.TypeID == "error" {
			continue
		}
		results = append(results, result)
	}
	return results
}
