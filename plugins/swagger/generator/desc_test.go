// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package generator

import (
	"reflect"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

const (
	actorID  = "example/contracts/dto:Actor"
	adminID  = "example/contracts/dto:Admin"
	actorPkg = "example/contracts/dto"
)

func actorProjectType() *model.Type {

	return &model.Type{
		Kind:          model.TypeKindStruct,
		TypeName:      "Actor",
		ImportPkgPath: actorPkg,
		StructFields: []*model.StructField{
			{TypeID: "string", Name: "ID", Tags: map[string][]string{"json": {"id"}}},
			{TypeID: "string", Name: "Name", Tags: map[string][]string{"json": {"name"}}},
		},
	}
}

func TestVariableToSchemaDescOnNullableRef(t *testing.T) {

	gen := newGenerator(&model.Project{
		Types: map[string]*model.Type{
			"string": {Kind: model.TypeKindString},
			actorID:  actorProjectType(),
		},
	})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:           actorID,
		NumberOfPointers: 1,
		Name:             "Author",
		Annotations:      tags.DocTags{"desc": "автор изменения"},
	}, actorPkg, true)

	if schema == nil || len(schema.OneOf) != 2 {
		t.Fatalf("expected oneOf nullable form, got %#v", schema)
	}
	if schema.Description != "автор изменения" {
		t.Fatalf("wrapper description = %q", schema.Description)
	}
	if schema.OneOf[0].Ref != "#/components/schemas/dto.Actor" || !schema.OneOf[1].Nullable {
		t.Fatalf("unexpected oneOf members: %#v", schema.OneOf)
	}
	for _, member := range schema.OneOf {
		if member.Description != "" {
			t.Fatalf("desc must not leak into oneOf members: %#v", member)
		}
	}
}

func TestVariableToSchemaDescOnStructSlice(t *testing.T) {

	gen := newGenerator(&model.Project{
		Types: map[string]*model.Type{
			"string": {Kind: model.TypeKindString},
			adminID: {
				Kind:          model.TypeKindStruct,
				TypeName:      "Admin",
				ImportPkgPath: actorPkg,
				StructFields: []*model.StructField{
					{TypeID: "string", Name: "ID", Tags: map[string][]string{"json": {"id"}}},
				},
			},
		},
	})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:      adminID,
		IsSlice:     true,
		Name:        "Admins",
		Annotations: tags.DocTags{"desc": "администраторы проекта"},
	}, actorPkg, true)

	if schema == nil || schema.Type != "array" {
		t.Fatalf("expected array schema, got %#v", schema)
	}
	if schema.Description != "администраторы проекта" {
		t.Fatalf("array description = %q", schema.Description)
	}
	if schema.Items == nil || schema.Items.Ref != "#/components/schemas/dto.Admin" {
		t.Fatalf("unexpected items: %#v", schema.Items)
	}
	if schema.Items.Description != "" {
		t.Fatalf("desc must not leak into items: %#v", schema.Items)
	}
}

func TestVariableToSchemaDescOnScalarSliceStaysOnArray(t *testing.T) {

	gen := newGenerator(&model.Project{Types: map[string]*model.Type{"string": {Kind: model.TypeKindString}}})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:      "string",
		IsSlice:     true,
		Name:        "Tags",
		Annotations: tags.DocTags{"desc": "теги записи", "enums": "a,b"},
	}, actorPkg, true)

	if schema == nil || schema.Type != "array" {
		t.Fatalf("expected array schema, got %#v", schema)
	}
	if schema.Description != "теги записи" {
		t.Fatalf("array description = %q", schema.Description)
	}
	if schema.Items == nil {
		t.Fatal("expected items")
	}
	if !reflect.DeepEqual(schema.Items.Enum, []string{"a", "b"}) {
		t.Fatalf("items must keep enums, got %#v", schema.Items)
	}
	if schema.Items.Description != "" {
		t.Fatalf("desc must not duplicate on items: %#v", schema.Items)
	}
}

