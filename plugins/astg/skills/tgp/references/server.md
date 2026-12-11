# Генерация Fiber-сервера: `tg server`

## Команда

```bash
tg server -o transport
tg server --out transport --contracts=UserService,OrderService
```

- `-o/--out` — обязателен, каталог генерируемого пакета внутри модуля.
- `--contracts-dir` — по умолчанию `contracts`.
- `--contracts` — фильтр имён (без `!Name`); фильтрует копию модели у генератора,
  снимок в БД не урезается.

Старые сгенерированные файлы в `--out` стираются до записи — коммиться до регенерации.

## Что генерируется

| На контракте                   | Артефакт                                                            |
|--------------------------------|---------------------------------------------------------------------|
| `http-server`                  | REST-маршруты Fiber                                                 |
| `jsonRPC-server`               | RPC endpoint (`POST /` + mounts по `http-prefix`), batch            |
| `ws-server` + `stream=…`       | WebSocket multiplex (JSON-RPC stream)                               |
| `sse-server` + `stream=server` | SSE endpoint (`text/event-stream`)                                  |
| `log`/`metrics`/`trace`        | `WithLog` / `WithMetrics` / `WithTrace`                             |
| `security` с `http:bearer`     | `Auth(...)`, subject в `srvctx.GetSubject`                          |
| `handler=` / `http-response=`  | ваш Fiber-обработчик вместо сгенерированного (формат `module:Func`) |

## Wiring

```go
srv := transport.New(slog.Default(), transport.UserService(impl))
srv.WithLog()
srv.WithMetrics()
if err := srv.Fiber().Listen(":8080"); err != nil {
	log.Fatal(err)
}
```

Ключевые опции `New`:

| Option                                                                           | Назначение                                                                     |
|----------------------------------------------------------------------------------|--------------------------------------------------------------------------------|
| `{Contract}(impl)`                                                               | регистрация реализации (имя = интерфейс)                                       |
| `SetReadBufferSize` / `SetWriteBufferSize` / `MaxBodySize` / `MaxStreamBodySize` | буферы, лимиты тела (отдельно stream)                                          |
| `ReadTimeout` / `WriteTimeout`                                                   | таймауты                                                                       |
| `MaxBatchSize` / `MaxBatchWorkers`                                               | JSON-RPC batch (дефолт 100 / 10)                                               |
| `MaxWSConnections(n)` / `MaxSSEConnections(n)`                                   | дефолт 512; `0` = без лимита                                                   |
| `MaxOpenStreams(n)`                                                              | WS: стримов на соединение (дефолт 64)                                          |
| `MaxWSMessageSize`                                                               | лимит WS-кадра                                                                 |
| `StreamWriteTimeout` / `SetSSEHeartbeat`                                         | stream-настройки (значения ≥ 1s)                                               |
| `WithWSOriginPolicy(...)`                                                        | политика Origin для WS-handshake (CSWSH); при cookie-overlay — авто SameOrigin |
| `MaxClientIDs(n)`                                                                | cardinality `client_id` в метриках (дефолт 64; `0` = off → overflow `other`)   |
| `AllowClientLogLevel(...)`                                                       | разрешённый уровень клиентских логов                                           |
| `WithRequestID` / `WithHeader(...)`                                              | request metadata                                                               |
| `TraceSampler` / `TraceInsecure`                                                 | настройки трассировки                                                          |
| `DurationBuckets` / `LatencyBuckets`                                             | до `WithMetrics()`                                                             |
| `Auth(opts...)`                                                                  | bearer JWT, fail-closed                                                        |
| `Use(...)`                                                                       | Fiber middleware                                                               |

Дефолтный `fiber.Config` включает `TrustProxy` + `Private`/`Loopback` — за
прокси доверенные заголовки работают из коробки.

## Auth (при `@tg security` с `http:bearer`)

```go
transport.Auth(
	transport.AuthorizationServer(asURL),
	transport.Resource(resourceURL),
	transport.Audience(aud...),
)
```

- `missing`/`invalid` → 401 + `WWW-Authenticate`; отказ `Allow` → 403.
- Неполная конфиг (AS/Audience) отклоняется на `Verify`, не на `New`.
- JWKS: RFC 8414 от AS или `|jwks=` в аннотации.
- Subject: `srvctx.GetSubject`.

## Пара ошибок (wireExternal)

В `transport/errors.go` сгенерированы структурные интерфейсы (импорт не нужен):

```go
wireExternal interface { ExternalError() error }
withErrorCode interface { Code() int }
withRedirect interface { RedirectTo() string }
```

Ошибка сервиса, реализующая `ExternalError()`, уходит клиенту в своей внешней
форме: REST — статус/тело, JSON-RPC и стримы — код `-32000`; исходная ошибка
с цепочкой — только в call-лог. `Code()` применяется вторым шагом и подменяет
только код. Без `ExternalError()` ошибка уходит как есть: REST — 500,
JSON-RPC и стримы — `-32000`; маскировка `-32603` («internal error») — только
когда итоговый код равен `-32603` (например, `Code()` внешней). Протокол
стримов — ack-first.

## Health / metrics / shutdown

```go
hs := transport.ServeHealth(log, "/health", ":8081",
	transport.WithCheck(func(ctx context.Context) (err error) {
		return db.PingContext(ctx)
	}))
defer hs.Stop()

srv.WithMetrics()
_ = srv.ServeMetrics(log, "/metrics", ":9090")

_ = srv.ShutdownWithTimeout(10 * time.Second) // или srv.Shutdown() — 30s
```

## Верификация

1. `go build ./... && go test ./...`.
2. Smoke: `curl http://localhost:8080/api/v1/users/1` для REST; для JSON-RPC —
   `{"jsonrpc":"2.0","id":1,"method":"userService.getUser","params":{...}}` на endpoint.
3. После смены контрактов — пересобрать и повторить smoke.

## Gotchas

- REST требует `http-method` + `http-path`; при `http-prefix` в path указывай ведущий `/`.
- `implicit`-аргументы могут исчезнуть из клиентских сигнатур — на сервере wire всё равно нужен.
- Lenient-парсинг header/query: неудача → zero-value. Строгая валидация — доменный
  метод `Parse(string) (T, error)` (или `(T)` / указатель).
- Multipart: несколько `io.Reader` читаются строго по порядку частей до EOF.
- Кастом ошибок REST: `srv.UserService().WithErrorHandler(...)` — только до `Listen`,
  только для контрактов с `http-server`.
- JSON-RPC params только в теле; batch headers/cookies берутся из overlay контекста.
- Повторный JSON-RPC `id` среди открытых stream → duplicate stream id.
