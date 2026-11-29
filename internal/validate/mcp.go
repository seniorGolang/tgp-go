// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package validate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"tgp/internal/model"
)

var (
	mcpNamePattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	mcpHeaderPattern = regexp.MustCompile(`^[!#$%&'*+\-.^_\x60|~A-Za-z0-9]+$`)
)

var mcpKinds = map[string]struct{}{
	model.MCPKindTool:          {},
	model.MCPKindResource:      {},
	model.MCPKindTemplate:      {},
	model.MCPKindPrompt:        {},
	model.MCPKindComplete:      {},
	model.MCPKindResourcesList: {},
	model.MCPKindSkillsList:    {},
	model.MCPKindSkillGet:      {},
	model.MCPKindDirectory:     {},
}

var mcpContentModes = map[string]struct{}{
	model.MCPContentBoth:       {},
	model.MCPContentStructured: {},
	model.MCPContentText:       {},
}

func contractMCPAnnotations(project *model.Project, contract *model.Contract) (err error) {

	if contract == nil || !model.ContractIsMCP(project, contract) {
		return nil
	}
	if model.ContractIsHTTPFamily(project, contract) {
		return fmt.Errorf("contract %q: mcp-server cannot combine with http-server/jsonRPC-server/ws-server/sse-server", contract.Name)
	}
	if model.ContractIsKafka(project, contract) {
		return fmt.Errorf("contract %q: mcp-server cannot combine with kafka", contract.Name)
	}
	if model.IsAnnotationSet(project, contract, nil, nil, model.TagStream) {
		return fmt.Errorf("contract %q: mcp-server cannot use stream annotation", contract.Name)
	}
	if len(contract.Methods) == 0 {
		return fmt.Errorf("contract %q: mcp-server requires at least one method", contract.Name)
	}
	scope := model.ContractMCPCacheScope(project, contract)
	if scope != model.MCPCacheScopePublic && scope != model.MCPCacheScopePrivate {
		return fmt.Errorf("contract %q: mcp-cache-scope must be public or private, got %q", contract.Name, scope)
	}
	if ttl := model.ContractMCPCacheTTL(project, contract); ttl < 0 {
		return fmt.Errorf("contract %q: mcp-cache-ttl must be >= 0", contract.Name)
	}
	hasHTTP := model.ContractMCPHTTP(project, contract)
	hasStdio := model.ContractMCPStdio(project, contract)
	if !hasHTTP && !hasStdio {
		return fmt.Errorf("contract %q: enable mcp-http and/or mcp-stdio", contract.Name)
	}
	for _, method := range contract.Methods {
		if err = validateMCPMethod(project, contract, method); err != nil {
			return
		}
	}
	return nil
}

