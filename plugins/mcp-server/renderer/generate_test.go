// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
	"tgp/plugins/mcp-server/renderer"
)

func TestRenderMCPServer(t *testing.T) {

	root := t.TempDir()
	outDir := filepath.Join(root, "mcp")
	contractsDir := filepath.Join(root, "contracts")
	dtoDir := filepath.Join(contractsDir, "dto")
	if err := os.MkdirAll(dtoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	goMod := "module example.com/app\n\ngo 1.26\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dtoDir, "dto.go"), []byte(`package dto
type EchoIn struct {
	// @tg mcp-header=Region
	Region string `+"`json:\"region\"`"+`
	Text   string `+"`json:\"text\"`"+`
}
type EchoOut struct {
	Text string `+"`json:\"text\"`"+`
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contractsDir, "weather.go"), []byte(`package contracts
import (
	"context"
	"example.com/app/contracts/dto"
	"example.com/app/mcp"
)
// @tg mcp-server
// @tg title=Weather
// @tg version=1.0.0
type WeatherMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=echo
	Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error)
	// @tg mcp=template
	// @tg mcp-uri=`+"`weather://{city}/current`"+`
	ReadCurrent(ctx context.Context, city string) (out dto.EchoOut, err error)
	// @tg mcp=prompt
	// @tg mcp-name=brief
	Brief(ctx context.Context, in dto.EchoIn) (out []dto.EchoOut, err error)
	// @tg mcp=complete
	// @tg mcp-ref=brief
	CompleteBrief(ctx context.Context, ref mcp.CompletionRef, argument mcp.CompleteArgument, completeCtx mcp.CompleteContext) (completion mcp.Completion, err error)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	inTypeID := "example.com/app/contracts/dto:EchoIn"
	outTypeID := "example.com/app/contracts/dto:EchoOut"
	project := &model.Project{
		ModulePath: "example.com/app",
		Types: map[string]*model.Type{
			inTypeID: {
				Kind: model.TypeKindStruct, TypeName: "EchoIn", ImportPkgPath: "example.com/app/contracts/dto",
				StructFields: []*model.StructField{
					{Name: "Region", TypeID: "string", Tags: map[string][]string{"json": {"region"}}, Annotations: tags.DocTags{model.TagMCPHeader: "Region"}},
					{Name: "Text", TypeID: "string", Tags: map[string][]string{"json": {"text"}}},
				},
			},
			outTypeID: {
				Kind: model.TypeKindStruct, TypeName: "EchoOut", ImportPkgPath: "example.com/app/contracts/dto",
				StructFields: []*model.StructField{
					{Name: "Text", TypeID: "string", Tags: map[string][]string{"json": {"text"}}},
				},
			},
		},
		Annotations: tags.DocTags{"title": "Weather", "version": "1.0.0"},
		Contracts: []*model.Contract{{
			Name: "WeatherMCP", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{model.TagServerMCP: "", "title": "Weather", "version": "1.0.0"},
			Methods: []*model.Method{
				{
					Name: "Echo", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "echo"},
					Args: []*model.Variable{
						{Name: "ctx", TypeID: "context:Context"},
						{Name: "in", TypeID: inTypeID},
					},
					Results: []*model.Variable{{Name: "out", TypeID: outTypeID}, {Name: "err", TypeID: "error"}},
				},
				{
					Name: "ReadCurrent", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTemplate, model.TagMCPURI: "weather://{city}/current"},
					Args: []*model.Variable{
						{Name: "ctx", TypeID: "context:Context"},
						{Name: "city", TypeID: "string"},
					},
					Results: []*model.Variable{{Name: "out", TypeID: outTypeID}, {Name: "err", TypeID: "error"}},
				},
				{
					Name: "Brief", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindPrompt, model.TagMCPName: "brief"},
					Args: []*model.Variable{
						{Name: "ctx", TypeID: "context:Context"},
						{Name: "in", TypeID: inTypeID},
					},
					Results: []*model.Variable{{Name: "out", TypeID: outTypeID, IsSlice: true}, {Name: "err", TypeID: "error"}},
				},
				{
					Name: "CompleteBrief", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindComplete, model.TagMCPRef: "brief"},
					Args: []*model.Variable{
						{Name: "ctx", TypeID: "context:Context"},
						{Name: "ref", TypeID: "example.com/app/mcp:CompletionRef"},
						{Name: "argument", TypeID: "example.com/app/mcp:CompleteArgument"},
						{Name: "completeCtx", TypeID: "example.com/app/mcp:CompleteContext"},
					},
					Results: []*model.Variable{
						{Name: "completion", TypeID: "example.com/app/mcp:Completion"},
						{Name: "err", TypeID: "error"},
					},
				},
			},
		}},
	}

	r := renderer.NewRenderer(project, outDir, "example.com/app", "mcp")
	if err := r.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, name := range []string{"server.go", "options.go", "interfaces.go", "catalog.go", "dispatch.go", "version.go", "engine.go", "http.go", "stdio.go"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
	optionsBody := readFile(t, filepath.Join(outDir, "options.go"))
	if strings.Contains(optionsBody, `"example.com/app/contracts"`) {
		t.Fatal("options.go must not import contracts package (import cycle)")
	}
	if !strings.Contains(optionsBody, "func WeatherMCP(impl weatherMCP)") {
		t.Fatalf("options.go must take local interface:\n%s", optionsBody)
	}
	if !strings.Contains(optionsBody, "engine.EnableTasks(store)") {
		t.Fatalf("WithTaskStore must enable the tasks extension via EnableTasks:\n%s", optionsBody)
	}
	if strings.Contains(optionsBody, "engine.tasks = store") {
		t.Fatal("WithTaskStore must not assign the store field directly: methods and capability stay unregistered")
	}
	interfacesBody := readFile(t, filepath.Join(outDir, "interfaces.go"))
	if !strings.Contains(interfacesBody, "type weatherMCP interface") {
		t.Fatalf("interfaces.go missing local weatherMCP:\n%s", interfacesBody)
	}
	if strings.Contains(interfacesBody, `"example.com/app/contracts"`) {
		t.Fatal("interfaces.go must not import contracts package")
	}
	for _, fragment := range []string{
		"CompleteBrief(ctx context.Context, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext) (completion Completion, err error)",
	} {
		if !strings.Contains(interfacesBody, fragment) {
			t.Fatalf("interfaces.go missing typed completion signature %q:\n%s", fragment, interfacesBody)
		}
	}
	body, err := os.ReadFile(filepath.Join(outDir, "server.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"func New", "Handler", "ServeStdio", "NotifyToolsChanged"} {
		if !strings.Contains(string(body), expected) {
			t.Fatalf("server.go missing %q", expected)
		}
	}
	catalog, err := os.ReadFile(filepath.Join(outDir, "catalog.go"))
	if err != nil {
		t.Fatal(err)
	}
	catalogBody := string(catalog)
	if !strings.Contains(catalogBody, `"echo"`) {
		t.Fatal("catalog missing echo tool")
	}
	if !strings.Contains(catalogBody, "x-mcp-header") && !strings.Contains(catalogBody, "Region") {
		t.Fatal("catalog missing mcp-header mapping")
	}
	if strings.Contains(catalogBody, "mustSchema") || strings.Contains(catalogBody, "json.Unmarshal") {
		t.Fatal("catalog must emit schema literals without mustSchema/json.Unmarshal")
	}
	if !strings.Contains(catalogBody, "JSONSchema{") {
		t.Fatal("catalog missing JSONSchema literals")
	}
	dispatch, err := os.ReadFile(filepath.Join(outDir, "dispatch.go"))
	if err != nil {
		t.Fatal(err)
	}
	dispatchBody := string(dispatch)
	if !strings.Contains(dispatchBody, "case \"echo\"") {
		t.Fatal("dispatch missing echo case")
	}
	if !strings.Contains(dispatchBody, "ToolResultFromValue") {
		t.Fatal("dispatch must use ToolResultFromValue for DTO/scalar tools")
	}
	if strings.Contains(dispatchBody, "ResolveCompletionRefKey") {
		t.Fatal("dispatch must not re-resolve completion ref key")
	}
	for _, fragment := range []string{
		`missing required argument: region`,
		`missing required argument: text`,
		"InvalidParams",
		"requiredArgs",
	} {
		if !strings.Contains(dispatchBody, fragment) {
			t.Fatalf("dispatch missing required-arg check %q:\n%s", fragment, dispatchBody)
		}
	}
	echoIdx := strings.Index(dispatchBody, `case "echo"`)
	regionIdx := strings.Index(dispatchBody, `missing required argument: region`)
	callIdx := strings.Index(dispatchBody, "server.services.weatherMCP.Echo")
	if echoIdx < 0 || regionIdx < 0 || callIdx < 0 || echoIdx >= regionIdx || regionIdx >= callIdx {
		t.Fatalf("required checks must run before service call in echo case")
	}
	for _, fragment := range []string{
		`refKey == "brief"`,
		`server.services.weatherMCP.CompleteBrief(ctx, ref, argument, completeCtx)`,
		"func (server *Server) complete(ctx context.Context, refKey string, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext, meta RequestMeta) (completion Completion, err error)",
	} {
		if !strings.Contains(dispatchBody, fragment) {
			t.Fatalf("dispatch missing completion routing %q:\n%s", fragment, dispatchBody)
		}
	}

	impl := `package mcp
import (
	"context"
	"example.com/app/contracts/dto"
)
type weather struct{}
func (weather) Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error) {
	return dto.EchoOut{Text: in.Region + ":" + in.Text}, nil
}
func (weather) ReadCurrent(ctx context.Context, city string) (out dto.EchoOut, err error) {
	return dto.EchoOut{Text: city}, nil
}
func (weather) Brief(ctx context.Context, in dto.EchoIn) (out []dto.EchoOut, err error) {
	return []dto.EchoOut{{Text: in.Text}}, nil
}
func (weather) CompleteBrief(ctx context.Context, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext) (completion Completion, err error) {
	completion.Values = []string{argument.Value}
	return
}
`
	if err = os.WriteFile(filepath.Join(outDir, "impl_test_support.go"), []byte(impl), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./mcp")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GO111MODULE=on")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile generated package: %v\n%s", err, out)
	}
}

