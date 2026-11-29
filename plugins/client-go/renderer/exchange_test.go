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

func TestRenderExchange_SkipsEmptyHTTPResponse(t *testing.T) {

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
							model.TagHTTPPath:   "/item/{id}",
						},
					},
					{
						Name: "Get",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "id", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "value", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/item/{id}/value",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "http-exchange.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if strings.Contains(source, "type responseHttpDelete ") || strings.Contains(source, "Formal exchange type") {
		t.Fatalf("empty HTTP response must not be generated:\n%s", source)
	}
	if !strings.Contains(source, "type responseHttpGet struct") {
		t.Fatalf("non-empty HTTP response must be generated:\n%s", source)
	}
	if strings.Contains(source, `xml:"`) {
		t.Fatalf("JSON HTTP exchange must not emit xml tags:\n%s", source)
	}
}

func TestRenderExchange_XMLTagsOnlyForXMLContentType(t *testing.T) {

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
						Name: "XmlEcho",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "payload", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "out", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod:          "POST",
							model.TagHTTPPath:            "/xml/echo",
							model.TagRequestContentType:  "application/xml",
							model.TagResponseContentType: "application/xml",
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "http-exchange.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, `xml:"payload"`) || !strings.Contains(source, `xml:"out"`) {
		t.Fatalf("XML method must emit xml tags:\n%s", source)
	}
}

func TestRenderExchange_KeepsEmptyJSONRPCResponse(t *testing.T) {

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
						Name: "Do",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
						},
						Results: []*model.Variable{
							{Name: "err", TypeID: "error"},
						},
					},
					{
						Name: "Echo",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "msg", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "out", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "rpc-exchange.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "type responseRpcDo struct{}") {
		t.Fatalf("JSON-RPC empty response must be generated for Unmarshal:\n%s", source)
	}
	if !strings.Contains(source, "type responseRpcEcho struct") {
		t.Fatalf("JSON-RPC non-empty response must be generated:\n%s", source)
	}
}

func TestRenderExchange_StreamResponseOnlyForClientMode(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				ID:      "Live",
				Annotations: tags.DocTags{
					model.TagServerWS: "",
					model.TagWSPath:   "/ws/live",
				},
				Methods: []*model.Method{
					{
						Name: "Subscribe",
						Annotations: tags.DocTags{
							model.TagStream: model.StreamModeServer,
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "symbol", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "ticks", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "count", TypeID: "int"},
							{Name: "err", TypeID: "error"},
						},
					},
					{
						Name: "Ingest",
						Annotations: tags.DocTags{
							model.TagStream: model.StreamModeClient,
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "batchID", TypeID: "string"},
							{Name: "samples", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
						},
						Results: []*model.Variable{
							{Name: "accepted", TypeID: "int"},
							{Name: "rejected", TypeID: "int"},
							{Name: "err", TypeID: "error"},
						},
					},
					{
						Name: "Chat",
						Annotations: tags.DocTags{
							model.TagStream: model.StreamModeBidi,
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "room", TypeID: "string"},
							{Name: "in", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
						},
						Results: []*model.Variable{
							{Name: "out", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 1},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-exchange.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "type responseLiveSubscribe struct") {
		t.Fatalf("server-stream response must be generated for ack:\n%s", source)
	}
	if strings.Contains(source, "type responseLiveChat ") {
		t.Fatalf("bidi-stream without non-chan results must not generate response:\n%s", source)
	}
	if !strings.Contains(source, "type responseLiveIngest struct") {
		t.Fatalf("client-stream response must be generated for final Unmarshal:\n%s", source)
	}
	if !strings.Contains(source, "type requestLiveSubscribe struct") {
		t.Fatalf("stream request types must still be generated:\n%s", source)
	}
}

func TestRenderHTTP_ErrorPathClosesBodyWithBlankAssign(t *testing.T) {

	project := httpClientTestProject()
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "http.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if strings.Contains(source, "\thttpResp.Body.Close()\n") {
		t.Fatalf("Body.Close must use blank assign:\n%s", source)
	}
	if !strings.Contains(source, "_ = httpResp.Body.Close()") {
		t.Fatalf("expected blank-assigned Body.Close:\n%s", source)
	}
}

