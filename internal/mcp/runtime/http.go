// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// Handler возвращает http.Handler Streamable HTTP MCP endpoint.
func (s *Engine) Handler() (handler http.Handler) {

	mux := http.NewServeMux()
	path := s.Path
	if path == "" {
		path = "/mcp"
	}
	mux.HandleFunc(path, s.serveHTTP)
	mux.HandleFunc("/.well-known/oauth-protected-resource", s.serveProtectedResource)
	if path != "/" && path != "" {
		mux.HandleFunc(strings.TrimRight(path, "/")+"/.well-known/oauth-protected-resource", s.serveProtectedResource)
	}
	return mux
}

func (s *Engine) serveHTTP(writer http.ResponseWriter, request *http.Request) {

	if request.Method == http.MethodGet {
		s.serveStream(writer, request)
		return
	}
	if request.Method == http.MethodDelete {
		s.serveDelete(writer, request)
		return
	}
	if request.Method != http.MethodPost {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err := s.ValidateOrigin(request.Header.Get("Origin")); err != nil {
		writeHTTPError(writer, http.StatusForbidden, NewErrorMessage(nil, ErrorInvalidRequest, "forbidden origin", nil))
		return
	}
	if !AcceptOK(request.Header.Get("Accept")) {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "Accept must include application/json and text/event-stream", nil))
		return
	}
	if s.Authorize != nil {
		token := bearerToken(request.Header.Get("Authorization"))
		if token == "" {
			writer.Header().Set("WWW-Authenticate", s.wwwAuthenticate())
			writeHTTPError(writer, http.StatusUnauthorized, NewErrorMessage(nil, ErrorInvalidRequest, "authorization required", nil))
			return
		}
		if authErr := s.Authorize(token); authErr != nil {
			writer.Header().Set("WWW-Authenticate", s.wwwAuthenticate())
			writeHTTPError(writer, http.StatusUnauthorized, NewErrorMessage(nil, ErrorInvalidRequest, authErr.Error(), nil))
			return
		}
	}
	body, err := io.ReadAll(io.LimitReader(request.Body, 1<<20))
	if err != nil {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "failed to read body", nil))
		return
	}
	msg, err := DecodeMessage(body)
	if err != nil {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, err.Error(), nil))
		return
	}
	if msg.IsNotification() && msg.Method != "" {
		if msg.Method == "notifications/cancelled" || msg.Method == "notifications/initialized" {
			_ = s.Handle(request.Context(), msg, discardEmitter{})
		}
		writer.WriteHeader(http.StatusAccepted)
		return
	}
	meta, metaErr := ParseRequestMeta(msg.Params)
	if metaErr != nil {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(msg.ID, ErrorInvalidParams, metaErr.Error(), nil))
		return
	}
	if sessionID := request.Header.Get(HeaderSessionID); sessionID != "" && !s.sessionAlive(sessionID) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(msg.ID, ErrorInvalidRequest, "session not found: initialize again", nil))
		return
	}
	paramHeaders := map[string]string{}
	if msg.Method == "tools/call" {
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		_ = json.Unmarshal(msg.Params, &params)
		if paths := s.ToolHeaders[params.Name]; len(paths) > 0 {
			paramHeaders, _ = ParamHeadersFromArguments(params.Arguments, paths)
		}
	}
	if err = ValidateRequestHeaders(request.Header, msg, meta, paramHeaders); err != nil {
		protocol, _ := AsProtocolError(err)
		if protocol == nil {
			protocol = HeaderMismatch(err.Error())
		}
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
		return
	}
	if meta.ProtocolVersion != "" && !s.versionSupported(meta.ProtocolVersion) {
		protocol := UnsupportedVersion(meta.ProtocolVersion, s.Supported)
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
		return
	}
	if _, ok := s.methods[msg.Method]; !ok {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(msg.ID, ErrorMethodNotFound, "Method not found: "+msg.Method, nil))
		return
	}
	if msg.Method == "initialize" {
		if sessionID := s.startSession(); sessionID != "" {
			writer.Header().Set(HeaderSessionID, sessionID)
		}
	}
	useSSE := msg.Method == "subscriptions/listen" || PreferSSE(request.Header.Get("Accept"))
	var emitter Emitter
	if useSSE {
		var sse *SSEEmitter
		if sse, err = NewSSEEmitter(writer); err != nil {
			writeHTTPError(writer, http.StatusInternalServerError, NewErrorMessage(msg.ID, ErrorInternal, err.Error(), nil))
			return
		}
		emitter = sse
	} else {
		emitter = NewJSONEmitter(writer)
	}
	ctx := request.Context()
	if err = s.Handle(ctx, msg, emitter); err != nil {
		if protocol, ok := AsProtocolError(err); ok {
			if !useSSE {
				writeHTTPError(writer, httpStatusForCode(protocol.Code), NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
				return
			}
			_ = emitter.Result(NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
			return
		}
		if !useSSE {
			writeHTTPError(writer, http.StatusInternalServerError, NewErrorMessage(msg.ID, ErrorInternal, err.Error(), nil))
			return
		}
		_ = emitter.Result(NewErrorMessage(msg.ID, ErrorInternal, err.Error(), nil))
	}
}

// serveStream открывает поток событий сессии (план Н7.6): клиент слушает
// server-initiated сообщения; поток живёт с пульсом до разрыва соединения
// или закрытия сессии DELETE-запросом.
func (s *Engine) serveStream(writer http.ResponseWriter, request *http.Request) {

	if err := s.ValidateOrigin(request.Header.Get("Origin")); err != nil {
		writeHTTPError(writer, http.StatusForbidden, NewErrorMessage(nil, ErrorInvalidRequest, "forbidden origin", nil))
		return
	}
	if !WantSSE(request.Header.Get("Accept")) {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "Accept must include text/event-stream", nil))
		return
	}
	if s.Authorize != nil {
		token := bearerToken(request.Header.Get("Authorization"))
		if token == "" {
			writer.Header().Set("WWW-Authenticate", s.wwwAuthenticate())
			writeHTTPError(writer, http.StatusUnauthorized, NewErrorMessage(nil, ErrorInvalidRequest, "authorization required", nil))
			return
		}
		if authErr := s.Authorize(token); authErr != nil {
			writer.Header().Set("WWW-Authenticate", s.wwwAuthenticate())
			writeHTTPError(writer, http.StatusUnauthorized, NewErrorMessage(nil, ErrorInvalidRequest, authErr.Error(), nil))
			return
		}
	}
	sessionID := request.Header.Get(HeaderSessionID)
	if sessionID != "" && !s.sessionAlive(sessionID) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found: initialize again", nil))
		return
	}
	var sse *SSEEmitter
	var err error
	if sse, err = NewSSEEmitter(writer); err != nil {
		writeHTTPError(writer, http.StatusInternalServerError, NewErrorMessage(nil, ErrorInternal, err.Error(), nil))
		return
	}
	ctx := request.Context()
	if sessionID != "" {
		var cancel context.CancelFunc
		if ctx, cancel = context.WithCancel(ctx); cancel != nil {
			defer cancel()
			s.attachStream(sessionID, cancel)
		}
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = sse.Close()
			return
		case <-ticker.C:
			if heartbeatErr := sse.Heartbeat(); heartbeatErr != nil {
				_ = sse.Close()
				return
			}
		}
	}
}

