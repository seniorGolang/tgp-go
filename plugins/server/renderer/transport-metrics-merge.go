// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive
)

func (r *transportRenderer) identityFamiliesVar() (c Code) {

	return Line().Var().Id("identityFamilies").Op("=").Map(String()).Bool().Values(Dict{
		Lit("service_versions_count"): True(),
	})
}

func (r *transportRenderer) mergeGatherersType() (c Code) {

	return Line().Type().Id("mergeGatherers").Index().Qual(PackagePrometheus, "Gatherer")
}

func (r *transportRenderer) mergeGatherersGatherFunc() (c Code) {

	return Func().Params(Id("mg").Id("mergeGatherers")).Id("Gather").
		Params().
		Params(Id("out").Index().Op("*").Qual(PackagePrometheusModel, "MetricFamily"), Id("err").Error()).
		BlockFunc(func(bg *Group) {
			bg.Id("families").Op(":=").Map(String()).Op("*").Qual(PackagePrometheusModel, "MetricFamily").Values()
			bg.Id("series").Op(":=").Map(String()).Map(Uint64()).Op("*").Qual(PackagePrometheusModel, "Metric").Values()
			bg.Id("schemas").Op(":=").Map(String()).Index().String().Values()
			bg.Var().Id("errs").Qual(PackagePrometheus, "MultiError")
			bg.For(List(Id("i"), Id("g")).Op(":=").Range().Id("mg")).BlockFunc(func(rg *Group) {
				rg.Var().Id("mfs").Index().Op("*").Qual(PackagePrometheusModel, "MetricFamily")
				rg.Var().Id("gatherErrs").Qual(PackagePrometheus, "MultiError")
				rg.If(List(Id("mfs"), Id("gatherErrs")).Op("=").Id("gathererMetrics").Call(Id("i"), Id("g")).Op(";").Len(Id("gatherErrs")).Op(">").Lit(0)).Block(
					Id("errs").Op("=").Append(Id("errs"), Id("gatherErrs").Op("...")),
				)
				rg.For(List(Id("_"), Id("mf")).Op(":=").Range().Id("mfs")).BlockFunc(func(mg *Group) {
					mg.If(Id("familyErrs").Op(":=").Id("mergeFamily").Call(Id("families"), Id("series"), Id("schemas"), Id("mf")).Op(";").Len(Id("familyErrs")).Op(">").Lit(0)).Block(
						Id("errs").Op("=").Append(Id("errs"), Id("familyErrs").Op("...")),
					)
				})
			})
			bg.Id("out").Op("=").Id("sortedFamilies").Call(Id("families"))
			bg.Err().Op("=").Id("errs").Dot("MaybeUnwrap").Call()
			bg.Return()
		})
}

func (r *transportRenderer) gathererMetricsFunc() (c Code) {

	return Func().Id("gathererMetrics").
		Params(Id("i").Int(), Id("g").Qual(PackagePrometheus, "Gatherer")).
		Params(Id("mfs").Index().Op("*").Qual(PackagePrometheusModel, "MetricFamily"), Id("errs").Qual(PackagePrometheus, "MultiError")).
		BlockFunc(func(bg *Group) {
			bg.Var().Id("gatherErr").Error()
			bg.If(List(Id("mfs"), Id("gatherErr")).Op("=").Id("g").Dot("Gather").Call().Op(";").Id("gatherErr").Op("==").Nil()).Block(
				Return(),
			)
			bg.Var().Id("multi").Qual(PackagePrometheus, "MultiError")
			bg.If(Id("ok").Op(":=").Qual(PackageErrors, "As").Call(Id("gatherErr"), Op("&").Id("multi")).Op(";").Id("ok")).BlockFunc(func(wg *Group) {
				wg.Id("errs").Op("=").Make(Qual(PackagePrometheus, "MultiError"), Lit(0), Len(Id("multi")))
				wg.For(List(Id("_"), Id("inner")).Op(":=").Range().Id("multi")).Block(
					Id("errs").Op("=").Append(Id("errs"), Qual(PackageFmt, "Errorf").Call(Lit("[from Gatherer #%d] %w"), Id("i").Op("+").Lit(1), Id("inner"))),
				)
				wg.Return()
			}).Else().Block(
				Id("errs").Op("=").Qual(PackagePrometheus, "MultiError").Values(Qual(PackageFmt, "Errorf").Call(Lit("[from Gatherer #%d] %w"), Id("i").Op("+").Lit(1), Id("gatherErr"))),
			)
			bg.Return()
		})
}