func validateMCPMethod(project *model.Project, contract *model.Contract, method *model.Method) (err error) {

	kind := model.MethodMCPKind(project, contract, method)
	if kind == "" {
		return fmt.Errorf("contract %q: method %q: @tg mcp=tool|resource|template|prompt|complete|resources-list|skills-list|skill-get|directory is required", contract.Name, method.Name)
	}
	if _, ok := mcpKinds[kind]; !ok {
		return fmt.Errorf("contract %q: method %q: unknown mcp kind %q", contract.Name, method.Name, kind)
	}
	switch kind {
	case model.MCPKindTool, model.MCPKindPrompt:
		name := model.MethodMCPName(project, contract, method)
		if !mcpNamePattern.MatchString(name) {
			return fmt.Errorf("contract %q: method %q: invalid mcp-name %q", contract.Name, method.Name, name)
		}
	case model.MCPKindResource, model.MCPKindTemplate:
		uri := model.MethodMCPURI(project, contract, method)
		if uri == "" {
			return fmt.Errorf("contract %q: method %q: mcp-uri is required for %s", contract.Name, method.Name, kind)
		}
	case model.MCPKindComplete:
		if model.MethodMCPRef(project, contract, method) == "" {
			return fmt.Errorf("contract %q: method %q: mcp-ref is required for complete", contract.Name, method.Name)
		}
	}
	if ui := model.MethodMCPUI(project, contract, method); ui != "" {
		if kind != model.MCPKindTool {
			return fmt.Errorf("contract %q: method %q: mcp-ui is only allowed on tools", contract.Name, method.Name)
		}
		if !strings.HasPrefix(ui, "ui://") {
			return fmt.Errorf("contract %q: method %q: mcp-ui must use ui:// scheme, got %q", contract.Name, method.Name, ui)
		}
	}
	if model.MethodMCPTask(project, contract, method) && kind != model.MCPKindTool {
		return fmt.Errorf("contract %q: method %q: mcp-task is only allowed on tools", contract.Name, method.Name)
	}
	content := model.MethodMCPContent(project, contract, method)
	if _, ok := mcpContentModes[content]; !ok {
		return fmt.Errorf("contract %q: method %q: mcp-content must be both|structured|text, got %q", contract.Name, method.Name, content)
	}
	headers := make(map[string]struct{})
	for _, arg := range method.Args {
		if arg.TypeID == typeIDContext {
			continue
		}
		header := model.VariableMCPHeader(project, contract, method, arg)
		if header == "" {
			continue
		}
		if !mcpHeaderPattern.MatchString(header) {
			return fmt.Errorf("contract %q: method %q: arg %q: invalid mcp-header %q", contract.Name, method.Name, arg.Name, header)
		}
		key := strings.ToLower(header)
		if _, exists := headers[key]; exists {
			return fmt.Errorf("contract %q: method %q: duplicate mcp-header %q", contract.Name, method.Name, header)
		}
		headers[key] = struct{}{}
		if !mcpHeaderPrimitive(arg) {
			return fmt.Errorf("contract %q: method %q: arg %q: mcp-header allowed only on string|bool|integer", contract.Name, method.Name, arg.Name)
		}
	}
	return nil
}

func mcpHeaderPrimitive(arg *model.Variable) (ok bool) {

	if arg == nil || arg.IsSlice || arg.MapKey != nil || arg.NumberOfPointers > 0 {
		return false
	}
	switch arg.TypeID {
	case "string", "bool", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		return true
	default:
		return false
	}
}

