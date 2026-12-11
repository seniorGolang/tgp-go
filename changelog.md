# Changelog

## 1.1.1 — 2026-11-30

### Плагины

| Плагин       | Изменение                                                                                             |
|--------------|-------------------------------------------------------------------------------------------------------|
| `mcp-server` | новый: `tg mcp -o …` — Go-сервер Model Context Protocol (`2026-07-28`) из контрактов `@tg mcp-server` |
| `astg`       | скил-каталог переписан: `skills/tgp/` вместо `tgp-contracts`/`tgp-pipeline`                           |
| `astg`       | `plugin.md`: зафиксировано отклонение legacy-аннотаций `kafka-consumer` / `kafka-publisher`           |
| `mcp-server` | `plugin.md`: в каталог добавлены `mcp-mime`, `mcp-title`                                              |
| прочие       | каталоги `skills/` удалены (скилы переехали в `astg`); команды и генерация без изменений              |

```mermaid
flowchart LR
    contracts["@tg mcp-server"] --> mcp["mcp-server (tg mcp)"]
    mcp --> pkg["Go-пакет MCP-сервера"]
    pkg --> http["Streamable HTTP: POST + SSE, сессии"]
    pkg --> stdio["stdio: newline JSON-RPC"]
    runtime["internal/mcp runtime"] --> pkg
```

### Аннотации

| Аннотация                                                                                                 | Уровень | Назначение                                                                                                                  |
|-----------------------------------------------------------------------------------------------------------|---------|-----------------------------------------------------------------------------------------------------------------------------|
| `mcp-server`                                                                                              | iface   | семейство MCP-контрактов; несовместимо с `http-server` / `jsonRPC-server` / `ws-server` / `sse-server` / `stream` / `kafka` |
| `mcp-path` / `mcp-http` / `mcp-stdio`                                                                     | iface   | путь endpoint (default `/mcp`); сужение транспортов (без них — оба)                                                         |
| `title` / `version` / `mcp-instructions`                                                                  | iface   | `serverInfo` и `instructions` discover; длинный текст — `file:path[#Section]`                                               |
| `mcp-cache-ttl` / `mcp-cache-scope`                                                                       | iface   | hints кэша list/read (`ttlMs`, `public` / `private`)                                                                        |
| `mcp-list-changed`                                                                                        | iface   | capability `listChanged` + subscribe-нотификации                                                                            |
| `mcp-ext-skills` / `mcp-skills=dir,…` / `mcp-ext-skills-dir`                                              | iface   | расширение Skills: статические каталоги (embed + sha256), `directoryRead`                                                   |
| `mcp-ext-tasks` / `mcp-ext-ui` / `mcp-ext-oauth-cc` / `mcp-ext-enterprise-auth` / `mcp-resource-metadata` | iface   | advertise расширений tasks / MCP Apps / auth; Protected Resource Metadata                                                   |
| `mcp=tool\|resource\|template\|prompt\|complete\|resources-list\|skills-list\|skill-get\|directory`       | method  | роль метода (обязательная)                                                                                                  |
| `mcp-name` / `mcp-uri` / `mcp-mime` / `mcp-title`                                                         | method  | wire-имя, URI / шаблон URI, MIME контента, заголовок элемента                                                               |
| `mcp-content` / `mcp-annotations` / `mcp-icons`                                                           | method  | формат ответа tool (`both` / `structured` / `text`), hints, `icons` в `tools/list`                                          |
| `mcp-ref` / `mcp-ui` / `mcp-ui-visibility` / `mcp-task`                                                   | method  | цель completion; `ui://`-resource + visibility; tool возвращает task                                                        |
| `mcp-header`                                                                                              | arg     | bind значения в HTTP-заголовок `Mcp-Param-<name>`                                                                           |

### Возможности

