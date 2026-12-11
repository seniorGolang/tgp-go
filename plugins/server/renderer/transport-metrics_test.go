// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderTransportMetrics_DefaultSecondsBuckets(t *testing.T) {

	project := transportServerTestProject()
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportMetrics(); err != nil {
		t.Fatalf("RenderTransportMetrics: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "metrics.go"))
	if err != nil {
		t.Fatalf("read metrics.go: %v", err)
	}
	source := string(content)
	for _, want := range []string{
		"var defaultSecondsBuckets = []float64{",
		"0.001", "0.0025", "0.0075", "0.015", "0.02", "0.035", "0.075",
		"func NewMetrics() (m *Metrics)",
		"func newMetrics(durationBuckets []float64, latencyBuckets []float64) (m *Metrics)",
		"func validBuckets(buckets []float64) (ok bool)",
		"durationBuckets = defaultSecondsBuckets",
		"latencyBuckets = defaultSecondsBuckets",
		"Buckets:   durationBuckets",
		"Buckets:   latencyBuckets",
		"func (srv *Server) MetricsRegistry() (reg *prometheus.Registry)",
		"func (srv *Server) ServeMetrics(log *slog.Logger, path string, address string, regs ...*prometheus.Registry)",
		"mergeGatherers{prometheus.DefaultGatherer}",
		"prometheus.DefaultGatherer.(*prometheus.Registry)",
		"promhttp.HandlerFor(gatherers, promhttp.HandlerOpts{})",
		"var identityFamilies = map[string]bool{\"service_versions_count\": true}",
		"type mergeGatherers []prometheus.Gatherer",
		"func (mg mergeGatherers) Gather() (out []*io_prometheus_client.MetricFamily, err error)",
		"func gathererMetrics(i int, g prometheus.Gatherer) (mfs []*io_prometheus_client.MetricFamily, errs prometheus.MultiError)",
		"func mergeFamily(families map[string]*io_prometheus_client.MetricFamily, series map[string]map[uint64]*io_prometheus_client.Metric, schemas map[string][]string, mf *io_prometheus_client.MetricFamily) (errs prometheus.MultiError)",
		"func mergeMetric(family *io_prometheus_client.MetricFamily, index map[uint64]*io_prometheus_client.Metric, identity bool, name string, m *io_prometheus_client.Metric) (err error)",
		"func mergeHistogram(prev *io_prometheus_client.Histogram, next *io_prometheus_client.Histogram, name string) (err error)",
		"func seriesHash(name string, m *io_prometheus_client.Metric) (sum uint64)",
		"func labelPairOrder(a *io_prometheus_client.LabelPair, b *io_prometheus_client.LabelPair) (order int)",
		"func sortedFamilies(families map[string]*io_prometheus_client.MetricFamily) (out []*io_prometheus_client.MetricFamily)",
		"func labelNames(m *io_prometheus_client.Metric) (names []string)",
		"family %q: help/type mismatch",
		"family %q: label set drift",
		"family %q: merge unsupported",
		"family %q: bucket layout mismatch",
		"metric %q: identity diverged",
		"[from Gatherer #%d] %w",
		"proto.Equal(prev, m)",
		"errs.MaybeUnwrap()",
		"default:",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("metrics.go must contain %q, got:\n%s", want, source)
		}
	}
	for _, stale := range []string{
		"prometheus.Gatherers(",
		"WireInternal",
	} {
		if strings.Contains(source, stale) {
			t.Fatalf("metrics.go must not contain %q, got:\n%s", stale, source)
		}
	}
	if strings.Contains(source, "0.001, 0.005, 0.01, 0.025") {
		t.Fatalf("old coarse bucket ladder must not remain, got:\n%s", source)
	}
	if strings.Contains(source, "NewGoCollector") {
		t.Fatalf("go collector must come from DefaultGatherer, not the private registry, got:\n%s", source)
	}
}

// Rendered harness output must pass the behavioral merge suite: the generated
// mergeGatherers is exercised against synthetic registry pairs in the nested
// testdata module (testdatasets are skipped by wildcard package walks).
func TestRenderTransportMetrics_MergeBehavior(t *testing.T) {

	dir := filepath.Join("testdata", "metricsmerge")
	renderer := NewTransportRenderer(transportServerTestProject(), dir)
	if err := renderer.RenderTransportMetrics(); err != nil {
		t.Fatalf("RenderTransportMetrics: %v", err)
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated merge behavior tests failed: %v\n%s", err, out)
	}
}

func TestRenderTransportOptions_DurationAndLatencyBuckets(t *testing.T) {

	project := transportServerTestProject()
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportOptions(); err != nil {
		t.Fatalf("RenderTransportOptions: %v", err)
	}
	if err := renderer.RenderTransportMetrics(); err != nil {
		t.Fatalf("RenderTransportMetrics: %v", err)
	}
	if err := renderer.RenderTransportServer(); err != nil {
		t.Fatalf("RenderTransportServer: %v", err)
	}

	optionsContent, err := os.ReadFile(filepath.Join(dir, "options.go"))
	if err != nil {
		t.Fatalf("read options.go: %v", err)
	}
	optionsSource := string(optionsContent)
	for _, want := range []string{
		"func DurationBuckets(buckets ...float64) (opt Option)",
		"func LatencyBuckets(buckets ...float64) (opt Option)",
		"if !validBuckets(buckets)",
		"srv.durationBuckets = append([]float64{}, buckets...)",
		"srv.latencyBuckets = append([]float64{}, buckets...)",
	} {
		if !strings.Contains(optionsSource, want) {
			t.Fatalf("options.go must contain %q, got:\n%s", want, optionsSource)
		}
	}

	serverContent, err := os.ReadFile(filepath.Join(dir, "server.go"))
	if err != nil {
		t.Fatalf("read server.go: %v", err)
	}
	serverSource := string(serverContent)
	for _, want := range []string{
		"durationBuckets []float64",
		"latencyBuckets",
		"srv.metrics = newMetrics(srv.durationBuckets, srv.latencyBuckets)",
	} {
		if !strings.Contains(serverSource, want) {
			t.Fatalf("server.go must contain %q, got:\n%s", want, serverSource)
		}
	}
}

func TestRenderTransportOptions_BucketsOnlyWithMetrics(t *testing.T) {

	project := transportServerTestProject()
	for _, contract := range project.Contracts {
		delete(contract.Annotations, TagMetrics)
	}
	dir := filepath.Join(t.TempDir(), "transport")
	renderer := NewTransportRenderer(project, dir)
	if err := renderer.RenderTransportOptions(); err != nil {
		t.Fatalf("RenderTransportOptions: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "options.go"))
	if err != nil {
		t.Fatalf("read options.go: %v", err)
	}
	source := string(content)
	if strings.Contains(source, "DurationBuckets") || strings.Contains(source, "LatencyBuckets") {
		t.Fatalf("bucket options must not be generated without @tg metrics, got:\n%s", source)
	}
}
