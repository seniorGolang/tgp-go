# Плагин mcp-server — MCP Server (stdio + Streamable HTTP)

## Назначение

Генерирует Go-пакет MCP-сервера по контрактам `@tg mcp-server` в соответствии со
спецификацией **Model Context Protocol `2026-07-28`**.

Транспорты:

- **Streamable HTTP** — `POST` на единый endpoint, JSON или SSE;
- **stdio** — newline-delimited JSON-RPC на stdin/stdout.

Полный рабочий процесс для агентов: skill `tgp-mcp-server`
(`plugins/mcp-server/skills/tgp-mcp-server/`, формат
[Agent Skills](https://agentskills.io/specification) /
[ext-skills](https://github.com/modelcontextprotocol/ext-skills)).
Краткая справка: `tg plugin doc mcp-server`.

## Когда использовать

- Нужен MCP server из tgp-контрактов.
- Контракты помечены `@tg mcp-server` (не смешивать с HTTP-family / kafka / stream).
- `--out` внутри Go-модуля.

## Команда

```bash
tg mcp -o internal/mcp
tg mcp --out internal/mcp --contracts WeatherMCP
```

| Параметр        | Обязательный | Описание                                 |
|-----------------|--------------|------------------------------------------|
| `out` / `-o`    | да           | Каталог пакета (basename = имя пакета)   |
| `contracts-dir` | нет          | Каталог контрактов (default `contracts`) |
| `contracts`     | нет          | Фильтр имён контрактов                   |
| `from-db`       | нет          | Закреплённая модель astg-db              |

## Аннотации

### Interface

| Аннотация                                              | Эффект                                                                                             |
|--------------------------------------------------------|----------------------------------------------------------------------------------------------------|
| `mcp-server`                                           | включает контракт в генерацию                                                                      |
| `mcp-path=/mcp`                                        | HTTP path endpoint                                                                                 |
| `mcp-http` / `mcp-stdio`                               | сужают транспорты (без них — оба)                                                                  |
| `title` / `version`                                    | `serverInfo`                                                                                       |
| `desc` / `mcp-instructions`                            | `instructions` в discover; длинный текст — `file:path` / `file:path#Section` (как у `desc` в ASTG) |
| `mcp-cache-ttl` / `mcp-cache-scope`                    | cache hints                                                                                        |
| `mcp-list-changed`                                     | capability listChanged + subscribe                                                                 |
| `mcp-ext-skills` / `mcp-skills` / `mcp-ext-skills-dir` | Skills extension                                                                                   |
| `mcp-ext-tasks`                                        | Tasks extension                                                                                    |
| `mcp-ext-ui`                                           | MCP Apps / UI                                                                                      |
| `mcp-ext-oauth-cc` / `mcp-ext-enterprise-auth`         | auth advertise                                                                                     |
| `mcp-resource-metadata`                                | Protected Resource Metadata                                                                        |

### Method

| Аннотация                                             | Роль                                                                             |
|-------------------------------------------------------|----------------------------------------------------------------------------------|
| `mcp=tool`                                            | tools/list + tools/call                                                          |
| `mcp=resource` + `mcp-uri`                            | static resource                                                                  |
| `mcp=template` + `mcp-uri`                            | resources/templates + read                                                       |
| `mcp=prompt`                                          | prompts/list + prompts/get                                                       |
| `mcp=complete` + `mcp-ref`                            | completion/complete (`mcp-ref` = prompt name или resource/template URI)          |
| `mcp=resources-list`                                  | динамический resources/list                                                      |
| `mcp=skills-list` / `mcp=skill-get` / `mcp=directory` | dynamic Skills / directory                                                       |
| `mcp-ui` / `mcp-ui-visibility`                        | tool → UI resource                                                               |
| `mcp-task`                                            | tool may return task                                                             |
| `mcp-name`                                            | wire name (default LowerCamel)                                                   |
| `mcp-mime`                                            | MIME ресурса (default `application/json`; `ui://` → `text/html;profile=mcp-app`) |
| `mcp-title`                                           | человекочитаемый заголовок tool/resource                                         |
| `mcp-annotations`                                     | tool annotations                                                                 |
| `mcp-icons`                                           | JSON icons for tools/list                                                        |
| `mcp-content`                                         | both\|structured\|text                                                           |
| `mcp-header` (field)                                  | `x-mcp-header` → `Mcp-Param-*`                                                   |

`[]byte` resource → `blob`; prompt messages / content blocks нормализуются runtime.
Pagination list: `WithListPageSize`. Completion: `ref/prompt.name` /
`ref/resource.uri`; `params.context` прокидывается в handler.

**Skills:** `@tg mcp-ext-skills` + `@tg mcp-skills=`dir`` (относительно
`contracts-dir`, `SKILL.md` с `name`==basename) → embed + digests +
`skills/list|get` + `resources/read`. `mcp-ext-skills-dir` →
`resources/directory/read`. Динамика: `mcp=skills-list` / `mcp=skill-get` /
`mcp=directory`.

**Scope:** server features 2026-07-28 + opt-in official extensions (skills, tasks, UI, auth advertise). Вне scope: OAuth AS, deprecated logging /
`notifications/message`, host `ui/*` bridge.

## Использование

```go
srv := mcp.New(
    mcp.WeatherMCP(impl),
    mcp.WithOriginAllowlist("https://app.example"),
)
http.ListenAndServe(":8080", srv.Handler())
// или
srv.ServeStdio(ctx)
```

MRTR: верните `ErrInputRequired(...)` из tool/resource/prompt; retry читает
`InputFromContext(ctx)`.
