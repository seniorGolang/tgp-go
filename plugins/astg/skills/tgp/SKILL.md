---
name: tgp
description: >-
  Платформа генерации кода tgp: CLI `tg` и плагины строят Go-сервисы (Fiber),
  Go/TS-клиенты, OpenAPI/Swagger, Kafka (franz-go) и MCP-серверы из Go-контрактов
  с аннотациями `@tg` в `contracts/`. Используй этот скил во всех задачах вокруг
  API и сервисов: создать или забутстрапить новый сервис, добавить/изменить
  эндпоинты, методы, стримы WS/SSE, kafka-события, MCP-инструменты, сгенерировать
  или перегенерировать транспорт/клиентов/SDK/документацию, настроить auth/bearer,
  починить пропавшие маршруты, методы или аннотации — даже если пользователь не
  называет tgp/tg/плагины явно. Триггеры: tg, tgp, @tg, contracts, astg, from-db,
  генерация API, регенерация, OpenAPI, Swagger, SDK, Fiber, franz-go, MCP.
---

# tgp: генерация сервисов, клиентов и OpenAPI из `@tg`-контрактов

## Система за одну минуту

- `tg` — CLI-хост; всю работу выполняют плагины. Команды: `tg init go`, `tg server`,
  `tg client go`, `tg client ts`, `tg swagger`, `tg kafka pub go`, `tg kafka sub go`,
  `tg mcp`, `tg astg json`.
- **Контракты** — экспортируемые Go-интерфейсы с аннотациями `// @tg …` в каталоге
  `contracts/` (плоско: только `.go` в самой папке, вложенные каталоги не сканируются).
  DTO — в `contracts/dto/` (`package dto`), в сигнатурах — `dto.Type`.
- Плагин `astg` разбирает контракты в resolved-модель; генераторы читают модель,
  а не комментарии. Неверная аннотация → неверный код, поэтому модель проверяют
  до генерации.
- Инспекция модели: `tg astg json -o .tg/project.json`, смотреть точечно через `jq`
  (не вставляй весь JSON в чат).
- Глубокая справка по плагину: `tg plugin doc <имя>` (например `tg plugin doc astg`).

## Универсальный цикл (любая правка API)

1. Правь контракты (`contracts/*.go`, `contracts/dto/*.go`) — не сгенерированный код.
2. Проверь модель: `tg astg json -o .tg/project.json` и jq-проверкой убедись, что
   контракты/методы/mapping/desc разрешились как задумано.
3. Сгенерируй затронутые поверхности (таблица ниже) из корня модуля.
4. Верифицируй: `go build ./... && go test ./...`; smoke — по одному вызову на каждый
   транспорт (curl для REST, RPC-запрос для JSON-RPC).
5. Помни: регенерация **стирает** старые сгенерированные файлы в выходном каталоге
   до записи новых. Коммиться перед регенерацией; незакоммиченные правки в
   сгенерированных каталогах пропадут.

| Нужно               | Команда                                                                | Выход        |
|---------------------|------------------------------------------------------------------------|--------------|
| Новый сервис с нуля | `tg init go -m <module> [--json-rpc a,b] [--rest c,d]`                 | весь проект  |
| Fiber-транспорт     | `tg server -o transport`                                               | `transport/` |
| Go SDK              | `tg client go --out ./client`                                          | `client/`    |
| TS SDK              | `tg client ts --out web` (+ `--package-json web/package.json` при npm) | `web/`       |
| OpenAPI 3.0         | `tg swagger --out docs/openapi.yaml` (`--serve :8080` для UI)          | файл         |
| Kafka publisher     | `tg kafka pub go --out internal/publisher/kafka`                       | пакет        |
| Kafka subscriber    | `tg kafka sub go --out internal/subscriber/kafka`                      | пакет        |
| MCP-сервер          | `tg mcp -o internal/mcp`                                               | пакет        |
| Экспорт модели      | `tg astg json -o .tg/project.json`                                     | файл         |

Общие флаги генераторов: `--out` (у `tg astg json` — `-o`), `--contracts-dir`
(по умолчанию `contracts`), `--contracts=Name1,Name2` (фильтр имён; исключения
`!Name` поддерживает только swagger; include и exclude одновременно запрещены).
`--out` обязателен у server, client go/ts, kafka pub/sub и mcp и должен лежать
внутри Go-модуля (`go.mod`); у `tg swagger` вывод опционален (нет `--out` и
`--serve` → UI на `:8080`).

