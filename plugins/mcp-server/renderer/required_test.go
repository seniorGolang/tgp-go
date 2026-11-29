// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"slices"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestArgRequired(t *testing.T) {

	t.Parallel()

	method := &model.Method{Name: "Echo"}
	tests := []struct {
		name string
		arg  *model.Variable
		want bool
	}{
		{name: "nil", want: false},
		{name: "plain", arg: &model.Variable{TypeID: "string", Name: "id"}, want: true},
		{name: "pointer", arg: &model.Variable{TypeID: "string", NumberOfPointers: 1, Name: "id"}, want: false},
		{
			name: "omitempty",
			arg:  &model.Variable{TypeID: "string", Name: "id", Annotations: tags.DocTags{"omitempty": "true"}},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := argRequired(nil, nil, method, tt.arg); got != tt.want {
				t.Fatalf("argRequired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFieldRequired(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		field *model.StructField
		want  bool
	}{
		{name: "nil", want: false},
		{name: "plain", field: &model.StructField{Name: "Text", TypeID: "string", Tags: map[string][]string{"json": {"text"}}}, want: true},
		{name: "omitempty", field: &model.StructField{Name: "Text", TypeID: "string", Tags: map[string][]string{"json": {"text", "omitempty"}}}, want: false},
		{name: "pointer", field: &model.StructField{Name: "Text", TypeID: "string", NumberOfPointers: 1, Tags: map[string][]string{"json": {"text"}}}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := fieldRequired(tt.field); got != tt.want {
				t.Fatalf("fieldRequired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToolRequiredKeysMatchesSchema(t *testing.T) {

	t.Parallel()

	baseID := "example.com/app/contracts/dto:Base"
	inID := "example.com/app/contracts/dto:EchoIn"
	project := &model.Project{
		Types: map[string]*model.Type{
			baseID: {
				Kind: model.TypeKindStruct, TypeName: "Base",
				StructFields: []*model.StructField{
					{Name: "Region", TypeID: "string", Tags: map[string][]string{"json": {"region"}}},
					{Name: "Note", TypeID: "string", Tags: map[string][]string{"json": {"note", "omitempty"}}},
				},
			},
			inID: {
				Kind: model.TypeKindStruct, TypeName: "EchoIn",
				StructFields: []*model.StructField{
					{Name: "Base", TypeID: baseID, Anonymous: true, Tags: map[string][]string{"json": {"inline"}}},
					{Name: "Text", TypeID: "string", Tags: map[string][]string{"json": {"text"}}},
				},
			},
		},
	}
	method := &model.Method{
		Name: "Echo",
		Args: []*model.Variable{
			{TypeID: "context:Context", Name: "ctx"},
			{TypeID: inID, Name: "in"},
		},
	}

	want := newSchemaBuilder(project).inputSchemaForMethod(method).Required
	got := toolRequiredKeys(project, method)
	if !slices.Equal(got, want) {
		t.Fatalf("toolRequiredKeys() = %v, want %v", got, want)
	}
	if !slices.Contains(got, "region") || !slices.Contains(got, "text") {
		t.Fatalf("embedded/plain required keys missing: %v", got)
	}
	if slices.Contains(got, "note") {
		t.Fatalf("omitempty field must not be required: %v", got)
	}
}
