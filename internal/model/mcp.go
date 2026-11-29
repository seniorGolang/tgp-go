// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package model

import (
	"strings"
)

const (
	MCPKindTool          = "tool"
	MCPKindResource      = "resource"
	MCPKindTemplate      = "template"
	MCPKindPrompt        = "prompt"
	MCPKindComplete      = "complete"
	MCPKindResourcesList = "resources-list"
	MCPKindSkillsList    = "skills-list"
	MCPKindSkillGet      = "skill-get"
	MCPKindDirectory     = "directory"

	MCPProtocolVersion   = "2026-07-28"
	MCPDefaultPath       = "/mcp"
	MCPCacheScopePublic  = "public"
	MCPCacheScopePrivate = "private"
	MCPContentBoth       = "both"
	MCPContentStructured = "structured"
	MCPContentText       = "text"
)

// ContractIsMCP — контракт с @tg mcp-server.
func ContractIsMCP(project *Project, contract *Contract) (ok bool) {

	if contract == nil {
		return false
	}
	return IsAnnotationSet(project, contract, nil, nil, TagServerMCP)
}

// ContractMCPPath — HTTP path MCP endpoint.
func ContractMCPPath(project *Project, contract *Contract) (path string) {

	path = strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, TagMCPPath, MCPDefaultPath))
	if path == "" {
		return MCPDefaultPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

// ContractMCPHTTP — включён ли Streamable HTTP (по умолчанию да, если mcp-stdio/mcp-http не сужают).
func ContractMCPHTTP(project *Project, contract *Contract) (enabled bool) {

	httpSet := IsAnnotationSet(project, contract, nil, nil, TagMCPHTTP)
	stdioSet := IsAnnotationSet(project, contract, nil, nil, TagMCPStdio)
	if !httpSet && !stdioSet {
		return true
	}
	return httpSet
}

// ContractMCPStdio — включён ли stdio транспорт.
func ContractMCPStdio(project *Project, contract *Contract) (enabled bool) {

	httpSet := IsAnnotationSet(project, contract, nil, nil, TagMCPHTTP)
	stdioSet := IsAnnotationSet(project, contract, nil, nil, TagMCPStdio)
	if !httpSet && !stdioSet {
		return true
	}
	return stdioSet
}

// ContractMCPInstructions — текст instructions для server/discover.
func ContractMCPInstructions(project *Project, contract *Contract) (text string) {

	text = strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, TagMCPInstructions, ""))
	if text != "" {
		return text
	}
	return strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, "desc", ""))
}

// ContractMCPCacheTTL — ttlMs для cacheable results (0 = не задан явно, runtime подставит дефолт).
func ContractMCPCacheTTL(project *Project, contract *Contract) (ttlMs int) {

	return GetAnnotationValueInt(project, contract, nil, nil, TagMCPCacheTTL, 0)
}

// ContractMCPCacheScope — public|private.
func ContractMCPCacheScope(project *Project, contract *Contract) (scope string) {

	scope = strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, TagMCPCacheScope, MCPCacheScopePublic))
	if scope == "" {
		return MCPCacheScopePublic
	}
	return scope
}

// ContractMCPListChanged — capability listChanged.
func ContractMCPListChanged(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPListChanged)
}

// MethodMCPKind — tool|resource|template|prompt|complete|resources-list.
func MethodMCPKind(project *Project, contract *Contract, method *Method) (kind string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPKind, ""))
}

// MethodMCPName — wire name tool/prompt (default: LowerCamel(method)).
func MethodMCPName(project *Project, contract *Contract, method *Method) (name string) {

	name = strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPName, ""))
	if name != "" {
		return name
	}
	if method == nil {
		return ""
	}
	return LowerCamel(method.Name)
}

// MethodMCPURI — uri или uriTemplate для resource/template.
func MethodMCPURI(project *Project, contract *Contract, method *Method) (uri string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPURI, ""))
}

// MethodMCPMime — MIME type ресурса.
func MethodMCPMime(project *Project, contract *Contract, method *Method) (mime string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPMime, ""))
}

// MethodMCPTitle — display title.
func MethodMCPTitle(project *Project, contract *Contract, method *Method) (title string) {

	title = strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPTitle, ""))
	if title != "" {
		return title
	}
	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, "summary", ""))
}

