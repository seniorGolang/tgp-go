package metricsmerge

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"google.golang.org/protobuf/proto"
)

const testHostname = "harness-host"

func seedRegistry(value float64) *prometheus.Registry {

	reg := prometheus.NewRegistry()
	gauge := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Name: "service_versions_count", Help: "Versions of service parts",
	}, []string{"part", "version", "hostname"})
	gauge.WithLabelValues("astg", VersionASTg, testHostname).Set(value)
	return reg
}

func entryCounterRegistry(value float64, clientID string) *prometheus.Registry {

	reg := prometheus.NewRegistry()
	counter := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
		Name: "service_entry_requests_total", Help: "Incoming HTTP requests to all endpoints",
	}, []string{"protocol", "result", "client_id"})
	counter.WithLabelValues("rest", "ok", clientID).Add(value)
	return reg
}

func durationHistogramRegistry(buckets []float64, observations []float64) *prometheus.Registry {

	reg := prometheus.NewRegistry()
	histogram := promauto.With(reg).NewHistogramVec(prometheus.HistogramOpts{
		Name: "service_request_duration_seconds", Help: "Full HTTP request duration in seconds",
		Buckets: buckets,
	}, []string{"client_id"})
	for _, observation := range observations {
		histogram.WithLabelValues("c1").Observe(observation)
	}
	return reg
}

func encodeText(t *testing.T, families []*dto.MetricFamily) (text string) {

	t.Helper()
	buf := &bytes.Buffer{}
	for _, family := range families {
		if _, err := expfmt.MetricFamilyToText(buf, family); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	text = buf.String()
	return
}

func mustGather(t *testing.T, gatherer prometheus.Gatherer) (families []*dto.MetricFamily) {

	t.Helper()
	var err error
	if families, err = gatherer.Gather(); err != nil {
		t.Fatalf("gather: %v", err)
	}
	return
}

func labelValue(metric *dto.Metric, name string) (value string) {

	for _, pair := range metric.Label {
		if pair.GetName() == name {
			value = pair.GetValue()
		}
	}
	return
}

func httpStatus(handler http.Handler) (status int) {

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	status = recorder.Code
	return
}

func TestMergeCounterSumSameLabels(t *testing.T) {

	families, err := mergeGatherers{entryCounterRegistry(5, "c1"), entryCounterRegistry(5, "c1")}.Gather()
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(families) != 1 || len(families[0].Metric) != 1 {
		t.Fatalf("expected 1 family / 1 series, got %d / %d", len(families), len(families[0].Metric))
	}
	if value := *families[0].Metric[0].Counter.Value; value != 10 {
		t.Fatalf("5+5 must merge to 10, got %v", value)
	}
}

func TestMergeCounterDisjointSeriesOrder(t *testing.T) {

	families, err := mergeGatherers{entryCounterRegistry(1, "a"), entryCounterRegistry(2, "b")}.Gather()
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(families[0].Metric) != 2 {
		t.Fatalf("expected 2 series, got %d", len(families[0].Metric))
	}
	if got := labelValue(families[0].Metric[0], "client_id"); got != "a" || *families[0].Metric[0].Counter.Value != 1 {
		t.Fatalf("first series must come from first registry, got %s=%v", got, *families[0].Metric[0].Counter.Value)
	}
	if got := labelValue(families[0].Metric[1], "client_id"); got != "b" || *families[0].Metric[1].Counter.Value != 2 {
		t.Fatalf("second series must come from second registry, got %s=%v", got, *families[0].Metric[1].Counter.Value)
	}
}

func TestMergeHistogramSum(t *testing.T) {

	std := []float64{0.1, 0.5, 1}
	families, err := mergeGatherers{
		durationHistogramRegistry(std, []float64{0.05, 0.2}),
		durationHistogramRegistry(std, []float64{0.3}),
	}.Gather()
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	histogram := families[0].Metric[0].Histogram
	if *histogram.SampleCount != 3 {
		t.Fatalf("sample count: want 3, got %d", *histogram.SampleCount)
	}
	if *histogram.SampleSum != 0.55 {
		t.Fatalf("sample sum: want 0.55, got %v", *histogram.SampleSum)
	}
	if len(histogram.Bucket) != 3 {
		t.Fatalf("expected 3 finite buckets (+Inf is expfmt-side), got %d", len(histogram.Bucket))
	}
	if *histogram.Bucket[0].CumulativeCount != 1 || *histogram.Bucket[1].CumulativeCount != 3 || *histogram.Bucket[2].CumulativeCount != 3 {
		t.Fatalf("cumulative counts wrong: %+v", histogram.Bucket)
	}
}

func TestMergeHistogramBucketMismatch(t *testing.T) {

	std := []float64{0.1, 0.5, 1}
	other := []float64{0.2, 0.5, 1}
	gatherers := mergeGatherers{durationHistogramRegistry(std, []float64{0.05}), durationHistogramRegistry(other, []float64{0.3})}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`family "service_request_duration_seconds": bucket layout mismatch`)) {
		t.Fatalf("expected bucket layout mismatch, got: %v", err)
	}
}

