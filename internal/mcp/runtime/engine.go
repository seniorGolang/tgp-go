// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"
)

// ToolFunc обрабатывает tools/call.
type ToolFunc func(ctx context.Context, name string, arguments json.RawMessage, meta RequestMeta) (result CallToolResult, err error)

// ResourceReadFunc читает resource.
type ResourceReadFunc func(ctx context.Context, uri string, meta RequestMeta) (contents []ResourceContents, err error)

// PromptGetFunc возвращает prompt messages.
type PromptGetFunc func(ctx context.Context, name string, arguments map[string]string, meta RequestMeta) (description string, messages []PromptMessage, err error)

// CompleteFunc обрабатывает completion/complete.
// refKey — уже извлечённый ключ маршрутизации (prompt name / resource uri).
type CompleteFunc func(ctx context.Context, refKey string, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext, meta RequestMeta) (completion Completion, err error)

// ResourcesListFunc — динамический resources/list.
type ResourcesListFunc func(ctx context.Context, cursor string, meta RequestMeta) (resources []Resource, nextCursor string, err error)

// Engine — MCP protocol engine (stdio + HTTP).
type Engine struct {
	Info          Implementation
	Capabilities  ServerCapabilities
	Instructions  string
	TTLMs         int
	CacheScope    string
	Supported     []string
	Path          string
	OriginAllow   map[string]struct{}
	StateKey      []byte
	Tools         []Tool
	Resources     []Resource
	Templates     []ResourceTemplate
	Prompts       []Prompt
	ToolHeaders   map[string]map[string]string // toolName -> jsonPath -> headerName
	CallTool      ToolFunc
	ReadResource  ResourceReadFunc
	GetPrompt     PromptGetFunc
	Complete      CompleteFunc
	ListResources ResourcesListFunc
	ListSkills    SkillsListFunc
	GetSkill      SkillGetFunc
	ListDirectory DirectoryListFunc
	Hub           *Hub
	Cancels       *CancelRegistry
	Authorize     func(token string) error
	ListPageSize  int // размер страницы tools/prompts/templates/static resources; 0 = без нарезки
	methods       map[string]func(context.Context, Message, RequestMeta, Emitter) error
	skills        skillSource
	tasks         TaskStore
	resourceMeta  *ProtectedResource
	sessMu        sync.Mutex
	sessions      map[string]context.CancelFunc // идентификатор сессии → отмена потока событий
}

// NewEngine создаёт server с дефолтами.
func NewEngine(info Implementation) (server *Engine) {

	server = &Engine{
		Info:        info,
		Supported:   append([]string{}, SupportedProtocolVersions...),
		TTLMs:       300000,
		CacheScope:  CacheScopePublic,
		Path:        "/mcp",
		Hub:         NewHub(),
		Cancels:     NewCancelRegistry(),
		ToolHeaders: map[string]map[string]string{},
		OriginAllow: map[string]struct{}{},
		sessions:    map[string]context.CancelFunc{},
	}
	server.methods = map[string]func(context.Context, Message, RequestMeta, Emitter) error{
		"initialize":               server.handleInitialize,
		"ping":                     server.handlePing,
		"server/discover":          server.handleDiscover,
		"tools/list":               server.handleToolsList,
		"tools/call":               server.handleToolsCall,
		"resources/list":           server.handleResourcesList,
		"resources/read":           server.handleResourcesRead,
		"resources/templates/list": server.handleTemplatesList,
		"prompts/list":             server.handlePromptsList,
		"prompts/get":              server.handlePromptsGet,
		"completion/complete":      server.handleComplete,
		"subscriptions/listen":     server.handleSubscribe,
		"notifications/cancelled":  server.handleCancelled,
	}
	return server
}

// NotifyToolsChanged публикует list_changed.
func (s *Engine) NotifyToolsChanged() {

	s.Hub.NotifyToolsListChanged()
}

// NotifyPromptsChanged публикует prompts list_changed.
func (s *Engine) NotifyPromptsChanged() {

	s.Hub.NotifyPromptsListChanged()
}

// NotifyResourcesChanged публикует resources list_changed.
func (s *Engine) NotifyResourcesChanged() {

	s.Hub.NotifyResourcesListChanged()
}

