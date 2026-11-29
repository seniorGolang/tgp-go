// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package generator

import (
	"fmt"
	"path/filepath"
	"strings"

	"tgp/internal/common"
	"tgp/internal/model"
	"tgp/internal/tags"
	"tgp/plugins/swagger/types"
)

func (g *generator) registerStruct(name string, pkgPath string, method *model.Method, variables []*model.Variable, requestContentType string, isRequest bool) {

	if len(variables) == 0 {
		g.schemas[name] = types.Schema{Type: typeObject}
		return
	}

	var required []string
	properties := make(types.Properties)

	methodTags := tags.DocTags(nil)
	if method != nil {
		methodTags = method.Annotations
	}
	useFormNames := requestContentType == contentForm && isRequest

	for _, variable := range variables {
		effective := model.EffectiveVariable(method, variable)
		if g.isContextType(effective.TypeID) {
			continue
		}
		if effective.TypeID == typeError {
			continue
		}

		var propName string
		if useFormNames {
			propName = g.getFormFieldName(effective, methodTags)
		}
		if propName == "" {
			propName = g.getJSONFieldName(effective)
		}
		if propName == "" || propName == "-" {
			propName = types.ToLowerCamel(effective.Name)
		}

		schema := g.variableToSchema(effective, pkgPath, isRequest)
		if schema != nil {
			properties[propName] = *schema
			if isRequest {
				if isRequiredGeneratedRequestField(effective, methodTags) {
					required = append(required, propName)
				}
			} else if isRequiredGeneratedResponseField(effective, methodTags) {
				required = append(required, propName)
			}
		}
	}

	g.schemas[name] = types.Schema{
		Type:       typeObject,
		Properties: properties,
		Required:   required,
	}
}

func (g *generator) variableToSchema(variable *model.Variable, pkgPath string, isArgument bool) (schema *types.Schema) {

	if variable == nil {
		return nil
	}

	desc := descriptionFromVariable(variable)
	schema = g.typeRefToSchema(&variable.TypeRef, variable.Annotations.Without(tagDesc), pkgPath, isArgument)
	if schema == nil || desc == "" {
		return schema
	}
	// В OpenAPI 3.0 $ref не допускает соседей — описание переносим в allOf-обёртку.
	if schema.Ref != "" && schema.Type == "" && len(schema.Enum) == 0 {
		return &types.Schema{
			AllOf: []types.Schema{
				{Ref: schema.Ref},
				{Description: desc},
			},
		}
	}
	schema.Description = desc
	return schema
}

