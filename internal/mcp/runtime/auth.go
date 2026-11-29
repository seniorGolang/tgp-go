// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"net/http"
	"strings"
)

// EnableOAuthClientCredentials объявляет oauth-client-credentials extension.
func (s *Engine) EnableOAuthClientCredentials() {

	s.setExtension(ExtOAuthCC, map[string]any{})
}

// EnableEnterpriseAuth объявляет enterprise-managed-authorization extension.
func (s *Engine) EnableEnterpriseAuth() {

	s.setExtension(ExtEnterpriseAuth, map[string]any{})
}

// SetProtectedResource задаёт RFC 9728 metadata для well-known endpoint.
func (s *Engine) SetProtectedResource(meta ProtectedResource) {

	s.resourceMeta = &meta
}

func (s *Engine) serveProtectedResource(writer http.ResponseWriter, request *http.Request) {

	if request.Method != http.MethodGet {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if s.resourceMeta == nil {
		http.NotFound(writer, request)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(writer).Encode(s.resourceMeta); err != nil {
		return
	}
}

func (s *Engine) wwwAuthenticate() (header string) {

	if s.resourceMeta == nil || s.resourceMeta.Resource == "" {
		return `Bearer realm="mcp"`
	}
	resource := strings.TrimRight(s.resourceMeta.Resource, "/")
	return `Bearer realm="mcp", resource_metadata="` + resource + `/.well-known/oauth-protected-resource"`
}
