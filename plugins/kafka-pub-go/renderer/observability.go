// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"

	"github.com/dave/jennifer/jen"
)

const (
	otelAttribute = "go.opentelemetry.io/otel/attribute"
	otelCodes     = "go.opentelemetry.io/otel/codes"
)

func (r *Renderer) renderMetrics() (err error) {

	source := newSrcFile(filepath.Base(r.outDir))
	source.Type().Id("metrics").StructFunc(func(group *jen.Group) {
		for _, field := range produceMetricFields() {
			if field.pointer {
				group.Id(field.name).Op("*").Qual(prometheusPath, field.kind)
				continue
			}
			group.Id(field.name).Qual(prometheusPath, field.kind)
		}
	})
	source.Line()
	source.Func().Id("newMetrics").Params(jen.Id("reg").Qual(prometheusPath, "Registerer")).Params(
		jen.Id("result").Op("*").Id("metrics"),
		jen.Id("err").Error(),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.Id("result").Op("=").Op("&").Id("metrics").CustomFunc(multiBraces(), func(group *jen.Group) {
			for _, field := range produceMetricFields() {
				group.Add(jen.Id(field.name).Op(":").Add(field.value()))
			}
		})
		for _, field := range produceMetricFields() {
			body.If(
				jen.List(jen.Id("result").Dot(field.name), jen.Id("err")).Op("=").Id("registerOrGet").Call(jen.Id("reg"), jen.Id("result").Dot(field.name)),
				jen.Id("err").Op("!=").Nil(),
			).Block(jen.Return(jen.Nil(), jen.Id("err")))
		}
		body.Id("result").Dot("info").Dot("Set").Call(jen.Lit(1))
		body.Return(jen.Id("result"), jen.Nil())
	})
	source.Line()
	source.Func().Id("registerOrGet").Op("[").Id("T").Qual(prometheusPath, "Collector").Op("]").Params(
		jen.Id("reg").Qual(prometheusPath, "Registerer"),
		jen.Id("collector").Id("T"),
	).Params(
		jen.Id("result").Id("T"),
		jen.Id("err").Error(),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.If(
			jen.Id("err").Op("=").Id("reg").Dot("Register").Call(jen.Id("collector")),
			jen.Id("err").Op("==").Nil(),
		).Block(jen.Return(jen.Id("collector"), jen.Nil()))
		body.Var().Id("registered").Qual(prometheusPath, "AlreadyRegisteredError")
		body.If(
			jen.Op("!").Qual("errors", "As").Call(jen.Id("err"), jen.Op("&").Id("registered")),
		).Block(jen.Return(jen.Id("result"), jen.Id("err")))
		body.Var().Id("ok").Bool()
		body.List(jen.Id("result"), jen.Id("ok")).Op("=").Id("registered").Dot("ExistingCollector").Assert(jen.Id("T"))
		body.If(jen.Op("!").Id("ok")).Block(jen.Return(
			jen.Id("result"),
			jen.Qual("fmt", "Errorf").Call(
				jen.Lit("registered collector has type %T, want %T"),
				jen.Id("registered").Dot("ExistingCollector"),
				jen.Id("collector"),
			),
		))
		body.Return(jen.Id("result"), jen.Nil())
	})
	source.Line()
	r.observeProduceCall(source)
	source.Line()
	r.observeProduceRecords(source)
	source.Line()
	r.produceHooks(source)
	return source.Save(filepath.Join(r.outDir, "metrics.go"))
}

