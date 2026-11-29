// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestAttachIfAliveRejectsSecondStream — повторная привязка стрима к живой
// сессии отклоняется: перезапись cancel лишала бы первый поток отмены.
func TestAttachIfAliveRejectsSecondStream(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	sessionID := server.startSession("sub")
	firstCancel := context.CancelFunc(func() {})
	alive, busy := server.attachIfAlive(sessionID, "sub", firstCancel)
	if !alive || busy {
		t.Fatalf("первая привязка должна пройти: alive=%v busy=%v", alive, busy)
	}
	_, busy = server.attachIfAlive(sessionID, "sub", context.CancelFunc(func() {}))
	if !busy {
		t.Fatal("вторая привязка к живой сессии должна быть отклонена как busy")
	}
	if !server.closeSession(sessionID, "sub") {
		t.Fatal("сессия должна закрываться её субъектом")
	}
}

// TestAttachIfAliveDeletesExpired — просроченная запись удаляется при
// привязке, а не остаётся в map бессрочно.
func TestAttachIfAliveDeletesExpired(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	server.TTLMs = 1
	sessionID := server.startSession("sub")
	time.Sleep(5 * time.Millisecond)
	alive, busy := server.attachIfAlive(sessionID, "sub", context.CancelFunc(func() {}))
	if alive || busy {
		t.Fatalf("просроченная сессия не должна привязываться: alive=%v busy=%v", alive, busy)
	}
	server.sessMu.Lock()
	_, ok := server.sessions[sessionID]
	server.sessMu.Unlock()
	if ok {
		t.Fatal("просроченная запись должна быть удалена при привязке")
	}
}

// TestSweepSessionsRemovesExpired — фоновая чистка удаляет просроченные
// записи: спам initialize не растит память.
func TestSweepSessionsRemovesExpired(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	server.TTLMs = 1
	first := server.startSession("sub")
	second := server.startSession("sub")
	time.Sleep(5 * time.Millisecond)
	server.sweepSessions()
	server.sessMu.Lock()
	_, firstLeft := server.sessions[first]
	_, secondLeft := server.sessions[second]
	server.sessMu.Unlock()
	if firstLeft || secondLeft {
		t.Fatalf("просроченные записи должны быть вычищены: first=%v second=%v", firstLeft, secondLeft)
	}
}

// TestSessionTTLMsMatchesSessionTTL — discover/list отдают эффективный TTL,
// а не сырой TTLMs: нулевой TTLMs превращается в дефолтную минуту.
// TestHTTPSessionExpiredSwept — просроченная сессия вычищается фоновой
// чисткой и перестаёт обслуживаться (404), а не живёт вечно.
func TestHTTPSessionExpiredSwept(t *testing.T) {

	restoredPeriod := sessionSweepPeriod
	sessionSweepPeriod = 20 * time.Millisecond
	defer func() { sessionSweepPeriod = restoredPeriod }()

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	server.TTLMs = 30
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
	time.Sleep(150 * time.Millisecond)

	replay := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"test","version":"1.0.0"}}}}`)))
	replay.Header.Set("Content-Type", "application/json")
	replay.Header.Set("Accept", "application/json, text/event-stream")
	replay.Header.Set("Mcp-Session-Id", sessionID)
	replayRec := httptest.NewRecorder()
	handler.ServeHTTP(replayRec, replay)
	if replayRec.Code != http.StatusNotFound {
		t.Fatalf("просроченная сессия должна отвечать 404, получено %d body=%s", replayRec.Code, replayRec.Body.String())
	}
}
