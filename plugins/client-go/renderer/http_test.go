// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestRenderHTTP_GeneratesSharedHelpersOnce(t *testing.T) {

	project := httpClientTestProject()
	dir := filepath.Join(t.TempDir(), "client")

	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "http.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)

	for _, fn := range []string{
		"func (cli *Client) applyHeadersFromCtx(",
		"func (cli *Client) doRoundTrip(",
		"func (cli *Client) recordHTTPMetrics(",
	} {
		if strings.Count(source, fn) != 1 {
			t.Fatalf("expected exactly one %q, got %d in:\n%s", fn, strings.Count(source, fn), source)
		}
	}
	if !strings.Contains(source, "serviceLabel string") {
		t.Fatalf("recordHTTPMetrics must accept serviceLabel parameter:\n%s", source)
	}
}

func TestRenderServiceClient_DoesNotDuplicateHTTPHelpers(t *testing.T) {

	project := httpClientTestProject()
	dir := filepath.Join(t.TempDir(), "client")

	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}

	contract := project.Contracts[0]
	if err := renderer.RenderServiceClient(contract); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "modes-client.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)

	for _, fn := range []string{
		"applyHeadersFromCtx",
		"doRoundTrip",
		"recordHTTPMetrics",
	} {
		if strings.Contains(source, "func (cli *ClientModes) "+fn) {
			t.Fatalf("must not generate per-contract helper %s in service client:\n%s", fn, source)
		}
	}
	if !strings.Contains(source, "cli.doRoundTrip(") {
		t.Fatalf("HTTP method must call shared doRoundTrip:\n%s", source)
	}
	if !strings.Contains(source, `cli.recordHTTPMetrics("modes",`) {
		t.Fatalf("HTTP method must call shared recordHTTPMetrics with service label:\n%s", source)
	}
}