func (g *generator) typeRefToSchema(typeRef *model.TypeRef, annotations tags.DocTags, pkgPath string, isArgument bool) (schema *types.Schema) {

	if typeRef == nil {
		return nil
	}

	if typeRef.IsSlice || typeRef.ArrayLen > 0 {
		itemTypeRef := &model.TypeRef{
			TypeID:           typeRef.TypeID,
			NumberOfPointers: typeRef.NumberOfPointers,
		}
		itemSchema := g.typeRefToSchema(itemTypeRef, annotations, pkgPath, isArgument)
		if itemSchema == nil {
			return nil
		}
		return &types.Schema{
			Type:  "array",
			Items: itemSchema,
		}
	}

	if typeRef.MapKey != nil && typeRef.MapValue != nil {
		valueSchema := g.typeRefToSchema(typeRef.MapValue, annotations, pkgPath, isArgument)
		if valueSchema == nil {
			return nil
		}
		return &types.Schema{
			Type:                 typeObject,
			AdditionalProperties: valueSchema,
		}
	}

	if typeRef.TypeID == typeIDIOReader || typeRef.TypeID == typeIDIOReadCloser {
		return &types.Schema{Type: typeString, Format: formatBinary}
	}

	typeInfo, found := g.project.Types[typeRef.TypeID]

	if !found {
		if types.IsExcludedTypeID(typeRef.TypeID, g.project) {
			if schema = g.basicTypeToSchema(typeRef.TypeID, annotations); schema == nil {
				return
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*schema,
						{Nullable: true},
					},
				}
			}
			return
		}
		if schema = g.basicTypeToSchema(typeRef.TypeID, annotations); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return
	}

	hasCustomMarshaler := g.hasMarshaler(typeInfo, isArgument)
	isExcluded := types.IsExplicitlyExcludedType(typeInfo)

	if hasCustomMarshaler && !isExcluded {
		typeName := g.normalizeTypeName(typeInfo, typeRef.TypeID, pkgPath)

		if _, found := g.schemas[typeName]; found {
			result := &types.Schema{
				Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*result,
						{Nullable: true},
					},
				}
			}
			schema = result
			return
		}

		anySchema := types.Schema{
			Type: typeObject,
		}
		anySchema.AdditionalProperties = &types.Schema{Type: typeObject}

		g.schemas[typeName] = anySchema

		result := &types.Schema{
			Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*result,
					{Nullable: true},
				},
			}
		}
		schema = result
		return
	}

	if types.IsExplicitlyExcludedType(typeInfo) {
		if schema = g.basicTypeToSchema(typeRef.TypeID, annotations); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return
	}

	if typeInfo.ArrayOfID != "" && types.IsExcludedTypeID(typeInfo.ArrayOfID, g.project) {
		if schema = g.basicTypeToSchema(typeInfo.ArrayOfID, annotations); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return
	}

	if types.IsExcludedTypeID(typeRef.TypeID, g.project) {
		if schema = g.basicTypeToSchema(typeRef.TypeID, annotations); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return
	}

	switch typeInfo.Kind {
	case model.TypeKindAlias:
		if len(typeInfo.Enums) > 0 && !hasEnumsAnnotation(annotations) {
			return g.namedEnumToSchema(typeInfo, typeRef, pkgPath)
		}
		if typeInfo.AliasOf != "" {
			baseTypeRef := &model.TypeRef{TypeID: typeInfo.AliasOf}
			baseSchema := g.typeRefToSchema(baseTypeRef, annotations, pkgPath, isArgument)
			if baseSchema == nil {
				return
			}

			typeName := g.normalizeTypeName(typeInfo, typeRef.TypeID, pkgPath)

			if _, found := g.schemas[typeName]; found {
				result := &types.Schema{
					Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
				}
				if typeRef.NumberOfPointers > 0 {
					return &types.Schema{
						OneOf: []types.Schema{
							*result,
							{Nullable: true},
						},
					}
				}
				return result
			}

			var aliasSchema types.Schema
			if baseSchema.Ref != "" {
				aliasSchema = types.Schema{
					AllOf: []types.Schema{
						{
							Ref: baseSchema.Ref,
						},
					},
				}
			} else {
				aliasSchema = *baseSchema
			}

			g.schemas[typeName] = aliasSchema

			result := &types.Schema{
				Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*result,
						{Nullable: true},
					},
				}
			}
			return result
		}
		return g.basicTypeToSchema(typeRef.TypeID, annotations)

	case model.TypeKindStruct:
		if schema = g.structTypeToSchema(typeInfo); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return

	case model.TypeKindArray:
		if typeInfo.ArrayOfID != "" {
			itemTypeRef := &model.TypeRef{TypeID: typeInfo.ArrayOfID}
			itemSchema := g.typeRefToSchema(itemTypeRef, annotations, pkgPath, isArgument)
			if itemSchema == nil {
				return
			}
			arraySchema := &types.Schema{
				Type:  "array",
				Items: itemSchema,
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*arraySchema,
						{Nullable: true},
					},
				}
			}
			return arraySchema
		}

	case model.TypeKindMap:
		if typeInfo.MapValue != nil {
			valueSchema := g.typeRefToSchema(typeInfo.MapValue, annotations, pkgPath, isArgument)
			if valueSchema == nil {
				return
			}
			mapSchema := &types.Schema{
				Type:                 typeObject,
				AdditionalProperties: valueSchema,
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*mapSchema,
						{Nullable: true},
					},
				}
			}
			return mapSchema
		}

	case model.TypeKindString, model.TypeKindInt, model.TypeKindInt8, model.TypeKindInt16,
		model.TypeKindInt32, model.TypeKindInt64, model.TypeKindUint, model.TypeKindUint8,
		model.TypeKindUint16, model.TypeKindUint32, model.TypeKindUint64,
		model.TypeKindFloat32, model.TypeKindFloat64, model.TypeKindBool,
		model.TypeKindByte, model.TypeKindRune, model.TypeKindError, model.TypeKindAny:
		if len(typeInfo.Enums) > 0 && !hasEnumsAnnotation(annotations) {
			return g.namedEnumToSchema(typeInfo, typeRef, pkgPath)
		}
		basicTypeID := typeRef.TypeID
		if hasEnumsAnnotation(annotations) && typeInfo.TypeName != "" && typeInfo.ImportPkgPath != "" {
			basicTypeID = enumUnderlyingTypeID(typeInfo)
		}
		if schema = g.basicTypeToSchema(basicTypeID, annotations); schema == nil {
			return
		}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*schema,
					{Nullable: true},
				},
			}
		}
		return

	default:
		if typeInfo.TypeName != "" {
			typeName := g.normalizeTypeName(typeInfo, typeRef.TypeID, pkgPath)
			refSchema := &types.Schema{
				Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
			}
			if typeRef.NumberOfPointers > 0 {
				return &types.Schema{
					OneOf: []types.Schema{
						*refSchema,
						{Nullable: true},
					},
				}
			}
			return refSchema
		}
	}

	if schema = g.basicTypeToSchema(typeRef.TypeID, annotations); schema == nil {
		return
	}
	if typeRef.NumberOfPointers > 0 {
		return &types.Schema{
			OneOf: []types.Schema{
				*schema,
				{Nullable: true},
			},
		}
	}
	return
}