func (r *transportRenderer) mergeFamilyFunc() (c Code) {

	return Func().Id("mergeFamily").
		Params(
			Id("families").Map(String()).Op("*").Qual(PackagePrometheusModel, "MetricFamily"),
			Id("series").Map(String()).Map(Uint64()).Op("*").Qual(PackagePrometheusModel, "Metric"),
			Id("schemas").Map(String()).Index().String(),
			Id("mf").Op("*").Qual(PackagePrometheusModel, "MetricFamily"),
		).
		Params(Id("errs").Qual(PackagePrometheus, "MultiError")).
		BlockFunc(func(bg *Group) {
			bg.Id("name").Op(":=").Id("mf").Dot("GetName").Call()
			bg.List(Id("existing"), Id("ok")).Op(":=").Id("families").Index(Id("name"))
			bg.If(Op("!").Id("ok")).Block(
				Id("existing").Op("=").Op("&").Qual(PackagePrometheusModel, "MetricFamily").Values(Dict{
					Id("Help"): Id("mf").Dot("Help"),
					Id("Name"): Id("mf").Dot("Name"),
					Id("Type"): Id("mf").Dot("Type"),
				}),
				Id("families").Index(Id("name")).Op("=").Id("existing"),
				Id("series").Index(Id("name")).Op("=").Map(Uint64()).Op("*").Qual(PackagePrometheusModel, "Metric").Values(),
			)
			bg.If(Id("existing").Dot("GetHelp").Call().Op("!=").Id("mf").Dot("GetHelp").Call().Op("||").Id("existing").Dot("GetType").Call().Op("!=").Id("mf").Dot("GetType").Call()).BlockFunc(func(mg *Group) {
				mg.Id("errs").Op("=").Append(Id("errs"), Qual(PackageFmt, "Errorf").Call(Lit("family %q: help/type mismatch"), Id("name")))
				mg.Return()
			})
			bg.If(Len(Id("mf").Dot("Metric")).Op(">").Lit(0)).BlockFunc(func(sc *Group) {
				sc.If(List(Id("schema"), Id("seen")).Op(":=").Id("schemas").Index(Id("name")).Op(";").Id("seen").Op("&&").Op("!").Qual(PackageSlices, "Equal").Call(Id("schema"), Id("labelNames").Call(Id("mf").Dot("Metric").Index(Lit(0))))).BlockFunc(func(dg *Group) {
					dg.Id("errs").Op("=").Append(Id("errs"), Qual(PackageFmt, "Errorf").Call(Lit("family %q: label set drift"), Id("name")))
					dg.Return()
				}).Else().If(Op("!").Id("seen")).Block(
					Id("schemas").Index(Id("name")).Op("=").Id("labelNames").Call(Id("mf").Dot("Metric").Index(Lit(0))),
				)
			})
			bg.If(Id("ok").Op("&&").Id("mf").Dot("GetType").Call().Op("==").Qual(PackagePrometheusModel, "MetricType_SUMMARY")).BlockFunc(func(sg *Group) {
				sg.Id("errs").Op("=").Append(Id("errs"), Qual(PackageFmt, "Errorf").Call(Lit("family %q: merge unsupported"), Id("name")))
				sg.Return()
			})
			bg.For(List(Id("_"), Id("m")).Op(":=").Range().Id("mf").Dot("Metric")).BlockFunc(func(mm *Group) {
				mm.If(Id("mergeErr").Op(":=").Id("mergeMetric").Call(
					Id("existing"),
					Id("series").Index(Id("name")),
					Id("identityFamilies").Index(Id("name")),
					Id("name"),
					Id("m"),
				).Op(";").Id("mergeErr").Op("!=").Nil()).Block(
					Id("errs").Op("=").Append(Id("errs"), Id("mergeErr")),
				)
			})
			bg.Return()
		})
}