func TestRenderHTTP_SkippedWithoutHTTPContracts(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Rpc",
				PkgPath: "example/contracts",
				ID:      "Rpc",
				Annotations: tags.DocTags{
					model.TagServerJSONRPC: "",
				},
				Methods: []*model.Method{
					{
						Name: "Ping",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
						},
						Results: []*model.Variable{
							{Name: "message", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")

	renderer := NewClientRenderer(project, dir, "example", "client")
	if renderer.HasHTTP() {
		t.Fatal("project without HTTP contracts must not require HTTP helpers")
	}
}

func TestRenderServiceClient_ResultHeaderBodyModeDecodesAndReadsHeader(t *testing.T) {

	project := annotationsResultHeaderProject("correlationId|X-Correlation-Id")
	source := renderAnnotationsClientSource(t, project)
	if !strings.Contains(source, "Decode(&_response_)") && !strings.Contains(source, "Decode(&_response_") {
		t.Fatalf("body-mode ResultHeader must decode JSON body:\n%s", source)
	}
	if !strings.Contains(source, `Header.Get("X-Correlation-Id")`) {
		t.Fatalf("body-mode ResultHeader must also read response header:\n%s", source)
	}
	if !strings.Contains(source, "CorrelationId") {
		t.Fatalf("body-mode exchange must keep CorrelationId field:\n%s", source)
	}
}

func TestRenderServiceClient_ResultHeaderExplicitSkipsBodyDecode(t *testing.T) {

	project := annotationsResultHeaderProject("correlationId|X-Correlation-Id|explicit")
	source := renderAnnotationsClientSource(t, project)
	if strings.Contains(source, "Decode(&_response_)") || strings.Contains(source, "Decode(&_response_") {
		t.Fatalf("explicit ResultHeader must skip body decode:\n%s", source)
	}
	if !strings.Contains(source, `Header.Get("X-Correlation-Id")`) {
		t.Fatalf("explicit ResultHeader must read response header:\n%s", source)
	}
}

func TestRenderServiceClient_EmptyResultsSkipsBodyDecode(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Http",
				PkgPath: "example/contracts",
				ID:      "Http",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					model.TagHTTPPrefix: "api/v1",
				},
				Methods: []*model.Method{
					{
						Name: "Delete",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "id", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "DELETE",
							model.TagHTTPPath:   "/item/:id",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "http-client.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if strings.Contains(source, "Decode(&_response_)") || strings.Contains(source, "Decode(&_response_") {
		t.Fatalf("Delete with no body results must skip decode:\n%s", source)
	}
	if strings.Contains(source, "path.Join") {
		t.Fatalf("path.Join must not touch parameter values (Clean enables route traversal):\n%s", source)
	}
	if !strings.Contains(source, `routePath := "/" + strings.Join([]string{`) {
		t.Fatalf("HTTP path must build declared route from literal segments:\n%s", source)
	}
	if !strings.Contains(source, `url.PathEscape(`) {
		t.Fatalf("path parameters must be escaped for RawPath:\n%s", source)
	}
	if !strings.Contains(source, `baseURL.Path = joinEndpointPath(baseURL.Path, routePath)`) {
		t.Fatalf("HTTP client must join endpoint path with declared route:\n%s", source)
	}
	if !strings.Contains(source, `baseURL.RawPath = joinEndpointPath(baseURL.RawPath, escapedPath)`) {
		t.Fatalf("HTTP client must carry escaped segments in RawPath (no double encoding):\n%s", source)
	}
	if !strings.Contains(source, `baseURL.RawQuery = ""`) {
		t.Fatalf("HTTP client must clear endpoint query before request query:\n%s", source)
	}
}

func TestRenderServiceClient_QuerySliceUsesCSVJoin(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Animals",
				PkgPath: "example/contracts",
				ID:      "Animals",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					model.TagHTTPPrefix: "api/v1",
				},
				Methods: []*model.Method{
					{
						Name: "All",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "animalID", TypeID: "int64", IsSlice: true},
						},
						Results: []*model.Variable{
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/animals",
							model.TagHTTPArg:    "animalID|animalId",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "animals-client.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, `strings.Join(_parts, ",")`) {
		t.Fatalf("query slice must CSV-join elements:\n%s", source)
	}
	if strings.Contains(source, "fmt.Sprint(animalID)") {
		t.Fatalf("must not Sprint whole slice into query:\n%s", source)
	}
}

func TestRenderServiceClient_QueryOptionalPointerScalars(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Team",
				PkgPath: "example/contracts",
				ID:      "Team",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					model.TagHTTPPrefix: "api/v1",
				},
				Methods: []*model.Method{
					{
						Name: "GetGroup",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "groupID", TypeID: "uint64", NumberOfPointers: 1},
							{Name: "managerID", TypeID: "uint64", NumberOfPointers: 1},
						},
						Results: []*model.Variable{
							{Name: "groups", TypeID: "int64", IsSlice: true},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/group",
							model.TagHTTPArg:    "groupID|group_id,managerID|manager_id",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "team-client.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if strings.Contains(source, "*fmt.Sprint(") {
		t.Fatalf("must not dereference fmt.Sprint result:\n%s", source)
	}
	if !strings.Contains(source, "fmt.Sprint(*groupID)") || !strings.Contains(source, "fmt.Sprint(*managerID)") {
		t.Fatalf("optional pointer scalars must be dereferenced inside Sprint:\n%s", source)
	}
}

func TestRenderServiceClient_QueryStringSliceUsesJoin(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Animals",
				PkgPath: "example/contracts",
				ID:      "Animals",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					model.TagHTTPPrefix: "api/v1",
				},
				Methods: []*model.Method{
					{
						Name: "ByTags",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "tags", TypeID: "string", IsSlice: true},
						},
						Results: []*model.Variable{
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/by-tags",
							model.TagHTTPArg:    "tags|tags",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "animals-client.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, `strings.Join(tags, ",")`) {
		t.Fatalf("string slice query must use strings.Join(tags, \",\"):\n%s", source)
	}
}

func annotationsResultHeaderProject(headerAnnotation string) (project *model.Project) {

	return &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Annotations",
				PkgPath: "example/contracts",
				ID:      "Annotations",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					model.TagHTTPPrefix: "api/v1",
				},
				Methods: []*model.Method{
					{
						Name: "ResultHeader",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
						},
						Results: []*model.Variable{
							{Name: "correlationId", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/annotations/result-header",
							model.TagHTTPHeader: headerAnnotation,
						},
					},
				},
			},
		},
	}
}

func renderAnnotationsClientSource(t *testing.T, project *model.Project) (source string) {

	t.Helper()
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "annotations-client.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	return string(content)
}

func httpClientTestProject() (project *model.Project) {

	project = &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Modes",
				PkgPath: "example/contracts",
				ID:      "Modes",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					TagMetrics:          "",
				},
				Methods: []*model.Method{
					{
						Name: "BodyHeader",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "token", TypeID: "string"},
							{Name: "body", TypeID: "example/contracts/dto:Item"},
						},
						Results: []*model.Variable{
							{Name: "ok", TypeID: "bool"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "POST",
							model.TagHTTPPath:   "/modes/body-header",
						},
					},
				},
			},
		},
	}
	return project
}
