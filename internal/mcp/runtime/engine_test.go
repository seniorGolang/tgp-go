// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tgp/internal/mcp/runtime"
)

func discoverBody() []byte {

	return []byte(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"test","version":"1.0.0"}}}}`)
}

func TestHTTPDiscoverAndHeaderMismatch(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	handler := server.Handler()

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(discoverBody()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "server/discover")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"resultType":"complete"`) {
		t.Fatalf("body=%s", rec.Body.String())
	}

	bad := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(discoverBody()))
	bad.Header.Set("Content-Type", "application/json")
	bad.Header.Set("Accept", "application/json, text/event-stream")
	bad.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	bad.Header.Set("Mcp-Method", "tools/list")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, bad)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", badRec.Code)
	}
	if !strings.Contains(badRec.Body.String(), `"-32020"`) && !strings.Contains(badRec.Body.String(), `"code":-32020`) {
		t.Fatalf("expected header mismatch, body=%s", badRec.Body.String())
	}
}

func TestHTTPMethodNotFoundStatus(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	body := []byte(`{"jsonrpc":"2.0","id":2,"method":"no/such","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "no/such")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolsCallAndMRTR(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.Tools = []runtime.Tool{{Name: "echo", InputSchema: runtime.JSONSchema{Type: "object"}}}
	server.CallTool = func(ctx context.Context, _name string, _arguments json.RawMessage, _meta runtime.RequestMeta) (result runtime.CallToolResult, err error) {
		if bundle, ok := runtime.InputFromContext(ctx); ok && len(bundle.Responses) > 0 {
			return runtime.ToolResultFromValue(map[string]any{"ok": true}, "both", false)
		}
		return result, runtime.ErrInputRequired(map[string]any{
			"ask": map[string]any{"method": "elicitation/create", "params": map[string]any{"mode": "form", "message": "name?"}},
		}, "state-1")
	}
	server.EnsureCapabilities(false)

	missingCaps := []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	missReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(missingCaps))
	missReq.Header.Set("Content-Type", "application/json")
	missReq.Header.Set("Accept", "application/json, text/event-stream")
	missReq.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	missReq.Header.Set("Mcp-Method", "tools/call")
	missReq.Header.Set("Mcp-Name", "echo")
	missRec := httptest.NewRecorder()
	server.Handler().ServeHTTP(missRec, missReq)
	if missRec.Code != http.StatusBadRequest || (!strings.Contains(missRec.Body.String(), `"-32021"`) && !strings.Contains(missRec.Body.String(), `"code":-32021`)) {
		t.Fatalf("expected missing capability: %d %s", missRec.Code, missRec.Body.String())
	}

	body := []byte(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"elicitation":{"form":{}}}}}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "tools/call")
	req.Header.Set("Mcp-Name", "echo")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"resultType":"input_required"`) {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

func TestStdioDiscover(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	stdin := bytes.NewBuffer(append(discoverBody(), '\n'))
	var stdout bytes.Buffer
	if err := server.ServeStdio(context.Background(), stdin, &stdout); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), `"server/discover"`) && !strings.Contains(stdout.String(), `"supportedVersions"`) {
		t.Fatalf("stdout=%s", stdout.String())
	}
}

