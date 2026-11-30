# Контракты `@tg`: полный каталог аннотаций

Канон для агента. После правок контрактов всегда: `tg astg json -o .tg/project.json`
→ проверка через `jq` → регенерация затронутых поверхностей.

## Layout (обязателен)

- `contracts/*.go` — **только** `@tg`-интерфейсы (+ пакетные аннотации). Плоский
  каталог: вложенные папки не сканируются.
- `contracts/dto/*.go` — DTO и shared-типы (`package dto`); в сигнатурах — `dto.Type`.
- Payload-структуры рядом с интерфейсами (в `package contracts`) не класть.
- `@tg`-интерфейсы в `contracts/dto` или вложенных папках не будут найдены.
- Только `.go` в самой папке `contracts-dir` (по умолчанию `contracts`; меняется
  флагом `--contracts-dir` у всех команд).

## Синтаксис

```go
// @tg <имя>[=<значение>] [<имя2>[=<значение2>] …]
```

- Несколько аннотаций на одной строке допустимы.
- Значения с пробелами/`|`/путями — **только в обратных кавычках**:
  `// @tg http-path=` `` `/api/v1/users/:id` ``. Без кавычек значение обрывается
  на первом пробеле.
- Повтор ключа мержится через `,`; аннотация без `=значение` — булев флаг.
- Подстановка текста: `file:путь` или `file:путь#Заголовок` — любой аннотации (длинные `desc`/`summary`, MCP `mcp-instructions`).

## Уровни и приоритет

Уровни: пакет → интерфейс → метод → поле/параметр.
Приоритет (выше перекрывает ниже): **поле/параметр → sub-аннотация метода (`<имя>.<ключ>`) → метод → интерфейс → пакет**.
Наследование в JSON-модели физически не дублируется — каскад вычисляют генераторы.

## Уровень пакета

| Аннотация                                                        | Значения / дефолт                                                                                                                                                            |
|------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `log`, `trace`, `metrics`                                        | флаги наблюдаемости                                                                                                                                                          |
| `http-prefix=<префикс>`                                          | префикс URL                                                                                                                                                                  |
| `packageJSON=<пакет>`                                            | JSON-кодек (дефолт `encoding/json`)                                                                                                                                          |
| `uuidPackage=<пакет>`                                            | UUID-пакет (дефолт `github.com/google/uuid`)                                                                                                                                 |
| `title=<заголовок>`                                              | OpenAPI `info.title` / serverInfo                                                                                                                                            |
| `version=<версия>`                                               | дефолт `1.0.0`                                                                                                                                                               |
| `desc=<описание>`                                                | OpenAPI `info.description`                                                                                                                                                   |
| `swaggerTags=<тег1,тег2>`                                        | теги OpenAPI                                                                                                                                                                 |
| `tagDesc.<тег>=<описание>`                                       | описание тега OpenAPI (на интерфейсе)                                                                                                                                        |
| `security=<схемы>`                                               | app2app без URL: `http:bearer[:JWT][\|jwks=/path/:sub/…]`, `apiKey:<in>:<name>`, `oauth2:tokenExchange`, `oauth2:clientCredentials[:jwt-bearer]`; форма `openId` отклоняется |
| `servers=<адрес>;<имя>`                                          | список через `\|`: ``servers=`https://api.example.com;Prod\|https://staging.example.com;Staging` ``                                                                          |
| `author=`, `npmName=`, `npmRegistry=`, `npmPrivate=`, `license=` | NPM-мета для TS-клиента                                                                                                                                                      |

## Уровень интерфейса

| Аннотация                                                         | Роль                                                         |
|-------------------------------------------------------------------|--------------------------------------------------------------|
| `http-server`                                                     | REST                                                         |
| `jsonRPC-server`                                                  | JSON-RPC 2.0 + batch                                         |
| `ws-server`                                                       | WebSocket stream                                             |
| `sse-server`                                                      | SSE (только server-stream)                                   |
| `kafka`                                                           | Kafka-контракт (отдельный, только этот флаг из транспортных) |
| `mcp-server`                                                      | MCP-контракт (отдельный; детали — references/mcp.md)         |
| `log` / `trace` / `metrics`, `http-prefix`, `swaggerTags`, `desc` | общие                                                        |
| `tagOmitemptyAll`                                                 | `omitempty` на все поля exchange                             |
| legacy `kafka-consumer` / `kafka-publisher`                       | **отклоняются** валидатором                                  |

