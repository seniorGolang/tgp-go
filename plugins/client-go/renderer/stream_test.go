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

func TestRenderServiceClient_GeneratesWebSocketStream(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerWS: "",
				},
				Methods: []*model.Method{
					{
						Name:        "Subscribe",
						Annotations: tags.DocTags{model.TagStream: model.StreamModeServer},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "symbol", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "ticks", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "err", TypeID: "error"},
						},
					},
					{
						Name:        "Ingest",
						Annotations: tags.DocTags{model.TagStream: model.StreamModeClient},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "samples", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 1},
						},
						Results: []*model.Variable{
							{Name: "accepted", TypeID: "int"},
							{Name: "err", TypeID: "error"},
						},
					},
					{
						Name:        "Chat",
						Annotations: tags.DocTags{model.TagStream: model.StreamModeBidi},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "in", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 1},
						},
						Results: []*model.Variable{
							{Name: "out", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")

	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-client.go"))
	if err != nil {
		t.Fatalf("read generated client: %v", err)
	}
	source := string(content)
	for _, fragment := range []string{"cli.webSocketDialer.DialContext", `$/stream`, "func (cli *ClientLive) Subscribe"} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("generated stream client does not contain %q:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "websocket.DefaultDialer.DialContext") {
		t.Fatalf("generated stream client must not dial through global default:\n%s", source)
	}
	for _, fragment := range []string{
		"var dialResp *http.Response",
		"conn, dialResp, err = cli.webSocketDialer.DialContext",
		"io.Copy(io.Discard, io.LimitReader(dialResp.Body, 1048576))",
		"dialResp.Body.Close()",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("WS Dial must drain and close handshake response on error, missing %q:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "conn, _, err = cli.webSocketDialer.DialContext") {
		t.Fatalf("WS Dial must not discard handshake response:\n%s", source)
	}
	for _, fragment := range []string{
		"case <-ctx.Done():",
		"case item, ok := <-samples:",
		"streamCtx, cancelStream := context.WithCancel(ctx)",
		"case item, ok := <-in:",
		"cancelStream()",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("generated stream cancellation missing %q:\n%s", fragment, source)
		}
	}
	if strings.Contains(source, "errs <-chan error") {
		t.Fatalf("WS stream client must keep its signature without errs channel:\n%s", source)
	}
	if strings.Contains(source, "errCh") {
		t.Fatalf("WS stream client must not carry the SSE error channel:\n%s", source)
	}
	if !strings.Contains(source, "err = message.Error") {
		t.Fatalf("WS input stream must deliver the JSON-RPC error structurally, got:\n%s", source)
	}
	if strings.Contains(source, `fmt.Errorf("%d: %s"`) {
		t.Fatalf("stream client must not flatten errors to text:\n%s", source)
	}
	if _, err = os.Stat(filepath.Join(dir, "stream.go")); err != nil {
		t.Fatalf("expected package stream helpers: %v", err)
	}
	helpers, err := os.ReadFile(filepath.Join(dir, "stream.go"))
	if err != nil {
		t.Fatalf("read stream.go: %v", err)
	}
	helperSrc := string(helpers)
	if !strings.Contains(helperSrc, "func (cli *Client) httpURL(rawPath string, escapedPath string, query url.Values) (resolved string)") {
		t.Fatalf("stream helpers must define httpURL:\n%s", helperSrc)
	}
	if !strings.Contains(helperSrc, "parsed.Path = joinEndpointPath(parsed.Path, rawPath)") {
		t.Fatalf("httpURL must join endpoint path with raw stream route:\n%s", helperSrc)
	}
	if !strings.Contains(helperSrc, "parsed.RawPath = joinEndpointPath(parsed.RawPath, escapedPath)") {
		t.Fatalf("httpURL must keep the escaped path in RawPath to avoid double encoding:\n%s", helperSrc)
	}
	if !strings.Contains(helperSrc, "cli.httpURL(rawPath, escapedPath, query)") {
		t.Fatalf("wsURL must delegate path join to httpURL:\n%s", helperSrc)
	}
	for _, fragment := range []string{
		"func (err rpcError) Error() (msg string)",
		"func (err rpcError) Code() (code int)",
	} {
		if !strings.Contains(helperSrc, fragment) {
			t.Fatalf("stream helpers must expose rpcError accessors, missing %q:\n%s", fragment, helperSrc)
		}
	}
}

func TestRenderServiceClient_SkipsImplicitDialAndDropsSyncResults(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerWS:   "",
					model.TagServerSSE:  "",
					model.TagHTTPPrefix: "api/v1",
					model.TagWSPath:     "/ws/live",
				},
				Methods: []*model.Method{
					{
						Name: "Subscribe",
						Annotations: tags.DocTags{
							model.TagStream:     model.StreamModeServer,
							model.TagSSEPath:    "/sse/live/subscribe",
							model.TagHTTPHeader: "locale|X-Locale|implicit",
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "locale", TypeID: "string"},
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
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-client.go"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, "func (cli *ClientLive) Subscribe(ctx context.Context, symbol string) (ticks <-chan string, count int, err error)") {
		t.Fatalf("expected client signature with count, got:\n%s", source)
	}
	if !strings.Contains(source, "func (cli *ClientLive) SubscribeSSE(ctx context.Context, symbol string) (ticks <-chan string, count int, status <-chan string, errs <-chan error, err error)") {
		t.Fatalf("SSE variant signature must carry count, status and errs channels:\n%s", source)
	}
	if strings.Contains(source, "locale") {
		t.Fatalf("implicit locale must not appear in client stream method:\n%s", source)
	}
	if strings.Contains(source, "dialHeader.Set(\"X-Locale\"") {
		t.Fatal("implicit header must not be dialed")
	}
	if !strings.Contains(source, `streamPath := "/api/v1/sse/live/subscribe"`) {
		t.Fatalf("SSE path must keep http-prefix absolute route:\n%s", source)
	}
	if !strings.Contains(source, "cli.httpURL(streamPath, escapedPath, query)") {
		t.Fatalf("SSE must resolve URL via httpURL:\n%s", source)
	}
	if strings.Contains(source, "cli.endpoint+streamPath") || strings.Contains(source, "cli.endpoint + streamPath") {
		t.Fatalf("SSE must not concatenate endpoint with streamPath:\n%s", source)
	}
	if !strings.Contains(source, "scanner.Buffer(nil, cli.maxSSEEventSize)") || !strings.Contains(source, "scanner.Err()") {
		t.Fatalf("SSE scanner must enforce the configured limit and check errors:\n%s", source)
	}
	if err = renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}
	if err = renderer.RenderClientOptions(); err != nil {
		t.Fatalf("RenderClientOptions: %v", err)
	}
	clientSource := mustRead(t, filepath.Join(dir, "client.go"))
	optionsSource := mustRead(t, filepath.Join(dir, "options.go"))
	for _, fragment := range []string{"defaultWebSocketDialer := *websocket.DefaultDialer", "maxSSEEventSize: 1048576"} {
		if !strings.Contains(clientSource, fragment) {
			t.Fatalf("client defaults missing %q:\n%s", fragment, clientSource)
		}
	}
	for _, fragment := range []string{"func WebSocketDialer(", "func MaxSSEEventSize(", "cli.webSocketDialer.TLSClientConfig = tlsConfig"} {
		if !strings.Contains(optionsSource, fragment) {
			t.Fatalf("client options missing %q:\n%s", fragment, optionsSource)
		}
	}
}