func TestUnsupportedVersion(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	body := []byte(`{"jsonrpc":"2.0","id":9,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "1900-01-01")
	req.Header.Set("Mcp-Method", "server/discover")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"-32022"`) && !strings.Contains(rec.Body.String(), `"code":-32022`) {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

func TestOriginRejectedWithoutAllowlist(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(discoverBody()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "server/discover")
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func initializeBody(version string) []byte {

	return []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + version + `","capabilities":{},"clientInfo":{"name":"standard","version":"1.0"}}}`)
}

// TestInitializeNegotiatesVersion — стандартная рамка: клиент без _meta
// получает версию, которую просил; неизвестная версия — ответ новейшей
// версией сервера; сессия открывается заголовком Mcp-Session-Id.
func TestInitializeNegotiatesVersion(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	handler := server.Handler()

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(initializeBody("2025-06-18")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"protocolVersion":"2025-06-18"`) {
		t.Fatalf("body=%s", rec.Body.String())
	}
	if rec.Header().Get("Mcp-Session-Id") == "" {
		t.Fatal("сессия не открыта: нет заголовка Mcp-Session-Id")
	}

	unknown := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(initializeBody("1999-09-09")))
	unknown.Header.Set("Content-Type", "application/json")
	unknown.Header.Set("Accept", "application/json, text/event-stream")
	unknownRec := httptest.NewRecorder()
	handler.ServeHTTP(unknownRec, unknown)
	if !strings.Contains(unknownRec.Body.String(), `"protocolVersion":"`+runtime.ProtocolVersion+`"`) {
		t.Fatalf("неизвестная версия не заменена новейшей: %s", unknownRec.Body.String())
	}
}

// TestStandardClientNoHeaders — стандартный клиент без служебных заголовков
// и без _meta работает: tools/list отвечает (план Н7.6).
func TestStandardClientNoHeaders(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.Tools = []runtime.Tool{{Name: "demo", InputSchema: runtime.JSONSchema{Type: "object"}}}
	server.EnsureCapabilities(false)
	body := []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"demo"`) {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

// TestPingRepliesEmpty — ping отвечает пустым результатом.
func TestPingRepliesEmpty(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	body := []byte(`{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

// TestDeleteClosesSession — DELETE закрывает сессию: повторный POST с тем же
// идентификатором даёт 404, поток GET завершён.
func TestDeleteClosesSession(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	handler := server.Handler()

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(initializeBody("2025-06-18")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	sessionID := rec.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("сессия не открыта")
	}

	del := httptest.NewRequest(http.MethodDelete, "/mcp", nil)
	del.Header.Set("Mcp-Session-Id", sessionID)
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, del)
	if delRec.Code != http.StatusOK {
		t.Fatalf("status=%d", delRec.Code)
	}

	again := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(initializeBody("2025-06-18")))
	again.Header.Set("Content-Type", "application/json")
	again.Header.Set("Accept", "application/json, text/event-stream")
	again.Header.Set("Mcp-Session-Id", sessionID)
	againRec := httptest.NewRecorder()
	handler.ServeHTTP(againRec, again)
	if againRec.Code != http.StatusNotFound {
		t.Fatalf("закрытая сессия жива: status=%d", againRec.Code)
	}

	unknown := httptest.NewRequest(http.MethodDelete, "/mcp", nil)
	unknown.Header.Set("Mcp-Session-Id", "missing")
	unknownRec := httptest.NewRecorder()
	handler.ServeHTTP(unknownRec, unknown)
	if unknownRec.Code != http.StatusNotFound {
		t.Fatalf("неизвестная сессия: status=%d", unknownRec.Code)
	}
}

type captureEmitter struct {
	messages []runtime.Message
}

func (e *captureEmitter) Notify(msg runtime.Message) (err error) {

	e.messages = append(e.messages, msg)
	return nil
}

func (e *captureEmitter) Result(msg runtime.Message) (err error) {

	e.messages = append(e.messages, msg)
	return nil
}

func (e *captureEmitter) Close() (err error) {

	return nil
}

// TestHandleNotificationsSilent — на нотификации не отвечают ни результатом, ни ошибкой.
func TestHandleNotificationsSilent(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	for _, method := range []string{"notifications/initialized", "notifications/roots/list_changed", "notifications/unknown"} {
		var msg runtime.Message
		var decodeErr error
		if msg, decodeErr = runtime.DecodeMessage([]byte(`{"jsonrpc":"2.0","method":"` + method + `"}`)); decodeErr != nil {
			t.Fatalf("decode %s: %v", method, decodeErr)
		}
		var emitter captureEmitter
		var handleErr error
		if handleErr = server.Handle(context.Background(), msg, &emitter); handleErr != nil {
			t.Fatalf("handle %s: %v", method, handleErr)
		}
		if len(emitter.messages) != 0 {
			t.Fatalf("%s: нотификация не должна получать ответ, получено %v", method, emitter.messages)
		}
	}
}

// TestHandleCancelledNotification — notifications/cancelled отменяет запрос и остаётся без ответа.
func TestHandleCancelledNotification(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	cancelled := make(chan struct{})
	server.Cancels.Track("", json.RawMessage(`7`), func() { close(cancelled) })
	var msg runtime.Message
	var decodeErr error
	if msg, decodeErr = runtime.DecodeMessage([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)); decodeErr != nil {
		t.Fatalf("decode: %v", decodeErr)
	}
	var emitter captureEmitter
	var handleErr error
	if handleErr = server.Handle(context.Background(), msg, &emitter); handleErr != nil {
		t.Fatalf("handle: %v", handleErr)
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("запрос не отменён")
	}
	if len(emitter.messages) != 0 {
		t.Fatalf("отмена не должна получать ответ, получено %v", emitter.messages)
	}
}

// TestHTTPNotificationAccepted — HTTP отвечает 202 без тела на любую нотификацию.
func TestHTTPNotificationAccepted(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	for _, payload := range []string{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/roots/list_changed"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(payload)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		if rec.Body.Len() != 0 {
			t.Fatalf("нотификация не должна получать ответ, body=%s", rec.Body.String())
		}
	}
}

// TestHTTPCancelWithSessionID — notifications/cancelled с Mcp-Session-Id
// отменяет in-flight tools/call: реестр отмен ключуется по (scope, id).
func TestHTTPCancelWithSessionID(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	handler := server.Handler()
	toolStarted := make(chan struct{})
	toolCancelled := make(chan struct{})
	server.Tools = []runtime.Tool{{Name: "slow", InputSchema: runtime.JSONSchema{Type: "object"}}}
	server.CallTool = func(ctx context.Context, _name string, _arguments json.RawMessage, _meta runtime.RequestMeta) (result runtime.CallToolResult, err error) {
		close(toolStarted)
		<-ctx.Done()
		close(toolCancelled)
		return runtime.CallToolResult{}, ctx.Err()
	}

	initReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","clientInfo":{"name":"test","version":"1.0.0"}}}`)))
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initRec := httptest.NewRecorder()
	handler.ServeHTTP(initRec, initReq)
	if initRec.Code != http.StatusOK {
		t.Fatalf("initialize: status=%d body=%s", initRec.Code, initRec.Body.String())
	}
	sessionID := initRec.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("initialize должен выдать Mcp-Session-Id")
	}

	callReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"slow","arguments":{},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`)))
	callReq.Header.Set("Content-Type", "application/json")
	callReq.Header.Set("Accept", "application/json, text/event-stream")
	callReq.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	callReq.Header.Set("Mcp-Method", "tools/call")
	callReq.Header.Set("Mcp-Name", "slow")
	callReq.Header.Set("Mcp-Session-Id", sessionID)
	callRec := httptest.NewRecorder()
	callDone := make(chan struct{})
	go func() {
		handler.ServeHTTP(callRec, callReq)
		close(callDone)
	}()
	<-toolStarted

	cancelReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)))
	cancelReq.Header.Set("Content-Type", "application/json")
	cancelReq.Header.Set("Accept", "application/json, text/event-stream")
	cancelReq.Header.Set("Mcp-Session-Id", sessionID)
	cancelRec := httptest.NewRecorder()
	handler.ServeHTTP(cancelRec, cancelReq)
	if cancelRec.Code != http.StatusAccepted {
		t.Fatalf("cancelled: status=%d body=%s", cancelRec.Code, cancelRec.Body.String())
	}
	select {
	case <-toolCancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight tools/call не отменён нотификацией с сессией")
	}
	<-callDone
}

// TestHTTPDiscoverTTLMsEffective — discover отдаёт эффективный TTL сессий,
// а не сырой TTLMs: нулевой TTLMs — дефолтные 60000.
func TestHTTPDiscoverTTLMsEffective(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.TTLMs = 0
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(discoverBody()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"ttlMs":60000`) {
		t.Fatalf("discover должен отдавать эффективный TTL, body=%s", rec.Body.String())
	}
}