func (g *generator) structTypeToSchema(typeInfo *model.Type) (schema *types.Schema) {

	var typeID string
	for id, typ := range common.SortedPairs(g.project.Types) {
		if typ == typeInfo {
			typeID = id
			break
		}
	}
	if typeID == "" {
		if typeInfo.ImportPkgPath != "" && typeInfo.TypeName != "" {
			typeID = fmt.Sprintf("%s:%s", typeInfo.ImportPkgPath, typeInfo.TypeName)
		} else {
			typeID = typeInfo.TypeName
		}
	}
	typeName := g.normalizeTypeName(typeInfo, typeID, typeInfo.ImportPkgPath)

	if _, found := g.schemas[typeName]; found {
		return &types.Schema{
			Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
		}
	}

	g.schemas[typeName] = types.Schema{
		Type:       typeObject,
		Properties: make(types.Properties),
	}

	var required []string
	properties := make(types.Properties)

	for _, field := range typeInfo.StructFields {
		if model.StructFieldEmbedded(g.project, field) {
			fieldVar := &model.Variable{
				TypeRef:     field.TypeRef,
				Name:        field.Name,
				Docs:        field.Docs,
				Directives:  field.Directives,
				Annotations: field.Annotations,
			}
			if fieldSchema := g.variableToSchema(fieldVar, typeInfo.ImportPkgPath, true); fieldSchema != nil {
				toMerge := g.resolveSchemaForMerge(fieldSchema)
				if len(toMerge.Properties) > 0 {
					merged := types.Schema{Properties: properties, Required: required}
					g.mergeSchema(&merged, toMerge)
					properties = merged.Properties
					required = merged.Required
				}
			}
			continue
		}

		jsonName := g.getJSONFieldNameFromStructField(field)
		if jsonName == "" || jsonName == "-" {
			continue
		}

		fieldVar := &model.Variable{
			TypeRef:     field.TypeRef,
			Name:        field.Name,
			Docs:        field.Docs,
			Directives:  field.Directives,
			Annotations: field.Annotations,
		}

		fieldSchema := g.variableToSchema(fieldVar, typeInfo.ImportPkgPath, true)
		if fieldSchema != nil && !fieldSchema.IsEmpty() {
			properties[jsonName] = *fieldSchema
			if isRequiredStructField(field) {
				required = append(required, jsonName)
			}
		}
	}

	schemaObj := types.Schema{
		Type:        typeObject,
		Properties:  properties,
		Required:    required,
		Description: descriptionFromType(typeInfo),
	}

	g.schemas[typeName] = schemaObj

	return &types.Schema{
		Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
	}
}

