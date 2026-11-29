// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive
)

func (r *transportRenderer) registerStreamFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("registerStream").
		Params(Id("stream").Id("streamCloser")).
		Params(Id("id").Uint64()).
		Block(
			Line(),
			If(Id("srv").Op("==").Nil().Op("||").Id("stream").Op("==").Nil()).Block(
				Return(),
			),
			Id("srv").Dot("streamsMu").Dot("Lock").Call(),
			Defer().Id("srv").Dot("streamsMu").Dot("Unlock").Call(),
			If(Id("srv").Dot("rootCtx").Op("!=").Nil().Op("&&").Id("srv").Dot("rootCtx").Dot("Err").Call().Op("!=").Nil()).Block(
				Id("stream").Dot("Close").Call(),
				Return(),
			),
			Id("srv").Dot("streamsSeq").Op("++"),
			Id("id").Op("=").Id("srv").Dot("streamsSeq"),
			Id("srv").Dot("streams").Index(Id("id")).Op("=").Id("stream"),
			Id("srv").Dot("streamsWG").Dot("Add").Call(Lit(1)),
			Return(),
		)
}

func (r *transportRenderer) unregisterStreamFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("unregisterStream").
		Params(Id("id").Uint64()).
		Block(
			Line(),
			If(Id("srv").Op("==").Nil().Op("||").Id("id").Op("==").Lit(0)).Block(
				Return(),
			),
			Id("srv").Dot("streamsMu").Dot("Lock").Call(),
			Delete(Id("srv").Dot("streams"), Id("id")),
			Id("srv").Dot("streamsMu").Dot("Unlock").Call(),
			Id("srv").Dot("streamsWG").Dot("Done").Call(),
		)
}

func (r *transportRenderer) cancelCloserType() Code {

	return Type().Id("cancelCloser").Struct(
		Id("cancel").Qual(PackageContext, "CancelFunc"),
	).Line().
		Func().Params(Id("closer").Id("cancelCloser")).
		Id("Close").
		Params().
		Block(
			Line(),
			Id("closer").Dot("cancel").Call(),
		)
}

func (r *transportRenderer) acquireWSFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("acquireWS").
		Params().
		Params(Id("ok").Bool()).
		Block(
			Line(),
			If(Id("srv").Dot("maxWSConnections").Op("<=").Lit(0)).Block(
				Id("ok").Op("=").True(),
				Return(),
			),
			For().Block(
				Id("current").Op(":=").Id("srv").Dot("wsConnections").Dot("Load").Call(),
				If(Id("current").Op(">=").Int64().Call(Id("srv").Dot("maxWSConnections"))).Block(
					Return(),
				),
				If(Id("srv").Dot("wsConnections").Dot("CompareAndSwap").Call(Id("current"), Id("current").Op("+").Lit(1))).Block(
					Id("ok").Op("=").True(),
					Return(),
				),
			),
		)
}

func (r *transportRenderer) releaseWSFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("releaseWS").
		Params().
		Block(
			Line(),
			If(Id("srv").Dot("maxWSConnections").Op("<=").Lit(0)).Block(
				Return(),
			),
			Id("srv").Dot("wsConnections").Dot("Add").Call(Lit(-1)),
		)
}

func (r *transportRenderer) acquireSSEFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("acquireSSE").
		Params().
		Params(Id("ok").Bool()).
		Block(
			Line(),
			If(Id("srv").Dot("maxSSEConnections").Op("<=").Lit(0)).Block(
				Id("ok").Op("=").True(),
				Return(),
			),
			For().Block(
				Id("current").Op(":=").Id("srv").Dot("sseConnections").Dot("Load").Call(),
				If(Id("current").Op(">=").Int64().Call(Id("srv").Dot("maxSSEConnections"))).Block(
					Return(),
				),
				If(Id("srv").Dot("sseConnections").Dot("CompareAndSwap").Call(Id("current"), Id("current").Op("+").Lit(1))).Block(
					Id("ok").Op("=").True(),
					Return(),
				),
			),
		)
}

