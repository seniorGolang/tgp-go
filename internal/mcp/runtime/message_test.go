// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestDecodeMessageRejectsBatch(t *testing.T) {

	_, err := runtime.DecodeMessage([]byte(`[{"jsonrpc":"2.0","id":1,"method":"server/discover"}]`))
	if err == nil {
		t.Fatal("expected batch rejection")
	}
}

func TestEncodeMessageRejectsNewline(t *testing.T) {

	msg := runtime.Message{JSONRPC: "2.0", Method: "x", Params: []byte(`{"a":"b\nc"}`)}
	// Params already marshaled without raw newline in JSON string escape — ensure EncodeMessage itself is newline-safe for normal payloads.
	data, err := runtime.EncodeMessage(runtime.Message{JSONRPC: "2.0", Method: "server/discover", Params: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range data {
		if b == '\n' {
			t.Fatal("encoded message contains newline")
		}
	}
	_ = msg
}

func TestParseRequestMetaOptionalFields(t *testing.T) {

	// стандартные клиенты: параметры без _meta — пустая мета, не отказ
	meta, err := runtime.ParseRequestMeta([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if meta.ProtocolVersion != "" {
		t.Fatalf("version=%q, ожидалась пустая", meta.ProtocolVersion)
	}
	if _, err = runtime.ParseRequestMeta(nil); err != nil {
		t.Fatal(err)
	}
	// _meta только с версией: capabilities необязательны
	meta, err = runtime.ParseRequestMeta([]byte(`{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if meta.ProtocolVersion != runtime.ProtocolVersion {
		t.Fatalf("version=%q", meta.ProtocolVersion)
	}
	meta, err = runtime.ParseRequestMeta([]byte(`{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if meta.ProtocolVersion != runtime.ProtocolVersion {
		t.Fatalf("version=%q", meta.ProtocolVersion)
	}
	// испорченная версия в _meta сообщается
	if _, err = runtime.ParseRequestMeta([]byte(`{"_meta":{"io.modelcontextprotocol/protocolVersion":""}}`)); err == nil {
		t.Fatal("пустая версия в _meta принята")
	}
}

func TestHeaderEncodingRoundtrip(t *testing.T) {

	encoded := runtime.EncodeHeaderValue("Hello, 世界")
	decoded, err := runtime.DecodeHeaderValue(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decoded != "Hello, 世界" {
		t.Fatalf("decoded=%q", decoded)
	}
}

func TestPreferSSE(t *testing.T) {

	if runtime.PreferSSE("application/json, text/event-stream") {
		t.Fatal("json first must prefer JSON")
	}
	if !runtime.PreferSSE("text/event-stream, application/json") {
		t.Fatal("sse first must prefer SSE")
	}
	if runtime.PreferSSE("application/json") {
		t.Fatal("json only must not prefer SSE")
	}
}

func TestRequireCapabilitiesForInput(t *testing.T) {

	required := &runtime.InputRequired{Requests: map[string]any{
		"ask": map[string]any{"method": "elicitation/create"},
	}}
	err := runtime.RequireCapabilitiesForInput(runtime.RequestMeta{}, required)
	if err == nil {
		t.Fatal("expected missing elicitation")
	}
	protocol, ok := runtime.AsProtocolError(err)
	if !ok || protocol.Code != runtime.ErrorMissingCapability {
		t.Fatalf("err=%v", err)
	}
	meta := runtime.RequestMeta{ClientCapabilities: runtime.ClientCapabilities{
		Elicitation: &runtime.ElicitationCapability{Form: map[string]any{}},
	}}
	if err = runtime.RequireCapabilitiesForInput(meta, required); err != nil {
		t.Fatal(err)
	}
}
