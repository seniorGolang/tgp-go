// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
)

// ParseRequestMeta извлекает обязательные поля _meta из params.
func ParseRequestMeta(params json.RawMessage) (meta RequestMeta, err error) {

	if len(params) == 0 || string(params) == "null" {
		err = errors.New("params._meta is required")
		return
	}
	var envelope struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	if err = json.Unmarshal(params, &envelope); err != nil {
		err = fmt.Errorf("decode params: %w", err)
		return
	}
	if len(envelope.Meta) == 0 {
		err = errors.New("params._meta is required")
		return
	}
	meta.Raw = make(map[string]any, len(envelope.Meta))
	for key, raw := range envelope.Meta {
		var value any
		_ = json.Unmarshal(raw, &value)
		meta.Raw[key] = value
	}
	versionRaw, ok := envelope.Meta[MetaProtocolVersion]
	if !ok {
		err = fmt.Errorf("%s is required", MetaProtocolVersion)
		return
	}
	if err = json.Unmarshal(versionRaw, &meta.ProtocolVersion); err != nil || meta.ProtocolVersion == "" {
		err = fmt.Errorf("%s must be a non-empty string", MetaProtocolVersion)
		return
	}
	capsRaw, ok := envelope.Meta[MetaClientCapabilities]
	if !ok {
		err = fmt.Errorf("%s is required", MetaClientCapabilities)
		return
	}
	if err = json.Unmarshal(capsRaw, &meta.ClientCapabilities); err != nil {
		err = fmt.Errorf("decode %s: %w", MetaClientCapabilities, err)
		return
	}
	if infoRaw, found := envelope.Meta[MetaClientInfo]; found {
		var info Implementation
		if err = json.Unmarshal(infoRaw, &info); err != nil {
			err = fmt.Errorf("decode %s: %w", MetaClientInfo, err)
			return
		}
		meta.ClientInfo = &info
	}
	if levelRaw, found := envelope.Meta[MetaLogLevel]; found {
		_ = json.Unmarshal(levelRaw, &meta.LogLevel)
	}
	if tokenRaw, found := envelope.Meta["progressToken"]; found {
		_ = json.Unmarshal(tokenRaw, &meta.ProgressToken)
	}
	return
}

// InjectParamsMeta добавляет/обновляет _meta в params object.
func InjectParamsMeta(params json.RawMessage, meta map[string]any) (out json.RawMessage, err error) {

	obj := map[string]any{}
	if len(params) > 0 && string(params) != "null" {
		if err = json.Unmarshal(params, &obj); err != nil {
			return
		}
	}
	existing, _ := obj["_meta"].(map[string]any)
	if existing == nil {
		existing = map[string]any{}
	}
	maps.Copy(existing, meta)
	obj["_meta"] = existing
	return json.Marshal(obj)
}

// ServerInfoMeta строит _meta с serverInfo.
func ServerInfoMeta(info Implementation) (meta map[string]any) {

	return map[string]any{MetaServerInfo: info}
}