func TestRenderHTTP_MultipartResponseBuffersIndependentParts(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{{
			Name:    "Files",
			PkgPath: "example/contracts",
			Annotations: tags.DocTags{
				model.TagServerHTTP: "",
			},
			Methods: []*model.Method{{
				Name: "Download",
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context:Context"},
				},
				Results: []*model.Variable{
					{Name: "first", TypeID: TypeIDIOReadCloser},
					{Name: "second", TypeID: TypeIDIOReadCloser},
					{Name: "err", TypeID: "error"},
				},
				Annotations: tags.DocTags{
					model.TagHTTPMethod: "GET",
					model.TagHTTPPath:   "/files",
				},
			}},
		}},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	source := mustRead(t, filepath.Join(dir, "files-client.go"))
	for _, fragment := range []string{
		"type sharedMultipartCloser struct",
		"pipes := map[string]*io.PipeWriter",
		"mr.NextPart()",
		"io.Copy(pipeWriter, part)",
		"CloseWithError(pumpErr)",
		"s.once.Do",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("multipart response missing %q:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "type streamingPartReader struct") {
		t.Fatalf("multipart response must not expose competing lazy readers:\n%s", source)
	}
}

func TestRenderExchange_ExternalSliceElement(t *testing.T) {

	const (
		modulePath = "example"
		uuidID     = "github.com/google/uuid:UUID"
		grantID    = modulePath + "/contracts:Grant"
	)

	project := &model.Project{
		ModulePath: modulePath,
		Types: map[string]*model.Type{
			uuidID: {
				Kind:          model.TypeKindArray,
				TypeName:      "UUID",
				ImportPkgPath: "github.com/google/uuid",
				PkgName:       "uuid",
			},
			grantID: {
				Kind:          model.TypeKindStruct,
				TypeName:      "Grant",
				ImportPkgPath: modulePath + "/contracts",
				PkgName:       "contracts",
			},
		},
		Contracts: []*model.Contract{
			{
				Name:    "Grant",
				PkgPath: modulePath + "/contracts",
				ID:      "Grant",
				Annotations: tags.DocTags{
					model.TagServerJSONRPC: "",
				},
				Methods: []*model.Method{
					{
						Name: "GetGrantsByOwners",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "ownerIDs", TypeID: uuidID, IsSlice: true},
							{Name: "ptrIDs", TypeID: uuidID, IsSlice: true, ElementPointers: 1},
							{Name: "grid", TypeID: uuidID, ArrayLen: 2},
							{Name: "grants", TypeID: grantID, IsSlice: true},
							{Name: "moments", TypeID: "time:Time", IsSlice: true},
							{Name: "index", MapKey: &model.TypeRef{TypeID: "string"}, MapValue: &model.TypeRef{TypeID: uuidID, IsSlice: true}},
							{Name: "labels", TypeID: "string", IsSlice: true},
							{Name: "payloads", IsSlice: true},
						},
						Results: []*model.Variable{
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}

	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, modulePath, "client")
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	source := strings.Join(strings.Fields(mustRead(t, filepath.Join(dir, "grant-exchange.go"))), " ")

	for _, fragment := range []string{
		"OwnerIDs []uuid.UUID",
		"PtrIDs []*uuid.UUID",
		"Grid [2]uuid.UUID",
		"Grants []dto.Grant",
		"Moments []time.Time",
		"Index map[string][]uuid.UUID",
		"Labels []string",
		"Payloads []any",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("exchange missing %q:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "OwnerIDs uuid.UUID") {
		t.Fatalf("slice must not collapse to element type:\n%s", source)
	}
}