| Область       | Дельта |
|---------------|--------|
| `mcp-runtime` | рамка протокола: `initialize` (согласование версии из `SupportedProtocolVersions` — диалект tgp `2026-07-28` + релизы 2025-06-18 / 2024-11-05), `ping`; сессии `Mcp-Session-Id` — DELETE закрывает вместе с потоком событий, GET открывает SSE-поток с пульсом; `_meta` и служебные заголовки необязательны |
| `mcp-runtime` | типизированные result / JSONSchema / completion вместо `map[string]any` — compile-time схемы tools |
| `server`      | `/metrics` агрегирует реестры: `DefaultGatherer` (`go_*` / `process_*`) + пользовательские — повторные series суммируются (counter/untyped и gauge — сумма, histogram — counts/sums/buckets), identity-семья `service_versions_count` дедуплицируется; дрейф лейблов/help/type/бакетов и чужие ошибки gatherer'ов — громкие |
| `astg-db`     | мультигрупповая БД контрактов: снапшот на группу (`<project>/<kind>/<version>/<group>.astg`), опция `--contracts-group` (единственная выбирается автоматически, иначе интерактив); `--all-contracts` в Info |
| `client-go`   | структурные JSON-RPC ошибки в стримах: errs-канал + аксессоры `Code()` |
| `client-go`   | SSE status-канал: комментарии сервера (`:connected` / heartbeat) пробрасываются клиенту |
| `client-go`   | опции `WebSocketDialer`, `MaxSSEEventSize`, `TokenRetry` (+ `token.Disabled()`), `TokenFlightTimeout`; multipart-download читается параллельно |
| `server`      | опции `MaxStreamBodySize`, `MaxClientIDs`, `AllowClientLogLevel`, `WithWSOriginPolicy`, `WithRequestID` / `WithHeader`, `TraceSampler` / `TraceInsecure` |
| `server`      | `TrustProxy` + `Private`/`Loopback` в дефолтном `fiber.Config` |

```mermaid
flowchart LR
    dg["prometheus.DefaultGatherer — go_* / process_*"] --> mg["mergeGatherers"]
    custom["пользовательские реестры"] --> mg
    mg -->|"сумма повторных series; дрейф схем — громкая ошибка"| metrics["GET /metrics"]
```

### Исправления

