# Новый сервис с нуля: `tg init go`

Одноразовый bootstrap нового Go-модуля. **Не** ежедневный генератор и не способ
«добавить контракт» в живой сервис — для этого правь контракты и регенерируй (см. SKILL.md, универсальный цикл).

## Команда

```bash
tg init go --module myapp
tg init go -m some -o my-service --json-rpc some --rest example
```

| Флаг             | Значение                                                                            |
|------------------|-------------------------------------------------------------------------------------|
| `-m/--module`    | обязателен; путь/имя Go-модуля — выбери финальный сразу (смена дорогая по импортам) |
| `-o/--out`       | каталог относительно cwd (дефолт — текущий)                                         |
| `--json-rpc a,b` | имена JSON-RPC интерфейсов через запятую                                            |
| `--rest c,d`     | имена REST интерфейсов (даёт CRUD-контракты + `contracts/dto/`)                     |
| ни одного        | один JSON-RPC контракт `Some`                                                       |

После записи шаблонов сам выполняет `go generate ./...` (transport + OpenAPI) и
`go mod tidy` — для этого нужны установленные tgp-плагины.

## Структура и владение

| Путь                                                    | Владение                                                         |
|---------------------------------------------------------|------------------------------------------------------------------|
| `contracts/`, `contracts/tg.go`                         | редактируешь (API); `tg.go` — метаданные + `go:generate` цепочка |
| `contracts/dto/`                                        | редактируешь (появляется при REST scaffold)                      |
| `internal/services/`                                    | редактируешь (заглушки NotImplemented — на замену)               |
| `internal/transport/`, `api/swagger.json`               | только регенерация                                               |
| `internal/config/`, `cmd/<module>/main.go`, `pkg/errs/` | runtime config, точка входа, ошибки                              |
| `go.mod`, `.golangci.yml`, `.gitignore`                 | проект                                                           |

В `cmd` уже есть: `signal.NotifyContext`, `transport.ServeHealth`,
`srv.ShutdownWithTimeout(cfg.ShutdownTimeout)` (`SHUTDOWN_TIMEOUT`, дефолт 10s).

## После init

1. Реализуй методы в `internal/services/`.
2. Развивай API через правку контрактов → `go generate ./...`.
3. Клиенты и Kafka добавляются отдельными генераторами (`tg client go/ts`,
   `tg kafka pub/sub go`) — init их не создаёт.

## Gotchas

- Каталог `--out` должен не существовать или не содержать `.go`-файлов; ошибка
  может быть `directory is not empty` даже для не-Go файлов.
- Bootstrap once: повторный запуск по живому сервису не выполняй.
