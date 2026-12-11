# OpenAPI 3.0: `tg swagger`

## Команда

```bash
tg swagger --out api-docs/openapi.yaml
tg swagger --serve :8080
tg swagger --out api-docs/openapi.json --serve :8080
tg swagger   # без флагов → UI на :8080
```

- `--out` — файл `.json`/`.yaml`/`.yml` (формат по расширению, каталог создаётся).
- Нужен хотя бы один режим: out, serve, или оба; без обоих — serve на `:8080`.
- `--contracts` поддерживает **исключения `!Name`** (у server/clients — нет):
  `tg swagger --out docs/openapi.yaml --contracts '!OrderService'`.
- Kafka в OpenAPI не попадает — намеренно.

## Что попадает в спецификацию

| Аннотация                                                  | Эффект                                                                                                                                                       |
|------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------|
| пакетные `title`/`version`/`desc`                          | `info`                                                                                                                                                       |
| `servers=``url;имя\|…``                                    | `servers[]`                                                                                                                                                  |
| `security`                                                 | `http:bearer…` → bearer-схема + глобальный `security`; `apiKey:<in>:<name>` → apiKey; `oauth2:*` → только `components.securitySchemes` (без URL в аннотации) |
| `swaggerTags` / `tagDesc.<тег>`                            | теги и описания                                                                                                                                              |
| `summary`/`desc`/`deprecated`/`requestBodyDesc`            | тексты операции                                                                                                                                              |
| `http-args/headers/cookies` при mode `explicit`/`implicit` | `parameters`; при `body` — в schema тела                                                                                                                     |
| `http-success`                                             | код успеха (дефолт 200)                                                                                                                                      |
| ws/sse                                                     | операция с `x-websocket: true` / `text/event-stream`                                                                                                         |

## Вывод `required` (если явно не задан)

| Контекст          | Обязательно, если                                              |
|-------------------|----------------------------------------------------------------|
| поле тела запроса | не указатель и нет `omitempty`                                 |
| поле тела ответа  | нет `omitempty` (указатель без omitempty всё равно required)   |
| query             | не указатель; явный `required` делает обязательным и указатель |
| header / cookie   | только явный `required`                                        |

Ошибки в `responses` — только коды/типы из модели метода; стандартные
400/401/500 не синтезируются.

## Верификация

```bash
jq -e '.openapi == "3.0.0" and (.paths | length > 0)' docs/openapi.json
jq '.paths, .components.schemas, .components.securitySchemes' docs/openapi.json
```

Для YAML — конвертация или linter по месту (jq работает только для JSON).

Diff перед merge — breaking, если: удалили path/verb; убрали параметр или
усилили required; несовместимая смена типа/enum; убрали security-схему;
переименовали `operationId`/tags. Совместимо: новые optional-поля, новые paths,
уточнение description/example.

## Gotchas

- Mode `body` → параметра в `parameters` нет, он в body schema — не «пропал».
- `openId` в `security` отклоняется; oauth2-схемы не всегда в глобальном `security`.
- Неверный `required` чаще из inference, чем из бага генератора — проверь
  указатели/`omitempty` в DTO.
- Типы с кастомным `MarshalJSON` дают opaque object.
- Пустой UI (нет summary/desc) — не баг swagger, а отсутствие аннотаций документации
  в контрактах.
- Не редактируй OpenAPI вручную как источник правды — правь контракты.
