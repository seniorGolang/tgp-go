// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestSkillsExtension(t *testing.T) {

	skillMD := "---\nname: code-review\ndescription: Review code.\n---\n\n# Review\n"
	checklist := "# Checklist\n"
	catalog := runtime.NewSkillCatalog()
	files := map[string][]byte{
		"skill://code-review/SKILL.md":                []byte(skillMD),
		"skill://code-review/references/checklist.md": []byte(checklist),
	}
	mimes := map[string]string{
		"skill://code-review/SKILL.md":                "text/markdown",
		"skill://code-review/references/checklist.md": "text/markdown",
	}
	if err := catalog.Add("skill://code-review/SKILL.md", map[string]any{
		"name":        "code-review",
		"description": "Review code.",
	}, files, mimes, false); err != nil {
		t.Fatal(err)
	}

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnableSkills(catalog, true)
	server.EnsureCapabilities(false)
	// Сырой нулевой TTLMs не должен попадать в ответы: клиент видит
	// эффективный TTL сессий (60000), а не omitempty-нуль.
	server.TTLMs = 0

	discover := postMCP(t, server, "server/discover", discoverBody(), map[string]string{"Mcp-Method": "server/discover"})
	if !strings.Contains(discover, `"io.modelcontextprotocol/skills"`) {
		t.Fatalf("discover missing skills extension: %s", discover)
	}
	if !strings.Contains(discover, `"directoryRead":true`) {
		t.Fatalf("discover missing directoryRead: %s", discover)
	}

	listBody := metaRPC(2, "skills/list", map[string]any{})
	list := postMCP(t, server, "skills/list", listBody, map[string]string{"Mcp-Method": "skills/list"})
	if !strings.Contains(list, `"skill://code-review/SKILL.md"`) {
		t.Fatalf("list=%s", list)
	}
	if !strings.Contains(list, `"ttlMs":60000`) {
		t.Fatalf("list must report effective ttl, got %s", list)
	}
	sum := sha256.Sum256([]byte(skillMD))
	wantDigest := "sha256:" + hex.EncodeToString(sum[:])
	if !strings.Contains(list, wantDigest) {
		t.Fatalf("missing digest %s in %s", wantDigest, list)
	}

	getBody := metaRPC(3, "skills/get", map[string]any{"uri": "skill://code-review/SKILL.md"})
	get := postMCP(t, server, "skills/get", getBody, map[string]string{"Mcp-Method": "skills/get"})
	if !strings.Contains(get, `"code-review"`) {
		t.Fatalf("get=%s", get)
	}
	if !strings.Contains(get, `"ttlMs":60000`) {
		t.Fatalf("get must report effective ttl, got %s", get)
	}

	readBody := metaRPC(4, "resources/read", map[string]any{"uri": "skill://code-review/SKILL.md"})
	read := postMCP(t, server, "resources/read", readBody, map[string]string{
		"Mcp-Method": "resources/read",
		"Mcp-Name":   "skill://code-review/SKILL.md",
	})
	if !strings.Contains(read, "Review") {
		t.Fatalf("read=%s", read)
	}

	dirBody := metaRPC(5, "resources/directory/read", map[string]any{"uri": "skill://code-review/references"})
	dir := postMCP(t, server, "resources/directory/read", dirBody, map[string]string{"Mcp-Method": "resources/directory/read"})
	if !strings.Contains(dir, "checklist.md") {
		t.Fatalf("dir=%s", dir)
	}

	unknown := metaRPC(6, "skills/get", map[string]any{"uri": "skill://missing/SKILL.md"})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(unknown))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "skills/get")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest && !strings.Contains(rec.Body.String(), `"-32602"`) {
		t.Fatalf("expected invalid params, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestTasksExtension(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnableTasks(nil)
	server.Tools = []runtime.Tool{{Name: "long", InputSchema: runtime.JSONSchema{Type: "object"}}}
	server.CallTool = func(ctx context.Context, _name string, _arguments json.RawMessage, _meta runtime.RequestMeta) (result runtime.CallToolResult, err error) {
		task, err := runtime.NewWorkingTask(nil, 500)
		if err != nil {
			return result, err
		}
		return server.StartTask(ctx, task)
	}
	server.EnsureCapabilities(false)

	noExt := metaRPC(1, "tools/call", map[string]any{"name": "long", "arguments": map[string]any{}})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(noExt))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "tools/call")
	req.Header.Set("Mcp-Name", "long")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"io.modelcontextprotocol/tasks"`) {
		t.Fatalf("expected missing tasks extension: %d %s", rec.Code, rec.Body.String())
	}

	withExt := []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"long","arguments":{},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/tasks":{}}}}}}`)
	body := postMCP(t, server, "tools/call", withExt, map[string]string{"Mcp-Method": "tools/call", "Mcp-Name": "long"})
	if !strings.Contains(body, `"resultType":"task"`) || !strings.Contains(body, `"taskId"`) {
		t.Fatalf("body=%s", body)
	}
	var envelope struct {
		Result struct {
			TaskID string `json:"taskId"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatal(err)
	}
	getBody := []byte(`{"jsonrpc":"2.0","id":3,"method":"tasks/get","params":{"taskId":"` + envelope.Result.TaskID + `","_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/tasks":{}}}}}}`)
	got := postMCP(t, server, "tasks/get", getBody, map[string]string{"Mcp-Method": "tasks/get"})
	if !strings.Contains(got, `"working"`) {
		t.Fatalf("get=%s", got)
	}
}

func TestUIAndAuthAdvertise(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnableUI()
	server.EnableOAuthClientCredentials()
	server.EnableEnterpriseAuth()
	server.SetProtectedResource(runtime.ProtectedResource{
		Resource:               "https://mcp.example.com",
		AuthorizationServers:   []string{"https://auth.example.com"},
		BearerMethodsSupported: []string{"header"},
	})
	server.Tools = []runtime.Tool{{
		Name:        "chart",
		InputSchema: runtime.JSONSchema{Type: "object"},
		Meta:        runtime.ToolUIMeta("ui://chart/view", []string{"model", "app"}),
	}}
	server.EnsureCapabilities(false)

	discover := postMCP(t, server, "server/discover", discoverBody(), map[string]string{"Mcp-Method": "server/discover"})
	for _, id := range []string{runtime.ExtUI, runtime.ExtOAuthCC, runtime.ExtEnterpriseAuth} {
		if !strings.Contains(discover, id) {
			t.Fatalf("missing %s in %s", id, discover)
		}
	}
	list := postMCP(t, server, "tools/list", metaRPC(2, "tools/list", map[string]any{}), map[string]string{"Mcp-Method": "tools/list"})
	if !strings.Contains(list, `"resourceUri":"ui://chart/view"`) {
		t.Fatalf("tools/list=%s", list)
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "https://auth.example.com") {
		t.Fatalf("prm %d %s", rec.Code, rec.Body.String())
	}
}

func postMCP(t *testing.T, server *runtime.Engine, method string, body []byte, headers map[string]string) (response string) {

	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status=%d body=%s", method, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func metaRPC(id int, method string, params map[string]any) []byte {

	if params == nil {
		params = map[string]any{}
	}
	params["_meta"] = map[string]any{
		"io.modelcontextprotocol/protocolVersion":    "2026-07-28",
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
	}
	raw, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		panic(err)
	}
	return raw
}
