// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
)

func ClientHasExtension(meta RequestMeta, extensionID string) (ok bool) {

	if meta.ClientCapabilities.Extensions == nil {
		return false
	}
	_, ok = meta.ClientCapabilities.Extensions[extensionID]
	return ok
}

func MissingExtension(extensionID string) (err *ProtocolError) {

	return MissingCapability(map[string]any{
		"extensions": map[string]any{
			extensionID: map[string]any{},
		},
	})
}

func (s *Engine) setExtension(extensionID string, settings map[string]any) {

	if s.Capabilities.Extensions == nil {
		s.Capabilities.Extensions = map[string]any{}
	}
	if settings == nil {
		settings = map[string]any{}
	}
	s.Capabilities.Extensions[extensionID] = settings
}

func (s *Engine) ensureResourcesCapability() {

	if s.Capabilities.Resources == nil {
		s.Capabilities.Resources = &ResourcesCapability{}
	}
}

func (s *Engine) registerMethod(method string, handler func(context.Context, Message, RequestMeta, Emitter) error) {

	if s.methods == nil {
		s.methods = map[string]func(context.Context, Message, RequestMeta, Emitter) error{}
	}
	s.methods[method] = handler
}