| Область       | Проблема | Исправление |
|---------------|----------|-------------|
| `server`      | `/metrics` отдавал только приватный реестр сервера — `go_*` / `process_*` и метрики, зарегистрированные в `DefaultGatherer`, пропадали | `DefaultGatherer` всегда в наборе; повторные реестры дедуплицируются |
| `client-go`   | цепочка TLS/oauth2 зависела от порядка `ConfigTLS` / `TokenSource` (oauth2.Transport без `Unwrap` рвал `httpTransportOf`) | композиция один раз в `New`: base transport → oauth2 → `token.Resource`; порядок опций не важен |
| `client-ts`   | HTTP-ошибка batch глоталась — колбэки не вызывались | пойманная ошибка раздаётся всем колбэкам `callback(err, null)`, как в Go-клиенте |
| `client-ts`   | битый SSE-кадр убивал подписку | кадр пропускается, как в Go-клиенте |
| `mcp-runtime` | `Cache-Control` не отражал scope кэша | `public` / `private` + `max-age` из TTL сессии |
| `mcp-runtime` | required-аргументы `prompts/get` не проверялись в рантайме | проверка как у `tools/call` |
| `mcp-runtime` | нотификации получали ответ `-32601` | диспетчер отбрасывает нотификации — guard в `Handle` вместо пер-транспортных фильтров |
| `server`      | JSON-RPC `data` ошибки всегда `Nil` | ошибка метода передаётся в `data`; internal-ошибки маскируют и `message`, и `data` |
| `server`      | JWKS-кэш затирал актуальный ключ при обновлении | LRU/TTL/cooldown с отдачей stale на время refresh |
| `server`      | SSE-слот освобождался once-релизом до конца стрима | handoff writer'у — слот живёт до конца стрима |
| `server`      | bearer пропускал запрос (`Next`) при незаданном auth | deny (fail-closed) |
| `server`      | subject в deny-логе не обрезался; после 405 отсутствовал return; ошибка Listen health-сервера смешивалась с основной | клип subject, return после 405, изоляция ошибки Listen |
| `server`      | `DisableStartupMessage` удалён в Fiber v3 — стартовый баннер возвращался | баннер глушится хуком `OnPreStartupMessage` |
| `client-go`   | слайс внешнего типа схлопывался в тип элемента | убраны special-case ветки в `fieldTypeFromTypeRef` / `ForClient` |
| `client-go`   | указательные скаляры в query-аргументах печатались адресом (`fmt.Sprint`) | разыменование аргумента перед Sprint |
| `server`      | per-method JSON-RPC-роуты требовали `method` в теле — запрос без него падал `-32601`, хотя метод уже выбран путём | пустой `method` легален: `-32601` только при непустом несовпадении; batch-пути и WS без изменений — там `method` обязателен |
| `mcp-server`  | импорт contracts в генерируемые интерфейсы давал цикл `contracts → mcp → contracts` | приватные service-интерфейсы в mcp-пакете |
| `mcp`         | DTO с полем `type` путались с content blocks | whitelist дискриминаторов в `ToolResultFromAny` |
| `astg`        | nil в кэше пакетов и затирание named return ломали повторные загрузки; ключи error types были нестабильны | безопасный кэш лоадера; дедуп ошибок по `TypeID` / `TypeName` |
| `cdb`         | запись index и проекта не была атомарной | атомарная запись |
| `init-go`     | `data` JSON-RPC-ошибки не декодировался | `rpcError` встраивает `Error` с `json:"data",inline` |
| `swagger`     | `desc` терялся на nullable-`$ref` и слайсах DTO | описание переносится в `variableToSchema`; для `$ref` — allOf-обёртка |

### Поведение

| Область   | Дельта |
|-----------|--------|
| генерат   | пара ошибок вместо `WireInternal`: `Error.ExternalError()` / `Error.SetInternal(err)`; plain-ошибка уходит как есть — JSON-RPC `-32000` / REST `500`, маска `-32603` только при итоговом коде `-32603`; REST-статус и redirect — `Code()` / `RedirectTo()` |
| генерат   | стримы ack-first: сервер подтверждает старт кадром ack до первого события; клиент ждёт ack только если сигнатура стрима возвращает не-канальный результат |
| `mcp`     | при присланном `Mcp-Method` для `tools/call` / `prompts/get` / `resources/read` обязателен согласованный `Mcp-Name` |
| генерат   | ноль комментариев в генерате — кроме копий доков контрактов, `//nolint` и `DO NOT EDIT` |
| генерация | шаблоны server / client-go / init-go переведены на Fiber v3: `fiber/v2` → `fiber/v3`, `adaptor/v2` → `v3/middleware/adaptor`, `contrib/websocket` → `contrib/v3`; `*fiber.Ctx` → `fiber.Ctx` (значение), `UserContext` → `Context`, `BodyParser` → `Bind().Body`, `Redirect().To()` |
| `init-go` | scaffold: `srv.Fiber().Listen` → `srv.Listen`; шаблон `.golangci.yml` синхронизирован с корневым конфигом |

### Миграция

| Область          | Было                                                     | Стало                                                                              |
|------------------|----------------------------------------------------------|------------------------------------------------------------------------------------|
| Fiber            | v2                                                       | v3 — перегенерировать server и scaffold (`srv.Listen` вместо `srv.Fiber().Listen`) |
| `astg-db`        | один снапшот на `project@version`                        | снапшот на группу `contracts-dir`; выбор группы — `--contracts-group`              |
| `client-go` Auth | транспорт зависел от порядка `ConfigTLS` / `TokenSource` | порядок опций не важен — цепочка собирается в `New`                                |

