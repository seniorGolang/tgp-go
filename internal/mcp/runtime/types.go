// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

const (
	ProtocolVersion = "2026-07-28"
	JSONRPCVersion  = "2.0"

	HeaderSessionID = "Mcp-Session-Id"

	MetaProtocolVersion    = "io.modelcontextprotocol/protocolVersion"
	MetaClientInfo         = "io.modelcontextprotocol/clientInfo"
	MetaClientCapabilities = "io.modelcontextprotocol/clientCapabilities"
	MetaServerInfo         = "io.modelcontextprotocol/serverInfo"
	MetaLogLevel           = "io.modelcontextprotocol/logLevel"
	MetaSubscriptionID     = "io.modelcontextprotocol/subscriptionId"

	ResultComplete      = "complete"
	ResultInputRequired = "input_required"
	ResultTask          = "task"
	CacheScopePublic    = "public"
	CacheScopePrivate   = "private"

	ExtSkills         = "io.modelcontextprotocol/skills"
	ExtTasks          = "io.modelcontextprotocol/tasks"
	ExtUI             = "io.modelcontextprotocol/ui"
	ExtOAuthCC        = "io.modelcontextprotocol/oauth-client-credentials"
	ExtEnterpriseAuth = "io.modelcontextprotocol/enterprise-managed-authorization"

	MIMEAppHTML = "text/html;profile=mcp-app"
	MIMEDir     = "inode/directory"

	ErrorInvalidRequest     = -32600
	ErrorMethodNotFound     = -32601
	ErrorInvalidParams      = -32602
	ErrorInternal           = -32603
	ErrorHeaderMismatch     = -32020
	ErrorMissingCapability  = -32021
	ErrorUnsupportedVersion = -32022
)

// SupportedProtocolVersions — реальные версии протокола, принимаемые
// сервером: диалект tgp и стандартные релизы рамки (план Н7.6 octoCPG).
var SupportedProtocolVersions = []string{
	ProtocolVersion,
	"2025-06-18",
	"2025-03-26",
	"2024-11-05",
}

// Implementation — имя и версия клиента/сервера.
type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Title   string `json:"title,omitempty"`
}

// ClientCapabilities — capabilities из request _meta.
type ClientCapabilities struct {
	Experimental map[string]any         `json:"experimental,omitempty"`
	Elicitation  *ElicitationCapability `json:"elicitation,omitempty"`
	Roots        *RootsCapability       `json:"roots,omitempty"`
	Sampling     *SamplingCapability    `json:"sampling,omitempty"`
	Extensions   map[string]any         `json:"extensions,omitempty"`
}

// ElicitationCapability — поддержка elicitation.
type ElicitationCapability struct {
	Form map[string]any `json:"form,omitempty"`
	URL  map[string]any `json:"url,omitempty"`
}

// RootsCapability — deprecated roots.
type RootsCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

// SamplingCapability — deprecated sampling.
type SamplingCapability struct{}

// ServerCapabilities — advertise в discover.
type ServerCapabilities struct {
	Experimental map[string]any         `json:"experimental,omitempty"`
	Extensions   map[string]any         `json:"extensions,omitempty"`
	Tools        *ToolsCapability       `json:"tools,omitempty"`
	Resources    *ResourcesCapability   `json:"resources,omitempty"`
	Prompts      *PromptsCapability     `json:"prompts,omitempty"`
	Completions  *CompletionsCapability `json:"completions,omitempty"`
}

// ToolsCapability — tools capability.
type ToolsCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

// ResourcesCapability — resources capability.
type ResourcesCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
	Subscribe   bool `json:"subscribe,omitempty"`
}

// PromptsCapability — prompts capability.
type PromptsCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

// CompletionsCapability — completion capability.
type CompletionsCapability struct{}

// RequestMeta — разобранный _meta запроса.
type RequestMeta struct {
	ProtocolVersion    string
	ClientInfo         *Implementation
	ClientCapabilities ClientCapabilities
	LogLevel           string
	ProgressToken      any
	Raw                map[string]any
}

// ToolIcon — иконка tool (wire icons[]).
type ToolIcon struct {
	Src      string   `json:"src"`
	MimeType string   `json:"mimeType,omitempty"`
	Sizes    []string `json:"sizes,omitempty"`
}

// JSONSchema — JSON Schema объект для tool input/output (MCP inline schema).
// AdditionalProperties — bool или JSONSchema (полиморфизм JSON Schema).
type JSONSchema struct {
	Type                 string                `json:"type,omitempty"`
	Description          string                `json:"description,omitempty"`
	Properties           map[string]JSONSchema `json:"properties,omitempty"`
	Required             []string              `json:"required,omitempty"`
	Items                *JSONSchema           `json:"items,omitempty"`
	AdditionalProperties any                   `json:"additionalProperties,omitempty"`
	Header               string                `json:"x-mcp-header,omitempty"`
}