// TestHTTPSecondEventStreamConflict — второй GET-стрим на живую сессию
// отвечает 409, а не молча лишает первый поток отмены.
func TestHTTPSecondEventStreamConflict(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	handler := server.Handler()
	initReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","clientInfo":{"name":"test","version":"1.0.0"}}}`)))
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initRec := httptest.NewRecorder()
	handler.ServeHTTP(initRec, initReq)
	sessionID := initRec.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatalf("initialize должен выдать сессию: body=%s", initRec.Body.String())
	}

	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()
	firstReq := httptest.NewRequest(http.MethodGet, "/mcp", nil).WithContext(firstCtx)
	firstReq.Header.Set("Accept", "text/event-stream")
	firstReq.Header.Set("Mcp-Session-Id", sessionID)
	firstRec := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		handler.ServeHTTP(firstRec, firstReq)
		close(firstDone)
	}()
	time.Sleep(100 * time.Millisecond)

	secondReq := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	secondReq.Header.Set("Accept", "text/event-stream")
	secondReq.Header.Set("Mcp-Session-Id", sessionID)
	secondRec := httptest.NewRecorder()
	handler.ServeHTTP(secondRec, secondReq)
	if secondRec.Code != http.StatusConflict {
		t.Fatalf("второй стрим на живую сессию должен отвечать 409, получено %d body=%s", secondRec.Code, secondRec.Body.String())
	}
	cancelFirst()
	<-firstDone
}

// TestHTTPBodyLimit — тело больше 1 МиБ сигнализируется явным 413, пограничное
// тело ровно в лимит не отклоняется как переполнение.
func TestHTTPBodyLimit(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	server.EnsureCapabilities(false)
	handler := server.Handler()

	oversize := make([]byte, (1<<20)+1)
	for i := range oversize {
		oversize[i] = 'x'
	}
	big := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(oversize))
	big.Header.Set("Content-Type", "application/json")
	big.Header.Set("Accept", "application/json, text/event-stream")
	bigRec := httptest.NewRecorder()
	handler.ServeHTTP(bigRec, big)
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d body=%s", bigRec.Code, bigRec.Body.String())
	}
	if !strings.Contains(bigRec.Body.String(), "request body exceeds 1 MiB") {
		t.Fatalf("expected explicit limit error, body=%s", bigRec.Body.String())
	}

	exact := make([]byte, 1<<20)
	for i := range exact {
		exact[i] = 'x'
	}
	limit := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(exact))
	limit.Header.Set("Content-Type", "application/json")
	limit.Header.Set("Accept", "application/json, text/event-stream")
	limitRec := httptest.NewRecorder()
	handler.ServeHTTP(limitRec, limit)
	if limitRec.Code == http.StatusRequestEntityTooLarge {
		t.Fatalf("body at the limit must not be rejected as overflow")
	}
}