### Скилы агента

- **Единый скил `tgp`** вместо 13 отдельных (`tgp-server`, `tgp-contracts`, `tgp-pipeline`, …): тело SKILL.md (универсальный цикл, железные правила, состав окружения, роутер) + references по каждому генератору, канонический каталог `@tg` и диагностика. Публикуется пакетом `astg` (зависимость всех генераторов — скил есть везде, где возможна генерация).
- **Состав окружения**: скил сам определяет установленные плагины (`tg pkg list`) и не исполняет команды отсутствующих генераторов — частичная установка перестала быть ловушкой.
- **Миграция**: пакет `astg` получил `post_install`-скрипт (`manifest.overrides.yml`), удаляющий устаревшие скилы `tgp-*` из агентских каталогов (`~/.agents`, `~/.claude`, `~/.cursor`, `~/.codex`) при обновлении — работает и при установке из локальной сборки `tg plugin build`. Ручной рецепт для нештатных остатков — скил `tgp`, references/plugin-mgmt.md.
- **Паритет-тест** `internal/model/annotations_parity_test.go`: каждый `@tg`-ключ из кода обязан быть в каталоге скила и в справочнике плагина; дрейф документации падает в CI.

### Установка

```bash
tg pkg add https://github.com/seniorGolang/tgp-go:mcp-server
```

---

## 1.1.0 — 2026-09-15

### Аннотации

| Аннотация                       | Уровень | Назначение                                             |
|---------------------------------|---------|--------------------------------------------------------|
| `security`                      | пакет   | app2app: `http:bearer[:JWT][                           |jwks=/path/:sub/…]`, `oauth2:tokenExchange`, `oauth2:clientCredentials[:jwt-bearer]`; `|jwks=` — `:name` как в `http-path` (claims/`kid`); без `|jwks=` — RFC 8414; URL в аннотации запрещены |
| `json:inline` / anonymous embed | поле    | разворот вложенного struct в wire / OpenAPI / клиентах |

```mermaid
flowchart LR
    sec["@tg security"] --> swagger[swagger]
    sec --> server["server Auth"]
    sec --> client["client-go Auth"]
    server --> wellknown["RFC 9728 well-known"]
    client --> meta["9728 WellKnownURL"]
    client --> tokens["7523 jwt-bearer → 8693 Exchange"]
```

### Возможности

| Область                | Дельта                                                                                                                                                                                                                             |
|------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `server`               | `Auth(...AuthOption)` — JWT fail-closed → `srvctx.GetSubject`; AS/Resource/Audience; `ClientHTTP`/`ConfigTLS`/`Bind`/`Allow`/`Verify`; 401 + RFC 9728 well-known                                                                   |
| `client-go`            | `Auth(...AuthOption)`: `TokenURL` / `Assertion` / `ResourceTokens` / `TokenRetry`; `TokenSource` остаётся `Option`; пакет `token` (RFC 7523 → 8693; RFC 9728 `WellKnownURL`/`FetchMetadata`)                                       |
| `client-go`            | skew `SkewFraction` (default 10% TTL) + `SkewMin`/`SkewMax`/`EarlyExpiry`; proactive RFC 9728 metadata до API + кэш `TokenSource`; на 401 — один re-obtain Resource (rewindable body); `TokenRetry` — IdP/metadata 429/5xx/network |
| `swagger`              | security-схемы из `@tg security` (`x-jwks-uri`, `x-grant-type`, `tokenUrl={authorizationServer}`)                                                                                                                                  |
| `server`               | `ServeHealth(log, path, address, opts…)` — `WithResponse` / `WithCheck` (probe 5s → `503`)                                                                                                                                         |
| `server`               | `Shutdown()` / `ShutdownWithTimeout(timeout)` — параллельный drain HTTP+metrics (`errors.Join`); `Shutdown` = default 30s                                                                                                          |
| `server`               | `MaxOpenStreams` (default 64); `MaxWSConnections` / `MaxSSEConnections` (default 512; `0` = off)                                                                                                                                   |
| `server` / `client-go` | `DurationBuckets` / `LatencyBuckets` до `WithMetrics()` (плотная сетка 1–50 ms → 10 s)                                                                                                                                             |
| `init-go`              | scaffold: `signal.NotifyContext`, `SHUTDOWN_TIMEOUT` / `ShutdownWithTimeout`, `ServeHealth` без `"ok"`, `PanicOnError`, `.golangci.yml`                                                                                            |
| `client-ts`            | stream: `onReady?: () => void` после SSE response / WS open; headers/identity/stream через tsg                                                                                                                                     |
| `client-ts`            | `form.ts`: изоморфные `parseFormValue` / `parseCSVFormValue` (browser + Node)                                                                                                                                                      |
| `astg`                 | anonymous embed + `json:inline` на struct fields                                                                                                                                                                                   |

