// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"tgp/internal/mcp/runtime"
)

// TestStdioNotificationsSilent — stdio не пишет в stdout ни байта в ответ на
// нотификации; запросы отвечаются как прежде.
func TestStdioNotificationsSilent(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/roots/list_changed"}`,
		`{"jsonrpc":"2.0","id":2,"method":"no/such"}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := server.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("ожидались 2 исходящих сообщения, получено %d: %s", len(lines), out.String())
	}
	answered := map[string]bool{}
	for _, line := range lines {
		switch {
		case strings.Contains(line, `"id":1`) && strings.Contains(line, `"result"`):
			answered["initialize"] = true
		case strings.Contains(line, `"id":2`) && strings.Contains(line, "-32601"):
			answered["method-not-found"] = true
		default:
			t.Fatalf("неожиданное исходящее сообщение: %s", line)
		}
	}
	if !answered["initialize"] || !answered["method-not-found"] {
		t.Fatalf("ответы на запросы потеряны: %v", answered)
	}
}
