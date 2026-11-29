// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"encoding/json"
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestToolResultFromAnyContentBlocks(t *testing.T) {

	blocks := []map[string]any{{"type": "image", "mimeType": "image/png", "data": "QQ=="}}
	result, err := runtime.ToolResultFromAny(blocks, "both", false)
	if err != nil || len(result.Content) != 1 || result.Content[0].Type != runtime.ContentTypeImage {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestToolResultFromAnyDomainSliceWithTypeField(t *testing.T) {

	channels := []map[string]any{{
		"id": "c1", "name": "general", "type": "O", "team_id": "t1",
	}}
	result, err := runtime.ToolResultFromAny(channels, "both", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != runtime.ContentTypeText {
		t.Fatalf("domain slice must use ToolResultFromValue text wrap, got content=%+v", result.Content)
	}
	if result.StructuredContent == nil {
		t.Fatal("expected structuredContent for domain DTO slice")
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) || string(raw) == "null" {
		t.Fatalf("structuredContent=%s", raw)
	}
}

func TestToolResultFromAnyMixedBlocksReject(t *testing.T) {

	mixed := []map[string]any{
		{"type": "text", "text": "ok"},
		{"type": "O", "name": "general"},
	}
	result, err := runtime.ToolResultFromAny(mixed, "both", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != runtime.ContentTypeText {
		t.Fatalf("mixed/invalid discriminators must not be treated as content blocks: %+v", result.Content)
	}
}

func TestToolResultFromAnyPrimitives(t *testing.T) {

	result, err := runtime.ToolResultFromAny("ping", "both", false)
	if err != nil || result.StructuredContent != "ping" || len(result.Content) != 1 || result.Content[0].Text != `"ping"` {
		t.Fatalf("string: %+v %v", result, err)
	}
	result, err = runtime.ToolResultFromAny(nil, "structured", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.StructuredContent.(map[string]any); !ok {
		t.Fatalf("nil: %+v", result.StructuredContent)
	}
}

func TestPromptMessagesFromValue(t *testing.T) {

	msgs, err := runtime.PromptMessagesFromValue([]string{"a", "b"})
	if err != nil || len(msgs) != 2 || msgs[0].Content.Text != "a" {
		t.Fatalf("strings: %+v %v", msgs, err)
	}
	typed := []runtime.PromptMessage{{Role: "assistant", Content: runtime.TextContent("x")}}
	msgs, err = runtime.PromptMessagesFromValue(typed)
	if err != nil || len(msgs) != 1 || msgs[0].Role != "assistant" {
		t.Fatalf("typed: %+v %v", msgs, err)
	}
}

// TestToolResultFromValueTextMode — строковый результат в text-режиме кладётся
// в текстовый блок без JSON-кавычек; нестроковый — маршалится как прежде.
func TestToolResultFromValueTextMode(t *testing.T) {

	result, err := runtime.ToolResultFromValue("hello", "text", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Text != "hello" {
		t.Fatalf("string must be delivered verbatim, got %+v", result.Content)
	}

	numbered, numErr := runtime.ToolResultFromValue(42, "text", false)
	if numErr != nil {
		t.Fatal(numErr)
	}
	if len(numbered.Content) != 1 || numbered.Content[0].Text != "42" {
		t.Fatalf("non-string must be marshaled, got %+v", numbered.Content)
	}

	if _, chanErr := runtime.ToolResultFromValue(make(chan int), "text", false); chanErr == nil {
		t.Fatal("unmarshalable value must return an error")
	}
}
