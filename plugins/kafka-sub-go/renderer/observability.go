// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive
)

const (
	prometheusPath = "github.com/prometheus/client_golang/prometheus"
	otelCodesPath  = "go.opentelemetry.io/otel/codes"
)

func (r *Renderer) renderMetrics() (err error) {

	file := NewSrcFile(r.pkgName)
	file.Type().Id("metrics").StructFunc(func(group *Group) {
		for _, field := range consumeMetricFields() {
			if field.pointer {
				group.Id(field.name).Op("*").Qual(field.pkg, field.kind)
				continue
			}
			group.Id(field.name).Qual(field.pkg, field.kind)
		}
	})
	file.Line()
	file.Func().Id("newMetrics").Params(Id("registerer").Qual(prometheusPath, "Registerer")).Params(
		Id("result").Op("*").Id("metrics"),
		Id("err").Error(),
	).BlockFunc(func(body *Group) {
		body.Line()
		body.Id("result").Op("=").Op("&").Id("metrics").CustomFunc(multiBraces(), func(group *Group) {
			for _, field := range consumeMetricFields() {
				group.Add(Id(field.name).Op(":").Add(field.value()))
			}
		})
		for _, field := range consumeMetricFields() {
			body.If(
				List(Id("result").Dot(field.name), Id("err")).Op("=").Id("registerOrGet").Call(Id("registerer"), Id("result").Dot(field.name)),
				Id("err").Op("!=").Nil(),
			).Block(Return(Nil(), Id("err")))
		}
		body.Return(Id("result"), Nil())
	})
	file.Line()
	file.Func().Id("registerOrGet").Op("[").Id("T").Qual(prometheusPath, "Collector").Op("]").Params(
		Id("reg").Qual(prometheusPath, "Registerer"),
		Id("collector").Id("T"),
	).Params(
		Id("result").Id("T"),
		Id("err").Error(),
	).BlockFunc(func(body *Group) {
		body.Line()
		body.If(
			Id("err").Op("=").Id("reg").Dot("Register").Call(Id("collector")),
			Id("err").Op("==").Nil(),
		).Block(Return(Id("collector"), Nil()))
		body.Var().Id("registered").Qual(prometheusPath, "AlreadyRegisteredError")
		body.If(
			Op("!").Qual("errors", "As").Call(Id("err"), Op("&").Id("registered")),
		).Block(Return(Id("result"), Id("err")))
		body.Var().Id("ok").Bool()
		body.List(Id("result"), Id("ok")).Op("=").Id("registered").Dot("ExistingCollector").Assert(Id("T"))
		body.If(Op("!").Id("ok")).Block(Return(
			Id("result"),
			Qual("fmt", "Errorf").Call(
				Lit("registered collector has type %T, want %T"),
				Id("registered").Dot("ExistingCollector"),
				Id("collector"),
			),
		))
		body.Return(Id("result"), Nil())
	})
	file.Line()
	r.observeDecode(&file)
	file.Line()
	r.observeHandler(&file)
	return file.Save(filepath.Join(r.outDir, "metrics.go"))
}

func (r *Renderer) observeDecode(file *GoFile) {

	file.Func().Params(Id("client").Op("*").Id("Client")).Id("observeDecode").Params(
		Id("contract").String(),
		Id("method").String(),
		Id("topic").String(),
		Id("bytes").Int(),
		Id("duration").Qual("time", "Duration"),
		Id("err").Error(),
	).BlockFunc(func(body *Group) {
		body.Line()
		body.If(Id("client").Dot("metrics").Op("==").Nil()).Block(Return())
		body.Id("result").Op(":=").Lit("ok")
		body.If(Id("err").Op("!=").Nil()).Block(
			Id("result").Op("=").Lit("error"),
			Id("client").Dot("metrics").Dot("records").Dot("WithLabelValues").Call(
				Id("contract"), Id("method"), Id("topic"), Id("result"), Lit("decode"),
			).Dot("Inc").Call(),
			Id("client").Dot("metrics").Dot("bytes").Dot("WithLabelValues").Call(
				Id("contract"), Id("method"), Id("topic"), Id("result"),
			).Dot("Add").Call(Id("float64").Call(Id("bytes"))),
		)
		body.Id("client").Dot("metrics").Dot("decodeDuration").Dot("WithLabelValues").Call(
			Id("contract"), Id("method"), Id("topic"), Id("result"),
		).Dot("Observe").Call(Id("duration").Dot("Seconds").Call())
	})
}

func (r *Renderer) observeHandler(file *GoFile) {

	file.Func().Params(Id("client").Op("*").Id("Client")).Id("observeHandler").Params(
		Id("contract").String(),
		Id("method").String(),
		Id("topic").String(),
		Id("records").Int(),
		Id("bytes").Int(),
		Id("duration").Qual("time", "Duration"),
		Id("err").Error(),
	).BlockFunc(func(body *Group) {
		body.Line()
		body.If(Id("client").Dot("metrics").Op("==").Nil()).Block(Return())
		body.Id("result").Op(":=").Lit("ok")
		body.Id("cause").Op(":=").Lit("none")
		body.If(Id("err").Op("!=").Nil()).Block(
			Id("result").Op("=").Lit("error"),
			Id("cause").Op("=").Lit("handler"),
		)
		body.Id("client").Dot("metrics").Dot("handlerDuration").Dot("WithLabelValues").Call(
			Id("contract"), Id("method"), Id("topic"), Id("result"),
		).Dot("Observe").Call(Id("duration").Dot("Seconds").Call())
		body.Id("client").Dot("metrics").Dot("records").Dot("WithLabelValues").Call(
			Id("contract"), Id("method"), Id("topic"), Id("result"), Id("cause"),
		).Dot("Add").Call(Id("float64").Call(Id("records")))
		body.Id("client").Dot("metrics").Dot("bytes").Dot("WithLabelValues").Call(
			Id("contract"), Id("method"), Id("topic"), Id("result"),
		).Dot("Add").Call(Id("float64").Call(Id("bytes")))
	})
}