func (r *transportRenderer) mergeMetricFunc() (c Code) {

	return Func().Id("mergeMetric").
		Params(
			Id("family").Op("*").Qual(PackagePrometheusModel, "MetricFamily"),
			Id("index").Map(Uint64()).Op("*").Qual(PackagePrometheusModel, "Metric"),
			Id("identity").Bool(),
			Id("name").String(),
			Id("m").Op("*").Qual(PackagePrometheusModel, "Metric"),
		).
		Params(Id("err").Error()).
		BlockFunc(func(bg *Group) {
			bg.Qual(PackageSlices, "SortFunc").Call(Id("m").Dot("Label"), Id("labelPairOrder"))
			bg.Id("key").Op(":=").Id("seriesHash").Call(Id("name"), Id("m"))
			bg.List(Id("prev"), Id("ok")).Op(":=").Id("index").Index(Id("key"))
			bg.If(Op("!").Id("ok")).Block(
				Id("index").Index(Id("key")).Op("=").Id("m"),
				Id("family").Dot("Metric").Op("=").Append(Id("family").Dot("Metric"), Id("m")),
				Return(),
			)
			bg.If(Id("identity")).BlockFunc(func(ig *Group) {
				ig.If(Op("!").Qual(PackageProto, "Equal").Call(Id("prev"), Id("m"))).Block(
					Err().Op("=").Qual(PackageFmt, "Errorf").Call(Lit("metric %q: identity diverged"), Id("name")),
				)
				ig.Return()
			})
			bg.Switch(Id("family").Dot("GetType").Call()).Block(
				Case(Qual(PackagePrometheusModel, "MetricType_COUNTER")).BlockFunc(func(ig *Group) {
					ig.Op("*").Id("prev").Dot("Counter").Dot("Value").Op("+=").Op("*").Id("m").Dot("Counter").Dot("Value")
					ig.If(Id("prev").Dot("Counter").Dot("Exemplar").Op("==").Nil()).Block(
						Id("prev").Dot("Counter").Dot("Exemplar").Op("=").Id("m").Dot("Counter").Dot("Exemplar"),
					)
				}),
				Case(Qual(PackagePrometheusModel, "MetricType_GAUGE")).Block(
					Op("*").Id("prev").Dot("Gauge").Dot("Value").Op("+=").Op("*").Id("m").Dot("Gauge").Dot("Value"),
				),
				Case(Qual(PackagePrometheusModel, "MetricType_UNTYPED")).Block(
					Op("*").Id("prev").Dot("Untyped").Dot("Value").Op("+=").Op("*").Id("m").Dot("Untyped").Dot("Value"),
				),
				Case(Qual(PackagePrometheusModel, "MetricType_HISTOGRAM")).Block(
					Err().Op("=").Id("mergeHistogram").Call(Id("prev").Dot("Histogram"), Id("m").Dot("Histogram"), Id("name")),
				),
				Default().Block(
					Err().Op("=").Qual(PackageFmt, "Errorf").Call(Lit("family %q: merge unsupported"), Id("name")),
				),
			)
			bg.Return()
		})
}

func (r *transportRenderer) mergeHistogramFunc() (c Code) {

	return Func().Id("mergeHistogram").
		Params(
			Id("prev").Op("*").Qual(PackagePrometheusModel, "Histogram"),
			Id("next").Op("*").Qual(PackagePrometheusModel, "Histogram"),
			Id("name").String(),
		).
		Params(Id("err").Error()).
		BlockFunc(func(bg *Group) {
			bg.If(Len(Id("prev").Dot("Bucket")).Op("!=").Len(Id("next").Dot("Bucket"))).BlockFunc(func(mg *Group) {
				mg.Err().Op("=").Qual(PackageFmt, "Errorf").Call(Lit("family %q: bucket layout mismatch"), Id("name"))
				mg.Return()
			})
			bg.For(List(Id("i"), Id("b")).Op(":=").Range().Id("prev").Dot("Bucket")).BlockFunc(func(bk *Group) {
				bk.If(Id("b").Dot("GetUpperBound").Call().Op("!=").Id("next").Dot("Bucket").Index(Id("i")).Dot("GetUpperBound").Call()).BlockFunc(func(mm *Group) {
					mm.Err().Op("=").Qual(PackageFmt, "Errorf").Call(Lit("family %q: bucket layout mismatch"), Id("name"))
					mm.Return()
				})
				bk.Op("*").Id("b").Dot("CumulativeCount").Op("+=").Op("*").Id("next").Dot("Bucket").Index(Id("i")).Dot("CumulativeCount")
			})
			bg.Op("*").Id("prev").Dot("SampleCount").Op("+=").Op("*").Id("next").Dot("SampleCount")
			bg.Op("*").Id("prev").Dot("SampleSum").Op("+=").Op("*").Id("next").Dot("SampleSum")
			bg.Return()
		})
}

