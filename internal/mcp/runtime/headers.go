// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

const (
	HeaderProtocolVersion = "Mcp-Protocol-Version"
	HeaderMethod          = "Mcp-Method"
	HeaderName            = "Mcp-Name"
	HeaderParamPrefix     = "Mcp-Param-"
	base64Prefix          = "=?base64?"
	base64Suffix          = "?="
)

// HeaderValues — значения, извлечённые из body для сверки.
type HeaderValues struct {
	Method string
	Name   string
	Params map[string]string
}

// DecodeHeaderValue декодирует plain или =?base64?...?= значение.
func DecodeHeaderValue(raw string) (value string, err error) {

	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, base64Prefix) && strings.HasSuffix(raw, base64Suffix) {
		encoded := strings.TrimSuffix(strings.TrimPrefix(raw, base64Prefix), base64Suffix)
		var decoded []byte
		if decoded, err = base64.StdEncoding.DecodeString(encoded); err != nil {
			return "", fmt.Errorf("decode base64 header: %w", err)
		}
		return string(decoded), nil
	}
	return raw, nil
}

// EncodeHeaderValue кодирует значение при необходимости.
func EncodeHeaderValue(value string) (encoded string) {

	if needsHeaderEncoding(value) {
		return base64Prefix + base64.StdEncoding.EncodeToString([]byte(value)) + base64Suffix
	}
	return value
}

func needsHeaderEncoding(value string) (needed bool) {

	if value == "" {
		return false
	}
	if strings.HasPrefix(value, base64Prefix) && strings.HasSuffix(value, base64Suffix) {
		return true
	}
	if strings.TrimSpace(value) != value {
		return true
	}
	for _, r := range value {
		if r < 0x20 || r > 0x7E {
			return true
		}
	}
	return false
}

// ExtractBodyHeaderValues достаёт method/name из JSON-RPC body.
func ExtractBodyHeaderValues(msg Message) (values HeaderValues, err error) {

	values.Method = msg.Method
	values.Params = map[string]string{}
	if len(msg.Params) == 0 || string(msg.Params) == "null" {
		return
	}
	var params map[string]json.RawMessage
	if err = json.Unmarshal(msg.Params, &params); err != nil {
		return
	}
	switch msg.Method {
	case "tools/call", "prompts/get":
		if raw, ok := params["name"]; ok {
			_ = json.Unmarshal(raw, &values.Name)
		}
	case "resources/read":
		if raw, ok := params["uri"]; ok {
			_ = json.Unmarshal(raw, &values.Name)
		}
	}
	return
}

// ValidateRequestHeaders сверяет служебные MCP headers с body, если клиент
// их прислал (план Н7.6 octoCPG): стандартные клиенты работают без них —
// отсутствие заголовков не отказ; свои агенты продолжают слать, и для них
// сверка сохраняется.
func ValidateRequestHeaders(headers http.Header, msg Message, meta RequestMeta, paramHeaders map[string]string) (err error) {

	versionHeader := strings.TrimSpace(headers.Get(HeaderProtocolVersion))
	if versionHeader != "" && versionHeader != meta.ProtocolVersion {
		if meta.ProtocolVersion != "" || !supportedVersion(versionHeader) {
			return HeaderMismatch("MCP-Protocol-Version does not match params._meta protocolVersion")
		}
	}
	methodHeader := strings.TrimSpace(headers.Get(HeaderMethod))
	if methodHeader == "" {
		return nil
	}
	if methodHeader != msg.Method {
		return HeaderMismatch("Mcp-Method does not match body method")
	}
	bodyValues, extractErr := ExtractBodyHeaderValues(msg)
	if extractErr != nil {
		return HeaderMismatch("failed to extract body header values")
	}
	needsName := msg.Method == "tools/call" || msg.Method == "prompts/get" || msg.Method == "resources/read"
	if needsName {
		nameHeader := headers.Get(HeaderName)
		if strings.TrimSpace(nameHeader) == "" {
			return HeaderMismatch("missing Mcp-Name header")
		}
		var decoded string
		if decoded, err = DecodeHeaderValue(nameHeader); err != nil {
			return HeaderMismatch("invalid Mcp-Name encoding")
		}
		if decoded != bodyValues.Name {
			return HeaderMismatch("Mcp-Name does not match body params")
		}
	}
	for name, expected := range paramHeaders {
		headerName := HeaderParamPrefix + name
		raw := headers.Get(headerName)
		if expected == "" {
			if strings.TrimSpace(raw) != "" {
				return HeaderMismatch("unexpected " + headerName)
			}
			continue
		}
		if strings.TrimSpace(raw) == "" {
			return HeaderMismatch("missing " + headerName)
		}
		var decoded string
		if decoded, err = DecodeHeaderValue(raw); err != nil {
			return HeaderMismatch("invalid " + headerName + " encoding")
		}
		if decoded != expected {
			return HeaderMismatch(headerName + " does not match body argument")
		}
	}
	return nil
}

// supportedVersion сообщает, что версия протокола входит в принимаемый набор.
func supportedVersion(version string) (ok bool) {

	return slices.Contains(SupportedProtocolVersions, version)
}

// ParamHeadersFromArguments извлекает значения для Mcp-Param-* из arguments по schema x-mcp-header.
func ParamHeadersFromArguments(arguments json.RawMessage, headerPaths map[string]string) (values map[string]string, err error) {

	values = map[string]string{}
	if len(headerPaths) == 0 {
		return
	}
	var args map[string]any
	if len(arguments) > 0 && string(arguments) != "null" {
		if err = json.Unmarshal(arguments, &args); err != nil {
			return
		}
	}
	for path, headerName := range headerPaths {
		raw, found := lookupPath(args, path)
		if !found || raw == nil {
			continue
		}
		values[headerName] = fmt.Sprint(raw)
	}
	return
}

func lookupPath(obj map[string]any, path string) (value any, found bool) {

	parts := strings.Split(path, ".")
	var current any = obj
	for _, part := range parts {
		asMap, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, found = asMap[part]
		if !found {
			return nil, false
		}
	}
	return current, true
}