func (r *Renderer) renderTracing() (err error) {

	file := NewSrcFile(r.pkgName)
	file.Func().Params(Id("client").Op("*").Id("Client")).Id("startConsumeSpan").Params(
		Id("ctx").Qual("context", "Context"),
		Id("contract").String(),
		Id("method").String(),
		Id("topic").String(),
		Id("records").Int(),
	).Params(
		Id("spanContext").Qual("context", "Context"),
		Id("finish").Func().Params(Id("err").Error()),
	).BlockFunc(func(body *Group) {
		body.Line()
		body.If(Id("client").Dot("tracer").Op("==").Nil()).Block(
			Return(Id("ctx"), Func().Params(Id("err").Error()).Block()),
		)
		body.List(Id("spanContext"), Id("span")).Op(":=").Id("client").Dot("tracer").Dot("Start").Call(
			Id("ctx"),
			Lit("kafka.consume/").Op("+").Id("contract").Op("+").Lit(".").Op("+").Id("method"),
		)
		body.Return(Id("spanContext"), finishSpan())
	})
	return file.Save(filepath.Join(r.outDir, "tracing.go"))
}

func finishSpan() *Statement {

	return Func().Params(Id("err").Error()).BlockFunc(func(body *Group) {
		body.If(Id("err").Op("!=").Nil()).Block(
			Id("span").Dot("RecordError").Call(Id("err")),
			Id("span").Dot("SetStatus").Call(Qual(otelCodesPath, "Error"), Id("err").Dot("Error").Call()),
		)
		body.Id("span").Dot("End").Call()
	})
}

type metricField struct {
	name    string
	kind    string
	pkg     string
	pointer bool
	value   func() *Statement
}

func consumeMetricFields() (fields []metricField) {

	return []metricField{
		{name: "polls", kind: "CounterVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newCounterVec("consume_polls_total", "Число циклов чтения Kafka.", Lit("result"), Lit("cause"))
		}},
		{name: "pollDuration", kind: "HistogramVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newHistogramVec("consume_poll_duration_seconds", "Длительность опроса и обработки.", Lit("result"))
		}},
		{name: "pollActive", kind: "Gauge", pkg: prometheusPath, value: func() *Statement {
			return Qual(prometheusPath, "NewGauge").Call(
				Qual(prometheusPath, "GaugeOpts").Add(inlineGroup(
					Id("Namespace").Op(":").Lit("tgp_kafka"),
					Id("Name").Op(":").Lit("consume_poll_active"),
					Id("Help").Op(":").Lit("Признак активной обработки опроса."),
				)),
			)
		}},
		{name: "records", kind: "CounterVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newCounterVec("consume_records_total", "Число обработанных записей.",
				Lit("contract"), Lit("method"), Lit("topic"), Lit("result"), Lit("cause"))
		}},
		{name: "bytes", kind: "CounterVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newCounterVec("consume_bytes_total", "Размер тел обработанных записей.",
				Lit("contract"), Lit("method"), Lit("topic"), Lit("result"))
		}},
		{name: "decodeDuration", kind: "HistogramVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newHistogramVec("consume_decode_duration_seconds", "Длительность разбора записей.",
				Lit("contract"), Lit("method"), Lit("topic"), Lit("result"))
		}},
		{name: "handlerDuration", kind: "HistogramVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newHistogramVec("consume_handler_duration_seconds", "Длительность обработчиков.",
				Lit("contract"), Lit("method"), Lit("topic"), Lit("result"))
		}},
		{name: "lag", kind: "GaugeVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return Qual(prometheusPath, "NewGaugeVec").Call(
				Qual(prometheusPath, "GaugeOpts").Add(inlineGroup(
					Id("Namespace").Op(":").Lit("tgp_kafka"),
					Id("Name").Op(":").Lit("consume_lag_records"),
					Id("Help").Op(":").Lit("Лаг чтения по partition."),
				)),
				Index().String().Add(inlineGroup(Lit("topic"), Lit("partition"))),
			)
		}},
		{name: "lagScrapeErrors", kind: "CounterVec", pkg: prometheusPath, pointer: true, value: func() *Statement {
			return newCounterVec("consume_lag_scrape_errors_total", "Ошибки обновления лага.", Lit("cause"))
		}},
	}
}

func newCounterVec(name string, help string, labels ...Code) *Statement {

	return Qual(prometheusPath, "NewCounterVec").Call(
		Qual(prometheusPath, "CounterOpts").Add(inlineGroup(
			Id("Namespace").Op(":").Lit("tgp_kafka"),
			Id("Name").Op(":").Lit(name),
			Id("Help").Op(":").Lit(help),
		)),
		Index().String().Add(inlineGroup(labels...)),
	)
}

func newHistogramVec(name string, help string, labels ...Code) *Statement {

	return Qual(prometheusPath, "NewHistogramVec").Call(
		Qual(prometheusPath, "HistogramOpts").Add(inlineGroup(
			Id("Namespace").Op(":").Lit("tgp_kafka"),
			Id("Name").Op(":").Lit(name),
			Id("Help").Op(":").Lit(help),
		)),
		Index().String().Add(inlineGroup(labels...)),
	)
}

func inlineGroup(items ...Code) *Statement {

	return CustomFunc(Options{Open: "{", Close: "}", Separator: ", "}, func(group *Group) {
		for _, item := range items {
			group.Add(item)
		}
	})
}

func multiBraces() Options {

	return Options{Open: "{", Close: "}", Separator: ",", Multi: true}
}