func TestRenderServiceClient_SSEStreamDeliversSubscribeError(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerSSE:  "",
					model.TagHTTPPrefix: "api/v1",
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
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	source := mustRead(t, filepath.Join(dir, "live-client.go"))
	if !strings.Contains(source, "func (cli *ClientLive) Subscribe(ctx context.Context, symbol string) (ticks <-chan string, status <-chan string, errs <-chan error, err error)") {
		t.Fatalf("SSE signature must carry status and errs channels:\n%s", source)
	}
	for _, fragment := range []string{
		"errCh := make(chan error, 1)",
		"errs = errCh",
		"statusCh := make(chan string, 8)",
		"status = statusCh",
		"if message.Error != nil {",
		"errCh <- message.Error",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("generated SSE client must deliver subscription error, missing %q:\n%s", fragment, source)
		}
	}
	for _, fragment := range []string{
		"if strings.HasPrefix(line, \":\") {",
		"comment := strings.TrimSpace(line[1:])",
		"case statusCh <- comment:",
		"case <-ctx.Done():",
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("generated SSE client must surface comments as status, missing %q:\n%s", fragment, source)
		}
	}
	for _, fragment := range []string{
		"close(errs)",
		"errs <- message.Error",
	} {
		if strings.Contains(source, fragment) {
			t.Fatalf("generated SSE client must not close or send the receive-only errs result, got %q:\n%s", fragment, source)
		}
	}
	if closed, items := strings.Index(source, "close(errCh)"), strings.Index(source, "close(items)"); closed < 0 || items < 0 || closed > items {
		t.Fatalf("close(errCh) must precede close(items):\n%s", source)
	}
	if status, items := strings.Index(source, "close(statusCh)"), strings.Index(source, "close(items)"); status < 0 || status > items {
		t.Fatalf("close(statusCh) must precede close(items):\n%s", source)
	}
}

func streamClientRender(t *testing.T) (source string) {

	t.Helper()
	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:        "Live",
				PkgPath:     "example/live",
				Annotations: tags.DocTags{model.TagServerWS: "", model.TagServerSSE: ""},
				Methods: []*model.Method{
					{
						Name:        "Subscribe",
						Annotations: tags.DocTags{model.TagStream: model.StreamModeServer, model.TagSSEPath: "/sse/live/subscribe"},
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
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "live-client.go"))
	if err != nil {
		t.Fatalf("read generated client: %v", err)
	}
	return string(content)
}