REST и JSON-RPC могут жить на одном интерфейсе. Kafka — отдельный контракт (смешение с http/jsonrpc/ws/sse/stream запрещено). MCP — отдельный контракт.

## Уровень метода: HTTP-семейство

| Аннотация                                                                            | Значения / дефолт                                                                          |
|--------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------|
| `http-method=<метод>`                                                                | GET, POST, PUT, PATCH, DELETE, OPTIONS; дефолт POST                                        |
| `http-path=<путь>`                                                                   | `:param`-placeholders                                                                      |
| `http-success=<код>`                                                                 | дефолт `200`                                                                               |
| `http-args=<arg>\|<ключ>[\|<mode>]`                                                  | query/path                                                                                 |
| `http-headers=<arg>\|<заголовок>[\|<mode>]`                                          | header                                                                                     |
| `http-cookies=<arg>\|<cookie>[\|<mode>]`                                             | cookie                                                                                     |
| `<код>=<pkg>:<Type>`                                                                 | HTTP-ошибки, коды 400–599, напр. `404=errs:NotFound`; плюс ошибки, найденные в реализациях |
| `handler=<модуль>:<Func>`                                                            | полностью свой Fiber-обработчик                                                            |
| `http-response=<модуль>:<Func>`                                                      | свой обработчик ответа                                                                     |
| `requestContentType=<mime>`                                                          | дефолт `application/json`                                                                  |
| `responseContentType=<mime>`                                                         | —                                                                                          |
| `http-multipart`, `http-part-name=<arg>\|<часть>`, `http-part-content=<arg>\|<mime>` | multipart                                                                                  |
| `enableInlineSingle`                                                                 | одиночный result без обёртки-объекта                                                       |
| `log-skip=<переменная>`                                                              | не логировать; значения `request`/`response` — весь атрибут                                |
| `deprecated`, `summary=`, `desc=`, `requestBodyDesc=`, `swaggerTags=`                | OpenAPI-тексты                                                                             |
| `stream=server\|client\|bidi`                                                        | направление stream (см. ниже)                                                              |
| `ws-path=`, `sse-path=`                                                              | путь stream-endpoint (с `:param`)                                                          |

## Уровень метода: Kafka (контракт `@tg kafka`)

| Аннотация                         | Значения / дефолт                                            |
|-----------------------------------|--------------------------------------------------------------|
| `kafka-topic=<топик>`             | обязателен, уникален в проекте                               |
| `kafka-key=<аргумент>`            | string / []byte / []string / [][]byte                        |
| `kafka-headers=<arg>\|<header>,…` | пары аргумент→header                                         |
| `kafka-message=<аргумент>`        | тело записи; иначе должен быть ровно один свободный аргумент |
| `kafka-codec=<имя>`               | `json` (дефолт), `bytes`, `msgpack`, `cbor`, `yaml`, `xml`   |
| `kafka-acks=<режим>`              | `noAck` / `leaderAck` / `allISRAcks` (дефолт)                |

Методы Kafka: первый аргумент `context.Context`, единственный результат `error`,
message не pointer. Key/header/message — разные аргументы. Примеры — references/kafka.md.

## Уровень интерфейса и метода: MCP (контракт `@tg mcp-server`)

MCP-контракт — отдельный интерфейс (смешение с http/kafka/stream запрещено).
Команда, рантайм и протокол — references/mcp.md; здесь — полный каталог аннотаций.

**Интерфейс:**

