# Kafka: `tg kafka pub go` и `tg kafka sub go`

Контракт — **отдельный** интерфейс с `@tg kafka` (без http/jsonrpc/ws/sse/stream).
Аннотации методов: `kafka-topic` (обязателен, уникален в проекте), `kafka-key`,
`kafka-headers=<arg>|<header>,…`, `kafka-message`, `kafka-codec`, `kafka-acks`.
Методы: `ctx` первым, единственный результат `error`, message не pointer.

## Publisher

```bash
tg kafka pub go --out internal/publisher/kafka
tg kafka pub go --out internal/publisher/kafka --contracts OrderEvents
```

Контракт:

```go
// @tg kafka
// @tg kafka-acks=allISRAcks
// @tg metrics
type OrderEvents interface {
	// @tg kafka-topic=orders.created
	// @tg kafka-key=orderID
	// @tg kafka-message=event
	// @tg kafka-codec=json
	OrderCreated(ctx context.Context, orderID string, event OrderCreated) (err error)
}
```

Runtime:

```go
publisher, err := kafka.New(log,
	kafka.Brokers("127.0.0.1:9092"), // обязателен
	kafka.TLS(&tls.Config{MinVersion: tls.VersionTLS12}),
	kafka.Auth(user, password),
	kafka.SASL("SCRAM-SHA-256"), // только вместе с Auth
	kafka.ShutdownTimeout(30*time.Second),
)
if err != nil {
	return err
}
defer publisher.Close()

return publisher.OrderEvents().OrderCreated(ctx, orderID, event)
```

- Batch: message `[]T` / `...T` — batch publish; пустой batch — no-op (норма);
  `[]byte` — одно сообщение, не batch.
- Codec cascade: method → iface → `json`. Кастомный codec — `kafka.Codec("name", c)`
  до `New`.

## Subscriber

```bash
tg kafka sub go --out internal/subscriber/kafka --contracts OrderEvents
```

Runtime:

```go
subscriber, err := kafka.New(log,
	kafka.Brokers("127.0.0.1:9092"), // обязателен
	kafka.Group("orders-worker"),    // обязателен
	kafka.OrderEventsMeta(handler),  // ровно одна форма на контракт
	kafka.ResetOffset(kafka.AtStart), // при отсутствии committed offset
	kafka.CommitAfterBatch(),         // default, at-least-once
	kafka.ShutdownTimeout(30*time.Second),
)
if err != nil {
	return err
}
defer subscriber.Close()

return subscriber.Run(ctx)
```

**Четыре формы handler (ровно одна на контракт; ноль/nil/две — ошибка):**

| Форма             | Вход                                                                                         |
|-------------------|----------------------------------------------------------------------------------------------|
| `{Contract}`      | одно событие `T`                                                                             |
| `{Contract}Meta`  | `T` + `Meta` (key, headers, topic, partition, offset, timestamp) — **рекомендуемый default** |
| `{Contract}Slice` | `[]T`                                                                                        |
| `{Contract}Batch` | `Batch[T]` (value + Meta на запись)                                                          |

Commit-политики: `CommitAfterBatch` (default, at-least-once, commit после
успешного handler) и `CommitAuto` (at-most-once, offset может уйти до успеха) —
вместе запрещены. Ошибка decode/handler/commit завершает `Run`; отмена ctx
останавливает poll; повторный `Run` запрещён. `ShutdownTimeout` — сколько `Close`
ждёт `Run`.

`kafka-acks` на subscriber не «пишет ack» по проводу — контракт общий с publisher,
не удивляйся флагу в модели.

## Общие правила

- Только `--out` (не `-o`), фильтр `--contracts`.
- `--out` внутри модуля (`go.mod` обязателен), имя пакета = basename каталога.
- Publisher и subscriber — **разные** пакеты.
- Топики глобально уникальны в проекте.
- `Auth` + `SASL` только вместе; `TLS` независимо.
- Идемпотентность/DLQ — в приложении, не в сгенерированном коде.
- Имена ожидаемых артефактов: конструктор `New`, options, методы контрактов (`OrderEvents()`), `Close` (pub) / `Run`+`Close` (sub).

## Верификация

1. `go build ./... && go test ./...`.
2. Smoke (при доступном брокере): publish одного события; consumer group читает.
3. Смена codec/acks → перегенерация + проверка wire.