func (g *generator) resolveRefToSchema(ref string) (resolved types.Schema, ok bool) {

	if ref == "" {
		return types.Schema{}, false
	}
	typeName := strings.TrimPrefix(ref, componentsSchemasPrefix)
	resolved, ok = g.schemas[typeName]
	return resolved, ok
}

func (g *generator) basicTypeToSchema(typeID string, varTags tags.DocTags) (result *types.Schema) {

	schema := &types.Schema{}

	if varTags != nil {
		if desc := varTags.Value("desc", ""); desc != "" {
			schema.Description = desc
		}
		if example := varTags.Value("example", ""); example != "" {
			schema.Example = example
		}
		if format := varTags.Value("format", ""); format != "" {
			schema.Format = format
		}
		if enums := varTags.Value("enums", ""); enums != "" {
			schema.Enum = strings.Split(enums, ",")
		}
		if newType := varTags.Value("type", ""); newType != "" {
			schema.Type = newType
			return schema
		}
	}

	openAPIType, format := types.GetSerializationFormatForTypeID(typeID, g.project)
	schema.Type = openAPIType
	if format != "" {
		schema.Format = format
	}

	return schema
}

func (g *generator) namedEnumToSchema(typeInfo *model.Type, typeRef *model.TypeRef, pkgPath string) (result *types.Schema) {

	typeName := g.normalizeTypeName(typeInfo, typeRef.TypeID, pkgPath)
	if _, found := g.schemas[typeName]; found {
		result = &types.Schema{Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName)}
		if typeRef.NumberOfPointers > 0 {
			return &types.Schema{
				OneOf: []types.Schema{
					*result,
					{Nullable: true},
				},
			}
		}
		return result
	}

	underlyingID := enumUnderlyingTypeID(typeInfo)
	schema := g.basicTypeToSchema(underlyingID, nil)
	if schema == nil {
		schema = &types.Schema{Type: typeString}
	}
	schema.Enum = enumSchemaValues(typeInfo.Enums)
	g.schemas[typeName] = *schema

	result = &types.Schema{Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName)}
	if typeRef.NumberOfPointers > 0 {
		return &types.Schema{
			OneOf: []types.Schema{
				*result,
				{Nullable: true},
			},
		}
	}
	return result
}

func hasEnumsAnnotation(annotations tags.DocTags) (ok bool) {

	if annotations == nil {
		return false
	}
	_, ok = annotations["enums"]
	return ok
}

func enumUnderlyingTypeID(typeInfo *model.Type) (typeID string) {

	if typeInfo == nil {
		return typeString
	}
	if typeInfo.UnderlyingTypeID != "" {
		return typeInfo.UnderlyingTypeID
	}
	if typeInfo.UnderlyingKind != "" {
		return string(typeInfo.UnderlyingKind)
	}
	switch typeInfo.Kind {
	case model.TypeKindAlias:
		if typeInfo.AliasOf != "" {
			return typeInfo.AliasOf
		}
		return typeString
	case model.TypeKindString, model.TypeKindInt, model.TypeKindInt8, model.TypeKindInt16,
		model.TypeKindInt32, model.TypeKindInt64, model.TypeKindUint, model.TypeKindUint8,
		model.TypeKindUint16, model.TypeKindUint32, model.TypeKindUint64,
		model.TypeKindFloat32, model.TypeKindFloat64, model.TypeKindBool,
		model.TypeKindByte, model.TypeKindRune:
		return string(typeInfo.Kind)
	default:
		return typeString
	}
}

func enumSchemaValues(enums []*model.EnumValue) (values []string) {

	if len(enums) == 0 {
		return nil
	}
	values = make([]string, 0, len(enums))
	for _, item := range enums {
		if item == nil {
			continue
		}
		values = append(values, item.Value)
	}
	return values
}