// MethodMCPContent — both|structured|text для tool result.
func MethodMCPContent(project *Project, contract *Contract, method *Method) (mode string) {

	mode = strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPContent, MCPContentBoth))
	if mode == "" {
		return MCPContentBoth
	}
	return mode
}

// MethodMCPRef — ссылка для completion (prompt/resource argument).
func MethodMCPRef(project *Project, contract *Contract, method *Method) (ref string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPRef, ""))
}

// MethodMCPAnnotationsRaw — сырая строка mcp-annotations.
func MethodMCPAnnotationsRaw(project *Project, contract *Contract, method *Method) (raw string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPAnnotations, ""))
}

// MethodMCPIconsRaw — JSON-массив icons для tools/list.
func MethodMCPIconsRaw(project *Project, contract *Contract, method *Method) (raw string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPIcons, ""))
}

// VariableMCPHeader — значение x-mcp-header для поля/аргумента.
func VariableMCPHeader(project *Project, contract *Contract, method *Method, variable *Variable) (header string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, variable, TagMCPHeader, ""))
}

// ProjectMCPContracts — все MCP-контракты проекта в стабильном порядке.
func ProjectMCPContracts(project *Project) (contracts []*Contract) {

	if project == nil {
		return nil
	}
	for _, contract := range ContractsSorted(project.Contracts) {
		if ContractIsMCP(project, contract) {
			contracts = append(contracts, contract)
		}
	}
	return contracts
}

// ProjectHasMCP — есть ли хотя бы один MCP-контракт.
func ProjectHasMCP(project *Project) (ok bool) {

	return len(ProjectMCPContracts(project)) > 0
}

// ContractMCPExtSkills — включён ли Skills extension.
func ContractMCPExtSkills(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPExtSkills) ||
		len(ContractMCPSkillsPaths(project, contract)) > 0
}

// ContractMCPExtSkillsDir — directoryRead для Skills.
func ContractMCPExtSkillsDir(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPExtSkillsDir)
}

// ContractMCPSkillsPaths — пути статических skill-директорий.
func ContractMCPSkillsPaths(project *Project, contract *Contract) (paths []string) {

	raw := strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, TagMCPSkills, ""))
	if raw == "" {
		return nil
	}
	for part := range strings.SplitSeq(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			paths = append(paths, part)
		}
	}
	return paths
}

// ContractMCPExtTasks — включён ли Tasks extension.
func ContractMCPExtTasks(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPExtTasks)
}

// ContractMCPExtUI — включён ли UI extension.
func ContractMCPExtUI(project *Project, contract *Contract) (enabled bool) {

	if contract == nil {
		return false
	}
	if IsAnnotationSet(project, contract, nil, nil, TagMCPExtUI) {
		return true
	}
	for _, method := range contract.Methods {
		if MethodMCPUI(project, contract, method) != "" {
			return true
		}
	}
	return false
}

// ContractMCPExtOAuthCC — advertise oauth-client-credentials.
func ContractMCPExtOAuthCC(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPExtOAuthCC)
}

// ContractMCPExtEnterpriseAuth — advertise enterprise-managed-authorization.
func ContractMCPExtEnterpriseAuth(project *Project, contract *Contract) (enabled bool) {

	return IsAnnotationSet(project, contract, nil, nil, TagMCPExtEnterpriseAuth)
}

// ContractMCPResourceMetadata — JSON Protected Resource Metadata или resource URL.
func ContractMCPResourceMetadata(project *Project, contract *Contract) (raw string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, nil, nil, TagMCPResourceMetadata, ""))
}

// MethodMCPUI — ui:// resource URI для tool.
func MethodMCPUI(project *Project, contract *Contract, method *Method) (uri string) {

	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPUI, ""))
}

// MethodMCPUIVisibility — visibility для _meta.ui (comma-separated).
func MethodMCPUIVisibility(project *Project, contract *Contract, method *Method) (items []string) {

	raw := strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagMCPUIVisibility, ""))
	if raw == "" {
		return nil
	}
	for part := range strings.SplitSeq(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}

// MethodMCPTask — tool может возвращать task.
func MethodMCPTask(project *Project, contract *Contract, method *Method) (enabled bool) {

	return IsAnnotationSet(project, contract, method, nil, TagMCPTask)
}
