// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"tgp/internal/mcp"
	"tgp/internal/model"
)

// Renderer формирует пакет MCP-сервера.
type Renderer struct {
	project          *model.Project
	outDir           string
	targetModulePath string
	outputRelPath    string
	contracts        []*model.Contract
	pkgName          string
}

// NewRenderer создаёт рендерер для MCP-контрактов.
func NewRenderer(project *model.Project, outDir string, targetModulePath string, outputRelPath string) (renderer *Renderer) {

	renderer = &Renderer{
		project:          project,
		outDir:           outDir,
		targetModulePath: targetModulePath,
		outputRelPath:    outputRelPath,
		pkgName:          packageName(outDir, outputRelPath),
		contracts:        model.ProjectMCPContracts(project),
	}
	return renderer
}

func packageName(outDir string, outputRelPath string) (name string) {

	base := filepath.Base(outDir)
	if strings.TrimSpace(outputRelPath) != "" {
		base = filepath.Base(outputRelPath)
	}
	var builder strings.Builder
	for index, r := range base {
		switch {
		case unicode.IsLetter(r) || r == '_':
			builder.WriteRune(r)
		case unicode.IsDigit(r):
			if builder.Len() == 0 {
				builder.WriteByte('_')
			}
			builder.WriteRune(r)
		case r == '-':
			builder.WriteByte('_')
		default:
			_ = index
		}
	}
	name = builder.String()
	if name == "" || name == "_" {
		return "mcp"
	}
	return name
}

// Render пишет runtime и сгенерированные адаптеры.
func (r *Renderer) Render() (err error) {

	if err = os.MkdirAll(r.outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err = mcp.WriteRuntime(r.outDir, r.pkgName); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderVersion(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderServer(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderInterfaces(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderOptions(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderCatalog(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderSkills(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	if err = r.renderDispatch(); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	return nil
}

func (r *Renderer) primaryContract() (contract *model.Contract) {

	if len(r.contracts) == 0 {
		return nil
	}
	return r.contracts[0]
}

type serverMeta struct {
	name         string
	version      string
	instructions string
	path         string
	ttl          int
	scope        string
	listChanged  bool
	httpEnabled  bool
	stdioEnabled bool
}

func (r *Renderer) serverInfo() (info serverMeta) {

	contract := r.primaryContract()
	info.name = strings.TrimSpace(model.GetAnnotationValue(r.project, contract, nil, nil, "title", filepath.Base(r.targetModulePath)))
	if info.name == "" {
		info.name = "mcp-server"
	}
	info.version = strings.TrimSpace(model.GetAnnotationValue(r.project, contract, nil, nil, "version", "1.0.0"))
	info.instructions = model.ContractMCPInstructions(r.project, contract)
	info.path = model.ContractMCPPath(r.project, contract)
	info.ttl = model.ContractMCPCacheTTL(r.project, contract)
	if info.ttl == 0 {
		info.ttl = 300000
	}
	info.scope = model.ContractMCPCacheScope(r.project, contract)
	for _, item := range r.contracts {
		if model.ContractMCPListChanged(r.project, item) {
			info.listChanged = true
		}
		if model.ContractMCPHTTP(r.project, item) {
			info.httpEnabled = true
		}
		if model.ContractMCPStdio(r.project, item) {
			info.stdioEnabled = true
		}
	}
	return info
}

func lowerFirst(name string) (out string) {

	if name == "" {
		return ""
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func parseAnnotations(raw string) (out map[string]any) {

	out = map[string]any{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for part := range strings.SplitSeq(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, value, ok := strings.Cut(part, "=")
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if !ok {
			out[key] = true
			continue
		}
		value = strings.TrimSpace(value)
		switch value {
		case "true":
			out[key] = true
		case "false":
			out[key] = false
		default:
			out[key] = value
		}
	}
	return out
}
