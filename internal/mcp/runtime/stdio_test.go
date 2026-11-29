// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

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

// TestStdioShutdownUnblocksScan — shutdown не ждёт заблокированный scanner.Scan:
// отмена контекста завершает ServeStdio сразу.
func TestStdioShutdownUnblocksScan(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	stdin, stdinWriter, _ := os.Pipe()
	defer stdinWriter.Close()
	defer stdin.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.ServeStdio(ctx, stdin, io.Discard)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case serveErr := <-done:
		if !errors.Is(serveErr, context.Canceled) {
			t.Fatalf("shutdown должен вернуть context.Canceled, получено %v", serveErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ServeStdio не завершился по отмене контекста: Scan блокирует shutdown")
	}
}

// TestStdioConcurrentShutdown — запросы, пришедшие под отмену контекста, не
// устраивают гонку Add/Wait: спавн воркеров живёт только в главном потоке
// (детектится только под -race).
func TestStdioConcurrentShutdown(t *testing.T) {

	server := runtime.NewEngine(runtime.Implementation{Name: "demo", Version: "1.0.0"})
	stdin, stdinWriter, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	defer stdin.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.ServeStdio(ctx, stdin, io.Discard)
	}()
	go func() {
		request := []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
		for range 512 {
			if _, writeErr := stdinWriter.Write(request); writeErr != nil {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case doneErr := <-done:
		_ = doneErr // важен сам факт остановки, а не причина
	case <-time.After(2 * time.Second):
		t.Fatal("ServeStdio не завершился по отмене контекста")
	}
	stdinWriter.Close()
}
