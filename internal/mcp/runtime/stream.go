// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Emitter interface {
	Notify(msg Message) (err error)
	Result(msg Message) (err error)
	Close() (err error)
}

type JSONEmitter struct {
	writer http.ResponseWriter
	once   sync.Once
}

func NewJSONEmitter(writer http.ResponseWriter) (emitter *JSONEmitter) {

	return &JSONEmitter{writer: writer}
}

func (e *JSONEmitter) Notify(_ Message) (err error) {

	return nil
}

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

func (e *JSONEmitter) Close() (err error) {

	return nil
}

type discardEmitter struct{}

func (discardEmitter) Notify(Message) (err error) { return nil }
func (discardEmitter) Result(Message) (err error) { return nil }
func (discardEmitter) Close() (err error)         { return nil }

type SSEEmitter struct {
	writer     http.ResponseWriter
	controller *http.ResponseController
	flusher    http.Flusher
	mu         sync.Mutex
	closed     bool
}

type batchEmitter struct {
	*SSEEmitter
}

func (e batchEmitter) Result(msg Message) (err error) {

	return e.Notify(msg)
}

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
	emitter = &SSEEmitter{writer: writer, controller: http.NewResponseController(writer), flusher: flusher}
	return
}

func (e *SSEEmitter) Notify(msg Message) (err error) {

	return e.write(msg)
}

func (e *SSEEmitter) Result(msg Message) (err error) {

	if err = e.write(msg); err != nil {
		return
	}
	return e.Close()
}

func (e *SSEEmitter) Close() (err error) {

	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return nil
}

func (e *SSEEmitter) Heartbeat() (err error) {

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("stream closed")
	}
	e.setWriteDeadline()
	if _, err = e.writer.Write([]byte(":\n\n")); err != nil {
		e.closed = true
		return
	}
	e.flusher.Flush()
	return
}

func (e *SSEEmitter) setWriteDeadline() {

	_ = e.controller.SetWriteDeadline(time.Now().Add(defaultWriteTimeout))
}

func (e *SSEEmitter) write(msg Message) (err error) {

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("stream closed")
	}
	e.setWriteDeadline()
	var data []byte
	if data, err = EncodeMessage(msg); err != nil {
		return
	}
	if _, err = fmt.Fprintf(e.writer, "data: %s\n\n", data); err != nil {
		e.closed = true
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

func AttachProgress(emitter Emitter, token any) (sink ProgressSink) {

	return progressEmitter{emitter: emitter, token: token}
}

func WantSSE(accept string) (ok bool) {

	return containsToken(accept, "text/event-stream")
}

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

func MustMarshal(value any) (raw json.RawMessage) {

	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}