// NotifyResourceUpdated публикует resource updated.
func (s *Engine) NotifyResourceUpdated(uri string) {

	s.Hub.NotifyResourceUpdated(uri)
}

// Handle обрабатывает одно inbound message.
func (s *Engine) Handle(ctx context.Context, msg Message, emitter Emitter) (err error) {

	if msg.Method == "notifications/cancelled" {
		return s.handleCancelled(ctx, msg, RequestMeta{}, emitter)
	}
	if msg.IsNotification() {
		return nil // спека JSON-RPC/MCP: на нотификации не отвечают — ни результатом, ни ошибкой
	}
	meta, metaErr := ParseRequestMeta(msg.Params)
	if metaErr != nil {
		return s.replyError(emitter, msg.ID, InvalidParams(metaErr.Error(), nil))
	}
	if meta.ProtocolVersion != "" && !s.versionSupported(meta.ProtocolVersion) {
		return s.replyError(emitter, msg.ID, UnsupportedVersion(meta.ProtocolVersion, s.Supported))
	}
	handler, ok := s.methods[msg.Method]
	if !ok {
		return s.replyError(emitter, msg.ID, MethodNotFound(msg.Method))
	}
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.Cancels.Track(msg.ID, cancel)
	defer s.Cancels.Untrack(msg.ID)
	reqCtx = WithProgressSink(reqCtx, AttachProgress(emitter, meta.ProgressToken))
	if err = handler(reqCtx, msg, meta, emitter); err != nil {
		if protocol, ok := AsProtocolError(err); ok {
			return s.replyError(emitter, msg.ID, protocol)
		}
		return s.replyError(emitter, msg.ID, NewProtocolError(ErrorInternal, err.Error(), nil))
	}
	return nil
}

func (s *Engine) replyError(emitter Emitter, id json.RawMessage, protocol *ProtocolError) (err error) {

	msg := NewErrorMessage(id, protocol.Code, protocol.Message, protocol.Data)
	return emitter.Result(msg)
}

func (s *Engine) replyResult(emitter Emitter, id json.RawMessage, result any) (err error) {

	msg, err := NewResultMessage(id, result)
	if err != nil {
		return err
	}
	return emitter.Result(msg)
}

func (s *Engine) withServerMeta(meta map[string]any) (out map[string]any) {

	out = map[string]any{}
	maps.Copy(out, meta)
	out[MetaServerInfo] = s.Info
	return out
}

func (s *Engine) handleDiscover(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	result := DiscoverResult{
		ResultType:        ResultComplete,
		SupportedVersions: append([]string{}, s.Supported...),
		Capabilities:      s.Capabilities,
		Instructions:      s.Instructions,
		TTLMs:             s.TTLMs,
		CacheScope:        s.CacheScope,
		Meta:              s.withServerMeta(nil),
	}
	return s.replyResult(emitter, msg.ID, result)
}

// handleInitialize — стандартная рамка протокола (план Н7.6): согласование
// версии и возможностей. Клиент просит версию — известная возвращается,
// неизвестная — сервер отвечает своей новейшей.
func (s *Engine) handleInitialize(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	var params struct {
		ProtocolVersion string             `json:"protocolVersion"`
		Capabilities    ClientCapabilities `json:"capabilities"`
		ClientInfo      Implementation     `json:"clientInfo"`
	}
	if len(msg.Params) > 0 && string(msg.Params) != "null" {
		if err = json.Unmarshal(msg.Params, &params); err != nil {
			return InvalidParams("invalid initialize params", nil)
		}
	}
	version := params.ProtocolVersion
	if version == "" {
		version = meta.ProtocolVersion
	}
	if version == "" || !s.versionSupported(version) {
		version = s.latestVersion()
	}
	return s.replyResult(emitter, msg.ID, InitializeResult{
		ProtocolVersion: version,
		Capabilities:    s.Capabilities,
		ServerInfo:      s.Info,
		Instructions:    s.Instructions,
	})
}

// handlePing — проверка живости соединения: пустой результат.
func (s *Engine) handlePing(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	return s.replyResult(emitter, msg.ID, EmptyResult{ResultType: ResultComplete})
}