func TestRenderDTOSliceWithTypeUsesFromValue(t *testing.T) {

	root := t.TempDir()
	outDir := filepath.Join(root, "mcp")
	channelID := "example.com/app/contracts/dto:Channel"
	project := &model.Project{
		ModulePath: "example.com/app",
		Types: map[string]*model.Type{
			channelID: {
				Kind: model.TypeKindStruct, TypeName: "Channel", ImportPkgPath: "example.com/app/contracts/dto",
				StructFields: []*model.StructField{
					{Name: "ID", TypeID: "string", Tags: map[string][]string{"json": {"id"}}},
					{Name: "Type", TypeID: "string", Tags: map[string][]string{"json": {"type"}}},
					{Name: "Name", TypeID: "string", Tags: map[string][]string{"json": {"name"}}},
				},
			},
		},
		Contracts: []*model.Contract{{
			Name: "BandMCP", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{model.TagServerMCP: "", "title": "Band", "version": "1.0.0"},
			Methods: []*model.Method{{
				Name: "ListChannels", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "list_channels"},
				Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
				Results: []*model.Variable{{Name: "channels", TypeID: channelID, IsSlice: true}, {Name: "err", TypeID: "error"}},
			}},
		}},
	}
	if err := renderer.NewRenderer(project, outDir, "example.com/app", "mcp").Render(); err != nil {
		t.Fatal(err)
	}
	dispatch := readFile(t, filepath.Join(outDir, "dispatch.go"))
	if !strings.Contains(dispatch, "ToolResultFromValue") {
		t.Fatal("DTO slice with json type field must use ToolResultFromValue")
	}
	if strings.Contains(dispatch, "ToolResultFromAny") {
		t.Fatal("DTO slice with json type field must not use ToolResultFromAny")
	}
}

