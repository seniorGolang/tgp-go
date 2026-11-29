// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

// EnableUI включает io.modelcontextprotocol/ui (MCP Apps).
// Host↔iframe ui/* сообщениями server не занимается — только advertise и _meta.ui на tools/resources.
func (s *Engine) EnableUI() {

	s.setExtension(ExtUI, map[string]any{})
	s.ensureResourcesCapability()
}

// ToolUIMeta строит _meta.ui для tools/list.
func ToolUIMeta(resourceURI string, visibility []string) (meta map[string]any) {

	ui := map[string]any{"resourceUri": resourceURI}
	if len(visibility) > 0 {
		ui["visibility"] = append([]string{}, visibility...)
	}
	return map[string]any{"ui": ui}
}

// ResourceUIMeta строит _meta.ui для UI resource (CSP/permissions/…).
func ResourceUIMeta(ui map[string]any) (meta map[string]any) {

	if ui == nil {
		return nil
	}
	return map[string]any{"ui": ui}
}