| Аннотация                                                              | Роль                                                                           |
|------------------------------------------------------------------------|--------------------------------------------------------------------------------|
| `mcp-server`                                                           | включает контракт                                                              |
| `mcp-path=/mcp`                                                        | HTTP path endpoint                                                             |
| `mcp-http` / `mcp-stdio`                                               | сузить транспорты (без обоих — включены оба)                                   |
| `title` / `version`                                                    | serverInfo                                                                     |
| `desc` / `mcp-instructions`                                            | instructions в discover; длинный текст — `file:путь` / `file:путь#Секция`      |
| `mcp-cache-ttl` (≥0) / `mcp-cache-scope` (`public` дефолт / `private`) | cache hints                                                                    |
| `mcp-list-changed`                                                     | capability listChanged + subscribe                                             |
| `mcp-ext-skills` + `mcp-skills=`путь``, `mcp-ext-skills-dir`           | Skills extension (статические скилы: каталог с `SKILL.md`, `name` == basename) |
| `mcp-ext-tasks`                                                        | Tasks extension                                                                |
| `mcp-ext-ui`                                                           | MCP Apps / UI                                                                  |
| `mcp-ext-oauth-cc` / `mcp-ext-enterprise-auth`                         | auth advertise                                                                 |
| `mcp-resource-metadata`                                                | Protected Resource Metadata                                                    |

**Метод** (`@tg mcp=<kind>` обязателен):

| Аннотация                                                    | Роль                                                                                                  |
|--------------------------------------------------------------|-------------------------------------------------------------------------------------------------------|
| `mcp=tool` / `resource` / `template` / `prompt` / `complete` | kinds; `resource`/`template` требуют `mcp-uri`, `complete` — `mcp-ref` (prompt name или resource URI) |
| `mcp=resources-list`                                         | динамический resources/list                                                                           |
| `mcp=skills-list` / `skill-get` / `directory`                | динамические Skills / directory                                                                       |
| `mcp-name`                                                   | wire-имя (паттерн `[A-Za-z0-9._-]{1,128}`, дефолт LowerCamel(метод))                                  |
| `mcp-uri`                                                    | URI ресурса/шаблона (обязателен для resource/template)                                                |
| `mcp-mime`                                                   | дефолт `application/json`; `ui://` → `text/html;profile=mcp-app`                                      |
| `mcp-title`, `mcp-annotations`, `mcp-icons`                  | метаданные tool                                                                                       |
| `mcp-content`                                                | `both` (дефолт) / `structured` / `text`                                                               |
| `mcp-ui` / `mcp-ui-visibility`                               | tool → UI-ресурс (`ui://`, URI совпадает с ресурсом)                                                  |
| `mcp-task`                                                   | tool может вернуть task (требует `mcp-ext-tasks`)                                                     |

**Аргумент:** `mcp-header` — значение из HTTP-заголовка `Mcp-Param-<name>`
(только string/bool/int-скаляры, уникален в методе case-insensitive);
`omitempty` — опциональный аргумент tool/prompt.

## Stream-методы

Интерфейсу нужны `ws-server` и/или `sse-server` (SSE — только `stream=server`);
на stream-методе не должно быть `http-method`. Канальные формы (проверены валидатором):

```go
// @tg stream=server
Subscribe(ctx context.Context, symbol string, token string) (ticks <-chan dto.Tick, count int, err error)

// @tg stream=client
Ingest(ctx context.Context, batchID string, samples <-chan dto.Sample) (accepted int, rejected int, err error)

// @tg stream=bidi
Chat(ctx context.Context, room string, in <-chan dto.ChatIn) (out <-chan dto.ChatOut, err error)
```

- `server` — ровно один `<-chan` в результатах, канальных аргументов нет;
  обычные результаты разрешены.
- `client` и `bidi` — только с `ws-server` (sse — только `stream=server`).
- `client` — ровно один `<-chan` аргумент, канальных результатов нет.
- `bidi` — по одному `<-chan` с обеих сторон.
- Не-stream методы контракта ws/sse не могут иметь каналы; контракт ws/sse
  обязан иметь хотя бы один stream-метод.

## Sub-аннотации и уровень поля/параметра

```go
// @tg token.required
// @tg token.desc=`Bearer token`
// @tg result.tags=`json:inline`
GetProfile(ctx context.Context, token string) (result dto.Profile, err error)
```

Ключи: `required`, `desc`, `format`, `example`, `enums`, `type`, `tags`,
`log-skip`, `http-part-name`, `http-part-content`. Прямой комментарий на поле
или параметре сильнее sub-аннотации.

`tags` (через `|`): `json:inline`, `json:<имя>,omitempty`, `form:<имя>`,
`dumper:hide`. Для `application/x-www-form-urlencoded` каждому полю body нужен
явный `form:<имя>`.

