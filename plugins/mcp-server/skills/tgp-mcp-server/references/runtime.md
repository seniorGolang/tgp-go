# Generated MCP runtime surface

Package name = basename of `--out` (example: `internal/mcp` → `package mcp`).
Runtime types and helpers are emitted into that package (engine, content, MRTR,
HTTP/stdio).

## Construct and serve

```go
srv := mcp.New(
	mcp.WeatherMCP(impl),
	mcp.WithOriginAllowlist("https://app.example"),
	mcp.WithTokenValidator(validator),
	mcp.WithRequestStateKey(key),
	mcp.WithListPageSize(50),
)

_ = http.ListenAndServe(":8080", srv.Handler())
_ = srv.ServeStdio(ctx)
```

| API | Role |
|-----|------|
| `New(options ...Option) *Server` | Build engine + catalog + dispatch |
| `ContractName(impl) Option` | Register handwritten implementation |
| `Handler() http.Handler` | Streamable HTTP (if HTTP enabled) |
| `ServeStdio(ctx) error` | stdio transport (if stdio enabled) |
| `Engine() *Engine` | Escape hatch for advanced wiring |
| `NotifyToolsChanged()` | `notifications/tools/list_changed` |
| `NotifyPromptsChanged()` | `notifications/prompts/list_changed` |
| `NotifyResourcesChanged()` | `notifications/resources/list_changed` |
| `NotifyResourceUpdated(uri)` | `notifications/resources/updated` |

Service interfaces are **private** in the generated package (`weatherMCP`, …).
`WeatherMCP(impl)` accepts that local interface — generated code does **not**
import `contracts`, so contracts may safely import mcp wire types
(`CompletionRef`, `CallToolResult`, …) without an import cycle.

`tokenValidator` is the same pattern:

```go
type tokenValidator interface {
	Validate(token string) (err error)
}
```

Pass any type with that method to `WithTokenValidator`.

## Options

| Option | Effect |
|--------|--------|
| `WithOriginAllowlist(origins...)` | Allowed `Origin` values; empty map denies browser Origins |
| `WithTokenValidator(v)` | Bearer token check on HTTP |
| `WithRequestStateKey(key)` | HMAC key for `SealState` / `OpenState` |
| `WithListPageSize(n)` | Paginate tools/prompts/templates/static resources lists (`0` = no split) |
| `WithTaskStore(store)` | Custom durable store for Tasks (`nil` → memory in `EnableTasks`) |
| `WithProtectedResource(meta)` | RFC 9728 PRM for well-known + `WWW-Authenticate` |

## Extensions runtime

| API | Role |
|-----|------|
| `EnableSkills(catalog, directoryRead)` | Skills methods + resource/directory wrap (called from generated `New`) |
| `NewSkillCatalog` / `(*SkillCatalog).Add` | Static skill files + digests (also via generated `buildSkillCatalog`) |
| `EnableTasks(store)` | `tasks/get|update|cancel` + notifications |
| `StartTask(ctx, task)` / `NewWorkingTask` | Create durable task for `tools/call` |
| `TaskResultFromTask` | Pack existing task as `resultType: task` |
| `EnableUI()` | Advertise Apps extension |
| `ToolUIMeta` / `ResourceUIMeta` | `_meta.ui` helpers |
| `EnableOAuthClientCredentials` / `EnableEnterpriseAuth` | Auth advertise |
| `SetProtectedResource` | PRM document |

Static skills: paths in `mcp-skills` are resolved against `contractsDir` at
**generate** time; bytes are embedded into the generated package.

Task tool handler (client must declare the extension):

```go
task, err := mcp.NewWorkingTask(nil, 1000)
if err != nil {
	return result, err
}
return engine.StartTask(ctx, task)
```

Keep a reference to `*Engine` (from `srv.Engine()`) inside the handwritten
service that returns tasks.
## Content helpers

| Helper | Use |
|--------|-----|
| `TextContent`, `ImageContent`, `AudioContent`, `ResourceLinkContent` | Tool content blocks |
| `ToolResultFromValue` / `ToolResultFromAny` / `ToolResultFromContents` | Build `CallToolResult` |
| `ToolResultFromError` | `isError` text result |
| `ResourceContentsText` / `ResourceContentsBlob` | Resource read payloads |
| `PromptMessagesFromValue` | Normalize prompt handler output |

Tool return modes (`mcp-content`):

- `both` — `structuredContent` + JSON text block
- `structured` — structured only
- `text` — JSON text block only

Returning `[]Content` or `CallToolResult` bypasses schema packing when you need
rich media.

Resource handler returning `[]byte` → wire `blob` (base64). Other values → JSON
text.

## MRTR

```go
state, err := mcp.SealState(key, domainState, time.Hour)
if err != nil {
	return mcp.CallToolResult{}, err
}
return mcp.CallToolResult{}, mcp.ErrInputRequired(map[string]any{
	"elicitation": map[string]any{ /* per client capability */ },
}, state)
```

On retry:

```go
if bundle, ok := mcp.InputFromContext(ctx); ok {
	// bundle.Responses, bundle.State
}
```

`AsInputRequired(err)` distinguishes MRTR from hard failures. Dispatch maps
`InputRequired` to `resultType: input_required` automatically for tools,
resources, and prompts.

## Progress and cancel

```go
_ = mcp.Progress(ctx, 0.5, 1.0, "halfway")
```

No-op without `progressToken`. Cancellation arrives as context cancel after
`notifications/cancelled` for the request id.

## Completion routing

Contract signature uses typed wire objects from the generated package:

`CompleteBrief(ctx, ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext) (Completion, error)`.

Engine resolves `ref` once via `ResolveCompletionRefKey` and passes `refKey` into
dispatch. Supported:

- `ref/prompt` → `.name`
- `ref/resource` → `.uri`

Contract `mcp-ref` must equal that resolved key.

`ToolResultFromValue` is used for scalars/DTOs; `ToolResultFromAny` only when the
result type is `Content` / `[]Content` / `CallToolResult`. Duck-typed JSON arrays
are treated as content blocks only if every element has `type` in the MCP
whitelist (`text` \| `image` \| `audio` \| `resource_link` \| `resource`) — a
domain field like channel `type:"O"` must not become a content block.

## Headers

| Header | Meaning |
|--------|---------|
| `MCP-Protocol-Version` | Protocol version |
| `Mcp-Method` | Must equal JSON-RPC method |
| `Mcp-Name` | Tool/prompt name or resource URI |
| `Mcp-Param-*` | Values for `@tg mcp-header` fields |

Non-ASCII / special values may use `=?base64?…?=`. Mismatch → protocol error.

## Subscriptions

Clients call `subscriptions/listen` (SSE on HTTP). Server push APIs above
publish list/resource notifications. Advertise `listChanged` with
`@tg mcp-list-changed` when you will call Notify*. Task status changes from
`StartTask` / `tasks/update` / `tasks/cancel` emit task notifications via the
hub automatically.

## Ownership

- Generated package: protocol glue only
- Handwritten `impl`: business logic, auth decisions inside validators, MRTR
  policies, URI authority
- Do not fork generated dispatch — change contracts and regenerate