func TestMergeIdentityDedup(t *testing.T) {

	families, err := mergeGatherers{seedRegistry(1), seedRegistry(1)}.Gather()
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(families) != 1 || len(families[0].Metric) != 1 {
		t.Fatalf("expected 1 family / 1 series, got %d / %d", len(families), len(families[0].Metric))
	}
	handler := promhttp.HandlerFor(mergeGatherers{prometheus.DefaultGatherer, seedRegistry(1), seedRegistry(1)}, promhttp.HandlerOpts{})
	if status := httpStatus(handler); status != http.StatusOK {
		t.Fatalf("expected HTTP 200 through promhttp, got %d", status)
	}
}

func TestMergeIdentityDiverged(t *testing.T) {

	gatherers := mergeGatherers{seedRegistry(1), seedRegistry(2)}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`metric "service_versions_count": identity diverged`)) {
		t.Fatalf("expected identity divergence error, got: %v", err)
	}
}

func TestMergeSummaryUnsupported(t *testing.T) {

	mk := func() *prometheus.Registry {
		reg := prometheus.NewRegistry()
		summary := promauto.With(reg).NewSummaryVec(prometheus.SummaryOpts{
			Name: "service_slow_total", Help: "s",
			Objectives: map[float64]float64{0.5: 0.05},
		}, []string{"client_id"})
		summary.WithLabelValues("c1").Observe(1)
		return reg
	}
	gatherers := mergeGatherers{mk(), mk()}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`family "service_slow_total": merge unsupported`)) {
		t.Fatalf("expected merge unsupported, got: %v", err)
	}
}

func TestMergeLabelSetDrift(t *testing.T) {

	drifted := func() *prometheus.Registry {
		reg := prometheus.NewRegistry()
		counter := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "service_entry_requests_total", Help: "Incoming HTTP requests to all endpoints",
		}, []string{"protocol", "result", "peer"})
		counter.WithLabelValues("rest", "ok", "x").Add(1)
		return reg
	}
	gatherers := mergeGatherers{entryCounterRegistry(1, "c1"), drifted()}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`family "service_entry_requests_total": label set drift`)) {
		t.Fatalf("expected label set drift, got: %v", err)
	}
}

func TestMergeHelpTypeMismatch(t *testing.T) {

	otherHelp := func() *prometheus.Registry {
		reg := prometheus.NewRegistry()
		counter := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "service_entry_requests_total", Help: "different help",
		}, []string{"protocol", "result", "client_id"})
		counter.WithLabelValues("rest", "ok", "c1").Add(1)
		return reg
	}
	gatherers := mergeGatherers{entryCounterRegistry(1, "c1"), otherHelp()}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`family "service_entry_requests_total": help/type mismatch`)) {
		t.Fatalf("expected help/type mismatch, got: %v", err)
	}
}

func TestMergeGathererErrorPrefix(t *testing.T) {

	gatherers := mergeGatherers{entryCounterRegistry(1, "c1"), failGatherer{errors.New("boom")}}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte("[from Gatherer #2] boom")) {
		t.Fatalf("expected [from Gatherer #2] prefix, got: %v", err)
	}
	failing := mergeGatherers{failGatherer{prometheus.MultiError{errors.New("a"), errors.New("b")}}}
	if _, err := failing.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte("[from Gatherer #1] a")) || !bytes.Contains([]byte(err.Error()), []byte("[from Gatherer #1] b")) {
		t.Fatalf("expected flattened prefixed MultiError, got: %v", err)
	}
}