### Исправления

| Область                   | Проблема                                                         | Исправление                                                                  |
|---------------------------|------------------------------------------------------------------|------------------------------------------------------------------------------|
| `server` / clients        | слайсы в query/header ломались (`fmt.Sprint([]T)`)               | CSV `join(",")` + поэлементный parse (TS ещё cookie/form)                    |
| `client-go` / `client-ts` | `http-prefix` удваивался **или** mount endpoint (`/cli`) терялся | join path endpoint + заявленный route со сворачиванием overlapping-сегментов |
| `client-go`               | тело handshake-ответа при ошибке WS Dial не закрывалось          | drain (`LimitReader` 1 MiB) + `Close`                                        |
| `client-ts`               | неограниченный входящий WS-буфер                                 | `maxBufferedMessages = 32` → overflow close                                  |
| `server`                  | SSE `streamCtx` не отменялся после конца стрима                  | `WithCancel` внутри `BodyStreamWriter` + `defer cancel`                      |
| `server`                  | JSON-RPC batch видел чужой/пустой Fiber Ctx для headers/cookies  | snapshot overlay в context на входе `serveBatch` / method                    |
| `astg`                    | типы с `MarshalJSON`/`UnmarshalJSON` раскрывали поля в схемах    | opaque (поля не тянутся в wire-замыкание)                                    |
| `astg`                    | приватные поля и шумные imports в модели                         | только exported fields; imports по определению типа                          |
| `astg` / hook             | `--contracts` урезал модель в пайплайне и БД                     | фильтр у генераторов; `astg-hook` пишет полный snapshot                      |

### Поведение

| Область  | Дельта                                                                                                                        |
|----------|-------------------------------------------------------------------------------------------------------------------------------|
| `server` | Fiber `Immutable` всегда; без лишних `Clone`/`CopyString`                                                                     |
| `server` | normalize `X-Client-Id` (`unknown` / `invalid` / charset+len); `MaxClientIDs` (default 64 → `other`; `0` = off)               |
| `server` | metric `path` = Fiber route template (`unmatched`); truncate panic URL / viewer / OTEL attrs; OTEL metrics без request `Host` |

### Миграция

