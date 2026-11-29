# Pinned-модели: снимки в БД контрактов (astg-hook / astg-db / astg-json)

Локальная БД контрактов живёт в `@tg/astg/db` (корень хоста tg). Схема:
`astg-hook` сохраняет снимок после разбора → `astg-db` подставляет его вместо
повторного разбора (`--from-db`) → `astg-json` экспортирует для инспекции.

## Сохранение снимка (astg-hook)

Post-плагин без своих опций: после любой генерации с локальным разбором пишет
полный снимок группы. Идентификатор записи:

| Компонент | Откуда |
|---|---|
| ключ проекта | sanitized git remote (`host.org.repo`), иначе module path (слэши → точки; односегментные — с префиксом `local.`) |
| версия | **тег → иначе ветка → иначе `default`** |
| группа | каталог контрактов запуска (`contracts`, `contracts/external`, …; `/` → `.`) |

- Ветка — **мутабельный** идентификатор: каждый успешный hook перезаписывает
  запись ветки. Для релиза — git tag.
- `--contracts` у генераторов снимок не урезает: сохраняется всегда полный проект группы.
- Hook — best-effort: сбой записи логируется на debug и **не валит** генерацию.
- Skip: нет `project` в запросе, есть `from-db`, пустой ключ.
- **Acceptance — read-back, а не exit 0:**

```bash
tg astg json --from-db <ключ>@<версия> -o .tg/saved.json && jq '.contracts | keys' .tg/saved.json
```

## Загрузка снимка (astg-db, опция `--from-db` любой команды)

```bash
tg server --from-db 'github.com.acme.api@v1.0.1' -o transport
tg client go --from-db 'github.com.acme.api:UserService,OrderService@v1.2.0' --out ./client
tg astg json --from-db myapi -o .tg/db.json
```

Ref-формы: `ключ`, `ключ@версия` (без версии — latest, **не** стабильный pin),
`ключ:C1,C2@версия` (фильтр контрактов в ref; карта типов не урезается).

Группы: `--contracts-group contracts.external` (принимается и сырой путь
`contracts/external`). Одна группа у версии выбирается автоматически; несколько
без опции → интерактив (в CI/неинтерактивной среде — **ошибка**, опция обязательна).

Слои фильтрации (не путать):

1. `--contracts-group` — какой снимок загрузить.
2. Список контрактов **в ref** — фильтрует загруженную модель.
3. `--contracts` на генераторе — только подавляет интерактивный UI, DB-модель не режет.
4. Урезание для генерации делает command-плагин на своей копии.

`all-contracts` (default false у генераторов, true у `tg astg json`) — полная
модель без интерактивного выбора контрактов. Для CI пинуй версию и группу явно.

## Инспекция модели (astg-json)

```bash
mkdir -p .tg                                   # каталог должен существовать
tg astg json -o .tg/project.json               # локальный разбор (или кэш)
tg astg json --from-db key@ver -o .tg/db.json
jq '.contracts | keys' .tg/project.json
jq '.contracts.UserService.methods[].name' .tg/project.json
```

- Пиши в файл (`-o`), не в stdout — модель большая; в чат только jq-фрагменты.
- Флаг-аннотации сериализуются как `true`.
- Наследование не мержится в каждый узел — каскад считай сам.
- Кэш ASTG актуален, пока не изменились `go.mod`/`go.sum`/релевантные `.go`
  (исключая `.tg`/`.git`/`vendor` и файлы с маркером генерации). «Модель не
  поменялась» → повтори с `no-cache` (см. references/troubleshooting.md).
- Сравнение local vs DB: два файла `-o` + diff.