// Collection must not abort: every drifted family is reported in one scrape
// and healthy families still merge through.
func TestMergeCollectsAllErrors(t *testing.T) {

	brokenHelp := func(help string) *prometheus.Registry {
		reg := prometheus.NewRegistry()
		promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "service_alpha_total", Help: help,
		}, []string{"k"}).WithLabelValues("x").Add(1)
		return reg
	}
	brokenDrift := func(label string) *prometheus.Registry {
		reg := prometheus.NewRegistry()
		promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "service_beta_total", Help: "b",
		}, []string{label}).WithLabelValues("x").Add(1)
		return reg
	}
	healthy := func(value float64) *prometheus.Registry {
		reg := prometheus.NewRegistry()
		promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "service_entry_requests_total", Help: "Incoming HTTP requests to all endpoints",
		}, []string{"protocol", "result", "client_id"}).WithLabelValues("rest", "ok", "c1").Add(value)
		return reg
	}
	gatherers := mergeGatherers{
		prometheus.Gatherers{brokenHelp("helpA"), brokenDrift("k"), healthy(2)},
		prometheus.Gatherers{brokenHelp("helpB"), brokenDrift("j"), healthy(3)},
	}
	families, err := gatherers.Gather()
	if err == nil {
		t.Fatalf("expected collected errors, got nil")
	}
	message := err.Error()
	for _, want := range []string{
		"2 error(s) occurred:",
		`family "service_alpha_total": help/type mismatch`,
		`family "service_beta_total": label set drift`,
	} {
		if !bytes.Contains([]byte(message), []byte(want)) {
			t.Fatalf("expected %q in combined error, got:\n%s", want, message)
		}
	}
	var healthyFamily *dto.MetricFamily
	for _, family := range families {
		if family.GetName() == "service_entry_requests_total" {
			healthyFamily = family
		}
	}
	if healthyFamily == nil || len(healthyFamily.Metric) != 1 {
		t.Fatalf("healthy family must still merge, got %+v", families)
	}
	if value := *healthyFamily.Metric[0].Counter.Value; value != 5 {
		t.Fatalf("healthy family must merge 2+3, got %v", value)
	}
}

// An unknown future dto metric type must fail loudly instead of being dropped.
func TestMergeUnknownTypeUnsupported(t *testing.T) {

	native := func() *dto.MetricFamily {
		return &dto.MetricFamily{
			Name: proto.String("service_native_total"),
			Help: proto.String("n"),
			Type: dto.MetricType_GAUGE_HISTOGRAM.Enum(),
			Metric: []*dto.Metric{{
				Label: []*dto.LabelPair{{Name: proto.String("k"), Value: proto.String("x")}},
				Gauge: &dto.Gauge{Value: proto.Float64(1)},
			}},
		}
	}
	gatherers := mergeGatherers{replayGatherer{[]*dto.MetricFamily{native()}}, replayGatherer{[]*dto.MetricFamily{native()}}}
	if _, err := gatherers.Gather(); err == nil || !bytes.Contains([]byte(err.Error()), []byte(`family "service_native_total": merge unsupported`)) {
		t.Fatalf("expected unknown type to fail loudly, got: %v", err)
	}
}

// Degenerate case: non-intersecting families (including a snapshot of the
// process DefaultGatherer) must expose byte-identically to the pass-through.
func TestMergeByteIdentityWithPassThrough(t *testing.T) {

	rich := func() *prometheus.Registry {
		reg := prometheus.NewRegistry()
		factory := promauto.With(reg)
		factory.NewCounterVec(prometheus.CounterOpts{Name: "service_c_total", Help: "c"}, []string{"k"}).WithLabelValues("x").Add(3)
		factory.NewGaugeVec(prometheus.GaugeOpts{Name: "service_g", Help: "g"}, []string{"k"}).WithLabelValues("x").Set(7)
		factory.NewHistogramVec(prometheus.HistogramOpts{Name: "service_h", Help: "h", Buckets: []float64{1, 2}}, []string{"k"}).WithLabelValues("x").Observe(1.5)
		factory.NewSummaryVec(prometheus.SummaryOpts{Name: "service_s", Help: "s", Objectives: map[float64]float64{0.5: 0.05}}, []string{"k"}).WithLabelValues("x").Observe(2)
		return reg
	}
	snapshot := replayGatherer{mustGather(t, prometheus.DefaultGatherer)}
	sets := []mergeGatherers{
		{rich()},
		{snapshot, rich()},
		{snapshot, replayGatherer{mustGather(t, entryCounterRegistry(1, "a"))}, replayGatherer{mustGather(t, entryCounterRegistry(2, "b"))}},
	}
	for _, set := range sets {
		want, err := prometheus.Gatherers(set).Gather()
		if err != nil {
			t.Fatalf("pass-through: %v", err)
		}
		got, err := set.Gather()
		if err != nil {
			t.Fatalf("merge: %v", err)
		}
		if encodeText(t, got) != encodeText(t, want) {
			t.Fatalf("byte identity broken for %d gatherers:\n--- pass-through ---\n%s\n--- merged ---\n%s", len(set), encodeText(t, want), encodeText(t, got))
		}
	}
}

type failGatherer struct {
	err error
}

func (f failGatherer) Gather() ([]*dto.MetricFamily, error) {
	return nil, f.err
}

type replayGatherer struct {
	families []*dto.MetricFamily
}

func (r replayGatherer) Gather() ([]*dto.MetricFamily, error) {
	return r.families, nil
}