// Tool — описание tool в tools/list.
type Tool struct {
	Name         string         `json:"name"`
	Title        string         `json:"title,omitempty"`
	Description  string         `json:"description,omitempty"`
	InputSchema  JSONSchema     `json:"inputSchema"`
	OutputSchema *JSONSchema    `json:"outputSchema,omitempty"`
	Annotations  map[string]any `json:"annotations,omitempty"`
	Icons        []ToolIcon     `json:"icons,omitempty"`
	Meta         map[string]any `json:"_meta,omitempty"`
}

// Resource — описание resource.
type Resource struct {
	URI         string         `json:"uri"`
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description,omitempty"`
	MimeType    string         `json:"mimeType,omitempty"`
	Size        int64          `json:"size,omitempty"`
	Meta        map[string]any `json:"_meta,omitempty"`
}

// ResourceTemplate — uri template.
type ResourceTemplate struct {
	URITemplate string `json:"uriTemplate"`
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// Prompt — описание prompt.
type Prompt struct {
	Name        string           `json:"name"`
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// PromptArgument — аргумент prompt.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// Дискриминаторы Content.type (закрытый union MCP).
const (
	ContentTypeText         = "text"
	ContentTypeImage        = "image"
	ContentTypeAudio        = "audio"
	ContentTypeResourceLink = "resource_link"
	ContentTypeResource     = "resource"
)

// Content — content block.
type Content struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	URI      string `json:"uri,omitempty"`
	Name     string `json:"name,omitempty"`
}

// ResourceContents — содержимое resource.
type ResourceContents struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	Blob     string `json:"blob,omitempty"`
}

// PromptMessage — сообщение prompt.
type PromptMessage struct {
	Role    string  `json:"role"`
	Content Content `json:"content"`
}

// CallToolResult — результат tools/call (complete | input_required | task).
type CallToolResult struct {
	ResultType        string         `json:"resultType"`
	Content           []Content      `json:"content,omitempty"`
	StructuredContent any            `json:"structuredContent,omitempty"`
	IsError           bool           `json:"isError,omitempty"`
	InputRequests     map[string]any `json:"inputRequests,omitempty"`
	RequestState      string         `json:"requestState,omitempty"`
	TaskID            string         `json:"taskId,omitempty"`
	Status            string         `json:"status,omitempty"`
	StatusMessage     string         `json:"statusMessage,omitempty"`
	CreatedAt         string         `json:"createdAt,omitempty"`
	LastUpdatedAt     string         `json:"lastUpdatedAt,omitempty"`
	TTLMs             *int64         `json:"ttlMs,omitempty"`
	PollIntervalMs    int            `json:"pollIntervalMs,omitempty"`
	Meta              map[string]any `json:"_meta,omitempty"`
}

// SkillFile — файл в манифесте skill.
type SkillFile struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// Skill — запись skills/list|get.
type Skill struct {
	URI         string         `json:"uri"`
	Frontmatter map[string]any `json:"frontmatter"`
	Resources   any            `json:"resources"` // []SkillFile или "dynamic"
}

// Task — состояние async task (ext-tasks).
type Task struct {
	TaskID         string         `json:"taskId"`
	Status         string         `json:"status"`
	StatusMessage  string         `json:"statusMessage,omitempty"`
	CreatedAt      string         `json:"createdAt"`
	LastUpdatedAt  string         `json:"lastUpdatedAt"`
	TTLMs          *int64         `json:"ttlMs"`
	PollIntervalMs int            `json:"pollIntervalMs,omitempty"`
	InputRequests  map[string]any `json:"inputRequests,omitempty"`
	Result         any            `json:"result,omitempty"`
	Error          any            `json:"error,omitempty"`
}

// ProtectedResource — RFC 9728 Protected Resource Metadata.
type ProtectedResource struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers,omitempty"`
	ScopesSupported        []string `json:"scopes_supported,omitempty"`
	BearerMethodsSupported []string `json:"bearer_methods_supported,omitempty"`
}

// DiscoverResult — server/discover.
type DiscoverResult struct {
	ResultType        string             `json:"resultType"`
	SupportedVersions []string           `json:"supportedVersions"`
	Capabilities      ServerCapabilities `json:"capabilities"`
	Instructions      string             `json:"instructions,omitempty"`
	TTLMs             int                `json:"ttlMs,omitempty"`
	CacheScope        string             `json:"cacheScope,omitempty"`
	Meta              map[string]any     `json:"_meta,omitempty"`
}

// InitializeResult — ответ initialize стандартной рамки протокола:
// согласованная версия, возможности и сведения сервера.
type InitializeResult struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ServerCapabilities `json:"capabilities"`
	ServerInfo      Implementation     `json:"serverInfo"`
	Instructions    string             `json:"instructions,omitempty"`
	Meta            map[string]any     `json:"_meta,omitempty"`
}