func (r *Renderer) observeProduceCall(source *GoFile) {

	source.Func().Params(jen.Id("c").Op("*").Id("Client")).Id("observeProduceCall").Params(
		jen.Id("contract").String(),
		jen.Id("method").String(),
		jen.Id("topic").String(),
		jen.Id("records").Int(),
		jen.Id("duration").Qual("time", "Duration"),
		jen.Id("callErr").Error(),
		jen.Id("cause").String(),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.If(jen.Id("c").Dot("metrics").Op("==").Nil()).Block(jen.Return())
		body.Id("result").Op(":=").Lit("ok")
		body.If(jen.Id("callErr").Op("!=").Nil()).Block(
			jen.Id("result").Op("=").Lit("error"),
		).Else().Block(
			jen.Id("cause").Op("=").Lit("none"),
		)
		body.Id("c").Dot("metrics").Dot("calls").Dot("WithLabelValues").Call(
			jen.Id("contract"), jen.Id("method"), jen.Id("topic"), jen.Id("result"), jen.Id("cause"),
		).Dot("Inc").Call()
		body.Id("c").Dot("metrics").Dot("duration").Dot("WithLabelValues").Call(
			jen.Id("contract"), jen.Id("method"), jen.Id("topic"), jen.Id("result"),
		).Dot("Observe").Call(jen.Id("duration").Dot("Seconds").Call())
		body.If(
			jen.Id("records").Op(">").Lit(0).Op("&&").Id("cause").Op("!=").Lit("encode"),
		).Block(jen.Id("c").Dot("metrics").Dot("batch").Dot("WithLabelValues").Call(jen.Id("topic")).
			Dot("Observe").Call(jen.Id("float64").Call(jen.Id("records"))))
	})
}

func (r *Renderer) observeProduceRecords(source *GoFile) {

	source.Func().Params(jen.Id("c").Op("*").Id("Client")).Id("observeProduceRecords").Params(
		jen.Id("contract").String(),
		jen.Id("method").String(),
		jen.Id("topic").String(),
		jen.Id("outcomes").Index().Id("produceOutcome"),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.If(jen.Id("c").Dot("metrics").Op("==").Nil()).Block(jen.Return())
		body.For(jen.List(jen.Id("_"), jen.Id("outcome")).Op(":=").Range().Id("outcomes")).BlockFunc(func(inner *jen.Group) {
			inner.Id("result").Op(":=").Lit("ok")
			inner.Id("cause").Op(":=").Lit("none")
			inner.If(jen.Id("outcome").Dot("err").Op("!=").Nil()).Block(
				jen.Id("result").Op("=").Lit("error"),
				jen.Id("cause").Op("=").Lit("produce"),
			).Else().Block(jen.Id("c").Dot("metrics").Dot("bytes").Dot("WithLabelValues").Call(
				jen.Id("contract"), jen.Id("method"), jen.Id("topic"),
			).Dot("Add").Call(jen.Id("float64").Call(jen.Id("outcome").Dot("bytes"))))
			inner.Id("c").Dot("metrics").Dot("records").Dot("WithLabelValues").Call(
				jen.Id("contract"), jen.Id("method"), jen.Id("topic"), jen.Id("result"), jen.Id("cause"),
			).Dot("Inc").Call()
		})
	})
}

func (r *Renderer) produceHooks(source *GoFile) {

	source.Func().Params(jen.Id("c").Op("*").Id("Client")).Id("produceHooks").Params().Params(
		jen.Id("hooks").Op("*").Id("produceHooks"),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.If(jen.Id("c").Dot("metrics").Op("==").Nil()).Block(jen.Return(jen.Nil()))
		body.Return(jen.Op("&").Id("produceHooks").CustomFunc(multiBraces(), func(group *jen.Group) {
			group.Add(jen.Id("onQueued").Op(":").Func().Params(jen.Id("records").Int()).BlockFunc(func(inner *jen.Group) {
				inner.Line()
				inner.Id("c").Dot("metrics").Dot("inflight").Dot("Add").Call(jen.Id("float64").Call(jen.Id("records")))
			}))
			group.Add(jen.Id("onFinished").Op(":").Func().Params().BlockFunc(func(inner *jen.Group) {
				inner.Line()
				inner.Id("c").Dot("metrics").Dot("inflight").Dot("Dec").Call()
			}))
		}))
	})
}

