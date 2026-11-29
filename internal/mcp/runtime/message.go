// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Message — JSON-RPC 2.0 envelope.
type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError — JSON-RPC error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// IsNotification — сообщение без id.
func (m Message) IsNotification() (ok bool) {

	if len(m.ID) == 0 || bytes.Equal(m.ID, []byte("null")) {
		return true
	}
	return false
}

// IsRequest — method задан и это не response.
func (m Message) IsRequest() (ok bool) {

	return m.Method != "" && m.Result == nil && m.Error == nil
}

// DecodeMessage разбирает одно JSON-RPC сообщение; batch запрещён.
func DecodeMessage(data []byte) (msg Message, err error) {

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		err = errors.New("empty message")
		return
	}
	if trimmed[0] == '[' {
		err = errors.New("JSON-RPC batch is not supported")
		return
	}
	if err = json.Unmarshal(trimmed, &msg); err != nil {
		return
	}
	if msg.JSONRPC != "" && msg.JSONRPC != JSONRPCVersion {
		err = fmt.Errorf("unsupported jsonrpc version %q", msg.JSONRPC)
		return
	}
	if msg.JSONRPC == "" {
		msg.JSONRPC = JSONRPCVersion
	}
	return
}

// EncodeMessage кодирует сообщение в одну строку без переносов.
func EncodeMessage(msg Message) (data []byte, err error) {

	if msg.JSONRPC == "" {
		msg.JSONRPC = JSONRPCVersion
	}
	if data, err = json.Marshal(msg); err != nil {
		return
	}
	if bytes.Contains(data, []byte{'\n'}) {
		err = errors.New("encoded message contains newline")
		return
	}
	return
}

// NewErrorMessage строит JSON-RPC error response.
func NewErrorMessage(id json.RawMessage, code int, message string, data any) (msg Message) {

	msg = Message{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Error:   &RPCError{Code: code, Message: message, Data: data},
	}
	if len(id) == 0 {
		msg.ID = nil
	}
	return
}

// NewResultMessage строит JSON-RPC result response.
func NewResultMessage(id json.RawMessage, result any) (msg Message, err error) {

	var raw json.RawMessage
	if raw, err = json.Marshal(result); err != nil {
		return
	}
	msg = Message{JSONRPC: JSONRPCVersion, ID: id, Result: raw}
	return
}

// NewNotification строит notification без id.
func NewNotification(method string, params any) (msg Message, err error) {

	var raw json.RawMessage
	if params != nil {
		if raw, err = json.Marshal(params); err != nil {
			return
		}
	}
	msg = Message{JSONRPC: JSONRPCVersion, Method: method, Params: raw}
	return
}