## Состав окружения (частичная установка)

Плагины можно устанавливать по одному — генератор может быть не установлен.
При активации скила один раз определи состав:

```bash
tg pkg list        # список установленных пакетов
# фолбэк: ls ~/.tg/scopes/*/plugins
```

Сопоставь задачи с составом — каждый reference требует свой плагин:

- `server.md` → `server`; `client-go.md` → `client-go`; `client-ts.md` → `client-ts`;
  `swagger.md` → `swagger`; `mcp.md` → `mcp-server`; `kafka.md` → `kafka-pub-go`
  и/или `kafka-sub-go`; `init.md` → `init-go`; `db-snapshots.md` → `astg-db`/`astg-hook`
  (опционально: без них недоступен только `--from-db`).
- `contracts.md`, `troubleshooting.md`, `plugin-mgmt.md` — доступны всегда (astg
  ставится зависимостью любого генератора).

Правило: генератор не установлен — его reference не читается для исполнения и его
команды не запускаются; сообщи пользователю команду доустановки и продолжай с
установленным.

## Железные правила

Нарушение любого пункта = невалидная модель, «пропавшие» методы или неверный wire:

1. Значения с пробелами, `|`, путями — **только в обратных кавычках**:
   `// @tg http-path=` + `` `/api/v1/users/:id` ``. Без кавычек значение обрывается
   на первом пробеле, хвост превращается в мусорные ключи.
2. Контракт = **экспортируемый** интерфейс с `@tg` в корне `contracts-dir`.
   Вложенные папки, embedded, неэкспортируемые интерфейсы и интерфейсы без `@tg`
   контрактами не считаются. Файлы с заголовком генерации tgp игнорируются.
3. Сигнатура метода: первый аргумент `context.Context`, последний результат `error`,
   остальные аргументы и результаты — **с именами**.
4. Семейства не смешивать на одном интерфейсе: HTTP-семейство (`http-server`/`jsonRPC-server`/`ws-server`/`sse-server` + `stream`) — один контракт;
   `@tg kafka` — отдельный контракт; `@tg mcp-server` — отдельный контракт.
5. Default mode маппинга — `body`: `http-headers=token|Authorization` без `|explicit`
   НЕ делает токен заголовком в сигнатуре клиента. Задавай mode (`explicit`/`implicit`/`body`)
   осознанно.
6. Никогда не правь сгенерированный код (`transport/`, `client/`, `web/`,
   `internal/mcp/`, kafka-пакеты): правь контракты и регенерируй.
7. Inherited-аннотации в JSON-модели не дублируются: эффективное значение — каскад
   поле/параметр → sub-аннотация метода → метод → интерфейс → пакет.

## Роутер: что читать дальше

Файлы лежат в папке этого скила (`references/…`). Загружай по необходимости:

- **references/contracts.md** — пишешь или правишь любые `@tg`-аннотации, DTO,
  сигнатуры, документацию OpenAPI. Полный каталог аннотаций с дефолтами и примерами.
- **references/init.md** — новый проект/репозиторий с нуля.
- **references/server.md** — генерация и wiring Fiber-сервера, auth, health,
  метрики, лимиты WS/SSE, graceful shutdown.
- **references/client-go.md** — Go SDK: batch, стримы, token/auth, метрики, загрузка файлов.
- **references/client-ts.md** — TS SDK: accessors RPC/REST, identity, npm-публикация.
- **references/swagger.md** — OpenAPI-артефакт, diff перед merge, вывод `required`.
- **references/kafka.md** — publisher/subscriber: формы handler, commit-политики,
  codec/acks, batch.
- **references/mcp.md** — MCP-сервер: виды методов, extensions, транспорты, MRTR.
- **references/db-snapshots.md** — pinned-модели: сохранение снимков, `--from-db`,
  группы, ref-формы, инспекция JSON.
- **references/troubleshooting.md** — что-то не так: ошибка валидации/генерации,
  «метод пропал», пустой выходной каталог, `-32602` — читай первым.
- **references/plugin-mgmt.md** — установка/обновление плагинов и скилов.

Правило: перед правкой контрактов открой `references/contracts.md`; при любой
неожиданности — `references/troubleshooting.md`.
