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

func TestRenderTransportFiber_RequestLoggerAlwaysIncludesClientID(t *testing.T) {

	project := transportFiberTestProject()
	dir := filepath.Join(t.TempDir(), "transport")

	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportFiber(); err != nil {
		t.Fatalf("RenderTransportFiber: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "fiber.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)

	if !strings.Contains(source, "func (srv *Server) requestLogger(ctx context.Context) (log *slog.Logger)") {
		t.Fatalf("expected requestLogger method, got:\n%s", source)
	}
	if !strings.Contains(source, `log = srv.log.With("clientID", srvctx.GetClientID(ctx))`) {
		t.Fatalf("requestLogger must always include clientID, got:\n%s", source)
	}
	if strings.Count(source, "srv.requestLogger(ctx)") < 3 {
		t.Fatalf("setLogger must use requestLogger in all branches, got:\n%s", source)
	}
	if strings.Contains(source, `SetContext(srvctx.WithCtx[*slog.Logger](ctx, srv.log))`) {
		t.Fatalf("setLogger must not put bare srv.log into context, got:\n%s", source)
	}
}

func TestRenderTransportFiber_RequestLoggerPreservesClientIDWithLogLevel(t *testing.T) {

	project := transportFiberTestProject()
	dir := filepath.Join(t.TempDir(), "transport")

	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportFiber(); err != nil {
		t.Fatalf("RenderTransportFiber: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "fiber.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)

	if !strings.Contains(source, "if srv.allowClientLogLevel") {
		t.Fatalf("X-Log-Level must be gated by allowClientLogLevel, got:\n%s", source)
	}
	if !strings.Contains(source, "levelName = ftx.Get(logLevelHeader)") {
		t.Fatalf("X-Log-Level branch must read header when allowed, got:\n%s", source)
	}
	if !strings.Contains(source, "log := srv.requestLogger(ctx)") {
		t.Fatalf("X-Log-Level branch must build level logger from requestLogger, got:\n%s", source)
	}
	if !strings.Contains(source, "baseHandler := log.Handler()") {
		t.Fatalf("level handler must preserve request logger attrs, got:\n%s", source)
	}
}

func TestRenderTransportFiber_RecoverUsesRouteAndClip(t *testing.T) {

	project := transportFiberTestProject()
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportFiber(); err != nil {
		t.Fatalf("RenderTransportFiber: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "fiber.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)
	if !strings.Contains(source, "path := metricRoutePath(ftx)") {
		t.Fatalf("recover must use metricRoutePath, got:\n%s", source)
	}
	if !strings.Contains(source, "clipString(") {
		t.Fatalf("recover must clip OriginalURL, got:\n%s", source)
	}
	if strings.Contains(source, "strings.Clone") {
		t.Fatalf("fiber.go must not Clone under Immutable, got:\n%s", source)
	}
	if !strings.Contains(source, "levelName = ftx.Get(logLevelHeader)") {
		t.Fatalf("setLogger must read log level via Get, got:\n%s", source)
	}
	if !strings.Contains(source, "srv.allowClientLogLevel") {
		t.Fatalf("setLogger must gate X-Log-Level, got:\n%s", source)
	}
	if strings.Contains(source, "Header.Peek(logLevelHeader)") {
		t.Fatalf("setLogger must not Peek log level header, got:\n%s", source)
	}
}

func transportFiberTestProject() (project *model.Project) {

	project = &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{
			{
				Name:    "Modes",
				PkgPath: "example/contracts",
				ID:      "Modes",
				Annotations: tags.DocTags{
					model.TagServerHTTP: "",
					TagLogger:           "",
				},
				Methods: []*model.Method{
					{
						Name: "Ping",
						Args: []*model.Variable{
							{Name: "ctx", TypeID: "context:Context"},
						},
						Results: []*model.Variable{
							{Name: "out", TypeID: "string"},
							{Name: "err", TypeID: "error"},
						},
						Annotations: tags.DocTags{
							model.TagHTTPMethod: "GET",
							model.TagHTTPPath:   "/ping",
						},
					},
				},
			},
		},
	}
	return project
}

func TestRenderTransportFiber_RESTErrorFunnel(t *testing.T) {

	project := transportFiberTestProject()
	dir := filepath.Join(t.TempDir(), "transport")

	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportFiber(); err != nil {
		t.Fatalf("RenderTransportFiber: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "fiber.go"))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	source := string(content)

	swapIdx := strings.Index(source, "requestErr = dual.ExternalError()")
	coderIdx := strings.Index(source, "out = coder")
	if swapIdx < 0 || coderIdx < 0 || swapIdx > coderIdx {
		t.Fatalf("restErrorResponse must swap paired errors to their external form before status derivation, got:\n%s", source)
	}
	if strings.Contains(source, "restErrorBody") {
		t.Fatalf("transport must not invent error bodies, got:\n%s", source)
	}
	if strings.Contains(source, "wireInternal") {
		t.Fatalf("fiber transport must not carry the removed wireInternal flag, got:\n%s", source)
	}
	if strings.Count(source, "ErrorResponsesTotal") != 1 {
		t.Fatalf("restErrorResponse must be the single metric increment point, got %d:\n%s", strings.Count(source, "ErrorResponsesTotal"), source)
	}
	if !strings.Contains(source, "func sendBadRequest(ftx fiber.Ctx, clientID string, cause error) (err error)") {
		t.Fatalf("expected sendBadRequest helper, got:\n%s", source)
	}
	if !strings.Contains(source, `errBadRequestData("bad request")`) {
		t.Fatalf("sendBadRequest must use fixed body, got:\n%s", source)
	}
	if !strings.Contains(source, "func sendUnsupportedMediaType(ftx fiber.Ctx, clientID string) (err error)") {
		t.Fatalf("expected sendUnsupportedMediaType helper, got:\n%s", source)
	}
	if !strings.Contains(source, "errUnsupportedMediaType()") {
		t.Fatalf("sendUnsupportedMediaType must route through errValidation code, got:\n%s", source)
	}
}
