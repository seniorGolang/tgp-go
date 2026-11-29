// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestMatchURITemplate(t *testing.T) {

	vars, ok := runtime.MatchURITemplate("weather://{city}/current", "weather://berlin/current")
	if !ok {
		t.Fatal("expected match")
	}
	if vars["city"] != "berlin" {
		t.Fatalf("vars=%v", vars)
	}
	if _, ok = runtime.MatchURITemplate("weather://{city}/current", "weather://berlin/history"); ok {
		t.Fatal("expected mismatch")
	}
}
