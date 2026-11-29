# MCP-сервер: `tg mcp`

MCP-контракт — **отдельный** интерфейс с `@tg mcp-server` (смешение с
http/kafka/stream запрещено). Полный каталог аннотаций MCP —
references/contracts.md (раздел «MCP»).

## Команда

```bash
tg mcp -o internal/mcp
tg mcp --out internal/mcp --contracts WeatherMCP
```

`-o/--out` обязателен; каталог внутри Go-модуля (`go.mod`).

## Использование

```go
srv := mcp.New(
	mcp.WeatherMCP(impl),
	mcp.WithOriginAllowlist("https://app.example"),
)
http.ListenAndServe(":8080", srv.Handler())
// или stdio:
srv.ServeStdio(ctx)
```

- Списки с пагинацией: `WithListPageSize`.
- MRTR (multi-round tool request): верни `ErrInputRequired(...)` из
  tool/resource/prompt; retry читает `InputFromContext(ctx)`.
- `[]byte` ресурс → `blob`; prompt-сообщения/content-блоки нормализует рантайм.

## Протокол (важно для отладки)

- `_meta` в параметрах запроса и служебные заголовки (`MCP-Protocol-Version`,
  `Mcp-Method`, `Mcp-Name`) — **опциональны**: их отсутствие не является
  отказом, пустая версия протокола не отклоняется. Не требуй их от клиентов.
- Исключение: если клиент прислал `Mcp-Method`, то для `tools/call`,
  `prompts/get` и `resources/read` обязателен согласованный `Mcp-Name`.
- Поддерживаемые версии (`SupportedProtocolVersions`): `2026-07-28` (диалект
  tgp), `2025-06-18`, `2024-11-05`. Версии `2025-03-26` нет.
- Сессии: `Mcp-Session-Id`; DELETE завершает сессию; GET SSE с пульсом.
- Методы рантайма: `initialize`, `ping`, `tools/*`, `resources/*`, `prompts/*`,
  `completion/complete`, `notifications/*` (нотификации не получают ответа —
  это норма протокола, не ошибка).
- Ответ на `initialize` содержит одну из поддерживаемых версий — не жёстко
  `2026-07-28`.

## Верификация

1. `go build ./... && go test ./...`.
2. Smoke HTTP: POST `initialize` на `/mcp`, дождаться результата с `serverInfo`;
   затем `tools/list` (или список по видам методов).
3. Smoke stdio: newline-delimited JSON-RPC в stdin, ответ в stdout.

## Gotchas

- Валидация: уникальность tool/prompt имён и resource/template URI; максимум
  один `resources-list`/`skills-list`/`skill-get`/`directory`; общий `mcp-path`
  между контрактами; `mcp-ui` только с совпадающим ресурсом; `skills-list`
  требует `skill-get` или статические скилы; `mcp-ext-skills-dir` требует
  `mcp-ext-skills`/`mcp-skills`.
- Ошибка `-32602` — invalid params (схема аргументов), не «заголовки
  отсутствуют».
- Нотификации без `id` не должны получать ответ — если клиент ждёт reply на
  notification, это ошибка клиента.