func (r *transportRenderer) releaseSSEFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("releaseSSE").
		Params().
		Block(
			Line(),
			If(Id("srv").Dot("maxSSEConnections").Op("<=").Lit(0)).Block(
				Return(),
			),
			Id("srv").Dot("sseConnections").Dot("Add").Call(Lit(-1)),
		)
}

func (r *transportRenderer) effectiveSSEHeartbeatFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("effectiveSSEHeartbeat").
		Params().
		Params(Id("heartbeat").Qual(PackageTime, "Duration")).
		Block(
			Line(),
			Id("heartbeat").Op("=").Id("srv").Dot("sseHeartbeat"),
			// Нулевые значения опций игнорируются: минимум 1s гарантирует,
			// что disconnect детектируется ошибкой записи за один интервал.
			If(Id("heartbeat").Op("<").Qual(PackageTime, "Second")).Block(
				Id("heartbeat").Op("=").Qual(PackageTime, "Second"),
			),
			Return(),
		)
}

func (r *transportRenderer) effectiveStreamWriteTimeoutFunc() Code {

	return Func().Params(Id("srv").Op("*").Id("Server")).
		Id("effectiveStreamWriteTimeout").
		Params().
		Params(Id("timeout").Qual(PackageTime, "Duration")).
		Block(
			Line(),
			Id("timeout").Op("=").Id("srv").Dot("streamWriteTimeout"),
			If(Id("timeout").Op("<").Qual(PackageTime, "Second")).Block(
				Id("timeout").Op("=").Qual(PackageTime, "Second"),
			),
			Return(),
		)
}

// wsConnType — один адаптер *websocket.Conn под stream.Conn на весь пакет:
// одинаковый для всех WS-контрактов, дубли на контракт не генерируются.
func (r *transportRenderer) wsConnType() Code {

	return Type().Id("wsConn").Struct(Id("c").Op("*").Qual(PackageFiberWebsocket, "Conn")).
		Line().Add(r.wsConnReadJSON()).
		Line().Add(r.wsConnWriteJSON()).
		Line().Add(r.wsConnSetWriteDeadline()).
		Line().Add(r.wsConnSetReadDeadline()).
		Line().Add(r.wsConnSetPongHandler()).
		Line().Add(r.wsConnWriteControl()).
		Line().Add(r.wsConnClose())
}

func (r *transportRenderer) wsConnReadJSON() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("ReadJSON").
		Params(Id("value").Any()).Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("ReadJSON").Call(Id("value"))),
	)
}

func (r *transportRenderer) wsConnWriteJSON() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("WriteJSON").
		Params(Id("value").Any()).Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("WriteJSON").Call(Id("value"))),
	)
}

func (r *transportRenderer) wsConnSetWriteDeadline() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("SetWriteDeadline").
		Params(Id("deadline").Qual(PackageTime, "Time")).Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("SetWriteDeadline").Call(Id("deadline"))),
	)
}

func (r *transportRenderer) wsConnSetReadDeadline() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("SetReadDeadline").
		Params(Id("deadline").Qual(PackageTime, "Time")).Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("SetReadDeadline").Call(Id("deadline"))),
	)
}

func (r *transportRenderer) wsConnSetPongHandler() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("SetPongHandler").
		Params(Id("handler").Func().Params(Id("appData").String()).Params(Id("err").Error())).Block(
		Id("conn").Dot("c").Dot("SetPongHandler").Call(Id("handler")),
	)
}

func (r *transportRenderer) wsConnWriteControl() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("WriteControl").
		Params(Id("code").Int(), Id("data").Index().Byte(), Id("deadline").Qual(PackageTime, "Time")).Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("WriteControl").Call(Id("code"), Id("data"), Id("deadline"))),
	)
}

func (r *transportRenderer) wsConnClose() Code {

	return Func().Params(Id("conn").Op("*").Id("wsConn")).Id("Close").
		Params().Params(Id("err").Error()).Block(
		Return(Id("conn").Dot("c").Dot("Close").Call()),
	)
}
