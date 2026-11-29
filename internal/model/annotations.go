// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package model

import (
	"strings"
)

const (
	TagHTTPMethod             = "http-method"
	DefaultHTTPMethod         = "POST"
	TagHTTPPrefix             = "http-prefix"
	TagHTTPPath               = "http-path"
	TagHTTPSuccess            = "http-success"
	TagHTTPArg                = "http-args"
	TagHTTPHeader             = "http-headers"
	TagHTTPCookies            = "http-cookies"
	TagRequestContentType     = "requestContentType"
	TagResponseContentType    = "responseContentType"
	TagHTTPMultipart          = "http-multipart"
	TagHTTPPartName           = "http-part-name"
	TagHTTPPartContent        = "http-part-content"
	TagServerJSONRPC          = "jsonRPC-server"
	TagServerHTTP             = "http-server"
	TagServerWS               = "ws-server"
	TagServerSSE              = "sse-server"
	TagStream                 = "stream"
	TagWSPath                 = "ws-path"
	TagSSEPath                = "sse-path"
	TagKafka                  = "kafka"
	TagKafkaConsumer          = "kafka-consumer"
	TagKafkaPublisher         = "kafka-publisher"
	TagKafkaTopic             = "kafka-topic"
	TagKafkaKey               = "kafka-key"
	TagKafkaHeaders           = "kafka-headers"
	TagKafkaMessage           = "kafka-message"
	TagKafkaCodec             = "kafka-codec"
	TagKafkaAcks              = "kafka-acks"
	TagServerMCP              = "mcp-server"
	TagMCPPath                = "mcp-path"
	TagMCPHTTP                = "mcp-http"
	TagMCPStdio               = "mcp-stdio"
	TagMCPKind                = "mcp"
	TagMCPName                = "mcp-name"
	TagMCPURI                 = "mcp-uri"
	TagMCPMime                = "mcp-mime"
	TagMCPTitle               = "mcp-title"
	TagMCPHeader              = "mcp-header"
	TagMCPAnnotations         = "mcp-annotations"
	TagMCPInstructions        = "mcp-instructions"
	TagMCPCacheTTL            = "mcp-cache-ttl"
	TagMCPCacheScope          = "mcp-cache-scope"
	TagMCPListChanged         = "mcp-list-changed"
	TagMCPContent             = "mcp-content"
	TagMCPRef                 = "mcp-ref"
	TagMCPIcons               = "mcp-icons"
	TagMCPExtSkills           = "mcp-ext-skills"
	TagMCPExtSkillsDir        = "mcp-ext-skills-dir"
	TagMCPSkills              = "mcp-skills"
	TagMCPExtTasks            = "mcp-ext-tasks"
	TagMCPExtUI               = "mcp-ext-ui"
	TagMCPExtOAuthCC          = "mcp-ext-oauth-cc"
	TagMCPExtEnterpriseAuth   = "mcp-ext-enterprise-auth"
	TagMCPResourceMetadata    = "mcp-resource-metadata"
	TagMCPUI                  = "mcp-ui"
	TagMCPUIVisibility        = "mcp-ui-visibility"
	TagMCPTask                = "mcp-task"
	TagHTTPEnableInlineSingle = "enableInlineSingle"
	TagParamTags              = "tags"
	TagRequired               = "required"
	TagVersion                = "version"
	TagLogger                 = "log"
	TagMetrics                = "metrics"
	TagTrace                  = "trace"
	TagLogSkip                = "log-skip"
	TagPackageJSON            = "packageJSON"
)

// Если аннотация http-method не задана, возвращает DefaultHTTPMethod.
func GetHTTPMethod(project *Project, contract *Contract, method *Method) (methodName string) {
	return strings.TrimSpace(GetAnnotationValue(project, contract, method, nil, TagHTTPMethod, DefaultHTTPMethod))
}

// Поиск снизу вверх (variable → method.Sub(variable) → method → contract → project).
func GetAnnotationValue(project *Project, contract *Contract, method *Method, variable *Variable, tagName string, defaultValue ...string) (value string) {

	if variable != nil && len(variable.Annotations) > 0 {
		if val, found := variable.Annotations[tagName]; found && val != "" {
			return val
		}
	}

	if sub := methodVariableAnnotations(method, variable); len(sub) > 0 {
		if val, found := sub[tagName]; found && val != "" {
			return val
		}
	}

	if method != nil && len(method.Annotations) > 0 {
		if val, found := method.Annotations[tagName]; found && val != "" {
			return val
		}
	}

	if contract != nil && len(contract.Annotations) > 0 {
		if val, found := contract.Annotations[tagName]; found && val != "" {
			return val
		}
	}

	if project != nil && project.Annotations != nil {
		return project.Annotations.Value(tagName, defaultValue...)
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return ""
}

func GetAnnotationValueInt(project *Project, contract *Contract, method *Method, variable *Variable, tagName string, defaultValue ...int) (value int) {

	if variable != nil && len(variable.Annotations) > 0 && variable.Annotations.IsSet(tagName) {
		return variable.Annotations.ValueInt(tagName, defaultValue...)
	}

	if sub := methodVariableAnnotations(method, variable); len(sub) > 0 && sub.IsSet(tagName) {
		return sub.ValueInt(tagName, defaultValue...)
	}

	if method != nil && len(method.Annotations) > 0 && method.Annotations.IsSet(tagName) {
		return method.Annotations.ValueInt(tagName, defaultValue...)
	}

	if contract != nil && len(contract.Annotations) > 0 && contract.Annotations.IsSet(tagName) {
		return contract.Annotations.ValueInt(tagName, defaultValue...)
	}

	if project != nil && project.Annotations != nil {
		return project.Annotations.ValueInt(tagName, defaultValue...)
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return
}

func GetAnnotationValueBool(project *Project, contract *Contract, method *Method, variable *Variable, tagName string, defaultValue ...bool) (value bool) {

	if variable != nil && len(variable.Annotations) > 0 && variable.Annotations.IsSet(tagName) {
		return variable.Annotations.ValueBool(tagName, defaultValue...)
	}

	if sub := methodVariableAnnotations(method, variable); len(sub) > 0 && sub.IsSet(tagName) {
		return sub.ValueBool(tagName, defaultValue...)
	}

	if method != nil && len(method.Annotations) > 0 && method.Annotations.IsSet(tagName) {
		return method.Annotations.ValueBool(tagName, defaultValue...)
	}

	if contract != nil && len(contract.Annotations) > 0 && contract.Annotations.IsSet(tagName) {
		return contract.Annotations.ValueBool(tagName, defaultValue...)
	}

	if project != nil && project.Annotations != nil {
		return project.Annotations.ValueBool(tagName, defaultValue...)
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return
}

func IsAnnotationSet(project *Project, contract *Contract, method *Method, variable *Variable, tagName string) (found bool) {

	if variable != nil && len(variable.Annotations) > 0 {
		if variable.Annotations.IsSet(tagName) {
			return true
		}
	}

	if sub := methodVariableAnnotations(method, variable); len(sub) > 0 {
		if sub.IsSet(tagName) {
			return true
		}
	}

	if method != nil && len(method.Annotations) > 0 {
		if method.Annotations.IsSet(tagName) {
			return true
		}
	}

	if contract != nil && len(contract.Annotations) > 0 {
		if contract.Annotations.IsSet(tagName) {
			return true
		}
	}

	if project != nil && project.Annotations != nil {
		return project.Annotations.IsSet(tagName)
	}

	return
}