| Область                                  | Было                                                     | Стало                                                                          |
|------------------------------------------|----------------------------------------------------------|--------------------------------------------------------------------------------|
| `server` bearer                          | `WithBearer(Subject\|Token, AS, Resource, Audience)`     | `Auth(AS, Resource, Audience)` + опц. `Bind`/`Allow`/`Verify`                  |
| `client-go` app2app                      | `TokenURL` / `Assertion` / `ResourceTokens` как `Option` | `Auth(TokenURL, Assertion)` / `Auth(ResourceTokens)`; `TokenSource` — `Option` |
| `server` health                          | `ServeHealth(log, path, addr, response)`                 | `ServeHealth(…, opts…)` + `WithResponse` / `WithCheck`                         |
| `server` shutdown                        | только `Shutdown()`                                      | `Shutdown()` + `ShutdownWithTimeout(timeout)` (`Shutdown` → default 30s)       |
| `@tg security`                           | URL / `openId` / legacy oauth2 flows в аннотации         | app2app-формы без URL; AS/API — runtime options                                |
| Prometheus buckets                       | редкая сетка `0.001…10`                                  | плотная 1–50 ms + override `DurationBuckets` / `LatencyBuckets`                |
| `--contracts`                            | фильтр в `astg` → урезанный snapshot в БД                | полный проект в astg/hook; фильтр на копии у генератора                        |
| query/header slices                      | `fmt.Sprint([]T)`                                        | CSV wire — перегенерировать server/clients                                     |
| `MaxWSConnections` / `MaxSSEConnections` | `0` = off (без default)                                  | default 512; `0` = explicit unlimited                                          |
| `MaxClientIDs`                           | `<= 0` игнорировалось                                    | `0` = off; `< 0` игнорируется                                                  |

---

## 1.0.9 — 2026-08-01

### Плагины

| Плагин      | Изменение                                                                        |
|-------------|----------------------------------------------------------------------------------|
| `astg-json` | новый: `tg astg json [-o …] [--from-db …]` — экспорт resolved ASTG-модели в JSON |

```mermaid
flowchart LR
    contracts[contracts] --> astg[astg]
    astg --> json[astg-json]
    db[(локальная БД)] --> astdb[astg-db]
    astdb --> json
    json --> out["stdout / файл"]
```

### Поведение

| Область                   | Дельта                                                                                                 |
|---------------------------|--------------------------------------------------------------------------------------------------------|
| `astg`                    | именованные скаляры с typed const (≥2) → `Type.Enums` (без обязательного `@tg enums`)                  |
| `swagger`                 | typed enums → `$ref` + `enum`; `@tg enums` на голых скалярах — как раньше                              |
| `client-go` / `client-ts` | генерация типизированных констант из `Type.Enums`                                                      |
| `client-ts`               | stream-методы принимают `signal?: AbortSignal` (SSE — `fetch`/`reader`, WS — закрытие сокета)          |
| `server`                  | SSE pump в runtime: `OpenSSE` / `PumpSSEServerStreamTyped`, `SetSSEHeartbeat`, `X-Accel-Buffering: no` |
| `server`                  | write deadline SSE сбрасывается до `OpenSSE` (Fiber переиспользует `Ctx` в `SetBodyStreamWriter`)      |
| `astg-db`                 | `all-contracts=true` — полная модель из БД без интерактивного выбора контрактов                        |

| Enums                     | Было                               | Стало                                 |
|---------------------------|------------------------------------|---------------------------------------|
| именованный тип + `const` | только через `@tg enums=…` на поле | автосбор в модель → OpenAPI / клиенты |
| голый скаляр              | `@tg enums=…`                      | без изменений                         |

### Установка

```bash
tg pkg add https://github.com/seniorGolang/tgp-go:astg-json
```

---

## 1.0.8 — 2026-07-24

### Плагины

| Плагин                                           | Изменение                         |
|--------------------------------------------------|-----------------------------------|
| `kafka-pub-go`                                   | новый: `tg kafka pub go -o …`     |
| `kafka-sub-go`                                   | новый: `tg kafka sub go -o …`     |
| `server` / `client-go` / `client-ts` / `swagger` | генерация WebSocket / SSE stream  |
| релиз пакета                                     | в поставку входят skills плагинов |

```mermaid
flowchart LR
    contracts["@tg kafka"] --> pub[kafka-pub-go]
    contracts --> sub[kafka-sub-go]
    stream["@tg ws-server / sse-server"] --> server[server]
    stream --> clients[client-go / client-ts]
    stream --> swagger[swagger]
```

