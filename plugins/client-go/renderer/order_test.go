// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func authProject() (project *model.Project) {

	project = &model.Project{
		ModulePath: "example",
		Types:      map[string]*model.Type{},
		Contracts: []*model.Contract{{
			Name:    "Modes",
			PkgPath: "example/contracts",
			ID:      "Modes",
			Annotations: tags.DocTags{
				model.TagServerHTTP: "",
			},
			Methods: []*model.Method{{
				Name: "Ping",
				Args: []*model.Variable{
					{Name: "ctx", TypeID: "context:Context"},
				},
				Results: []*model.Variable{
					{Name: "message", TypeID: "string"},
					{Name: "err", TypeID: "error"},
				},
				Annotations: tags.DocTags{
					model.TagHTTPMethod: "GET",
					model.TagHTTPPath:   "/ping",
				},
			}},
		}},
	}
	return project
}

func TestRenderOptionOrder_CompositionLivesInNew(t *testing.T) {

	project := authProject()
	project.Annotations = tags.DocTags{
		"security": "http:bearer:JWT|jwks=/jwks/{sub}/.well-known/keys",
	}
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, project.ModulePath, "client")
	if err := renderer.RenderToken(); err != nil {
		t.Fatalf("RenderToken: %v", err)
	}
	if err := renderer.RenderClientOptions(); err != nil {
		t.Fatalf("RenderClientOptions: %v", err)
	}
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}

	options := mustRead(t, filepath.Join(dir, "options.go"))
	for _, fragment := range []string{
		"func httpTransportOf(",
		"cli.tlsConfig = tlsConfig",
		"cli.tokenSrc = src",
	} {
		if !strings.Contains(options, fragment) {
			t.Fatalf("options.go missing %q:\n%s", fragment, options)
		}
	}
	for _, fragment := range []string{
		"transport.TLSClientConfig",
		"&oauth2.Transport",
	} {
		if strings.Contains(options, fragment) {
			t.Fatalf("options.go must not mutate transport (%q):\n%s", fragment, options)
		}
	}

	clientSrc := mustRead(t, filepath.Join(dir, "client.go"))
	for _, fragment := range []string{
		"func (cli *Client) applyTLS()",
		"cli.applyTLS()",
		"&oauth2.Transport{",
		"cli.tokenSrc != nil",
	} {
		if !strings.Contains(clientSrc, fragment) {
			t.Fatalf("client.go missing %q:\n%s", fragment, clientSrc)
		}
	}
	optsIdx := strings.Index(clientSrc, "cli.applyOpts(opts)")
	tlsIdx := strings.Index(clientSrc, "cli.applyTLS()")
	oauthIdx := strings.Index(clientSrc, "&oauth2.Transport{")
	resourceIdx := strings.Index(clientSrc, "cli.wireResourceAuth()")
	if optsIdx < 0 || tlsIdx < optsIdx || oauthIdx < tlsIdx || resourceIdx < oauthIdx {
		t.Fatalf("composition order must be applyOpts → applyTLS → oauth2 → wireResourceAuth:\n%s", clientSrc)
	}
}

func TestRenderOptionOrder_WithoutSecurity(t *testing.T) {

	project := authProject()
	dir := filepath.Join(t.TempDir(), "client")
	renderer := NewClientRenderer(project, dir, project.ModulePath, "client")
	if err := renderer.RenderToken(); err != nil {
		t.Fatalf("RenderToken: %v", err)
	}
	if err := renderer.RenderClientOptions(); err != nil {
		t.Fatalf("RenderClientOptions: %v", err)
	}
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}

	options := mustRead(t, filepath.Join(dir, "options.go"))
	if strings.Contains(options, "TokenSource") || strings.Contains(options, "oauth2") {
		t.Fatalf("auth surface must not exist without security:\n%s", options)
	}
	if !strings.Contains(options, "cli.tlsConfig = tlsConfig") {
		t.Fatalf("ConfigTLS must store config without security:\n%s", options)
	}
	clientSrc := mustRead(t, filepath.Join(dir, "client.go"))
	if !strings.Contains(clientSrc, "cli.applyTLS()") {
		t.Fatalf("client.go must apply stored TLS config:\n%s", clientSrc)
	}
	if strings.Contains(clientSrc, "oauth2") {
		t.Fatalf("client.go must not reference oauth2 without security:\n%s", clientSrc)
	}
}