func (r *transportRenderer) seriesHashFunc() (c Code) {

	return Func().Id("seriesHash").
		Params(Id("name").String(), Id("m").Op("*").Qual(PackagePrometheusModel, "Metric")).
		Params(Id("sum").Uint64()).
		BlockFunc(func(bg *Group) {
			bg.Id("h").Op(":=").Qual(PackageFnv, "New64a").Call()
			bg.List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Call(Id("name")))
			bg.List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Values(Lit(0xff)))
			bg.For(List(Id("_"), Id("lp")).Op(":=").Range().Id("m").Dot("Label")).Block(
				List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Call(Id("lp").Dot("GetName").Call())),
				List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Values(Lit(0xff))),
				List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Call(Id("lp").Dot("GetValue").Call())),
				List(Id("_"), Id("_")).Op("=").Id("h").Dot("Write").Call(Index().Byte().Values(Lit(0xff))),
			)
			bg.Id("sum").Op("=").Id("h").Dot("Sum64").Call()
			bg.Return()
		})
}

func (r *transportRenderer) labelPairOrderFunc() (c Code) {

	return Func().Id("labelPairOrder").
		Params(Id("a").Op("*").Qual(PackagePrometheusModel, "LabelPair"), Id("b").Op("*").Qual(PackagePrometheusModel, "LabelPair")).
		Params(Id("order").Int()).
		Block(
			Id("order").Op("=").Qual(PackageStrings, "Compare").Call(Id("a").Dot("GetName").Call(), Id("b").Dot("GetName").Call()),
			Return(),
		)
}

func (r *transportRenderer) sortedFamiliesFunc() (c Code) {

	return Func().Id("sortedFamilies").
		Params(Id("families").Map(String()).Op("*").Qual(PackagePrometheusModel, "MetricFamily")).
		Params(Id("out").Index().Op("*").Qual(PackagePrometheusModel, "MetricFamily")).
		BlockFunc(func(bg *Group) {
			bg.Id("names").Op(":=").Make(Index().String(), Lit(0), Len(Id("families")))
			bg.For(Id("name").Op(":=").Range().Id("families")).Block(
				Id("names").Op("=").Append(Id("names"), Id("name")),
			)
			bg.Qual(PackageSlices, "Sort").Call(Id("names"))
			bg.Id("out").Op("=").Make(Index().Op("*").Qual(PackagePrometheusModel, "MetricFamily"), Lit(0), Len(Id("names")))
			bg.For(List(Id("_"), Id("name")).Op(":=").Range().Id("names")).Block(
				Id("out").Op("=").Append(Id("out"), Id("families").Index(Id("name"))),
			)
			bg.Return()
		})
}

func (r *transportRenderer) labelNamesFunc() (c Code) {

	return Func().Id("labelNames").
		Params(Id("m").Op("*").Qual(PackagePrometheusModel, "Metric")).
		Params(Id("names").Index().String()).
		BlockFunc(func(bg *Group) {
			bg.Id("names").Op("=").Make(Index().String(), Lit(0), Len(Id("m").Dot("Label")))
			bg.For(List(Id("_"), Id("lp")).Op(":=").Range().Id("m").Dot("Label")).Block(
				Id("names").Op("=").Append(Id("names"), Id("lp").Dot("GetName").Call()),
			)
			bg.Return()
		})
}
