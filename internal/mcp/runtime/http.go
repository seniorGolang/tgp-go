// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxHTTPBody = 1 << 20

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
	if !strings.Contains(strings.ToLower(request.Header.Get("Content-Type")), "application/json") {
		writeHTTPError(writer, http.StatusUnsupportedMediaType, NewErrorMessage(nil, ErrorInvalidRequest, "Content-Type must be application/json", nil))
		return
	}
	subject := ""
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
		subject = subjectHash(token)
	}
	body, err := io.ReadAll(io.LimitReader(request.Body, maxHTTPBody+1))
	if err != nil {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "failed to read body", nil))
		return
	}
	if len(body) > maxHTTPBody {

		writeHTTPError(writer, http.StatusRequestEntityTooLarge, NewErrorMessage(nil, ErrorInvalidRequest, "request body exceeds 1 MiB", nil))
		return
	}
	msgs, batch, decodeErr := DecodeMessages(body)
	if decodeErr != nil {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, decodeErr.Error(), nil))
		return
	}
	sessionID := request.Header.Get(HeaderSessionID)
	if sessionID != "" && !s.sessionAlive(sessionID, subject) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found: initialize again", nil))
		return
	}
	if batch {
		s.serveHTTPBatch(writer, request, sessionID, msgs)
		return
	}
	msg := msgs[0]
	if msg.IsNotification() && msg.Method != "" {

		notificationCtx := request.Context()
		if sessionID != "" {
			notificationCtx = WithConnScope(notificationCtx, sessionID)
		}
		_ = s.Handle(notificationCtx, msg, discardEmitter{})
		writer.WriteHeader(http.StatusAccepted)
		return
	}
	if protocol := s.messageHeaderProtocol(request, msg); protocol != nil {
		writeHTTPError(writer, httpStatusForCode(protocol.Code), NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
		return
	}
	if msg.Method == "initialize" {
		if newSessionID := s.startSession(subject); newSessionID != "" {
			writer.Header().Set(HeaderSessionID, newSessionID)
		}
	}
	writer.Header().Set("Cache-Control", s.cacheControlHeader())
	requestCtx := request.Context()
	if sessionID != "" {
		requestCtx = WithConnScope(requestCtx, sessionID)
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
	ctx := requestCtx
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

func (s *Engine) cacheControlHeader() (value string) {

	maxAge := int(s.sessionTTL() / time.Second)
	if s.CacheScope == CacheScopePrivate {
		return "private,max-age=" + strconv.Itoa(maxAge)
	}
	return "public,max-age=" + strconv.Itoa(maxAge)
}

func (s *Engine) messageHeaderProtocol(request *http.Request, msg Message) (protocol *ProtocolError) {

	meta, metaErr := ParseRequestMeta(msg.Params)
	if metaErr != nil {
		return InvalidParams(metaErr.Error(), nil)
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
	if err := ValidateRequestHeaders(request.Header, msg, meta, paramHeaders); err != nil {
		if protocol, ok := AsProtocolError(err); ok {
			return protocol
		}
		return HeaderMismatch(err.Error())
	}
	if meta.ProtocolVersion != "" && !s.versionSupported(meta.ProtocolVersion) {
		return UnsupportedVersion(meta.ProtocolVersion, s.Supported)
	}
	if _, ok := s.methods[msg.Method]; !ok {
		return MethodNotFound(msg.Method)
	}
	return nil
}

func (s *Engine) serveHTTPBatch(writer http.ResponseWriter, request *http.Request, sessionID string, msgs []Message) {

	ctx := request.Context()
	if sessionID != "" {
		ctx = WithConnScope(ctx, sessionID)
	}
	notificationOnly := true
	for _, msg := range msgs {
		if !msg.IsNotification() {
			notificationOnly = false
			break
		}
	}
	if notificationOnly {
		for _, msg := range msgs {
			_ = s.Handle(ctx, msg, discardEmitter{})
		}
		writer.WriteHeader(http.StatusAccepted)
		return
	}
	writer.Header().Set("Cache-Control", s.cacheControlHeader())
	sse, sseErr := NewSSEEmitter(writer)
	if sseErr != nil {
		writeHTTPError(writer, http.StatusInternalServerError, NewErrorMessage(nil, ErrorInternal, sseErr.Error(), nil))
		return
	}
	emitter := batchEmitter{SSEEmitter: sse}
	for _, msg := range msgs {
		if msg.IsNotification() {
			_ = s.Handle(ctx, msg, discardEmitter{})
			continue
		}
		if protocol := s.messageHeaderProtocol(request, msg); protocol != nil {
			_ = emitter.Notify(NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
			continue
		}
		_ = s.Handle(ctx, msg, emitter)
	}
	_ = sse.Close()
}

func (s *Engine) serveStream(writer http.ResponseWriter, request *http.Request) {

	if err := s.ValidateOrigin(request.Header.Get("Origin")); err != nil {
		writeHTTPError(writer, http.StatusForbidden, NewErrorMessage(nil, ErrorInvalidRequest, "forbidden origin", nil))
		return
	}
	if !WantSSE(request.Header.Get("Accept")) {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "Accept must include text/event-stream", nil))
		return
	}
	subject := ""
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
		subject = subjectHash(token)
	}
	sessionID := request.Header.Get(HeaderSessionID)
	if sessionID == "" {

		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "missing Mcp-Session-Id", nil))
		return
	}
	if !s.sessionAlive(sessionID, subject) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found: initialize again", nil))
		return
	}
	if !s.acquireActiveStream() {
		writeHTTPError(writer, http.StatusServiceUnavailable, NewErrorMessage(nil, ErrorInvalidRequest, "too many active streams", nil))
		return
	}
	defer s.releaseActiveStream()
	ctx := WithConnScope(request.Context(), sessionID)
	var cancel context.CancelFunc
	ctx, cancel = context.WithCancel(ctx)
	defer cancel()

	handle := &streamHandle{cancel: cancel}
	alive, busy := s.attachIfAlive(sessionID, subject, handle)
	if !alive {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found: initialize again", nil))
		return
	}
	if busy {
		writeHTTPError(writer, http.StatusConflict, NewErrorMessage(nil, ErrorInvalidRequest, "another event stream is active for this session", nil))
		return
	}
	defer s.detachIfAlive(sessionID, handle)
	sse, sseErr := NewSSEEmitter(writer)
	if sseErr != nil {
		writeHTTPError(writer, http.StatusInternalServerError, NewErrorMessage(nil, ErrorInternal, sseErr.Error(), nil))
		return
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

func (s *Engine) serveDelete(writer http.ResponseWriter, request *http.Request) {

	if err := s.ValidateOrigin(request.Header.Get("Origin")); err != nil {
		writeHTTPError(writer, http.StatusForbidden, NewErrorMessage(nil, ErrorInvalidRequest, "forbidden origin", nil))
		return
	}

	subject := ""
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
		subject = subjectHash(token)
	}
	sessionID := request.Header.Get(HeaderSessionID)
	if sessionID == "" {
		writeHTTPError(writer, http.StatusBadRequest, NewErrorMessage(nil, ErrorInvalidRequest, "missing Mcp-Session-Id", nil))
		return
	}
	if !s.closeSession(sessionID, subject) {
		writeHTTPError(writer, http.StatusNotFound, NewErrorMessage(nil, ErrorInvalidRequest, "session not found", nil))
		return
	}
	writer.WriteHeader(http.StatusOK)
}

func (s *Engine) acquireActiveStream() (ok bool) {

	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	if s.activeStreams >= s.maxActiveStreams() {
		return false
	}
	s.activeStreams++
	return true
}

func (s *Engine) releaseActiveStream() {

	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	if s.activeStreams > 0 {
		s.activeStreams--
	}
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
