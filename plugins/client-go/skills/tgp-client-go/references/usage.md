# Go client usage

## Contents

- Runtime options
- RPC batch
- Mapping modes
- Errors
- Streams
- Files
- Metrics

## Runtime options

| Option | Role |
|--------|------|
| `Name` | identity / `X-Client-Id` and metric labels |
| `Headers` | copy selected values from `context.Value` by the same string keys |
| `ConfigTLS` / `ClientHTTP` / `Transport` | networking |
| `BeforeRequest` / `AfterRequest` | hooks |
| `DecodeError` / `DecodeHTTPError` | RPC vs REST errors |
| `LogRequest` / `LogOnError` / `ToCurl` | logging (Authorization redacted) |
| `WithMetrics` / `LatencyBuckets` | Prometheus (client-owned registry) |
| `Auth` / `TokenSource` | see [auth.md](auth.md) |

Options are order-independent: TLS, token source and resource transport are composed once in `New` (base TLS → `oauth2.Transport` → `token.Resource`). Options are valid only as `New` arguments; applying an `Option` to an already built client is not supported.

Do not enable full request logging around secrets without reviewing `log-skip`.

## RPC batch

Build requests with generated `Req<Method>` functions, attach callbacks where results are needed, then call `Client.Batch`. Batch support exists only when the selected model contains JSON-RPC contracts.

## Mapping modes

- `explicit`: remains an explicit client argument and is sent through the mapped HTTP element
- `implicit`: may be removed from the method signature; provide it through shared headers/context
- `body`: remains in request/response JSON rather than becoming a distinct parameter

When generated signatures surprise you, inspect method annotations and their inheritance with `tgp-astg-json`.

## Errors

Use separate decoders:

- `DecodeError` for JSON-RPC error objects
- `DecodeHTTPError` for non-successful REST responses

Keep domain error decoding in handwritten consumer code; regeneration must not erase it.

## Streams

- Server stream: receive from the returned channel until close or context cancellation
- Client stream: send values through the generated input channel and obtain the final result
- Bidirectional stream: coordinate both channel directions and cancellation
- If both WS and SSE are generated, use the `SSE`-suffixed method to force SSE
- SSE methods also return a `status <-chan string` carrying SSE comments from the
  server (`connected`, `heartbeat`) — drain it together with the data channel to keep
  the stream flowing and to observe connection liveness

Connection-scoped WS headers are established during dial. SSE metadata belongs to its HTTP request.

## Files

- Close every returned `io.ReadCloser`
- Treat multiple stream parts as ordered multipart data
- Do not read the next multipart stream before consuming the current one to EOF
- Propagate context cancellation during long upload/download operations

## Metrics

`WithMetrics` uses a client-owned Prometheus registry. Expose `GetMetricsRegistry()` explicitly or combine it with other gatherers; do not assume registration in the global registry. Pass `LatencyBuckets` only before `WithMetrics`, strictly increasing and `> 0`.
