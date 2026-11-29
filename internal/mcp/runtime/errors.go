// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"errors"
	"fmt"
)

type ProtocolError struct {
	Code    int
	Message string
	Data    any
}

func (e *ProtocolError) Error() (text string) {

	if e == nil {
		return ""
	}
	return fmt.Sprintf("mcp %d: %s", e.Code, e.Message)
}

func NewProtocolError(code int, message string, data any) (err *ProtocolError) {

	return &ProtocolError{Code: code, Message: message, Data: data}
}

func HeaderMismatch(message string) (err *ProtocolError) {

	return NewProtocolError(ErrorHeaderMismatch, message, nil)
}

func MissingCapability(required map[string]any) (err *ProtocolError) {

	return NewProtocolError(ErrorMissingCapability, "missing required client capability", map[string]any{
		"requiredCapabilities": required,
	})
}

func UnsupportedVersion(requested string, supported []string) (err *ProtocolError) {

	return NewProtocolError(ErrorUnsupportedVersion, "Unsupported protocol version", map[string]any{
		"supported": supported,
		"requested": requested,
	})
}

func InvalidParams(message string, data any) (err *ProtocolError) {

	return NewProtocolError(ErrorInvalidParams, message, data)
}

func MethodNotFound(method string) (err *ProtocolError) {

	return NewProtocolError(ErrorMethodNotFound, "Method not found: "+method, nil)
}

func AsProtocolError(err error) (protocol *ProtocolError, ok bool) {

	if err == nil {
		return nil, false
	}
	ok = errors.As(err, &protocol)
	return
}
