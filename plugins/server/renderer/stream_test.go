// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func TestRenderWebSocket_ClientStreamJoinsFeedIn(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	project.Contracts[0].Methods[0] = &model.Method{
		Name: "Ingest",
		Annotations: tags.DocTags{
			model.TagStream: model.StreamModeClient,
		},
		Args: []*model.Variable{
			{Name: "ctx", TypeID: "context:Context"},
			{Name: "samples", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 1},
		},
		Results: []*model.Variable{
			{Name: "accepted", TypeID: "int"},
			{Name: "err", TypeID: "error"},
		},
	}
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderWebSocket(); err != nil {
		t.Fatalf("RenderWebSocket: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-websocket.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"feedCtx, feedCancel := context.WithCancel(ctx)",
		"feedErr := make(chan error, 1)",
		"stream.FeedIn[string](feedCtx, rawIn, samples)",
		"feedCancel()",
		"e := <-feedErr",
		"http.svc.ingest(feedCtx, samples)",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "_ = stream.FeedIn") {
		t.Fatal("FeedIn errors must not be discarded")
	}
}

func TestRenderWebSocket_UniqueConnAndMixedResults(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderWebSocket(); err != nil {
		t.Fatalf("RenderWebSocket: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-websocket.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"&wsConn{c: conn}",
		"ticks, response.Count, err = http.svc.subscribe",
		"session.WriteResult(requestBase.ID, response)",
		"stream.NewSession(",
		"http.srv.maxOpenStreams",
		"http.srv.maxWSMessageSize",
		"conn.SetReadLimit(",
		`conn.Locals("wsCtx")`,
		"ctx := sessionCtx",
		"writeTimeout",
		"http.srv.registerStream(session)",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "stream.KeyOverlay") {
		t.Fatal("WS without HTTP keys must not put overlay into context")
	}
	if strings.Contains(source, "overlay :=") {
		t.Fatal("WS without HTTP keys must not allocate overlay map")
	}
	if strings.Contains(source, "acquireWS()") {
		t.Fatal("WS connection limit must be acquired in HTTP upgrade middleware, not serveWS")
	}
	if !strings.Contains(source, "defer http.srv.releaseWS()") {
		t.Fatal("serveWS must release WS slot after fasthttp Hijack owns the connection")
	}
	if strings.Contains(source, "context.WithValue(context.Background(), stream.KeyOverlay") {
		t.Fatal("WS session must inherit upgrade UserContext, not Background alone")
	}
	if strings.Contains(source, "type ws") && strings.Contains(source, "Conn struct") {
		t.Fatal("per-contract WS adapter must not be generated, shared wsConn lives in server.go")
	}
}

func TestRenderWebSocket_OverlayKeepsClone(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	method := project.Contracts[0].Methods[0]
	method.Args = append(method.Args, &model.Variable{Name: "token", TypeID: "string"})
	method.Annotations[model.TagHTTPHeader] = "token|X-Token"
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderWebSocket(); err != nil {
		t.Fatalf("RenderWebSocket: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-websocket.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, `strings.Clone(conn.Headers("X-Token"))`) {
		t.Fatalf("WS overlay must Clone conn values (Immutable does not cover websocket.Conn), got:\n%s", source)
	}
	if !strings.Contains(source, "context.WithValue(sessionCtx, stream.KeyOverlay, overlay)") {
		t.Fatalf("WS with HTTP keys must put overlay into context:\n%s", source)
	}
}

func TestRenderWebSocket_SkipsEmptyOverlay(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderWebSocket(); err != nil {
		t.Fatalf("RenderWebSocket: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-websocket.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if strings.Contains(source, "KeyOverlay") {
		t.Fatalf("empty WS overlay must not use KeyOverlay:\n%s", source)
	}
	if !strings.Contains(source, "ctx := sessionCtx") {
		t.Fatalf("empty WS overlay must reuse sessionCtx:\n%s", source)
	}
}

func TestRenderSSE_MixedResultsFinalMarshal(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderSSE(); err != nil {
		t.Fatalf("RenderSSE: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-sse.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"var release func()",
		"var writerSet bool",
		"http.srv.acquireSSE()",
		"if err != nil || !writerSet {",
		"writerSet = true",
		"defer release()",
		"parentCtx := ftx.Context()",
		"var writeErr error",
		"streamCtx, cancel := context.WithCancel(parentCtx)",
		"defer cancel()",
		"conn := ftx.RequestCtx().Conn()",
		"conn.SetWriteDeadline(time.Now().Add(http.srv.effectiveStreamWriteTimeout()))",
		"stream.OpenSSE(writer, beforeWrite)",
		"stream.PumpSSEServerStreamTyped[string]",
		"ackResult, writeErr = stream.MarshalResult(response)",
		"stream.WriteSSEBuf(writer, stream.Message{",
		"Result: ackResult",
		"stream.WriteSSEError(writer, requestBase.ID, writeErr, beforeWrite)",
		"stream.DefaultSSEHeartbeat",
		"effectiveSSEHeartbeat()",
		"X-Accel-Buffering",
		"ticks, response.Count, writeErr = http.svc.subscribe(streamCtx",
		"return nil",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "once.Do") {
		t.Fatal("SSE must hand the slot to the writer instead of releasing at handler exit")
	}
	if strings.Count(source, "defer release()") != 1 {
		t.Fatal("SSE must release the slot exactly once, inside the writer")
	}
	if strings.Contains(source, "ticks, response.Count, err = http.svc.subscribe") {
		t.Fatal("BodyStreamWriter must not assign named handler err")
	}
	if !strings.Contains(source, "stream.MarshalResult(response)") || !strings.Contains(source, "stream.WriteSSEError(writer, requestBase.ID, writeErr, beforeWrite)") {
		t.Fatal("MarshalResult error must WriteSSEError")
	}
	idxAcquire := strings.Index(source, "http.srv.acquireSSE()")
	idxBody := strings.Index(source, "decodeBodyReader(ftx)")
	if idxAcquire < 0 || idxBody < 0 || idxAcquire > idxBody {
		t.Fatal("acquireSSE must run before body parse")
	}
	idxHandoff := strings.Index(source, "writerSet = true")
	idxWriter := strings.Index(source, "SetBodyStreamWriter")
	if idxHandoff < 0 || idxWriter < 0 || idxHandoff < idxWriter {
		t.Fatal("slot handoff must complete after SetBodyStreamWriter registration")
	}
	idxDefer := strings.Index(source, "if err != nil || !writerSet")
	if idxDefer < 0 || idxDefer > idxBody {
		t.Fatal("conditional release must be deferred before body parse to cover error branches")
	}
	if idxConn := strings.Index(source, "conn.SetWriteDeadline(time.Now().Add(http.srv.effectiveStreamWriteTimeout()))"); idxConn < 0 {
		t.Fatal("missing SetWriteDeadline")
	} else if idxOpen := strings.Index(source, "stream.OpenSSE(writer, beforeWrite)"); idxOpen < idxConn {
		t.Fatal("rolling deadline callback must be declared before OpenSSE")
	}
	idxRelease := strings.Index(source, "if release != nil")
	idxCancel := strings.Index(source, "defer cancel()")
	if idxRelease < 0 {
		t.Fatal("missing release handoff inside writer")
	} else if idxCancel < idxRelease {
		t.Fatal("defer cancel must follow release defer so cancel runs first on exit")
	}
	if strings.Contains(source, "streamCtx := ftx.Context()") {
		t.Fatal("SSE must not use request context as stream lifetime without WithCancel")
	}
	if strings.Contains(source, "ticks, err = http.svc.subscribe") {
		t.Fatal("SSE must not drop non-chan results")
	}
	if strings.Contains(source, `fmt.Fprintf(writer, "data: %s`) {
		t.Fatal("SSE must use stream runtime instead of inline fmt.Fprintf")
	}
	if strings.Contains(source, "go.opentelemetry.io/otel/trace") || strings.Contains(source, "SpanFromContext") {
		t.Fatal("SSE without @tg trace must not import or call otel/trace")
	}
}

func TestRenderSSE_EndsSpanWhenTraceEnabled(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	project.Contracts[0].Annotations[TagTrace] = ""
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderSSE(); err != nil {
		t.Fatalf("RenderSSE: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-sse.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, `"go.opentelemetry.io/otel/trace"`) {
		t.Fatalf("SSE with @tg trace must import otel/trace, got:\n%s", source)
	}
	if !strings.Contains(source, "trace.SpanFromContext(streamCtx).End()") {
		t.Fatalf("SSE with @tg trace must end span at stream exit, got:\n%s", source)
	}
	idxCancel := strings.Index(source, "defer cancel()")
	idxEnd := strings.Index(source, "trace.SpanFromContext(streamCtx).End()")
	if idxCancel < 0 || idxEnd < 0 || idxEnd < idxCancel {
		t.Fatal("SpanFromContext.End must follow defer cancel so End runs before cancel on exit")
	}
}

func TestRenderSSE_CancelsStreamContextInsideWriter(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	project.Contracts[0].Methods[0].Results = []*model.Variable{
		{Name: "ticks", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
		{Name: "err", TypeID: "error"},
	}
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderSSE(); err != nil {
		t.Fatalf("RenderSSE: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-sse.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"parentCtx := ftx.Context()",
		"SetBodyStreamWriter(func(writer *bufio.Writer)",
		"var writeErr error",
		"streamCtx, cancel := context.WithCancel(parentCtx)",
		"defer cancel()",
		"ticks, writeErr = http.svc.subscribe(streamCtx",
		"stream.PumpSSEServerStreamTyped[string](streamCtx,",
		"stream.EmptyResult()",
		"return nil",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
	idxWriter := strings.Index(source, "SetBodyStreamWriter(func(writer *bufio.Writer)")
	idxCancel := strings.Index(source, "streamCtx, cancel := context.WithCancel(parentCtx)")
	idxDefer := strings.Index(source, "defer cancel()")
	if idxWriter < 0 || idxCancel < idxWriter || idxDefer < idxCancel {
		t.Fatalf("WithCancel+defer cancel must be inside BodyStreamWriter, got:\n%s", source)
	}
}

func TestRenderSSE_HTTPContractWiresServerRef(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-http.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(content), "srv") || !strings.Contains(string(content), "*Server") {
		t.Fatalf("SSE contract http wrapper must expose srv *Server:\n%s", content)
	}
}

func TestRenderHTTP_WSAcquireBeforeUpgrade(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-http.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"http.srv.acquireWS()",
		"http.srv.releaseWS()",
		`fiber.NewError(fiber.StatusServiceUnavailable, "too many WS connections")`,
		`ftx.Locals("wsCtx", ftx.Context())`,
		"ftx.Next()",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "defer http.srv.releaseWS()") {
		t.Fatal("HTTP middleware must not defer releaseWS: fasthttp Hijack returns before serveWS ends")
	}
	idxAcquire := strings.Index(source, "http.srv.acquireWS()")
	idxLocals := strings.Index(source, `ftx.Locals("wsCtx"`)
	idxNext := strings.Index(source, "ftx.Next()")
	idxRelease := strings.Index(source, "http.srv.releaseWS()")
	if idxAcquire < 0 || idxLocals < 0 || idxNext < 0 || idxRelease < 0 {
		t.Fatal("missing acquire/Locals/Next/release markers")
	}
	if idxAcquire > idxLocals || idxLocals > idxNext {
		t.Fatalf("acquire must run before Locals and Next, got order acquire=%d locals=%d next=%d", idxAcquire, idxLocals, idxNext)
	}
	if idxRelease < idxNext {
		t.Fatal("middleware releaseWS must run only after Next error path")
	}
	if !strings.Contains(source, "!websocket.IsWebSocketUpgrade(ftx)") {
		t.Fatalf("non-upgrade requests must be rejected before acquire, got:\n%s", source)
	}
	idxUpgrade := strings.Index(source, "!websocket.IsWebSocketUpgrade(ftx)")
	if idxUpgrade > idxAcquire {
		t.Fatal("IsWebSocketUpgrade check must precede acquireWS")
	}
}

func TestRenderTransportOptions_SSEHeartbeat(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportOptions(); err != nil {
		t.Fatalf("RenderTransportOptions: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "options.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"func SetSSEHeartbeat(interval time.Duration) Option",
		"srv.sseHeartbeat = interval",
		"httpSvc.srv = srv",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
}

func streamTestProject(name string, transportTag string) (project *model.Project) {

	return &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    name,
				PkgPath: "example/contracts",
				Annotations: tags.DocTags{
					transportTag:        "",
					model.TagHTTPPrefix: "api/v1",
					model.TagWSPath:     "/ws/live",
				},
				Methods: []*model.Method{
					{
						Name: "Subscribe",
						Annotations: tags.DocTags{
							model.TagStream:  model.StreamModeServer,
							model.TagSSEPath: "/sse/live/subscribe",
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "symbol", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "ticks", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "count", TypeID: "int"},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
}

func TestRenderStreamRPC_PublicRPCErrorCodeOverride(t *testing.T) {

	if !strings.Contains(streamRPCGo, "type wireExternal interface") {
		t.Fatalf("stream package must declare wireExternal contract:\n%s", streamRPCGo)
	}
	if !strings.Contains(streamRPCGo, "err = dual.ExternalError()") {
		t.Fatalf("publicRPCError must swap paired errors to their external form:\n%s", streamRPCGo)
	}
	if strings.Contains(streamRPCGo, "type wireInternal interface") {
		t.Fatalf("unpaired stream errors default to internalError without the wireInternal flag:\n%s", streamRPCGo)
	}
	if strings.Contains(streamRPCGo, "err.(interface{ Code() int })") {
		t.Fatalf("error code must be extracted via errors.As, not direct assert:\n%s", streamRPCGo)
	}
	if !strings.Contains(streamRPCGo, "var coder interface{ Code() int }") {
		t.Fatalf("expected errors.As target for Code() int:\n%s", streamRPCGo)
	}
	if !strings.Contains(streamRPCGo, "code = coder.Code()") {
		t.Fatalf("wire code must be overridable by the carried error's Code():\n%s", streamRPCGo)
	}
}

func TestRenderSSE_EndsSpanForUntracedContractInTracedProject(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	traced := streamTestProject("Matrix", model.TagServerSSE)
	traced.Contracts[0].Annotations[TagTrace] = ""
	project.Contracts = append(project.Contracts, traced.Contracts[0])

	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderSSE(); err != nil {
		t.Fatalf("RenderSSE: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-sse.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, "trace.SpanFromContext(streamCtx).End()") {
		t.Fatalf("SSE writer must end the middleware span even without @tg trace on the contract, got:\n%s", source)
	}
}

func TestRenderSSE_DecodesUnknownContentLength(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := renderer.RenderSSE(); err != nil {
		t.Fatalf("RenderSSE: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-sse.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, "contentLength > 0 || contentLength == -1") {
		t.Fatalf("chunked/unknown Content-Length must still be decoded, got:\n%s", source)
	}
	if !strings.Contains(source, "errors.Is(err, io.EOF)") {
		t.Fatalf("empty chunked body (io.EOF) must not fail the request, got:\n%s", source)
	}
	if strings.Contains(source, "ContentLength() != 0") {
		t.Fatalf("CL==0/==-1 must not be treated the same, got:\n%s", source)
	}
}

func TestRenderWebSocket_OriginCheckedBeforeUpgrade(t *testing.T) {

	project := streamTestProject("Live", model.TagServerWS)
	dir := filepath.Join(t.TempDir(), "transport")
	contractRenderer := NewContractRenderer(project, project.Contracts[0], dir)
	if err := contractRenderer.RenderWebSocket(); err != nil {
		t.Fatalf("RenderWebSocket: %v", err)
	}
	if err := contractRenderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	transportRenderer := NewTransportRenderer(project, dir)
	if err := transportRenderer.RenderTransportServer(); err != nil {
		t.Fatalf("RenderTransportServer: %v", err)
	}
	wsSource := mustReadFile(t, filepath.Join(dir, "live-websocket.go"))
	if strings.Contains(wsSource, `origin == ""`) {
		t.Fatalf("empty Origin must be allowed (non-browser client), got:\n%s", wsSource)
	}
	if !strings.Contains(wsSource, `if origin != "" {`) {
		t.Fatalf("only non-empty Origin must be compared, got:\n%s", wsSource)
	}
	if !strings.Contains(wsSource, "_ = conn.Close()") {
		t.Fatalf("mismatch fallback must close the hijacked conn, got:\n%s", wsSource)
	}
	serverSource := mustReadFile(t, filepath.Join(dir, "server.go"))
	if !strings.Contains(serverSource, "func wsOriginMatches(origin string, host string) (ok bool)") {
		t.Fatalf("expected shared origin matcher in server.go, got:\n%s", serverSource)
	}
	httpSource := mustReadFile(t, filepath.Join(dir, "live-http.go"))
	if !strings.Contains(httpSource, "wsOriginMatches(origin, ftx.Hostname())") {
		t.Fatalf("middleware must check Origin before upgrade, got:\n%s", httpSource)
	}
	if !strings.Contains(httpSource, "fiber.ErrForbidden") {
		t.Fatalf("origin mismatch must answer 403 pre-upgrade, got:\n%s", httpSource)
	}
}

func TestRenderTransportOptions_StreamTimeoutsMinimum(t *testing.T) {

	project := streamTestProject("Live", model.TagServerSSE)
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportOptions(); err != nil {
		t.Fatalf("RenderTransportOptions: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "options.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{
		"if timeout < time.Second {",
		"slog.Warn(\"stream write timeout below 1s minimum, keeping previous value\"",
		"if interval < time.Second {",
		"slog.Warn(\"sse heartbeat below 1s minimum, keeping previous value\"",
		"srv.sseHeartbeat = interval",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("missing %q in:\n%s", fragment, source)
		}
	}
}
