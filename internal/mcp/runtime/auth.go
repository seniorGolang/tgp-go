// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (s *Engine) EnableOAuthClientCredentials() {

	s.setExtension(ExtOAuthCC, map[string]any{})
}

func (s *Engine) EnableEnterpriseAuth() {

	s.setExtension(ExtEnterpriseAuth, map[string]any{})
}

func (s *Engine) SetProtectedResource(meta ProtectedResource) {

	if !validResourceMetaURL(meta.Resource) {
		return
	}
	s.resourceMeta = &meta
}

func validResourceMetaURL(raw string) (ok bool) {

	if strings.TrimSpace(raw) == "" {
		return false
	}
	for _, r := range raw {
		if r < 0x21 || r > 0x7E || r == '"' || r == '\\' {
			return false
		}
	}
	return true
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