func TestRenderContractsMayImportMCPTypes(t *testing.T) {

	root := t.TempDir()
	outDir := filepath.Join(root, "mcp")
	contractsDir := filepath.Join(root, "contracts")
	if err := os.MkdirAll(contractsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	completeRefID := "example.com/app/mcp:CompletionRef"
	completeArgID := "example.com/app/mcp:CompleteArgument"
	completeCtxID := "example.com/app/mcp:CompleteContext"
	completionID := "example.com/app/mcp:Completion"
	project := &model.Project{
		ModulePath: "example.com/app",
		Types: map[string]*model.Type{
			completeRefID: {Kind: model.TypeKindStruct, TypeName: "CompletionRef", ImportPkgPath: "example.com/app/mcp"},
			completeArgID: {Kind: model.TypeKindStruct, TypeName: "CompleteArgument", ImportPkgPath: "example.com/app/mcp"},
			completeCtxID: {Kind: model.TypeKindStruct, TypeName: "CompleteContext", ImportPkgPath: "example.com/app/mcp"},
			completionID:  {Kind: model.TypeKindStruct, TypeName: "Completion", ImportPkgPath: "example.com/app/mcp"},
		},
		Contracts: []*model.Contract{{
			Name: "BandMCP", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{model.TagServerMCP: "", "title": "Band", "version": "1.0.0"},
			Methods: []*model.Method{{
				Name:        "CompleteBrief",
				Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindComplete, model.TagMCPRef: "brief"},
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context:Context"},
					{Name: "ref", TypeID: completeRefID},
					{Name: "argument", TypeID: completeArgID},
					{Name: "completeCtx", TypeID: completeCtxID},
				},
				Results: []*model.Variable{
					{Name: "completion", TypeID: completionID},
					{Name: "err", TypeID: "error"},
				},
			}},
		}},
	}
	if err := renderer.NewRenderer(project, outDir, "example.com/app", "mcp").Render(); err != nil {
		t.Fatal(err)
	}
	interfacesBody := readFile(t, filepath.Join(outDir, "interfaces.go"))
	if strings.Contains(interfacesBody, "example.com/app/mcp.") || strings.Contains(interfacesBody, `"example.com/app/mcp"`) {
		t.Fatalf("local mcp types must be unqualified in interfaces.go:\n%s", interfacesBody)
	}
	if !strings.Contains(interfacesBody, "ref CompletionRef") || !strings.Contains(interfacesBody, "completion Completion") {
		t.Fatalf("expected local Completion* types:\n%s", interfacesBody)
	}
	if err := os.WriteFile(filepath.Join(contractsDir, "band.go"), []byte(`package contracts
import (
	"context"
	"example.com/app/mcp"
)
type BandMCP interface {
	CompleteBrief(ctx context.Context, ref mcp.CompletionRef, argument mcp.CompleteArgument, completeCtx mcp.CompleteContext) (completion mcp.Completion, err error)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "impl_test_support.go"), []byte(`package mcp
import "context"
type band struct{}
func (band) CompleteBrief(ctx context.Context, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext) (completion Completion, err error) {
	completion.Values = []string{"ok"}
	return
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GO111MODULE=on")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("contracts→mcp without cycle must compile: %v\n%s", err, out)
	}
}

func TestRenderTransportScopeAndPrivateCache(t *testing.T) {

	root := t.TempDir()
	outDir := filepath.Join(root, "mcp")
	project := &model.Project{
		ModulePath: "example.com/app",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{{
			Name: "HTTPOnly", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{
				model.TagServerMCP: "", model.TagMCPHTTP: "", model.TagMCPCacheScope: model.MCPCacheScopePrivate,
				"title": "HTTP", "version": "1.0.0",
			},
			Methods: []*model.Method{{
				Name: "Ping", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "ping"},
				Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
				Results: []*model.Variable{{Name: "err", TypeID: "error"}},
			}},
		}},
	}
	r := renderer.NewRenderer(project, outDir, "example.com/app", "mcp")
	if err := r.Render(); err != nil {
		t.Fatal(err)
	}
	server := readFile(t, filepath.Join(outDir, "server.go"))
	if !strings.Contains(server, "Handler") || strings.Contains(server, "ServeStdio") {
		t.Fatalf("http-only must emit Handler without ServeStdio:\n%s", server)
	}
	if !strings.Contains(server, `"private"`) {
		t.Fatalf("expected private cacheScope in server.go:\n%s", server)
	}

	stdioDir := filepath.Join(root, "stdio")
	stdioProject := &model.Project{
		ModulePath: "example.com/app",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{{
			Name: "StdioOnly", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{model.TagServerMCP: "", model.TagMCPStdio: "", "title": "Stdio", "version": "1.0.0"},
			Methods: []*model.Method{{
				Name: "Ping", Annotations: tags.DocTags{model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "ping"},
				Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
				Results: []*model.Variable{{Name: "err", TypeID: "error"}},
			}},
		}},
	}
	if err := renderer.NewRenderer(stdioProject, stdioDir, "example.com/app", "mcp").Render(); err != nil {
		t.Fatal(err)
	}
	stdioServer := readFile(t, filepath.Join(stdioDir, "server.go"))
	if strings.Contains(stdioServer, "func (server *Server) Handler") || !strings.Contains(stdioServer, "ServeStdio") {
		t.Fatalf("stdio-only must emit ServeStdio without Handler:\n%s", stdioServer)
	}
}

