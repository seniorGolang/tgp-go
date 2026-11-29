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

func http2CurlRender(t *testing.T) (source string) {

	t.Helper()
	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:        "Rpc",
				PkgPath:     "example/contracts",
				ID:          "Rpc",
				Annotations: tags.DocTags{model.TagServerJSONRPC: ""},
				Methods: []*model.Method{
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
	if err := renderer.RenderJSONRPCPackage(dir); err != nil {
		t.Fatalf("RenderJSONRPCPackage: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "jsonrpc", "http2curl.go"))
	if err != nil {
		t.Fatalf("read generated http2curl: %v", err)
	}
	return string(content)
}

func TestRenderHTTP2Curl_MasksSessionRefAndArrays(t *testing.T) {

	source := http2CurlRender(t)
	for _, pattern := range []string{`"session"`, `"ref"`} {
		if !strings.Contains(source, pattern) {
			t.Fatalf("sensitiveKeyPatterns must include %s:\n%s", pattern, source)
		}
	}
	if !strings.Contains(source, "value.([]any)") {
		t.Fatalf("maskSensitiveMap must recurse into array elements:\n%s", source)
	}
}

func TestRenderHTTP2Curl_NeverDropsCurlOnBody(t *testing.T) {

	source := http2CurlRender(t)
	if !strings.Contains(source, "func maskedBodyText(contentType string, body []byte) (text string)") {
		t.Fatalf("maskedBodyText must return text without error:\n%s", source)
	}
	if !strings.Contains(source, `"<body masked>"`) {
		t.Fatalf("unreadable JSON must degrade to placeholder, not drop curl:\n%s", source)
	}
	if strings.Contains(source, "masked body: %w") {
		t.Fatalf("maskedBodyText must not return errors:\n%s", source)
	}
	if strings.Contains(source, "bodyText, err := maskedBodyText") {
		t.Fatalf("ToCurl must not abort on masked body:\n%s", source)
	}
}

func TestRenderClient_MetricsAsAndDialerAndTLS(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:        "Rpc",
				PkgPath:     "example/contracts",
				ID:          "Rpc",
				Annotations: tags.DocTags{model.TagServerJSONRPC: "", model.TagMetrics: ""},
				Methods: []*model.Method{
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
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	clientSource, err := os.ReadFile(filepath.Join(dir, "client.go"))
	if err != nil {
		t.Fatalf("read client.go: %v", err)
	}
	source := string(clientSource)
	if !strings.Contains(source, "net.Dialer{") {
		t.Fatalf("defaultTransport must bound dial stage:\n%s", source)
	}
	if !strings.Contains(source, "http.DefaultTransport.(*http.Transport).Clone()") {
		t.Fatalf("applyTLS must clone shared default transport:\n%s", source)
	}
	httpSource, err := os.ReadFile(filepath.Join(dir, "http.go"))
	if err != nil {
		t.Fatalf("read http.go: %v", err)
	}
	if !strings.Contains(string(httpSource), "errors.As(err, &ec)") {
		t.Fatalf("recordHTTPMetrics must unwrap wrapped errors:\n%s", httpSource)
	}
	rpcSource, err := os.ReadFile(filepath.Join(dir, "rpc-client.go"))
	if err != nil {
		t.Fatalf("read rpc-client.go: %v", err)
	}
	if !strings.Contains(string(rpcSource), "errors.As(err, &ec)") {
		t.Fatalf("recordRPCMetrics must unwrap wrapped errors:\n%s", rpcSource)
	}
}
