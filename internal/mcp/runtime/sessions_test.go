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
	firstHandle := &streamHandle{cancel: func() {}}
	alive, busy := server.attachIfAlive(sessionID, "sub", firstHandle)
	if !alive || busy {
		t.Fatalf("первая привязка должна пройти: alive=%v busy=%v", alive, busy)
	}
	_, busy = server.attachIfAlive(sessionID, "sub", &streamHandle{cancel: func() {}})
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
	alive, busy := server.attachIfAlive(sessionID, "sub", &streamHandle{cancel: func() {}})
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

// TestDetachIfAliveReleasesStream — detach по своему хендлу освобождает
// сессию для повторного стрима; чужой хендл поле не трогает.
func TestDetachIfAliveReleasesStream(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	sessionID := server.startSession("sub")
	first := &streamHandle{cancel: func() {}}
	if alive, busy := server.attachIfAlive(sessionID, "sub", first); !alive || busy {
		t.Fatalf("первая привязка должна пройти: alive=%v busy=%v", alive, busy)
	}
	second := &streamHandle{cancel: func() {}}
	server.detachIfAlive(sessionID, second)
	if _, busy := server.attachIfAlive(sessionID, "sub", second); !busy {
		t.Fatal("чужой хендл не должен снимать привязку: сессия остаётся busy")
	}
	server.detachIfAlive(sessionID, first)
	if _, busy := server.attachIfAlive(sessionID, "sub", second); busy {
		t.Fatal("detach по своему хендлу должен освобождать сессию")
	}
}

// TestSessionAliveRenewsDeadline — успешная проверка продлевает deadline:
// активная сессия переживает исходный TTL (скользящее окно).
func TestSessionAliveRenewsDeadline(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	server.TTLMs = 50
	sessionID := server.startSession("sub")
	time.Sleep(30 * time.Millisecond)
	if !server.sessionAlive(sessionID, "sub") {
		t.Fatal("живая сессия должна проходить проверку")
	}
	time.Sleep(40 * time.Millisecond)
	if !server.sessionAlive(sessionID, "sub") {
		t.Fatal("сессия должна быть продлена при последней проверке")
	}
}

// TestStartSessionEvictsOldest — при исчерпании лимита вытесняется сессия
// с самым старым deadline, новые живут.
func TestStartSessionEvictsOldest(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	server.maxSessions = 2
	first := server.startSession("sub")
	second := server.startSession("sub")
	third := server.startSession("sub")
	if !server.sessionAlive(second, "sub") || !server.sessionAlive(third, "sub") {
		t.Fatal("свежие сессии должны остаться живыми")
	}
	if server.sessionAlive(first, "sub") {
		t.Fatal("старейшая сессия должна быть вытеснена")
	}
}

// TestServeStreamDetachedAfterEnd — после завершения SSE-стрима сессия
// снова принимает новое подключение: 409 держится только на живой стрим.
func TestServeStreamDetachedAfterEnd(t *testing.T) {

	server := NewEngine(Implementation{Name: "demo", Version: "1.0.0"})
	handler := server.Handler()
	initReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)))
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initRec := httptest.NewRecorder()
	handler.ServeHTTP(initRec, initReq)
	sessionID := initRec.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatalf("initialize должен выдать сессию: %s", initRec.Body.String())
	}

	streamCtx, cancelStream := context.WithCancel(context.Background())
	first := httptest.NewRequest(http.MethodGet, "/mcp", nil).WithContext(streamCtx)
	first.Header.Set("Accept", "text/event-stream")
	first.Header.Set("Mcp-Session-Id", sessionID)
	firstRec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(firstRec, first)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancelStream()
	<-done

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	second := httptest.NewRequest(http.MethodGet, "/mcp", nil).WithContext(secondCtx)
	second.Header.Set("Accept", "text/event-stream")
	second.Header.Set("Mcp-Session-Id", sessionID)
	secondRec := httptest.NewRecorder()
	secondDone := make(chan struct{})
	go func() {
		handler.ServeHTTP(secondRec, second)
		close(secondDone)
	}()
	time.Sleep(50 * time.Millisecond)
	if secondRec.Code == http.StatusConflict {
		cancelSecond()
		<-secondDone
		t.Fatalf("после завершения стрима повторный GET не должен получать 409: %s", secondRec.Body.String())
	}
	cancelSecond()
	<-secondDone
	cancelStream()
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