func (g *generator) normalizeTypeName(typeInfo *model.Type, typeID string, defaultPkgPath string) (typeName string) {

	var pkgPath string

	switch {
	case typeInfo.TypeName != "":
		typeName = typeInfo.TypeName
		pkgPath = typeInfo.ImportPkgPath
		if pkgPath == "" {
			if strings.Contains(typeID, ":") {
				parts := strings.Split(typeID, ":")
				if len(parts) == 2 {
					pkgPath = parts[0]
				}
			}
		}
	default:
		if strings.Contains(typeID, ":") {
			parts := strings.Split(typeID, ":")
			if len(parts) == 2 {
				pkgPath = parts[0]
				typeName = parts[1]
			} else {
				typeName = typeID
			}
		} else {
			typeName = typeID
		}
	}

	if pkgPath == "" {
		pkgPath = defaultPkgPath
	}

	if pkgPath != "" && !strings.Contains(typeName, ".") {
		var pkgName string
		for _, typ := range common.SortedPairs(g.project.Types) {
			if typ.ImportPkgPath == pkgPath && typ.TypeName == typeName {
				if typ.PkgName != "" {
					pkgName = typ.PkgName
					break
				}
			}
		}
		if pkgName == "" {
			basePkg := filepath.Base(pkgPath)
			if strings.Contains(pkgPath, "/") {
				parts := strings.Split(pkgPath, "/")
				if len(parts) > 0 {
					basePkg = parts[len(parts)-1]
				}
			}
			pkgName = basePkg
		}
		typeName = fmt.Sprintf("%s.%s", pkgName, typeName)
	}

	return typeName
}

func (g *generator) getFormFieldName(variable *model.Variable, methodTags tags.DocTags) (formName string) {

	if name, ok := tags.FormFieldName(methodTags, variable.Name); ok {
		return name
	}
	return
}

func (g *generator) getJSONFieldName(variable *model.Variable) (jsonName string) {

	fieldName := types.ToLowerCamel(variable.Name)

	if variable.Annotations != nil {
		if jsonTag := variable.Annotations.Value("json", ""); jsonTag != "" {
			jsonParts := strings.Split(jsonTag, ",")
			return jsonParts[0]
		}
	}

	if strings.HasPrefix(fieldName, strings.ToLower(string(fieldName[0]))) {
		return ""
	}

	return fieldName
}

func (g *generator) getJSONFieldNameFromStructField(field *model.StructField) (jsonName string) {

	name, inline := tags.StructFieldJSONName(field.Tags, field.Name)
	if inline {
		return ""
	}
	if name == "" || name == "-" {
		return name
	}
	if _, ok := field.Tags["json"]; ok {
		return name
	}

	return types.ToLowerCamel(name)
}

func (g *generator) hasMarshaler(typ *model.Type, isArgument bool) (hasMarshaler bool) {

	if typ == nil {
		return
	}

	if len(typ.ImplementsInterfaces) > 0 {
		for _, iface := range typ.ImplementsInterfaces {
			if isArgument {
				if iface == "encoding/json:Marshaler" || iface == "encoding/text:Marshaler" {
					return true
				}
			} else {
				if iface == "encoding/json:Unmarshaler" || iface == "encoding/text:Unmarshaler" {
					return true
				}
			}
		}
	}

	if typ.Kind == model.TypeKindAlias && typ.AliasOf != "" {
		if baseType, exists := g.project.Types[typ.AliasOf]; exists {
			return g.hasMarshaler(baseType, isArgument)
		}
	}

	return false
}

func (g *generator) isContextType(typeID string) (isContext bool) {
	return typeID == typeIDContext || typeID == "Context"
}

func (g *generator) toSchema(typeName string) (schema types.Schema) {

	typeName = strings.TrimPrefix(typeName, "*")
	return types.Schema{
		Ref: fmt.Sprintf(componentsSchemasPrefix+"%s", typeName),
	}
}
