// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestResolveCompletionRefKey(t *testing.T) {

	key, err := runtime.ResolveCompletionRefKey(runtime.CompletionRef{Type: "ref/prompt", Name: "brief"})
	if err != nil || key != "brief" {
		t.Fatalf("prompt: key=%q err=%v", key, err)
	}
	key, err = runtime.ResolveCompletionRefKey(runtime.CompletionRef{Type: "ref/resource", URI: "weather://{city}/current"})
	if err != nil || key != "weather://{city}/current" {
		t.Fatalf("resource: key=%q err=%v", key, err)
	}
	if _, err = runtime.ResolveCompletionRefKey(runtime.CompletionRef{Type: "ref/resource", Name: "status"}); err == nil {
		t.Fatal("expected error for resource without uri")
	}
	if _, err = runtime.ResolveCompletionRefKey(runtime.CompletionRef{Type: "ref/prompt"}); err == nil {
		t.Fatal("expected error for prompt without name")
	}
	if _, err = runtime.ResolveCompletionRefKey(runtime.CompletionRef{Type: "ref/other", Name: "x"}); err == nil {
		t.Fatal("expected error for unsupported type")
	}
	if _, err = runtime.ResolveCompletionRefKey(runtime.CompletionRef{}); err == nil {
		t.Fatal("expected error for empty type")
	}
}