// versionSupported сообщает, что версия протокола принимается сервером.
func (s *Engine) versionSupported(version string) (ok bool) {

	return slices.Contains(s.Supported, version)
}

// latestVersion — новейшая версия протокола сервера.
func (s *Engine) latestVersion() (version string) {

	version = s.Supported[0]
	return version
}

// startSession открывает сессию стандартной рамки: случайный идентификатор,
// поток событий пока не открыт.
func (s *Engine) startSession() (id string) {

	raw := make([]byte, 16)
	if _, randErr := rand.Read(raw); randErr != nil {
		return ""
	}
	sessionID := hex.EncodeToString(raw)
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	s.sessions[sessionID] = nil
	return sessionID
}

// sessionAlive сообщает, что сессия открыта.
func (s *Engine) sessionAlive(sessionID string) (alive bool) {

	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	_, alive = s.sessions[sessionID]
	return alive
}

// attachStream привязывает отмену потока событий к сессии.
func (s *Engine) attachStream(sessionID string, cancel context.CancelFunc) {

	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	s.sessions[sessionID] = cancel
}

// closeSession закрывает сессию: поток событий отменяется; сессии нет —
// false (клиент инициализирует заново).
func (s *Engine) closeSession(sessionID string) (closed bool) {

	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	cancel, alive := s.sessions[sessionID]
	if !alive {
		return false
	}
	delete(s.sessions, sessionID)
	if cancel != nil {
		cancel()
	}
	return true
}