func TestVariableToSchemaDescOnPureRefWrapsAllOf(t *testing.T) {

	gen := newGenerator(&model.Project{
		Types: map[string]*model.Type{
			"string": {Kind: model.TypeKindString},
			actorID:  actorProjectType(),
		},
	})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:      actorID,
		Name:        "Author",
		Annotations: tags.DocTags{"desc": "актор операции"},
	}, actorPkg, true)

	if schema == nil || len(schema.AllOf) != 2 {
		t.Fatalf("expected allOf ref wrapper, got %#v", schema)
	}
	if schema.AllOf[0].Ref != "#/components/schemas/dto.Actor" || schema.AllOf[1].Description != "актор операции" {
		t.Fatalf("unexpected allOf members: %#v", schema.AllOf)
	}
}

func TestVariableToSchemaDescOnScalar(t *testing.T) {

	gen := newGenerator(&model.Project{Types: map[string]*model.Type{"string": {Kind: model.TypeKindString}}})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:      "string",
		Name:        "Status",
		Annotations: tags.DocTags{"desc": "статус обработки"},
	}, actorPkg, true)

	if schema == nil || schema.Description != "статус обработки" {
		t.Fatalf("scalar description = %#v", schema)
	}
}

func TestVariableToSchemaDescAnnotationWinsOverDocs(t *testing.T) {

	gen := newGenerator(&model.Project{Types: map[string]*model.Type{"string": {Kind: model.TypeKindString}}})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:      "string",
		Name:        "Status",
		Docs:        []string{"статус из доков"},
		Annotations: tags.DocTags{"desc": "статус из аннотации"},
	}, actorPkg, true)

	if schema == nil || schema.Description != "статус из аннотации" {
		t.Fatalf("annotation desc must win, got %#v", schema)
	}
}

func TestVariableToSchemaDescFallsBackToDocs(t *testing.T) {

	gen := newGenerator(&model.Project{Types: map[string]*model.Type{"string": {Kind: model.TypeKindString}}})

	schema := gen.variableToSchema(&model.Variable{
		TypeID: "string",
		Name:   "UserID",
		Docs:   []string{"@tg json=userID", "идентификатор пользователя"},
	}, actorPkg, true)

	if schema == nil || schema.Description != "идентификатор пользователя" {
		t.Fatalf("docs fallback description = %#v", schema)
	}
}

func TestVariableToSchemaWithoutDescAndDocs(t *testing.T) {

	gen := newGenerator(&model.Project{Types: map[string]*model.Type{"string": {Kind: model.TypeKindString}}})

	schema := gen.variableToSchema(&model.Variable{
		TypeID: "string",
		Name:   "Status",
		Docs:   []string{"@tg json=status"},
	}, actorPkg, true)

	if schema == nil {
		t.Fatal("expected schema")
	}
	if schema.Description != "" {
		t.Fatalf("@tg lines must not become description, got %q", schema.Description)
	}
}

func TestVariableToSchemaPointerDocsReachDescription(t *testing.T) {

	gen := newGenerator(&model.Project{
		Types: map[string]*model.Type{
			"string": {Kind: model.TypeKindString},
			actorID:  actorProjectType(),
		},
	})

	schema := gen.variableToSchema(&model.Variable{
		TypeID:           actorID,
		NumberOfPointers: 1,
		Name:             "Author",
		Docs:             []string{"кто выполнил операцию"},
	}, actorPkg, true)

	if schema == nil || len(schema.OneOf) != 2 {
		t.Fatalf("expected oneOf nullable form, got %#v", schema)
	}
	if schema.Description != "кто выполнил операцию" {
		t.Fatalf("docs-based description = %q", schema.Description)
	}
}

func TestRegisterStructDescOnRefArg(t *testing.T) {

	gen := newGenerator(&model.Project{
		Types: map[string]*model.Type{
			"string": {Kind: model.TypeKindString},
			actorID:  actorProjectType(),
		},
	})

	gen.registerStruct("requestSample", actorPkg, nil, []*model.Variable{
		{
			TypeID:      actorID,
			Name:        "Author",
			Annotations: tags.DocTags{"json": "author", "desc": "автор изменения"},
		},
	}, contentJSON, true)

	prop := gen.schemas["requestSample"].Properties["author"]
	if len(prop.AllOf) != 2 || prop.AllOf[1].Description != "автор изменения" {
		t.Fatalf("expected allOf-wrapped description, got %#v", prop)
	}
}