**Enums:** предпочтительна именованная форма — `type Role string` + ≥2 typed
констант того же типа собираются в модель без аннотаций. `@tg enums=a,b` —
только для голых скаляров или override.

## Mapping modes (`http-args` / `http-headers` / `http-cookies`)

Формат `arg|key` или `arg|key|mode`. Дефолт — `body`.

| Mode       | Сервер                                                                | Клиент                                    | OpenAPI             |
|------------|-----------------------------------------------------------------------|-------------------------------------------|---------------------|
| `explicit` | значение только через header/cookie/query/path, в body не дублируется | аргумент в сигнатуре                      | отдельный parameter |
| `implicit` | как explicit, значение часто из middleware/контекста                  | аргумент **может исчезнуть** из сигнатуры | документируется     |
| `body`     | тело первично, HTTP-элемент — overlay/override                        | в теле JSON                               | в schema тела       |

```go
// @tg http-headers=token|Authorization|explicit
// @tg token.required
GetProfile(ctx context.Context, token string) (profile dto.Profile, err error)
```

## Wire-форма

- Слайсы в header/query — CSV (`a,b,c`), не Go-слайс по проводу.
- `io.Reader` / `io.ReadCloser` — только при `http-server`: один — raw body,
  несколько или `http-multipart` — multipart (строго последовательное чтение частей).
- Opaque-типы с `MarshalJSON`/`UnmarshalJSON` не разворачиваются в wire-схему.
- **Пара ошибок**: если ошибка сервиса структурно реализует
  `ExternalError() error` (сгенерированный интерфейс в `transport/errors.go`,
  импорт не нужен) — клиенту уходит именно она, а исходная ошибка с цепочкой
  остаётся только в call-лог. REST — статус/тело; JSON-RPC и стримы — код
  `-32000`; без `ExternalError()` ошибка уходит как есть (REST — 500,
  JSON-RPC и стримы — `-32000`); `-32603` маскируется только при итоговом
  коде `-32603`. Вторым шагом `Code() int` подменяет код; также распознаётся
  `RedirectTo() string`.
- JSON-RPC: имя метода `{contract}.{method}` в camelCase; batch — на стороне
  server/clients.
- Наследование: пакет `log metrics` + интерфейс `trace` + метод `http-path` →
  у метода эффективны всё перечисленное по каскаду.

## Правила сигнатур (валидатор)

- Первый аргумент `context.Context`, последний результат `error`.
- Все остальные аргументы и результаты — с именами.
- Только экспортируемые интерфейсы; embedded не обрабатываются.
- **Не поддерживаются**: generics, slice/array каналов, func-типы,
  `unsafe.Pointer`, именованные интерфейсы (кроме `context.Context`,
  `io.Reader`, `io.ReadCloser`).

## Примеры

REST + JSON-RPC на одном интерфейсе:

```go
// @tg jsonRPC-server http-server
// @tg http-prefix=api/v1
// @tg swaggerTags=users
// @tg log metrics
type UserService interface {
	// @tg http-method=POST
	// @tg http-path=/users
	// @tg http-success=201
	// @tg summary=Creates a new user
	// @tg 409=errs:Conflict
	CreateUser(ctx context.Context, user dto.CreateUserRequest) (id string, err error)

	// @tg http-method=GET
	// @tg http-path=/users/:id
	// @tg http-args=id|userId|explicit
	// @tg 404=errs:NotFound
	GetUser(ctx context.Context, id string) (user dto.User, err error)
}
```

DTO с полями и enum:

```go
type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type CreateUserRequest struct {
	// @tg required
	// @tg desc=User email address
	// @tg format=email
	Email string `json:"email"`

	// @tg required
	// @tg log-skip
	Password string `json:"password"`
}
```

## Проверка перед генерацией

1. Какие значения в path/query/header/cookie/body — осознанно?
2. `implicit`-значения исчезнут из клиентских сигнатур — приемлемо?
3. Один result с `enableInlineSingle` — обёртка не нужна?
4. Опциональные поля: `pointer` + `omitempty` + `required` — согласованы?
5. Секреты помечены `log-skip`?
6. Файловые методы: raw body или multipart?
7. `tg astg json -o .tg/project.json` показывает задуманную модель?