func TestRenderStreamWS_ClosesConnOnErrorPaths(t *testing.T) {

	source := streamClientRender(t)
	if !strings.Contains(source, "defer func() {") || !strings.Contains(source, "if err != nil {") || !strings.Contains(source, "_ = conn.Close()") {
		t.Fatalf("Subscribe must close conn on any post-dial error path:\n%s", source)
	}
	dialIdx := strings.Index(source, "cli.webSocketDialer.DialContext")
	deferIdx := strings.Index(source, "defer func() {")
	if dialIdx < 0 || deferIdx < dialIdx || !strings.Contains(source, "for {") {
		t.Fatalf("close-on-error defer must follow dial and precede the ack loop:\n%s", source)
	}
}

func TestRenderStreamSSE_StatusDropAndPreAckError(t *testing.T) {

	source := streamClientRender(t)
	if !strings.Contains(source, `case statusCh <- comment:`) || !strings.Contains(source, "default:") {
		t.Fatalf("status send must be non-blocking with drop:\n%s", source)
	}
	if !strings.Contains(source, `errors.New("SSE stream ended before ack")`) {
		t.Fatalf("clean EOF before ack must reach errCh:\n%s", source)
	}
}

// TestRenderServiceClient_SSEChannelOnlyStartsReaderImmediately — стрим
// «только канал» не ждёт ack-кадра: единственный кадр с верхнеуровневым id —
// финал, reader обязан стартовать сразу после 200 OK.
func TestRenderServiceClient_SSEChannelOnlyStartsReaderImmediately(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerSSE:  "",
					model.TagHTTPPrefix: "api/v1",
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
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	source := mustRead(t, filepath.Join(dir, "live-client.go"))
	for _, fragment := range []string{"acked", "SSE stream ended before ack", "abortStream"} {
		if strings.Contains(source, fragment) {
			t.Fatalf("channel-only SSE must not wait for ack, found %q:\n%s", fragment, source)
		}
	}
	if !strings.Contains(source, "scanner := bufio.NewScanner(response.Body)") {
		t.Fatalf("reader must start right after 200 OK:\n%s", source)
	}
}

// TestRenderServiceClient_WSWriteDeadlineAndReadLimit — WS-клиент ставит
// write deadline перед каждой записью и ограничивает размер кадров после
// диала; терминальная ошибка стрима попадает в лог.
func TestRenderServiceClient_WSWriteDeadlineAndReadLimit(t *testing.T) {

	project := &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerWS: "",
					model.TagWSPath:   "/ws/live",
				},
				Methods: []*model.Method{
					{
						Name: "Subscribe",
						Annotations: tags.DocTags{
							model.TagStream: model.StreamModeServer,
						},
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
							{Name: "symbol", TypeID: "string"},
						},
						Results: []*model.Variable{
							{Name: "ticks", ChanOf: &model.TypeRef{TypeID: "string"}, ChanDirection: 2},
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}
	source := mustRead(t, filepath.Join(dir, "live-client.go"))
	for _, fragment := range []string{
		"conn.SetReadLimit(int64(cli.maxSSEEventSize))",
		"conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))",
		`slog.ErrorContext(ctx, "websocket stream terminated with error"`,
	} {
		if !strings.Contains(source, fragment) {
			t.Fatalf("WS client missing %q:\n%s", fragment, source)
		}
	}
	clientSource := mustRead(t, filepath.Join(dir, "client.go"))
	if !strings.Contains(clientSource, "var wsWriteTimeout = time.Second * 10") {
		t.Fatalf("client.go must declare the WS write timeout knob:\n%s", clientSource)
	}
}

// TestRenderServiceClient_SSEOnlyEmitsDialAuth — SSE+bearer без WS: вызов
// applyDialAuth в SSE-запросе должен сопровождаться определением метода,
// иначе генерат не компилируется.
func TestRenderServiceClient_SSEOnlyEmitsDialAuth(t *testing.T) {

	project := &model.Project{
		ModulePath:  "example",
		Types:       map[string]*model.Type{},
		Annotations: tags.DocTags{"security": "http:bearer:JWT|jwks=/jwks"},
		Contracts: []*model.Contract{
			{
				Name:    "Live",
				PkgPath: "example/live",
				Annotations: tags.DocTags{
					model.TagServerSSE:  "",
					model.TagHTTPPrefix: "api/v1",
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
							{Name: "err", TypeID: "error"},
						},
					},
				},
			},
		},
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, "example", "client")
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}
	streamSource := mustRead(t, filepath.Join(dir, "live-client.go"))
	if !strings.Contains(streamSource, "cli.applyDialAuth(ctx, request.Header)") {
		t.Fatalf("SSE request must apply dial auth:\n%s", streamSource)
	}
	clientSource := mustRead(t, filepath.Join(dir, "client.go"))
	if !strings.Contains(clientSource, "func (cli *Client) applyDialAuth(") {
		t.Fatalf("SSE+bearer without WS must still emit the applyDialAuth definition:\n%s", clientSource)
	}
}
