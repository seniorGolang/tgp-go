// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

// Emitter отправляет JSON-RPC сообщения в рамках одного request response.
type Emitter interface {
	Notify(msg Message) (err error)
	Result(msg Message) (err error)
	Close() (err error)
}

// JSONEmitter — одиночный JSON response (без SSE).
type JSONEmitter struct {
	writer http.ResponseWriter
	once   sync.Once
}

// NewJSONEmitter создаёт emitter для application/json.
func NewJSONEmitter(writer http.ResponseWriter) (emitter *JSONEmitter) {

	return &JSONEmitter{writer: writer}
}

// Notify игнорируется для JSON mode (progress требует SSE).
func (e *JSONEmitter) Notify(_ Message) (err error) {

	return nil
}

// Result пишет один JSON object.
func (e *JSONEmitter) Result(msg Message) (err error) {

	var writeErr error
	e.once.Do(func() {
		var data []byte
		if data, writeErr = EncodeMessage(msg); writeErr != nil {
			return
		}
		status := http.StatusOK
		if msg.Error != nil {
			status = httpStatusForCode(msg.Error.Code)
		}
		e.writer.Header().Set("Content-Type", "application/json")
		e.writer.WriteHeader(status)
		_, writeErr = e.writer.Write(data)
	})
	return writeErr
}

// Close no-op.
func (e *JSONEmitter) Close() (err error) {

	return nil
}

// discardEmitter глушит исходящие сообщения: нотификации по спеке не получают
// ответа, поэтому транспорт отдаёт диспетчеру пустой emitter.
type discardEmitter struct{}

func (discardEmitter) Notify(Message) (err error) { return nil }
func (discardEmitter) Result(Message) (err error) { return nil }
func (discardEmitter) Close() (err error)         { return nil }

// SSEEmitter — text/event-stream response.
type SSEEmitter struct {
	writer  http.ResponseWriter
	flusher http.Flusher
	mu      sync.Mutex
	closed  bool
}

// NewSSEEmitter создаёт SSE emitter.
func NewSSEEmitter(writer http.ResponseWriter) (emitter *SSEEmitter, err error) {

	flusher, ok := writer.(http.Flusher)
	if !ok {
		err = errors.New("streaming unsupported")
		return
	}
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")
	writer.WriteHeader(http.StatusOK)
	flusher.Flush()
	emitter = &SSEEmitter{writer: writer, flusher: flusher}
	return
}

// Notify пишет data: event.
func (e *SSEEmitter) Notify(msg Message) (err error) {

	return e.write(msg)
}

// Result пишет финальный response и закрывает логически.
func (e *SSEEmitter) Result(msg Message) (err error) {

	if err = e.write(msg); err != nil {
		return
	}
	return e.Close()
}

// Close помечает stream закрытым.
func (e *SSEEmitter) Close() (err error) {

	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return nil
}

// Heartbeat пишет SSE comment.
func (e *SSEEmitter) Heartbeat() (err error) {

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("stream closed")
	}
	if _, err = e.writer.Write([]byte(":\n\n")); err != nil {
		return
	}
	e.flusher.Flush()
	return
}

func (e *SSEEmitter) write(msg Message) (err error) {

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("stream closed")
	}
	var data []byte
	if data, err = EncodeMessage(msg); err != nil {
		return
	}
	if _, err = fmt.Fprintf(e.writer, "data: %s\n\n", data); err != nil {
		return
	}
	e.flusher.Flush()
	return
}

type progressEmitter struct {
	emitter Emitter
	token   any
}

func (p progressEmitter) Progress(progress float64, total *float64, message string) (err error) {

	if p.token == nil {
		return nil
	}
	params := map[string]any{
		"progressToken": p.token,
		"progress":      progress,
		"message":       message,
	}
	if total != nil {
		params["total"] = *total
	}
	var msg Message
	if msg, err = NewNotification("notifications/progress", params); err != nil {
		return
	}
	return p.emitter.Notify(msg)
}

// AttachProgress возвращает ProgressSink поверх Emitter; без token — no-op.
func AttachProgress(emitter Emitter, token any) (sink ProgressSink) {

	return progressEmitter{emitter: emitter, token: token}
}

// WantSSE — клиент просит event-stream.
func WantSSE(accept string) (ok bool) {

	return containsToken(accept, "text/event-stream")
}

// PreferSSE — SSE, если event-stream раньше application/json или json отсутствует.
func PreferSSE(accept string) (ok bool) {

	if !WantSSE(accept) {
		return false
	}
	parts := splitComma(accept)
	jsonIdx, sseIdx := -1, -1
	for i, part := range parts {
		if jsonIdx < 0 && (part == "application/json" || hasPrefixToken(part, "application/json") || part == "*/*") {
			jsonIdx = i
		}
		if sseIdx < 0 && (part == "text/event-stream" || hasPrefixToken(part, "text/event-stream")) {
			sseIdx = i
		}
	}
	if sseIdx < 0 {
		return false
	}
	if jsonIdx < 0 {
		return true
	}
	return sseIdx < jsonIdx
}

func containsToken(header string, token string) (ok bool) {

	for _, part := range splitComma(header) {
		if part == token || hasPrefixToken(part, token) {
			return true
		}
	}
	return false
}

func splitComma(value string) (parts []string) {

	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == ',' {
			part := trimSpace(value[start:i])
			if part != "" {
				parts = append(parts, part)
			}
			start = i + 1
		}
	}
	return
}

func trimSpace(value string) (out string) {

	for value != "" && (value[0] == ' ' || value[0] == '\t') {
		value = value[1:]
	}
	for value != "" && (value[len(value)-1] == ' ' || value[len(value)-1] == '\t') {
		value = value[:len(value)-1]
	}
	return value
}

func hasPrefixToken(part string, token string) (ok bool) {

	if len(part) < len(token) {
		return false
	}
	if part[:len(token)] != token {
		return false
	}
	if len(part) == len(token) {
		return true
	}
	return part[len(token)] == ';'
}

// MustMarshal — helper для тестов/каталога.
func MustMarshal(value any) (raw json.RawMessage) {

	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}
