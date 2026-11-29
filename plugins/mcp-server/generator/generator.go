// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package generator

import (
	"errors"
	"fmt"

	"tgp/internal/model"
	"tgp/internal/validate"
	"tgp/plugins/mcp-server/renderer"
)

// Generate проверяет модель и генерирует MCP-сервер.
func Generate(project *model.Project, outDir string, targetModulePath string, outputRelPath string) (err error) {

	if err = validate.Project(project); err != nil {
		return fmt.Errorf("invalid project: %w", err)
	}
	if err = validate.MCPProject(project); err != nil {
		return fmt.Errorf("invalid mcp project: %w", err)
	}
	for _, contract := range project.Contracts {
		if err = validate.Contract(contract, project); err != nil {
			return fmt.Errorf("validate contract %q: %w", contract.Name, err)
		}
	}
	if !model.ProjectHasMCP(project) {
		return errors.New("no mcp-server contracts")
	}
	r := renderer.NewRenderer(project, outDir, targetModulePath, outputRelPath)
	if err = r.Render(); err != nil {
		return fmt.Errorf("render mcp server: %w", err)
	}
	return nil
}
