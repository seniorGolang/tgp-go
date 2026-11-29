// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package validate_test

import (
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
	"tgp/internal/validate"
)

func TestMCPProjectRejectsDuplicatesAndMixedFamilies(t *testing.T) {

	project := &model.Project{
		Contracts: []*model.Contract{
			{
				Name:        "A",
				Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPPath: "/mcp"},
				Methods: []*model.Method{
					{Name: "T1", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "echo"}, Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}}},
				},
			},
			{
				Name:        "B",
				Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPPath: "/other"},
				Methods: []*model.Method{
					{Name: "T2", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "echo"}, Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}}},
				},
			},
		},
	}
	if err := validate.MCPProject(project); err == nil {
		t.Fatal("expected path mismatch error")
	}
	project.Contracts[1].Annotations[model.TagMCPPath] = "/mcp"
	if err := validate.MCPProject(project); err == nil {
		t.Fatal("expected duplicate tool name")
	}
}

func TestMCPContractRejectsHTTPFamily(t *testing.T) {

	project := &model.Project{}
	contract := &model.Contract{
		Name:        "Bad",
		Annotations: tags.DocTags{model.TagServerMCP: "", model.TagServerHTTP: ""},
		Methods: []*model.Method{
			{Name: "T", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool}, Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}}},
		},
	}
	if err := validate.Contract(contract, project); err == nil {
		t.Fatal("expected mixed family error")
	}
}

func TestMCPProjectUIRequiresResource(t *testing.T) {

	project := &model.Project{
		Contracts: []*model.Contract{{
			Name:        "UI",
			Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPExtUI: ""},
			Methods: []*model.Method{
				{
					Name: "Chart",
					Annotations: tags.DocTags{
						model.TagMCPKind: model.MCPKindTool,
						model.TagMCPName: "chart",
						model.TagMCPUI:   "ui://chart/view",
					},
					Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
					Results: []*model.Variable{{Name: "err", TypeID: "error"}},
				},
			},
		}},
	}
	if err := validate.MCPProject(project); err == nil {
		t.Fatal("expected missing ui resource")
	}
	project.Contracts[0].Methods = append(project.Contracts[0].Methods, &model.Method{
		Name: "View",
		Annotations: tags.DocTags{
			model.TagMCPKind: model.MCPKindResource,
			model.TagMCPURI:  "ui://chart/view",
			model.TagMCPMime: "text/html;profile=mcp-app",
		},
		Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
		Results: []*model.Variable{{Name: "html", TypeID: "string"}, {Name: "err", TypeID: "error"}},
	})
	if err := validate.MCPProject(project); err != nil {
		t.Fatal(err)
	}
}

func TestMCPSkillsDirRequiresSkills(t *testing.T) {

	project := &model.Project{
		Contracts: []*model.Contract{{
			Name:        "Skills",
			Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPExtSkillsDir: ""},
			Methods: []*model.Method{{
				Name:        "Echo",
				Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "echo"},
				Args:        []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
				Results:     []*model.Variable{{Name: "err", TypeID: "error"}},
			}},
		}},
	}
	if err := validate.MCPProject(project); err == nil {
		t.Fatal("expected mcp-ext-skills-dir without skills to fail")
	}
	project.Contracts[0].Annotations[model.TagMCPExtSkills] = ""
	if err := validate.MCPProject(project); err != nil {
		t.Fatal(err)
	}
}

func TestMCPSkillsListRequiresGetOrStatic(t *testing.T) {

	project := &model.Project{
		Contracts: []*model.Contract{{
			Name:        "Skills",
			Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPExtSkills: ""},
			Methods: []*model.Method{{
				Name:        "List",
				Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindSkillsList},
				Args:        []*model.Variable{{Name: "ctx", TypeID: "context:Context"}, {Name: "cursor", TypeID: "string"}},
				Results:     []*model.Variable{{Name: "skills", TypeID: "any"}, {Name: "next", TypeID: "string"}, {Name: "err", TypeID: "error"}},
			}},
		}},
	}
	if err := validate.MCPProject(project); err == nil {
		t.Fatal("expected skills-list without skill-get to fail")
	}
	project.Contracts[0].Methods = append(project.Contracts[0].Methods, &model.Method{
		Name:        "Get",
		Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindSkillGet},
		Args:        []*model.Variable{{Name: "ctx", TypeID: "context:Context"}, {Name: "uri", TypeID: "string"}},
		Results:     []*model.Variable{{Name: "skill", TypeID: "any"}, {Name: "err", TypeID: "error"}},
	})
	if err := validate.MCPProject(project); err != nil {
		t.Fatal(err)
	}
}

func TestMCPNameAndHeaderHelpers(t *testing.T) {

	if !validate.MCPNameValid("get_weather") {
		t.Fatal("expected valid name")
	}
	if validate.MCPNameValid("bad name") {
		t.Fatal("expected invalid name")
	}
	if !validate.MCPHeaderValid("Region") {
		t.Fatal("expected valid header")
	}
	if validate.MCPHeaderValid("") {
		t.Fatal("expected invalid empty header")
	}
}

func TestMCPMethodRejectsInvalidAnnotations(t *testing.T) {

	project := &model.Project{}
	base := func(method *model.Method) *model.Contract {
		return &model.Contract{
			Name:        "Weather",
			Annotations: tags.DocTags{model.TagServerMCP: ""},
			Methods:     []*model.Method{method},
		}
	}

	missingURI := base(&model.Method{
		Name: "Status", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindResource},
		Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}},
	})
	if err := validate.Contract(missingURI, project); err == nil {
		t.Fatal("expected missing mcp-uri")
	}

	missingRef := base(&model.Method{
		Name: "Complete", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindComplete},
		Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}},
	})
	if err := validate.Contract(missingRef, project); err == nil {
		t.Fatal("expected missing mcp-ref")
	}

	badContent := base(&model.Method{
		Name: "Echo", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPContent: "xml"},
		Args: []*model.Variable{{Name: "ctx", TypeID: "context:Context"}}, Results: []*model.Variable{{Name: "err", TypeID: "error"}},
	})
	if err := validate.Contract(badContent, project); err == nil {
		t.Fatal("expected invalid mcp-content")
	}

	badHeader := base(&model.Method{
		Name: "Echo", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool},
		Args: []*model.Variable{
			{Name: "ctx", TypeID: "context:Context"},
			{Name: "payload", TypeID: "any", Annotations: tags.DocTags{model.TagMCPHeader: "Payload"}},
		},
		Results: []*model.Variable{{Name: "err", TypeID: "error"}},
	})
	if err := validate.Contract(badHeader, project); err == nil {
		t.Fatal("expected non-primitive mcp-header rejection")
	}
}