// MCPProject проверяет уникальность MCP имён/URI и не более одного resources-list.
func MCPProject(project *model.Project) (err error) {

	if project == nil {
		return nil
	}
	toolNames := make(map[string]string)
	promptNames := make(map[string]string)
	uris := make(map[string]string)
	templates := make(map[string]string)
	uiTargets := make(map[string]struct{})
	var resourcesListOwner string
	var skillsListOwner string
	var skillGetOwner string
	var directoryOwner string
	var path string
	for _, contract := range project.Contracts {
		if !model.ContractIsMCP(project, contract) {
			continue
		}
		contractPath := model.ContractMCPPath(project, contract)
		if path == "" {
			path = contractPath
		} else if path != contractPath {
			return fmt.Errorf("mcp contracts must share the same mcp-path, got %q and %q", path, contractPath)
		}
		if model.ContractMCPExtSkillsDir(project, contract) && !model.ContractMCPExtSkills(project, contract) {
			return fmt.Errorf("contract %q: mcp-ext-skills-dir requires mcp-ext-skills or mcp-skills", contract.Name)
		}
		for _, method := range contract.Methods {
			kind := model.MethodMCPKind(project, contract, method)
			owner := contract.Name + "." + method.Name
			switch kind {
			case model.MCPKindTool:
				name := model.MethodMCPName(project, contract, method)
				if prev, exists := toolNames[name]; exists {
					return fmt.Errorf("duplicate mcp tool name %q: %s and %s", name, prev, owner)
				}
				toolNames[name] = owner
				if model.MethodMCPTask(project, contract, method) && !model.ContractMCPExtTasks(project, contract) {
					return fmt.Errorf("%s: mcp-task requires contract mcp-ext-tasks", owner)
				}
			case model.MCPKindPrompt:
				name := model.MethodMCPName(project, contract, method)
				if prev, exists := promptNames[name]; exists {
					return fmt.Errorf("duplicate mcp prompt name %q: %s and %s", name, prev, owner)
				}
				promptNames[name] = owner
			case model.MCPKindResource:
				uri := model.MethodMCPURI(project, contract, method)
				if prev, exists := uris[uri]; exists {
					return fmt.Errorf("duplicate mcp resource uri %q: %s and %s", uri, prev, owner)
				}
				uris[uri] = owner
				if strings.HasPrefix(uri, "ui://") {
					uiTargets[uri] = struct{}{}
				}
			case model.MCPKindTemplate:
				uri := model.MethodMCPURI(project, contract, method)
				if prev, exists := templates[uri]; exists {
					return fmt.Errorf("duplicate mcp uri template %q: %s and %s", uri, prev, owner)
				}
				templates[uri] = owner
			case model.MCPKindResourcesList:
				if resourcesListOwner != "" {
					return fmt.Errorf("only one mcp=resources-list allowed, found %s and %s", resourcesListOwner, owner)
				}
				resourcesListOwner = owner
			case model.MCPKindSkillsList:
				if skillsListOwner != "" {
					return fmt.Errorf("only one mcp=skills-list allowed, found %s and %s", skillsListOwner, owner)
				}
				skillsListOwner = owner
				if !model.ContractMCPExtSkills(project, contract) {
					return fmt.Errorf("%s: skills-list requires mcp-ext-skills", owner)
				}
			case model.MCPKindSkillGet:
				if skillGetOwner != "" {
					return fmt.Errorf("only one mcp=skill-get allowed, found %s and %s", skillGetOwner, owner)
				}
				skillGetOwner = owner
				if !model.ContractMCPExtSkills(project, contract) {
					return fmt.Errorf("%s: skill-get requires mcp-ext-skills", owner)
				}
			case model.MCPKindDirectory:
				if directoryOwner != "" {
					return fmt.Errorf("only one mcp=directory allowed, found %s and %s", directoryOwner, owner)
				}
				directoryOwner = owner
				if !model.ContractMCPExtSkillsDir(project, contract) {
					return fmt.Errorf("%s: directory requires mcp-ext-skills-dir", owner)
				}
			}
		}
	}
	hasStaticSkills := false
	for _, contract := range project.Contracts {
		if !model.ContractIsMCP(project, contract) {
			continue
		}
		if len(model.ContractMCPSkillsPaths(project, contract)) > 0 {
			hasStaticSkills = true
		}
		for _, method := range contract.Methods {
			ui := model.MethodMCPUI(project, contract, method)
			if ui == "" {
				continue
			}
			if _, ok := uiTargets[ui]; !ok {
				return fmt.Errorf("%s.%s: mcp-ui %q must match a mcp=resource uri", contract.Name, method.Name, ui)
			}
		}
	}
	if skillsListOwner != "" && skillGetOwner == "" && !hasStaticSkills {
		return fmt.Errorf("%s: mcp=skills-list requires mcp=skill-get or mcp-skills", skillsListOwner)
	}
	return nil
}

// MCPNameValid проверяет charset имени tool/prompt.
func MCPNameValid(name string) (ok bool) {

	return mcpNamePattern.MatchString(name)
}

// MCPHeaderValid проверяет token syntax для x-mcp-header.
func MCPHeaderValid(name string) (ok bool) {

	if name == "" {
		return false
	}
	for _, r := range name {
		if r > unicode.MaxASCII || unicode.IsControl(r) {
			return false
		}
	}
	return mcpHeaderPattern.MatchString(name)
}