func (r *Renderer) renderTracing() (err error) {

	source := newSrcFile(filepath.Base(r.outDir))
	source.Func().Params(jen.Id("c").Op("*").Id("Client")).Id("startProduceSpan").Params(
		jen.Id("ctx").Qual("context", "Context"),
		jen.Id("contract").String(),
		jen.Id("method").String(),
		jen.Id("topic").String(),
		jen.Id("records").Int(),
	).Params(
		jen.Id("spanContext").Qual("context", "Context"),
		jen.Id("finish").Func().Params(jen.Id("err").Error()),
	).BlockFunc(func(body *jen.Group) {
		body.Line()
		body.If(jen.Id("c").Dot("tracer").Op("==").Nil()).Block(
			jen.Return(jen.Id("ctx"), jen.Func().Params(jen.Id("err").Error()).Block()),
		)
		body.List(jen.Id("spanContext"), jen.Id("span")).Op(":=").Id("c").Dot("tracer").Dot("Start").Call(
			jen.Id("ctx"),
			jen.Lit("kafka.produce/").Op("+").Id("contract").Op("+").Lit(".").Op("+").Id("method"),
		)
		body.Id("span").Dot("SetAttributes").CustomFunc(multiParens(), func(group *jen.Group) {
			group.Add(jen.Qual(otelAttribute, "String").Call(jen.Lit("messaging.system"), jen.Lit("kafka")))
			group.Add(jen.Qual(otelAttribute, "String").Call(jen.Lit("messaging.destination"), jen.Id("topic")))
			group.Add(jen.Qual(otelAttribute, "String").Call(jen.Lit("tgp.contract"), jen.Id("contract")))
			group.Add(jen.Qual(otelAttribute, "String").Call(jen.Lit("tgp.method"), jen.Id("method")))
			group.Add(jen.Qual(otelAttribute, "Int").Call(jen.Lit("tgp.records"), jen.Id("records")))
		})
		body.Return(jen.Id("spanContext"), r.finishSpan())
	})
	return source.Save(filepath.Join(r.outDir, "tracing.go"))
}

func (r *Renderer) finishSpan() *jen.Statement {

	return jen.Func().Params(jen.Id("err").Error()).BlockFunc(func(body *jen.Group) {
		body.If(jen.Id("err").Op("!=").Nil()).Block(
			jen.Id("span").Dot("RecordError").Call(jen.Id("err")),
			jen.Id("span").Dot("SetStatus").Call(jen.Qual(otelCodes, "Error"), jen.Id("err").Dot("Error").Call()),
		)
		body.Id("span").Dot("End").Call()
	})
}

type metricField struct {
	name    string
	kind    string
	pointer bool
	value   func() *jen.Statement
}