func (s *Engine) handleToolsList(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	var params struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	tools := append([]Tool{}, s.Tools...)
	sort.SliceStable(tools, func(i int, j int) bool {
		return tools[i].Name < tools[j].Name
	})
	var start, end int
	var next string
	if start, end, next, err = PageBounds(len(tools), params.Cursor, s.listPageSize()); err != nil {
		return err
	}
	return s.replyResult(emitter, msg.ID, ListToolsResult{
		ResultType: ResultComplete,
		Tools:      tools[start:end],
		NextCursor: next,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleToolsCall(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		Name           string          `json:"name"`
		Arguments      json.RawMessage `json:"arguments"`
		InputResponses map[string]any  `json:"inputResponses"`
		RequestState   string          `json:"requestState"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil {
		return InvalidParams("invalid tools/call params", nil)
	}
	if params.Name == "" {
		return InvalidParams("tools/call requires name", nil)
	}
	if s.CallTool == nil {
		return MethodNotFound("tools/call")
	}
	if len(params.InputResponses) > 0 || params.RequestState != "" {
		ctx = WithInput(ctx, InputBundle{Responses: params.InputResponses, State: params.RequestState})
	}
	var result CallToolResult
	if result, err = s.CallTool(ctx, params.Name, params.Arguments, meta); err != nil {
		if required, ok := AsInputRequired(err); ok {
			if err = RequireCapabilitiesForInput(meta, required); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
				return err
			}
			result = CallToolResultFromInputRequired(required)
			result.Meta = s.withServerMeta(nil)
			return s.replyResult(emitter, msg.ID, result)
		}
		return err
	}
	if result.ResultType == ResultTask {
		if err = s.requireTaskExtension(meta); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
			return err
		}
		result.Meta = s.withServerMeta(result.Meta)
		return s.replyResult(emitter, msg.ID, result)
	}
	if result.ResultType == ResultInputRequired {
		if err = RequireCapabilitiesForInput(meta, &InputRequired{Requests: result.InputRequests, State: result.RequestState}); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
			return err
		}
	}
	if result.ResultType == "" {
		result.ResultType = ResultComplete
	}
	result.Meta = s.withServerMeta(result.Meta)
	return s.replyResult(emitter, msg.ID, result)
}

func (s *Engine) handleResourcesList(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	var resources []Resource
	var next string
	if s.ListResources != nil {
		if resources, next, err = s.ListResources(ctx, params.Cursor, meta); err != nil {
			return err
		}
	} else {
		resources = append([]Resource{}, s.Resources...)
		sort.SliceStable(resources, func(i int, j int) bool {
			return resources[i].URI < resources[j].URI
		})
		var start, end int
		if start, end, next, err = PageBounds(len(resources), params.Cursor, s.listPageSize()); err != nil {
			return err
		}
		resources = resources[start:end]
	}
	return s.replyResult(emitter, msg.ID, ListResourcesResult{
		ResultType: ResultComplete,
		Resources:  resources,
		NextCursor: next,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleResourcesRead(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		URI            string         `json:"uri"`
		InputResponses map[string]any `json:"inputResponses"`
		RequestState   string         `json:"requestState"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.URI == "" {
		return InvalidParams("resources/read requires uri", nil)
	}
	if s.ReadResource == nil {
		return MethodNotFound("resources/read")
	}
	if len(params.InputResponses) > 0 || params.RequestState != "" {
		ctx = WithInput(ctx, InputBundle{Responses: params.InputResponses, State: params.RequestState})
	}
	var contents []ResourceContents
	if contents, err = s.ReadResource(ctx, params.URI, meta); err != nil {
		if required, ok := AsInputRequired(err); ok {
			if err = RequireCapabilitiesForInput(meta, required); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
				return err
			}
			result := CallToolResultFromInputRequired(required)
			result.Meta = s.withServerMeta(nil)
			return s.replyResult(emitter, msg.ID, result)
		}
		return err
	}
	if contents == nil {
		contents = []ResourceContents{}
	}
	return s.replyResult(emitter, msg.ID, ReadResourceResult{
		ResultType: ResultComplete,
		Contents:   contents,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleTemplatesList(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	var params struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	templates := append([]ResourceTemplate{}, s.Templates...)
	sort.SliceStable(templates, func(i int, j int) bool {
		return templates[i].URITemplate < templates[j].URITemplate
	})
	var start, end int
	var next string
	if start, end, next, err = PageBounds(len(templates), params.Cursor, s.listPageSize()); err != nil {
		return err
	}
	return s.replyResult(emitter, msg.ID, ListTemplatesResult{
		ResultType:        ResultComplete,
		ResourceTemplates: templates[start:end],
		NextCursor:        next,
		TTLMs:             s.TTLMs,
		CacheScope:        s.CacheScope,
		Meta:              s.withServerMeta(nil),
	})
}

func (s *Engine) handlePromptsList(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	var params struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	prompts := append([]Prompt{}, s.Prompts...)
	sort.SliceStable(prompts, func(i int, j int) bool {
		return prompts[i].Name < prompts[j].Name
	})
	var start, end int
	var next string
	if start, end, next, err = PageBounds(len(prompts), params.Cursor, s.listPageSize()); err != nil {
		return err
	}
	return s.replyResult(emitter, msg.ID, ListPromptsResult{
		ResultType: ResultComplete,
		Prompts:    prompts[start:end],
		NextCursor: next,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) listPageSize() (size int) {

	if s == nil || s.ListPageSize <= 0 {
		return defaultListPageSize
	}
	return s.ListPageSize
}

func (s *Engine) handlePromptsGet(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		Name           string            `json:"name"`
		Arguments      map[string]string `json:"arguments"`
		InputResponses map[string]any    `json:"inputResponses"`
		RequestState   string            `json:"requestState"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.Name == "" {
		return InvalidParams("prompts/get requires name", nil)
	}
	if s.GetPrompt == nil {
		return MethodNotFound("prompts/get")
	}
	if len(params.InputResponses) > 0 || params.RequestState != "" {
		ctx = WithInput(ctx, InputBundle{Responses: params.InputResponses, State: params.RequestState})
	}
	var description string
	var messages []PromptMessage
	if description, messages, err = s.GetPrompt(ctx, params.Name, params.Arguments, meta); err != nil {
		if required, ok := AsInputRequired(err); ok {
			if err = RequireCapabilitiesForInput(meta, required); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
				return err
			}
			result := CallToolResultFromInputRequired(required)
			result.Meta = s.withServerMeta(nil)
			return s.replyResult(emitter, msg.ID, result)
		}
		return err
	}
	return s.replyResult(emitter, msg.ID, GetPromptResult{
		ResultType:  ResultComplete,
		Description: description,
		Messages:    messages,
		Meta:        s.withServerMeta(nil),
	})
}

func (s *Engine) handleComplete(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		Ref      CompletionRef    `json:"ref"`
		Argument CompleteArgument `json:"argument"`
		Context  CompleteContext  `json:"context"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil {
		return InvalidParams("invalid completion/complete params", nil)
	}
	if s.Complete == nil {
		return MethodNotFound("completion/complete")
	}
	var refKey string
	if refKey, err = ResolveCompletionRefKey(params.Ref); err != nil {
		return err
	}
	var completion Completion
	if completion, err = s.Complete(ctx, refKey, params.Ref, params.Argument, params.Context, meta); err != nil {
		return err
	}
	if completion.Values == nil {
		completion.Values = []string{}
	}
	return s.replyResult(emitter, msg.ID, CompleteResult{
		ResultType: ResultComplete,
		Completion: completion,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleSubscribe(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = meta
	var params struct {
		Notifications SubscriptionFilter `json:"notifications"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	acked := params.Notifications
	if s.Capabilities.Tools == nil || !s.Capabilities.Tools.ListChanged {
		acked.ToolsListChanged = false
	}
	if s.Capabilities.Prompts == nil || !s.Capabilities.Prompts.ListChanged {
		acked.PromptsListChanged = false
	}
	if s.Capabilities.Resources == nil {
		acked.ResourcesListChanged = false
		acked.ResourceSubscriptions = nil
	} else {
		if !s.Capabilities.Resources.ListChanged {
			acked.ResourcesListChanged = false
		}
		if !s.Capabilities.Resources.Subscribe {
			acked.ResourceSubscriptions = nil
		}
	}
	if s.Capabilities.Extensions == nil || s.Capabilities.Extensions[ExtTasks] == nil {
		acked.TaskSubscriptions = nil
	}
	ackParams := map[string]any{
		"notifications": acked,
		"_meta":         map[string]any{MetaSubscriptionID: jsonRawAsAny(msg.ID)},
	}
	var ack Message
	if ack, err = NewNotification("notifications/subscriptions/acknowledged", ackParams); err != nil {
		return err
	}
	if err = emitter.Notify(ack); err != nil { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		return err
	}
	sub := &Subscription{
		ID:     msg.ID,
		Filter: acked,
		Send: func(notification Message) error {
			return emitter.Notify(notification)
		},
	}
	s.Hub.Add(sub)
	defer s.Hub.Remove(msg.ID)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return s.replyResult(emitter, msg.ID, EmptyResult{
				ResultType: ResultComplete,
				Meta:       map[string]any{MetaSubscriptionID: jsonRawAsAny(msg.ID)},
			})
		case <-ticker.C:
			if hb, ok := emitter.(interface {
				Heartbeat() error
			}); ok {
				_ = hb.Heartbeat()
			}
		}
	}
}

func (s *Engine) handleCancelled(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = ctx
	_ = meta
	_ = emitter
	var params struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil {
		return nil //nolint:nilerr // невалидный notifications/cancelled игнорируем по протоколу
	}
	s.Cancels.Cancel(params.RequestID)
	return nil
}

// EnsureCapabilities выставляет capabilities по каталогу.
func (s *Engine) EnsureCapabilities(listChanged bool) {

	if len(s.Tools) > 0 || s.CallTool != nil {
		s.Capabilities.Tools = &ToolsCapability{ListChanged: listChanged}
	}
	if len(s.Resources) > 0 || len(s.Templates) > 0 || s.ReadResource != nil || s.ListResources != nil {
		s.Capabilities.Resources = &ResourcesCapability{ListChanged: listChanged, Subscribe: listChanged}
	}
	if len(s.Prompts) > 0 || s.GetPrompt != nil {
		s.Capabilities.Prompts = &PromptsCapability{ListChanged: listChanged}
	}
	if s.Complete != nil {
		s.Capabilities.Completions = &CompletionsCapability{}
	}
}

// ValidateOrigin проверяет Origin header (DNS rebinding): пустой Origin допустим;
// непустой без allowlist или вне allowlist — запрещён.
func (s *Engine) ValidateOrigin(origin string) (err error) {

	if origin == "" {
		return nil
	}
	if len(s.OriginAllow) == 0 {
		return errors.New("origin not allowed")
	}
	if _, ok := s.OriginAllow[origin]; ok {
		return nil
	}
	return errors.New("origin not allowed")
}
