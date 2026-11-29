// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"errors"
	"fmt"
)

// ProtocolError — ошибка уровня протокола (JSON-RPC error).
type ProtocolError struct {
	Code    int
	Message string
	Data    any
}

// Error реализует error.
func (e *ProtocolError) Error() (text string) {

	if e == nil {
		return ""
	}
	return fmt.Sprintf("mcp %d: %s", e.Code, e.Message)
}

// NewProtocolError создаёт ProtocolError.
func NewProtocolError(code int, message string, data any) (err *ProtocolError) {

	return &ProtocolError{Code: code, Message: message, Data: data}
}

// HeaderMismatch — несовпадение HTTP headers и body.
func HeaderMismatch(message string) (err *ProtocolError) {

	return NewProtocolError(ErrorHeaderMismatch, message, nil)
}

// MissingCapability — клиент не объявил нужную capability.
// required — объект requiredCapabilities (например {"elicitation":{}} или {"extensions":{...}}).
func MissingCapability(required map[string]any) (err *ProtocolError) {

	return NewProtocolError(ErrorMissingCapability, "missing required client capability", map[string]any{
		"requiredCapabilities": required,
	})
}

// UnsupportedVersion — неподдерживаемая версия протокола.
func UnsupportedVersion(requested string, supported []string) (err *ProtocolError) {

	return NewProtocolError(ErrorUnsupportedVersion, "Unsupported protocol version", map[string]any{
		"supported": supported,
		"requested": requested,
	})
}

// InvalidParams — JSON-RPC -32602.
func InvalidParams(message string, data any) (err *ProtocolError) {

	return NewProtocolError(ErrorInvalidParams, message, data)
}

// MethodNotFound — JSON-RPC -32601.
func MethodNotFound(method string) (err *ProtocolError) {

	return NewProtocolError(ErrorMethodNotFound, "Method not found: "+method, nil)
}

// AsProtocolError извлекает ProtocolError.
func AsProtocolError(err error) (protocol *ProtocolError, ok bool) {

	if err == nil {
		return nil, false
	}
	ok = errors.As(err, &protocol)
	return
}