func produceMetricFields() (fields []metricField) {

	return []metricField{
		{name: "calls", kind: "CounterVec", pointer: true, value: func() *jen.Statement {
			return newCounterVec("produce_calls_total", "Число вызовов публикации.",
				jen.Lit("contract"), jen.Lit("method"), jen.Lit("topic"), jen.Lit("result"), jen.Lit("cause"))
		}},
		{name: "records", kind: "CounterVec", pointer: true, value: func() *jen.Statement {
			return newCounterVec("produce_records_total", "Число опубликованных записей.",
				jen.Lit("contract"), jen.Lit("method"), jen.Lit("topic"), jen.Lit("result"), jen.Lit("cause"))
		}},
		{name: "bytes", kind: "CounterVec", pointer: true, value: func() *jen.Statement {
			return newCounterVec("produce_bytes_total", "Размер успешно опубликованных тел.",
				jen.Lit("contract"), jen.Lit("method"), jen.Lit("topic"))
		}},
		{name: "duration", kind: "HistogramVec", pointer: true, value: func() *jen.Statement {
			return jen.Qual(prometheusPath, "NewHistogramVec").Call(
				jen.Qual(prometheusPath, "HistogramOpts").Add(inlineGroup(
					jen.Id("Namespace").Op(":").Lit("tgp_kafka"),
					jen.Id("Name").Op(":").Lit("produce_duration_seconds"),
					jen.Id("Help").Op(":").Lit("Длительность публикации."),
					jen.Id("Buckets").Op(":").Qual(prometheusPath, "DefBuckets"),
				)),
				jen.Index().String().Add(inlineGroup(
					jen.Lit("contract"), jen.Lit("method"), jen.Lit("topic"), jen.Lit("result"),
				)),
			)
		}},
		{name: "batch", kind: "HistogramVec", pointer: true, value: func() *jen.Statement {
			return jen.Qual(prometheusPath, "NewHistogramVec").Call(
				jen.Qual(prometheusPath, "HistogramOpts").Add(inlineGroup(
					jen.Id("Namespace").Op(":").Lit("tgp_kafka"),
					jen.Id("Name").Op(":").Lit("produce_batch_records"),
					jen.Id("Help").Op(":").Lit("Число записей в вызове."),
					jen.Id("Buckets").Op(":").Add(jen.Index().Float64().Add(inlineGroup(
						jen.Lit(1), jen.Lit(2), jen.Lit(5), jen.Lit(10), jen.Lit(25), jen.Lit(50),
						jen.Lit(100), jen.Lit(250), jen.Lit(500), jen.Lit(1000), jen.Lit(2500), jen.Lit(5000),
					))),
				)),
				jen.Index().String().Add(inlineGroup(jen.Lit("topic"))),
			)
		}},
		{name: "inflight", kind: "Gauge", value: func() *jen.Statement {
			return jen.Qual(prometheusPath, "NewGauge").Call(
				jen.Qual(prometheusPath, "GaugeOpts").Add(inlineGroup(
					jen.Id("Namespace").Op(":").Lit("tgp_kafka"),
					jen.Id("Name").Op(":").Lit("produce_inflight"),
					jen.Id("Help").Op(":").Lit("Число записей, ожидающих completion."),
				)),
			)
		}},
		{name: "info", kind: "Gauge", value: func() *jen.Statement {
			return jen.Qual(prometheusPath, "NewGauge").Call(
				jen.Qual(prometheusPath, "GaugeOpts").Add(inlineGroup(
					jen.Id("Namespace").Op(":").Lit("tgp_kafka"),
					jen.Id("Name").Op(":").Lit("client_info"),
					jen.Id("Help").Op(":").Lit("Версия Kafka-клиента."),
					jen.Id("ConstLabels").Op(":").Qual(prometheusPath, "Labels").Add(inlineGroup(
						jen.Lit("version").Op(":").Id("VersionASTg"),
					)),
				)),
			)
		}},
	}
}

func newCounterVec(name string, help string, labels ...jen.Code) *jen.Statement {

	return jen.Qual(prometheusPath, "NewCounterVec").Call(
		jen.Qual(prometheusPath, "CounterOpts").Add(inlineGroup(
			jen.Id("Namespace").Op(":").Lit("tgp_kafka"),
			jen.Id("Name").Op(":").Lit(name),
			jen.Id("Help").Op(":").Lit(help),
		)),
		jen.Index().String().Add(inlineGroup(labels...)),
	)
}

func inlineGroup(items ...jen.Code) *jen.Statement {

	return jen.CustomFunc(jen.Options{Open: "{", Close: "}", Separator: ", "}, func(group *jen.Group) {
		for _, item := range items {
			group.Add(item)
		}
	})
}

func multiBraces() jen.Options {

	return jen.Options{Open: "{", Close: "}", Separator: ",", Multi: true}
}

func multiParens() jen.Options {

	return jen.Options{Open: "(", Close: ")", Separator: ",", Multi: true}
}
