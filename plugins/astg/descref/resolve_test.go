// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package descref

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestResolveFileRefsInProject_mcpInstructions(t *testing.T) {

	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "# Overview\n\nCall echo first.\n\n# Details\n\nExtra notes.\n"
	if err := os.WriteFile(filepath.Join(docs, "mcp-instructions.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	project := &model.Project{
		Contracts: []*model.Contract{
			{
				Name: "WeatherMCP",
				Annotations: tags.DocTags{
					model.TagServerMCP:       "",
					model.TagMCPInstructions: "file:docs/mcp-instructions.md",
				},
			},
			{
				Name: "SectionMCP",
				Annotations: tags.DocTags{
					model.TagMCPInstructions: "file:docs/mcp-instructions.md#Overview",
				},
			},
			{
				Name: "InlineMCP",
				Annotations: tags.DocTags{
					model.TagMCPInstructions: "Call echo before templates.",
				},
			},
		},
	}

	ResolveFileRefsInProject(project, root)

	if got := project.Contracts[0].Annotations[model.TagMCPInstructions]; got != strings.TrimSpace(body) {
		t.Fatalf("full file: got %q, want %q", got, strings.TrimSpace(body))
	}
	if got := project.Contracts[1].Annotations[model.TagMCPInstructions]; got != "Call echo first." {
		t.Fatalf("section: got %q, want %q", got, "Call echo first.")
	}
	if got := project.Contracts[2].Annotations[model.TagMCPInstructions]; got != "Call echo before templates." {
		t.Fatalf("inline: got %q, want unchanged", got)
	}
}

func TestResolveFileRefsInProject_missingKeepsRaw(t *testing.T) {

	root := t.TempDir()
	project := &model.Project{
		Contracts: []*model.Contract{
			{
				Annotations: tags.DocTags{
					model.TagMCPInstructions: "file:docs/missing.md",
				},
			},
		},
	}

	ResolveFileRefsInProject(project, root)

	if got := project.Contracts[0].Annotations[model.TagMCPInstructions]; got != "file:docs/missing.md" {
		t.Fatalf("missing file should keep raw ref, got %q", got)
	}
}