func TestRenderExtensions(t *testing.T) {

	root := t.TempDir()
	outDir := filepath.Join(root, "mcp")
	contractsDir := filepath.Join(root, "contracts")
	skillDir := filepath.Join(contractsDir, "skills", "ops")
	if err := os.MkdirAll(filepath.Join(skillDir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: ops\ndescription: Ops skill.\n---\n\n# Ops\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "notes.md"), []byte("# notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	project := &model.Project{
		ModulePath:   "example.com/app",
		ContractsDir: contractsDir,
		Types:        map[string]*model.Type{},
		Contracts: []*model.Contract{{
			Name: "ExtMCP", PkgPath: "example.com/app/contracts",
			Annotations: tags.DocTags{
				model.TagServerMCP: "", model.TagMCPExtSkills: "", model.TagMCPExtSkillsDir: "",
				model.TagMCPSkills: "skills/ops", model.TagMCPExtTasks: "", model.TagMCPExtUI: "",
				model.TagMCPExtOAuthCC: "", model.TagMCPResourceMetadata: "https://mcp.example.com",
				"title": "Ext", "version": "1.0.0",
			},
			Methods: []*model.Method{
				{
					Name: "Chart", Annotations: tags.DocTags{
						model.TagMCPKind: model.MCPKindTool, model.TagMCPName: "chart",
						model.TagMCPUI: "ui://chart/view", model.TagMCPTask: "",
					},
					Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
					Results: []*model.Variable{{Name: "err", TypeID: "error"}},
				},
				{
					Name: "View", Annotations: tags.DocTags{
						model.TagMCPKind: model.MCPKindResource, model.TagMCPURI: "ui://chart/view",
						model.TagMCPMime: "text/html;profile=mcp-app",
					},
					Args:    []*model.Variable{{Name: "ctx", TypeID: "context:Context"}},
					Results: []*model.Variable{{Name: "html", TypeID: "string"}, {Name: "err", TypeID: "error"}},
				},
			},
		}},
	}
	if err := renderer.NewRenderer(project, outDir, "example.com/app", "mcp").Render(); err != nil {
		t.Fatal(err)
	}
	server := readFile(t, filepath.Join(outDir, "server.go"))
	for _, needle := range []string{"EnableSkills", "EnableTasks", "EnableUI", "EnableOAuthClientCredentials", "SetProtectedResource", "buildSkillCatalog"} {
		if !strings.Contains(server, needle) {
			t.Fatalf("server.go missing %q:\n%s", needle, server)
		}
	}
	if _, err := os.Stat(filepath.Join(outDir, "skillsbundle.go")); err != nil {
		t.Fatal(err)
	}
	skills := readFile(t, filepath.Join(outDir, "skillsbundle.go"))
	if !strings.Contains(skills, "skill://ops/SKILL.md") {
		t.Fatalf("skillsbundle.go missing skill uri:\n%s", skills)
	}
	catalog := readFile(t, filepath.Join(outDir, "catalog.go"))
	if !strings.Contains(catalog, "ToolUIMeta") || !strings.Contains(catalog, "ui://chart/view") {
		t.Fatalf("catalog missing UI meta:\n%s", catalog)
	}
}

func readFile(t *testing.T, path string) (body string) {

	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
