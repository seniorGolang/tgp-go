// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestRenderClientError_JSONRPCErrorExposesCode(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:        "Calc",
				PkgPath:     "example/calc",
				Annotations: tags.DocTags{model.TagServerJSONRPC: ""},
				Methods: []*model.Method{
					{
						Name: "Add",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "a", TypeID: "int"},
							{Name: "b", TypeID: "int"},
						},
						Results: []*model.Variable{
							{Name: "sum", TypeID: "int"},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderClientError(); err != nil {
		t.Fatalf("RenderClientError: %v", err)
	}
	source := mustRead(t, filepath.Join(dir, "error.go"))
	for _, fragment := range []string{
		"func (err errorJSONRPC) Error() string",
		"func (err errorJSONRPC) Code() (code int)",
		"return err.CodeNum",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("error.go must expose the JSON-RPC error code accessor, missing %q:\n%s", fragment, source)
		}
	}
}