func TestOptionOrder_RuntimeTLS(t *testing.T) {

	root := t.TempDir()
	dir := filepath.Join(root, "client")
	project := authProject()
	project.Annotations = tags.DocTags{
		"security": "http:bearer:JWT|jwks=/jwks/{sub}/.well-known/keys",
	}
	renderer := NewClientRenderer(project, dir, project.ModulePath, "client")
	if err := renderer.RenderToken(); err != nil {
		t.Fatalf("RenderToken: %v", err)
	}
	if err := renderer.RenderClientOptions(); err != nil {
		t.Fatalf("RenderClientOptions: %v", err)
	}
	if err := renderer.RenderVersion(); err != nil {
		t.Fatalf("RenderVersion: %v", err)
	}
	if err := renderer.RenderClient(); err != nil {
		t.Fatalf("RenderClient: %v", err)
	}
	if err := renderer.RenderPathHelpers(); err != nil {
		t.Fatalf("RenderPathHelpers: %v", err)
	}
	if err := renderer.RenderStreamHelpers(); err != nil {
		t.Fatalf("RenderStreamHelpers: %v", err)
	}
	if err := renderer.RenderClientError(); err != nil {
		t.Fatalf("RenderClientError: %v", err)
	}
	if err := renderer.RenderHTTP(); err != nil {
		t.Fatalf("RenderHTTP: %v", err)
	}
	if err := renderer.RenderExchange(project.Contracts[0]); err != nil {
		t.Fatalf("RenderExchange: %v", err)
	}
	if err := renderer.RenderServiceClient(project.Contracts[0]); err != nil {
		t.Fatalf("RenderServiceClient: %v", err)
	}

	goMod := "module example\n\ngo 1.26\n\nrequire (\n" +
		"\tgithub.com/golang-jwt/jwt/v5 v5.3.0\n" +
		"\tgithub.com/google/uuid v1.6.0\n" +
		"\tgolang.org/x/oauth2 v0.30.0\n" +
		")\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}

	testSrc := `package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

type staticSource struct{}

func (staticSource) Token() (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "static", TokenType: "Bearer"}, nil
}

type opaqueRoundTripper struct{ base http.RoundTripper }

func (o *opaqueRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return o.base.RoundTrip(req)
}

func baseTransport(rt http.RoundTripper) (base *http.Transport) {

	for rt != nil {
		if transport, ok := rt.(*http.Transport); ok {
			return transport
		}
		if source, ok := rt.(*oauth2.Transport); ok {
			rt = source.Base
			continue
		}
		return nil
	}
	return nil
}

func ping(t *testing.T, cli *Client, endpoint string) (body string, err error) {

	t.Helper()
	req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint+"/ping", nil)
	if reqErr != nil {
		return "", reqErr
	}
	resp, respErr := cli.httpClient.Do(req)
	if respErr != nil {
		return "", respErr
	}
	defer resp.Body.Close()
	data, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return "", readErr
	}
	return string(data), nil
}

func TestOptionOrderTLSChain(t *testing.T) {

	marker := &tls.Config{MinVersion: tls.VersionTLS13}
	for _, opts := range [][]Option{
		{ConfigTLS(marker), TokenSource(staticSource{})},
		{TokenSource(staticSource{}), ConfigTLS(marker)},
	} {
		cli := New("http://127.0.0.1:1", opts...)
		base := baseTransport(cli.httpClient.Transport)
		if base == nil {
			t.Fatal("no *http.Transport base in chain")
		}
		if base.TLSClientConfig != marker {
			t.Fatal("TLS config must reach the base transport in any option order")
		}
	}
}

func TestOptionOrderCustomTransport(t *testing.T) {

	marker := &tls.Config{MinVersion: tls.VersionTLS13}
	for _, tlsFirst := range []bool{true, false} {
		custom := &http.Transport{}
		opts := []Option{Transport(custom), ConfigTLS(marker)}
		if !tlsFirst {
			opts = []Option{ConfigTLS(marker), Transport(custom)}
		}
		New("http://127.0.0.1:1", opts...)
		if custom.TLSClientConfig != marker {
			t.Fatal("TLS config must apply to a custom transport in any option order")
		}
	}
	for _, tlsFirst := range []bool{true, false} {
		custom := &http.Transport{}
		opts := []Option{Transport(custom), TokenSource(staticSource{})}
		if !tlsFirst {
			opts = []Option{TokenSource(staticSource{}), Transport(custom)}
		}
		cli := New("http://127.0.0.1:1", opts...)
		wrapped, ok := cli.httpClient.Transport.(*oauth2.Transport)
		if !ok || wrapped.Base != custom {
			t.Fatal("token source must wrap the custom transport in any option order")
		}
	}
}

func TestOptionOrderOpaqueWrapper(t *testing.T) {

	inner := &http.Transport{}
	New("http://127.0.0.1:1", Transport(&opaqueRoundTripper{base: inner}), ConfigTLS(&tls.Config{MinVersion: tls.VersionTLS13}))
	if inner.TLSClientConfig != nil {
		t.Fatal("TLS must not be forced through an opaque wrapper")
	}
}

func TestOptionOrderLive(t *testing.T) {

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer static" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte("pong"))
	}))
	t.Cleanup(srv.Close)

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	tlsCfg := &tls.Config{RootCAs: pool}

	for _, order := range []struct {
		name string
		opts []Option
	}{
		{name: "source before tls", opts: []Option{TokenSource(staticSource{}), ConfigTLS(tlsCfg)}},
		{name: "tls before source", opts: []Option{ConfigTLS(tlsCfg), TokenSource(staticSource{})}},
	} {
		t.Run(order.name, func(t *testing.T) {
			cli := New(srv.URL, order.opts...)
			body, err := ping(t, cli, srv.URL)
			if err != nil {
				t.Fatalf("ping: %v", err)
			}
			if body != "pong" {
				t.Fatalf("body=%q", body)
			}
		})
	}

	broken := New(srv.URL, TokenSource(staticSource{}))
	if _, err := ping(t, broken, srv.URL); err == nil {
		t.Fatal("expected TLS failure without ConfigTLS")
	}
}
`
	if err := os.WriteFile(filepath.Join(dir, "order_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "test", "-mod=mod", "./client/")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GO111MODULE=on")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go test client: %v\n%s", err, out)
	}
}
