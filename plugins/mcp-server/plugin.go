// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"tgp/core/data"
	"tgp/core/i18n"
	"tgp/core/plugin"
	"tgp/internal/cleanup"
	"tgp/internal/helper"
	"tgp/internal/model"
	"tgp/internal/validate"
	"tgp/plugins/mcp-server/generator"
	"tgp/plugins/mcp-server/goimports"
)

//go:embed plugin.md
var pluginDoc string

// McpServerPlugin генерирует MCP Server (stdio + Streamable HTTP) из @tg mcp-server.
type McpServerPlugin struct{}

// Execute генерирует пакет MCP-сервера.
func (p *McpServerPlugin) Execute(request data.Storage) (response data.Storage, err error) {

	response = request
	var project *model.Project
	if project, err = helper.GetProject(request); err != nil {
		return
	}
	var filter []string
	if filter, err = helper.ParseStringList(request, "contracts"); err != nil {
		return nil, fmt.Errorf("failed to parse contracts: %w", err)
	}
	if project, err = helper.ProjectWithFilter(project, filter); err != nil {
		return nil, fmt.Errorf("failed to filter contracts: %w", err)
	}
	if err = validate.Project(project); err != nil {
		return nil, fmt.Errorf("invalid project: %w", err)
	}
	if err = validate.MCPProject(project); err != nil {
		return nil, fmt.Errorf("invalid mcp project: %w", err)
	}
	for _, contract := range project.Contracts {
		if err = validate.Contract(contract, project); err != nil {
			return nil, fmt.Errorf("validate contract %q: %w", contract.Name, err)
		}
	}
	var output string
	if output, err = helper.GetOutput(request); err != nil || output == "" {
		return
	}
	if err = os.MkdirAll(output, 0o700); err != nil {
		return
	}
	targetModulePath, moduleRoot := goimports.GetModuleInfo(filepath.Join(output, "_.go"))
	if targetModulePath == "" {
		return nil, fmt.Errorf("go.mod not found for output directory %s", output)
	}
	var outputRelPath string
	if outputRelPath, err = filepath.Rel(moduleRoot, output); err != nil {
		return nil, fmt.Errorf("output path outside module: %w", err)
	}
	if err = cleanup.GeneratedFiles(output); err != nil {
		return nil, fmt.Errorf("cleanup generated files: %w", err)
	}
	if err = generator.Generate(project, output, targetModulePath, outputRelPath); err != nil {
		return nil, fmt.Errorf("generate mcp-server: %w", err)
	}
	return response, nil
}

// Info возвращает метаданные плагина.
func (p *McpServerPlugin) Info() (info plugin.Info, err error) {

	info = plugin.Info{
		Name:         namePlugin,
		Doc:          pluginDoc,
		Description:  i18n.Msg("MCP server generator (stdio + Streamable HTTP, protocol 2026-07-28)"),
		Author:       "AlexK (seniorGolang@gmail.com)",
		License:      "MIT",
		Category:     "mcp",
		Dependencies: []string{"astg"},
		Commands: []plugin.Command{{
			Path:        []string{"mcp"},
			Description: i18n.Msg("Generate MCP Go server"),
			Options: []plugin.Option{
				{Name: "contracts-dir", Type: typeString, Description: i18n.Msg("Path to contracts folder (relative to rootDir)"), Default: "contracts"},
				{Name: "out", Type: typeString, Description: i18n.Msg("Path to output directory (package name = basename)"), Required: true},
				{Name: "contracts", Type: typeString, Description: i18n.Msg("Comma-separated list of contracts for filtering")},
			},
		}},
		AllowedEnvVars: []string{"GOPATH", "GOROOT", "GOMODCACHE"},
		AllowedPaths:   map[string]string{"@go": "w", "$GOPATH/src": "r", "$GOROOT": "r", "$GOMODCACHE": "r"},
	}
	return info, nil
}
