# TypeScript SDK: `tg client ts`

## Команда

```bash
tg client ts --out web
tg client ts --out web --package-json web/package.json --contracts=UserService
tg client ts --out web --no-doc --no-client-id
```

- Только `--out` (не `-o`); пути `--out`/`--package-json` — от **корня проекта**
  (каталог запуска `tg`).
- `--package-json` требует пакетной аннотации `@tg npmName` — иначе ошибка.
- `--no-client-id` — без `identity.ts` и `X-Client-Id`.
- `go generate`: директива стартует из каталога пакета — используй
  `//go:generate sh -c "cd .. && tg client ts --out web"` или клади директиву
  в `.go` в корне модуля.

## Инвентарь

`client.ts` (`newClient`, accessors, `batch`), `options.ts`, `headers.ts`,
`error.ts` (`ErrorDecoder`/`HTTPErrorDecoder`), `identity.ts` (если не
`--no-client-id`), `form.ts` (CSV/form), `batch.ts`+`jsonrpc/` (при JSON-RPC),
`{service}.ts`/`{service}-http.ts`/`{service}-exchange.ts`, `tsconfig.json`,
`version.ts`, `readme.md`.

## Использование

```typescript
import { newClient } from './client';

const client = newClient('https://api.example.com', {
  clientName: 'web-checkout',
  headers: async () => ({ Authorization: `Bearer ${await getToken()}` }),
});

const user = await client.userService().getUser('123');          // JSON-RPC
const created = await client.userServiceHTTP().createUser({...}); // REST
```

- RPC → `userService()`, REST → `userServiceHTTP()` — не перепутай accessors;
  при одном транспорте в контракте другой accessor отсутствует.

Опции: `url`, `headers` (объект или sync/async функция), `clientName`,
`idGeneratorFn`, `errorDecoder` (RPC-ошибки), `httpErrorDecoder` (REST-ошибки).
Кастомные decoder'ы — штатный механизм, не обходные пути; держи их в handwritten
коде вне регенерируемого каталога.

## Batch

```typescript
await client.batch([
  { rpcRequest: userService.reqGetUser('1'),
    retHandler: (error, response) => { /* … */ } },
]);
```

## Стримы

Последние аргументы stream-методов: `signal?: AbortSignal`, `onReady?: () => void`.
SSE: `signal` → `fetch` + `reader.cancel`, `onReady` после успешного response.
WS: abort → `socket.close`, `onReady` после `open`. В браузере custom upgrade
headers недоступны — клиент дублирует значения в **query**, сервер читает query
как fallback.

## Blob / FormData / CSV

Один binary body/result → `Blob`; несколько/multipart → `FormData`; слайсы в
header/query/form — CSV через `form.ts`.

## NPM

```go
// @tg npmName=@your-org/api-client
// @tg version=v1.0.0
// @tg license=MIT
```

```bash
tg client ts --out web --package-json web/package.json
cd web && npm install && npm run build && npm publish
```

Регенерация затирает `package.json`/`tsconfig` — не хранить в них ручные правки.
Identity по умолчанию: Node → hostname-based, браузер → agent + hash User-Agent
(уходит в `X-Client-Id`, согласуй с server metrics `MaxClientIDs`).

## Верификация

1. `npx tsc -p web/tsconfig.json` (или `npm run build`).
2. Smoke: один RPC, один REST, при наличии — стрим с `AbortSignal`.
3. При npm — проверить `package.json` exports.

## Gotchas

- Полифиллы `fetch`/`crypto.randomUUID`/`Blob` зависят от runtime.
- В Go-контракте `context.Context` и `error` обязательны; в TS контекст не
  передаётся, ошибки — исключения (throw).
- Не патчи сгенерированный TS — правь контракты и регенерируй.