### Аннотации

| Аннотация                                                       | Уровень        | Назначение                 |
|-----------------------------------------------------------------|----------------|----------------------------|
| `ws-server`                                                     | iface          | WebSocket stream           |
| `sse-server`                                                    | iface          | SSE server-stream          |
| `stream=server\|client\|bidi`                                   | method         | направление потока         |
| `ws-path` / `sse-path`                                          | method         | путь endpoint              |
| `kafka`                                                         | iface          | контракт событий Kafka     |
| `kafka-topic` / `kafka-key` / `kafka-headers` / `kafka-message` | method         | топик, ключ, headers, тело |
| `kafka-codec` / `kafka-acks`                                    | iface / method | кодек и acks               |

### Поведение

| Область           | Дельта                                                                                              |
|-------------------|-----------------------------------------------------------------------------------------------------|
| stream wire       | JSON-RPC 2.0 (`$/stream`, `$/stream.end`, `$/cancel`); SSE — `text/event-stream`                    |
| headers на stream | SSE — из HTTP-запроса; WS — из upgrade (connection-scoped); в браузере TS дублирует headers в query |
| XML exchange      | при `requestContentType` / `responseContentType` = XML — XML-теги и root wrap/unwrap (TS)           |
| `astg-db`         | см. матрицу `from-db` ниже                                                                          |

| Ввод                                          | Выбор проекта | Выбор контрактов |
|-----------------------------------------------|---------------|------------------|
| `--from-db` (пусто)                           | да            | да               |
| `--from-db project@version`                   | нет           | да               |
| `--from-db project:C1,C2@version`             | нет           | нет              |
| `--from-db project@version --contracts C1,C2` | нет           | нет              |

### Установка

```bash
tg pkg add https://github.com/seniorGolang/tgp-go:kafka-pub-go
tg pkg add https://github.com/seniorGolang/tgp-go:kafka-sub-go
```

---

## 1.0.7 — 2026-07-14

### Аннотации

| Было                                              | Стало                                         |
|---------------------------------------------------|-----------------------------------------------|
| аннотации только на пакет / iface / method / поле | + sub на методе: `// @tg <arg\|result>.<key>` |
| приоритет method → iface → пакет                  | поле/параметр → sub → method → iface → пакет  |

| Sub-ключ                                                 | Назначение                                                 |
|----------------------------------------------------------|------------------------------------------------------------|
| `required`, `desc`, `format`, `example`, `enums`, `type` | как у поля/параметра                                       |
| `tags`                                                   | `json:inline`, `json:…,omitempty`, `form:…`, `dumper:hide` |
| `log-skip`, `http-part-name`, `http-part-content`        | логирование / multipart                                    |

### Поведение

| Область        | Дельта                                                                                                   |
|----------------|----------------------------------------------------------------------------------------------------------|
| JSON-RPC batch | общий batch всегда `POST /`; дополнительно mount’ы по `http-prefix` (и предкам) со scoped картой методов |
| HTTP argmap    | единые режимы path / body omit / header / cookie                                                         |
| `server`       | `clientId` в логах и `client_id` в метриках из `X-Client-Id` (иначе `unknown`)                           |
| `client-ts`    | по умолчанию шлёт `X-Client-Id`; опция `--no-client-id` отключает                                        |
| `client-ts`    | `--package-json` + `@tg npmName` → `package.json` / `tsconfig` с `outDir: dist`                          |
| `swagger`      | `required` явный и выведенный; sub на методе в схемах                                                    |

| Контекст OpenAPI  | `required`, если…                                                      |
|-------------------|------------------------------------------------------------------------|
| поле тела запроса | не указатель и нет `omitempty`                                         |
| поле тела ответа  | нет `omitempty` (указатель без `omitempty` — обязателен)               |
| query             | не указатель; указатель — только при `@tg required` / `<var>.required` |
| header / cookie   | только при явном `required`                                            |

