// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func tscTestProject() (project *model.Project) {

	return &model.Project{
		ModulePath: "example",
		Version:    "1.0.0",
		Contracts: []*model.Contract{{
			Name:    "Rpc",
			PkgPath: "example/contracts",
			Annotations: tags.DocTags{
				model.TagServerJSONRPC: "",
				model.TagHTTPPrefix:    "api/v1",
			},
			Methods: []*model.Method{{
				Name: "Echo",
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context.Context"},
					{Name: "msg", TypeID: "string"},
				},
				Results: []*model.Variable{
					{Name: "out", TypeID: "string"},
				},
			}},
		}, {
			Name:    "Annotations",
			PkgPath: "example/contracts",
			Annotations: tags.DocTags{
				model.TagServerHTTP: "",
				model.TagHTTPPrefix: "api/v1",
			},
			Methods: []*model.Method{{
				Name: "HeaderRequired",
				Annotations: tags.DocTags{
					model.TagHTTPMethod: "GET",
					model.TagHTTPPath:   "/annotations/header-required",
					model.TagHTTPHeader: "token|X-Auth-Token|explicit",
				},
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context.Context"},
					{Name: "token", TypeID: "string"},
				},
				Results: []*model.Variable{
					{Name: "ok", TypeID: "bool"},
				},
			}, {
				Name: "QueryOptional",
				Annotations: tags.DocTags{
					model.TagHTTPMethod: "GET",
					model.TagHTTPPath:   "/annotations/query-optional",
					model.TagHTTPArg:    "filter|filter",
				},
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context.Context"},
					{Name: "filter", TypeID: "string", NumberOfPointers: 1},
				},
				Results: []*model.Variable{
					{Name: "value", TypeID: "string"},
				},
			}, {
				Name: "ResultHeader",
				Annotations: tags.DocTags{
					model.TagHTTPMethod: "GET",
					model.TagHTTPPath:   "/annotations/result-header",
					model.TagHTTPHeader: "correlationId|X-Correlation-Id",
				},
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context.Context"},
				},
				Results: []*model.Variable{
					{Name: "correlationId", TypeID: "string"},
				},
			}},
		},
			{
				Name:    "Live",
				PkgPath: "example/contracts",
				Annotations: tags.DocTags{
					model.TagServerWS:   "",
					model.TagServerSSE:  "",
					model.TagHTTPPrefix: "api/v1",
					model.TagWSPath:     "/ws/live",
				},
				Methods: []*model.Method{
					{
						Name: "Subscribe",
						Annotations: tags.DocTags{
							model.TagStream:  model.StreamModeServer,
							model.TagSSEPath: "/sse/live/subscribe",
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
						Name:        "Chat",
						Annotations: tags.DocTags{model.TagStream: model.StreamModeBidi},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "in", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 1},
						},
						Results: []*model.Variable{
							{Name: "out", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
}

// TestGenerateClient_streamAckWiring — ack-метод (non-chan результат)
// импортирует exchange-тип и передаёт expectsAck=true; метод без ack — false.
func TestGenerateClient_streamAckWiring(t *testing.T) {

	dir := t.TempDir()
	if err := GenerateClient(tscTestProject(), dir, Options{}); err != nil {
		t.Fatalf("GenerateClient: %v", err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "live.ts"))
	if err != nil {
		t.Fatalf("read live.ts: %v", err)
	}
	text := string(source)
	if !strings.Contains(text, "import {type ResponseLiveSubscribe}") {
		t.Fatalf("ack exchange type must be imported:\n%s", text)
	}
	if !strings.Contains(text, "streamWebSocket<string, ResponseLiveSubscribe>(") {
		t.Fatalf("ack method must type TAck from the exchange:\n%s", text)
	}
	if !strings.Contains(text, ", true)") {
		t.Fatalf("ack method must pass expectsAck=true:\n%s", text)
	}
	if !strings.Contains(text, ", false)") {
		t.Fatalf("no-ack method must pass expectsAck=false:\n%s", text)
	}
	if !strings.Contains(text, "streamWebSocket<string>(") {
		t.Fatalf("no-ack method must keep the void generator:\n%s", text)
	}
}

func runTscCheck(t *testing.T, dir string) {

	t.Helper()
	if _, err := exec.LookPath("npx"); err != nil {
		t.Skip("npx not available")
	}
	cmd := exec.Command("npx", "--yes", "-p", "typescript@5.4.5", "tsc", "--noEmit", "-p", "tsconfig.json")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tsc failed: %v\n%s", err, output)
	}
}

func TestGenerateClient_passesTypeScriptCheck_withClientIdentity(t *testing.T) {

	dir := t.TempDir()
	if err := GenerateClient(tscTestProject(), dir, Options{ClientIdentity: true}); err != nil {
		t.Fatalf("GenerateClient: %v", err)
	}
	runTscCheck(t, dir)
}

func TestGenerateClient_passesTypeScriptCheck_withoutClientIdentity(t *testing.T) {

	dir := t.TempDir()
	if err := GenerateClient(tscTestProject(), dir, Options{ClientIdentity: false}); err != nil {
		t.Fatalf("GenerateClient: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "identity.ts")); !os.IsNotExist(err) {
		t.Fatalf("identity.ts must not exist when client identity disabled")
	}
	runTscCheck(t, dir)
}

func TestGenerateClient_httpGetOmitsContentTypeWithoutBody(t *testing.T) {

	dir := t.TempDir()
	if err := GenerateClient(tscTestProject(), dir, Options{ClientIdentity: false}); err != nil {
		t.Fatalf("GenerateClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "annotations-http.ts"))
	if err != nil {
		t.Fatalf("read annotations-http.ts: %v", err)
	}
	source := string(content)

	headerRequiredIdx := strings.Index(source, "public async headerRequired")
	resultHeaderIdx := strings.Index(source, "public async resultHeader")
	if headerRequiredIdx < 0 || resultHeaderIdx < 0 {
		t.Fatalf("expected headerRequired and resultHeader methods")
	}
	headerRequiredBlock := source[headerRequiredIdx:resultHeaderIdx]
	if strings.Contains(headerRequiredBlock, `"Content-Type"`) {
		t.Fatalf("GET without body must not set Content-Type, got:\n%s", headerRequiredBlock)
	}
	if !strings.Contains(headerRequiredBlock, `"Accept"`) {
		t.Fatalf("GET must still set Accept")
	}
}

func TestGenerateClient_resultHeaderBodyModeReadsJSONAndHeader(t *testing.T) {

	dir := t.TempDir()
	if err := GenerateClient(tscTestProject(), dir, Options{ClientIdentity: false}); err != nil {
		t.Fatalf("GenerateClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "annotations-http.ts"))
	if err != nil {
		t.Fatalf("read annotations-http.ts: %v", err)
	}
	source := string(content)
	resultHeaderIdx := strings.Index(source, "public async resultHeader")
	if resultHeaderIdx < 0 {
		t.Fatal("expected resultHeader method")
	}
	block := source[resultHeaderIdx:]
	if !strings.Contains(block, ".json()") {
		t.Fatalf("body-mode resultHeader must parse JSON body:\n%s", block)
	}
	if !strings.Contains(block, "X-Correlation-Id") {
		t.Fatalf("body-mode resultHeader must read X-Correlation-Id header:\n%s", block)
	}
	if strings.Contains(block, `!== ""`) || strings.Contains(block, `!= null &&`) {
		t.Fatalf("header must always override body (including empty), got guard:\n%s", block)
	}
	bodyAssign := strings.Index(block, "mergedResult.correlationId = _responseData_")
	headerAssign := strings.Index(block, `parseFormValue(_response_.headers.get("X-Correlation-Id")`)
	if bodyAssign < 0 || headerAssign < 0 || bodyAssign > headerAssign {
		t.Fatalf("expected body assign then unconditional header assign:\n%s", block)
	}
}
