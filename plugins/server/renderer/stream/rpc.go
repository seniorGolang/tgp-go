// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	Version                = "2.0"
	MethodStream           = "$/stream"
	MethodStreamEnd        = "$/stream.end"
	MethodCancel           = "$/cancel"
	DefaultMaxOpenStreams  = 64
	DefaultIncomingBuffer  = 32
	incomingBufferOverflow = "incoming buffer overflow"
	parseError             = -32700
	invalidRequestError    = -32600
	methodNotFoundError    = -32601
	InvalidParamsError     = -32602
	internalError          = -32603
	serverError            = -32000
)

type Message struct {
	ID      json.RawMessage `json:"id,omitempty"`
	Version string          `json:"jsonrpc"`
	Method  string          `json:"method,omitempty"`
	Error   *Error          `json:"error,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type ChunkParams struct {
	ID   json.RawMessage `json:"id"`
	Seq  int64           `json:"seq"`
	Item json.RawMessage `json:"item"`
}

type EndParams struct {
	ID json.RawMessage `json:"id"`
}

type CancelParams struct {
	ID json.RawMessage `json:"id"`
}

type Conn interface {
	ReadJSON(v any) (err error)
	WriteJSON(v any) (err error)
	Close() (err error)
}

type writeDeadliner interface {
	SetWriteDeadline(deadline time.Time) (err error)
}

type Handler func(ctx context.Context, req Message, sess *Session) (result json.RawMessage, err error)

type Session struct {
	conn           Conn
	handlers       map[string]Handler
	mu             sync.Mutex
	streams        map[string]*openStream
	writeMu        sync.Mutex
	closed         atomic.Bool
	maxOpenStreams int
	incomingBuffer int
	writeTimeout   time.Duration
}

type openStream struct {
	ctx       context.Context
	cancel    context.CancelFunc
	in        chan json.RawMessage
	inMu      sync.Mutex
	inClosed  bool
	finalized atomic.Bool
	seq       atomic.Int64
}

func (st *openStream) claimFinal() (ok bool) {

	return st.finalized.CompareAndSwap(false, true)
}

func NewSession(conn Conn, handlers map[string]Handler, maxOpenStreams int, writeTimeout time.Duration) (sess *Session) {

	if maxOpenStreams <= 0 {
		maxOpenStreams = DefaultMaxOpenStreams
	}
	sess = &Session{
		conn:           conn,
		handlers:       handlers,
		streams:        make(map[string]*openStream),
		maxOpenStreams: maxOpenStreams,
		incomingBuffer: DefaultIncomingBuffer,
		writeTimeout:   writeTimeout,
	}
	return
}

func (s *Session) Serve(ctx context.Context) {

	defer s.Close()
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			s.Close()
		case <-stop:
		}
	}()
	for {
		if ctx.Err() != nil {
			return
		}
		var msg Message
		if err := s.conn.ReadJSON(&msg); err != nil {
			return
		}
		s.dispatch(ctx, msg)
	}
}

type liveConn interface {
	SetReadDeadline(deadline time.Time) (err error)
	SetPongHandler(handler func(appData string) (err error))
	WriteControl(code int, data []byte, deadline time.Time) (err error)
}

const (
	pingControl = 0x9

	DefaultPongWait = 60 * time.Second
)

func (s *Session) ServeLive(ctx context.Context, pongWait time.Duration) {

	live, ok := s.conn.(liveConn)
	if !ok {
		s.Serve(ctx)
		return
	}
	if pongWait <= 0 {
		pongWait = DefaultPongWait
	}
	pingPeriod := pongWait / 2
	if pingPeriod <= 0 {
		pingPeriod = time.Second
	}
	if err := live.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}
	live.SetPongHandler(func(string) (err error) {
		return live.SetReadDeadline(time.Now().Add(pongWait))
	})
	stop := make(chan struct{})
	defer close(stop)
	go s.pingLoop(ctx, live, pingPeriod, stop)
	s.Serve(ctx)
}

func (s *Session) pingLoop(ctx context.Context, live liveConn, period time.Duration, stop <-chan struct{}) {

	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-stop:
			return
		case <-ticker.C:
			if err := live.WriteControl(pingControl, nil, time.Now().Add(period)); err != nil {
				s.Close()
				return
			}
		}
	}
}

func (s *Session) Close() {

	if !s.closed.CompareAndSwap(false, true) {
		return
	}
	s.mu.Lock()
	for _, st := range s.streams {
		st.cancel()
		s.closeIncoming(st)
	}
	s.streams = make(map[string]*openStream)
	s.mu.Unlock()
	_ = s.conn.Close()
}

func (s *Session) dispatch(ctx context.Context, msg Message) {

	method := msg.Method
	switch method {
	case MethodStream:
		s.handleChunk(msg)
		return
	case MethodStreamEnd:
		s.handleEnd(msg)
		return
	case MethodCancel:
		s.handleCancel(msg)
		return
	}
	if method == "" {
		return
	}
	handler, ok := s.handlers[strings.ToLower(method)]
	if !ok {
		if len(msg.ID) > 0 {
			_ = s.Write(errorMessage(msg.ID, methodNotFoundError, "method not found: "+method))
		}
		return
	}
	if len(msg.ID) == 0 {
		return
	}
	streamID := string(msg.ID)
	s.mu.Lock()
	if _, exists := s.streams[streamID]; exists {
		s.mu.Unlock()
		_ = s.Write(errorMessage(msg.ID, invalidRequestError, "duplicate stream id"))
		return
	}
	if len(s.streams) >= s.maxOpenStreams {
		s.mu.Unlock()
		_ = s.Write(errorMessage(msg.ID, invalidRequestError, "too many open streams"))
		return
	}
	streamCtx, cancel := context.WithCancel(ctx)
	buf := s.incomingBuffer
	if buf <= 0 {
		buf = DefaultIncomingBuffer
	}
	st := &openStream{ctx: streamCtx, cancel: cancel, in: make(chan json.RawMessage, buf)}
	s.streams[streamID] = st
	s.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			s.mu.Lock()
			if s.streams[streamID] == st {
				delete(s.streams, streamID)
			}
			s.mu.Unlock()
		}()
		defer func() {
			if rec := recover(); rec != nil {
				if !st.claimFinal() {
					return
				}
				_ = s.Write(errorMessage(msg.ID, internalError, "internal error"))
			}
		}()
		result, err := handler(streamCtx, msg, s)
		if !st.claimFinal() {
			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			code, message := publicRPCError(err)
			_ = s.Write(errorMessage(msg.ID, code, message))
			return
		}
		_ = s.Write(Message{ID: msg.ID, Version: Version, Result: result})
	}()
}

func (s *Session) handleChunk(msg Message) {

	var params ChunkParams
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params.ID) == 0 {
		return
	}
	s.mu.Lock()
	st := s.streams[string(params.ID)]
	s.mu.Unlock()
	if st == nil || st.in == nil {
		return
	}
	overflow, ignored := st.enqueue(params.Item)
	if ignored {
		return
	}
	if overflow {
		s.failIncoming(st, params.ID)
	}
}

func (st *openStream) enqueue(item json.RawMessage) (overflow bool, ignored bool) {

	st.inMu.Lock()
	defer st.inMu.Unlock()
	if st.inClosed || st.ctx.Err() != nil {
		ignored = true
		return
	}
	select {
	case st.in <- item:
	case <-st.ctx.Done():
		ignored = true
	default:
		overflow = true
	}
	return
}

func (s *Session) failIncoming(st *openStream, id json.RawMessage) {

	st.cancel()
	s.closeIncoming(st)
	if !st.claimFinal() {
		return
	}
	_ = s.Write(errorMessage(id, invalidRequestError, incomingBufferOverflow))
}

func (s *Session) handleEnd(msg Message) {

	var params EndParams
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params.ID) == 0 {
		return
	}
	s.mu.Lock()
	st := s.streams[string(params.ID)]
	s.mu.Unlock()
	if st == nil {
		return
	}
	s.closeIncoming(st)
}

func (s *Session) closeIncoming(st *openStream) {

	if st == nil || st.in == nil {
		return
	}
	st.inMu.Lock()
	defer st.inMu.Unlock()
	if st.inClosed {
		return
	}
	st.inClosed = true
	close(st.in)
}

func (s *Session) handleCancel(msg Message) {

	var params CancelParams
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params.ID) == 0 {
		return
	}
	s.mu.Lock()
	st := s.streams[string(params.ID)]
	s.mu.Unlock()
	if st != nil {
		st.cancel()
	}
}

func (s *Session) Write(msg Message) (err error) {

	if s.closed.Load() {
		return io.ErrClosedPipe
	}
	if msg.Version == "" {
		msg.Version = Version
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.writeTimeout > 0 {
		if deadliner, ok := s.conn.(writeDeadliner); ok {
			if err = deadliner.SetWriteDeadline(time.Now().Add(s.writeTimeout)); err != nil {
				return
			}
		}
	}
	return s.conn.WriteJSON(msg)
}

type wireExternal interface {
	ExternalError() error
}

func publicRPCError(err error) (code int, message string) {

	var dual wireExternal
	if errors.As(err, &dual) {

		err = dual.ExternalError()
		code = serverError
	} else {
		code = internalError
	}
	if rpcErr, ok := errors.AsType[*Error](err); ok {
		return rpcErr.Code, rpcErr.Message
	}
	var coder interface{ Code() int }
	if errors.As(err, &coder) {
		code = coder.Code()
	}
	if code == internalError {
		return internalError, "internal error"
	}
	return code, err.Error()
}

func (s *Session) WriteResult(id json.RawMessage, value any) (err error) {

	var raw json.RawMessage
	if raw, err = MarshalResult(value); err != nil {
		return
	}
	return s.Write(Message{ID: id, Version: Version, Result: raw})
}

func (s *Session) SendChunk(id json.RawMessage, item any) (err error) {

	s.mu.Lock()
	st := s.streams[string(id)]
	s.mu.Unlock()
	var seq int64 = 1
	if st != nil {
		seq = st.seq.Add(1)
	}
	var raw json.RawMessage
	switch typed := item.(type) {
	case json.RawMessage:
		raw = typed
	case []byte:
		raw = json.RawMessage(typed)
	default:
		if raw, err = json.Marshal(item); err != nil {
			return
		}
	}
	var params json.RawMessage
	if params, err = json.Marshal(ChunkParams{ID: id, Seq: seq, Item: raw}); err != nil {
		return
	}
	return s.Write(Message{Version: Version, Method: MethodStream, Params: params})
}

func (s *Session) Incoming(id json.RawMessage) (items <-chan json.RawMessage, ok bool) {

	s.mu.Lock()
	st := s.streams[string(id)]
	s.mu.Unlock()
	if st == nil || st.in == nil {
		return nil, false
	}
	return st.in, true
}

func PumpOut(ctx context.Context, sess *Session, id json.RawMessage, out <-chan json.RawMessage) (err error) {

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case item, open := <-out:
			if !open {
				return nil
			}
			if err = sess.SendChunk(id, item); err != nil {
				return
			}
		}
	}
}

func PumpOutTyped[T any](ctx context.Context, sess *Session, id json.RawMessage, out <-chan T) (err error) {

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case item, open := <-out:
			if !open {
				return nil
			}
			if err = sess.SendChunk(id, item); err != nil {
				return
			}
		}
	}
}

func FeedIn[T any](ctx context.Context, raw <-chan json.RawMessage, dst chan<- T) (err error) {

	defer close(dst)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case item, open := <-raw:
			if !open {
				return nil
			}
			var value T
			if err = json.Unmarshal(item, &value); err != nil {
				return fmt.Errorf("invalid stream item: %w", err)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case dst <- value:
			}
		}
	}
}

func errorMessage(id json.RawMessage, code int, message string) (msg Message) {

	if id == nil {
		id = json.RawMessage("null")
	}
	return Message{
		ID:      id,
		Version: Version,
		Error:   &Error{Code: code, Message: message},
	}
}

func (e *Error) Error() (s string) {

	if e == nil {
		return ""
	}
	return e.Message
}

func EmptyResult() (raw json.RawMessage) {

	return json.RawMessage(`{}`)
}

func MarshalResult(value any) (raw json.RawMessage, err error) {

	if value == nil {
		return EmptyResult(), nil
	}
	return json.Marshal(value)
}
