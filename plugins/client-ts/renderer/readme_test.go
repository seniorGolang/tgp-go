// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"bytes"
	"strings"
	"testing"

	"tgp/internal/markdown"
	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestRenderReadmeTS_CookieBrowserNote(t *testing.T) {

	project := &model.Project{
		ModulePath: "example.com/app",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Modes",
				PkgPath: "example/contracts",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
				},
				Methods: []*model.Method{
					{
						Name: "Mode",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "session", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "mode", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod:  "GET",
							model.TagHTTPPath:    "/mode",
							model.TagHTTPCookies: "session|ModeSession|explicit",
						},
					},
				},
			},
		},
	}
	renderer := NewClientRenderer(project, t.TempDir(), false, "", false)
	var buf bytes.Buffer
	md := markdown.NewMarkdown(&buf)
	renderer.renderClientDescriptionTS(md)
	content := md.String()
	if !strings.Contains(content, "Cookie в браузере") {
		t.Fatalf("readme must document browser Cookie limitation:\n%s", content)
	}
	if !strings.Contains(content, "document.cookie") {
		t.Fatalf("readme must point at document.cookie workaround:\n%s", content)
	}

	project.Contracts[0].Methods[0].Annotations[model.TagHTTPCookies] = ""
	md = markdown.NewMarkdown(&buf)
	renderer.renderClientDescriptionTS(md)
	if strings.Contains(md.String(), "Cookie в браузере") {
		t.Fatalf("cookie note must be omitted without explicit-cookie methods:\n%s", md.String())
	}
}
