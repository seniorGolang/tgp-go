# Go SDK: `tg client go`

## Команда

```bash
tg client go --out ./client
tg client go --out ./client --contracts=UserService --doc-file=./client/readme.md
tg client go --out ./client --no-doc
```

- Только `--out` (не `-o`); должен лежать **внутри** Go-модуля (`go.mod` обязателен).
- `--contracts` — без `!Name` (исключения — фича swagger).
- Дефолт документации: `<out>/readme.md`; `--no-doc` отключает.
- Старые сгенерированные файлы стираются до записи.

## Инвентарь артефактов

| Условие                | Файлы                                                    |
|------------------------|----------------------------------------------------------|
| всегда                 | `client.go`, `options.go`, `error.go`, `version.go`      |
| JSON-RPC               | `batch.go`, `jsonrpc/`                                   |
| всегда                 | `dto/`, `{contract}-client.go`, `{contract}-exchange.go` |
| WS/SSE stream          | `stream.go`                                              |
| security bearer/oauth2 | `token/`                                                 |
| `@tg metrics`          | `metrics.go`                                             |
| form/multipart         | `schema/`                                                |

Нет security-аннотаций → `token/` и `Auth` не существуют — не ищи их в options.

## Использование

```go
cli := client.New("https://api.example.com", client.Name("orders-worker"))
user, err := cli.UserService().GetUser(ctx, "123")
```

Endpoint: origin или URL с path; REST/SSE/WS склеивают path endpoint с заявленным
route, совпадающие сегменты сворачиваются (нет `/api/v1/api/v1`). JSON-RPC ходит
на сам endpoint.

Ключевые options: `Name`, `Headers("X-Request-ID", …)`, `ConfigTLS`/`ClientHTTP`/
`Transport`, `WebSocketDialer`, `BeforeRequest`/`AfterRequest`, `Auth(...)`,
`TokenSource(src)`, `DecodeError`/`DecodeHTTPError`, `LogRequest`/`LogOnError`,
`MaxSSEEventSize`, `WithMetrics`/`LatencyBuckets`, `ToCurl`.

Композиция TLS и oauth2-транспорта выполняется в `New` — порядок опций не важен.

## Batch

```go
cli.Batch(ctx,
	userService.ReqGetUser(nil, "1"),
	userService.ReqGetUser(func(u User, err error) { /* … */ }, "2"),
)
```

## Headers из контекста

```go
cli := client.New(url, client.Headers("X-Request-ID", "X-User-ID"))
ctx = context.WithValue(ctx, "X-Request-ID", "req-123")
ctx = context.WithValue(ctx, "X-User-ID", "user-456")
```

Ключи `context.Value` должны совпадать со строками в `Headers(...)` — иначе
значения не подставятся.

## Auth и пакет `token`

```go
cli := client.New(apiURL,
	client.Auth(
		client.TokenURL(tokenURL),
		client.Assertion(sub, kid, pem), // jwt-bearer → Resource + Exchange
		client.TokenRetry(client.MaxAttempts(8), client.Backoff(50*time.Millisecond, 2*time.Second)),
	),
)
// альтернативы: client.Auth(client.ResourceTokens(obtain)); client.TokenSource(src)
```

- Skew ~10% TTL (`SkewFraction`/`SkewMin`/`SkewMax`/`EarlyExpiry`).
- На API 401 — один re-obtain + replay, если тело rewindable; иначе
  `token.ErrBodyNotRewindable` (upload с Auth).
- Retry IdP (429/5xx/сеть) через `TokenRetry`; API 5xx им не ретраются.
  `TokenRetry(client.Disabled())` выключает retry; `TokenFlightTimeout` —
  лимит времени на получение токена.

## Стримы и файлы

- server-stream — читать из канала до close/cancel; client-stream — писать в
  входной канал; bidi — координировать оба. Протокол — ack-first.
- WS+SSE в контракте → метод с суффиксом `SSE` форсирует SSE.
- **SSE-методы с error-результатом** возвращают перед каналами данных два
  дополнительных канала: `status <-chan string` и `errs <-chan error`
  (ошибки стрима структурные, не через fmt). WS-сигнатуры не расширены.
- Headers на WS задаются при dial (connection-scoped).
- Файлы: один `io.Reader`/`io.ReadCloser` — raw body; несколько/multipart — `schema/`. **Всегда закрывай** возвращённый `io.ReadCloser`; multipart-download качает
  части параллельно (насос на `io.Pipe`) — читай читателем, а не вручную по частям.

## Метрики

```go
cli := client.New(url,
	client.LatencyBuckets(0.001, 0.01, 0.1, 1, 10),
	client.WithMetrics(),
)
reg := cli.GetMetricsRegistry() // отдельный registry, не глобальный
```

## Верификация

1. `go build ./... && go test ./...` (в модуле потребителя — тоже).
2. Smoke: один RPC, один REST, стрим с отменой контекста при наличии.

## Gotchas

- Смена `enableInlineSingle`/enums/mapping ломает компиляцию потребителей — ожидаемо,
  обнови вызывающий код.
- `implicit`-аргументы «исчезают» из сигнатуры — сверяй mapping через `tg astg json`.
- Handwritten код не хранить в пакете клиента — регенерация его сотрёт (кастомные decoder'ы держи в своём коде).
- Слайсы в header/query — CSV по проводу.