// serveDelete закрывает сессию стандартной рамки: поток событий завершён,
// идентификатор снят (план Н7.6).
func (s *Engine) serveDelete(writer http.ResponseWriter, request *http.Request) {

	if err := s.ValidateOrigin(request.Header.Get("Origin")); err != nil {
		writeHTTPError(writer, http.StatusForbidden, NewErrorMessage(nil, ErrorInvalidRequest, "forbidden origin", nil))
		return
	}
	sessionID := request.Header.Get(HeaderSessionID)
	if sessionID == "" {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "missing Mcp-Session-Id", nil))
		return
	}
	if !s.closeSession(sessionID) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found", nil))
		return
	}
	writer.WriteHeader(http.StatusOK)
}

func httpStatusForCode(code int) (status int) {

	switch code {
	case ErrorMethodNotFound:
		return http.StatusNotFound
	case ErrorHeaderMismatch, ErrorMissingCapability, ErrorUnsupportedVersion, ErrorInvalidParams, ErrorInvalidRequest:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeHTTPError(writer http.ResponseWriter, status int, msg Message) {

	data, err := EncodeMessage(msg)
	if err != nil {
		http.Error(writer, err.Error(), status)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = writer.Write(data)
}

type discardEmitter struct{}

func (discardEmitter) Notify(Message) error  { return nil }
func (discardEmitter) Result(Message) error  { return nil }
func (discardEmitter) Close() error          { return nil }

// AcceptOK проверяет Accept header содержит json и event-stream.
func AcceptOK(accept string) (ok bool) {

	hasJSON := containsToken(accept, "application/json") || strings.Contains(accept, "*/*")
	hasSSE := containsToken(accept, "text/event-stream") || strings.Contains(accept, "*/*")
	return hasJSON && hasSSE
}

func bearerToken(header string) (token string) {

	header = strings.TrimSpace(header)
	if len(header) < 8 {
		return ""
	}
	if !strings.EqualFold(header[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(header[7:])
}