---

## 1.0.6 — 2026-07-08

### Поведение

| Плагин    | Дельта                                                                                                 |
|-----------|--------------------------------------------------------------------------------------------------------|
| `astg-db` | пустой `--from-db`: выбор проекта, затем множественный выбор контрактов; пустая база / отмена → ошибка |
| `init-go` | scaffold без `automaxprocs`                                                                            |
| `server`  | HTTP-типы транспорта генерируются только при наличии HTTP-контрактов                                   |

---

## 1.0.5 — 2026-05-25

### Миграция

| Область              | Было                       | Стало                                               |
|----------------------|----------------------------|-----------------------------------------------------|
| `client-go` endpoint | `endpoint` + `rpcEndpoint` | один `endpoint` (HTTP и JSON-RPC)                   |
| `client-go` ошибки   | один `DecodeError`         | `DecodeError` (JSON-RPC) + `DecodeHTTPError` (REST) |
| `client-ts` ошибки   | только JSON-RPC decoder    | + `ResponseError` / `HTTPErrorDecoder`              |
| sub-теги             | `tags.result=…`            | `result.tags=…`                                     |
| toolchain            | Go 1.25                    | Go 1.26                                             |

### Возможности

| Область   | Дельта                                                  |
|-----------|---------------------------------------------------------|
| inline    | поддержка inline-полей / `json:inline` в генераторах    |
| `swagger` | success без payload; default-схема ошибок без HTTP-кода |

---

## 1.0.3 — 2026-04-13

### Поведение

| Плагин    | Дельта                                                                                                                                           |
|-----------|--------------------------------------------------------------------------------------------------------------------------------------------------|
| `swagger` | отдельная schema тела запроса; неявные режимы аргументов не попадают в query                                                                     |
| `server`  | единый конвейер string→тип для header / cookie / query (HTTP и JSON-RPC); lenient → zero-value, строгий `Parse` / `Parse{Type}` у доменного типа |
| `server`  | multipart: без pre-parse form в Fiber; строгий порядок частей `io.Reader` и EOF                                                                  |

---

## 1.0.2 — 2026-03-23

### Плагины

| Плагин      | Назначение                                                                       |
|-------------|----------------------------------------------------------------------------------|
| `astg-db`   | загрузка модели из локальной БД (`from-db`, ref `project[:contracts][@version]`) |
| `astg-hook` | сохранение модели в локальную БД после разбора                                   |

```mermaid
flowchart LR
    astg[astg] --> hook[astg-hook]
    hook --> db[(локальная БД)]
    db --> astdb[astg-db]
    astdb --> gen[server / clients / swagger]
```

### Возможности

| Область                                       | Дельта                                                                   |
|-----------------------------------------------|--------------------------------------------------------------------------|
| `http-headers` / `http-cookies` / `http-args` | режимы `explicit` \| `implicit` \| `body`                                |
| `swagger` / `astg`                            | security-схемы: `http`, `apiKey`, `oauth2`, `openId`; аннотации на полях |

---

## 1.0.1 — 2026-02-13

### Поведение

| Область                | Дельта                                                |
|------------------------|-------------------------------------------------------|
| `http-prefix`          | в `http-path` нужен ведущий `/`                       |
| `client-go` / `server` | multipart / form / content-type в HTTP                |
| метрики клиента        | лейбл `service` = lowerCamel контракта; + `client_id` |

---

## 1.0.0 — 2026-02-06

Первый релиз плагинов:

| Плагин      | Роль                  |
|-------------|-----------------------|
| `astg`      | модель контрактов     |
| `server`    | Fiber HTTP / JSON-RPC |
| `client-go` | Go-клиент             |
| `client-ts` | TypeScript-клиент     |
| `swagger`   | OpenAPI 3.0           |
| `init-go`   | scaffold Go-проекта   |
