// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

func (s *Engine) EnableUI() {

	s.setExtension(ExtUI, map[string]any{})
	s.ensureResourcesCapability()
}

func ToolUIMeta(resourceURI string, visibility []string) (meta map[string]any) {

	ui := map[string]any{"resourceUri": resourceURI}
	if len(visibility) > 0 {
		ui["visibility"] = append([]string{}, visibility...)
	}
	return map[string]any{"ui": ui}
}

func ResourceUIMeta(ui map[string]any) (meta map[string]any) {

	if ui == nil {
		return nil
	}
	return map[string]any{"ui": ui}
}
