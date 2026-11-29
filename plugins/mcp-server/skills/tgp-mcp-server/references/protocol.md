# MCP protocol surface (`2026-07-28`)

Authoritative base: [MCP 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28).
This plugin generates **server features** over Streamable HTTP and stdio.

## Transports

### Streamable HTTP

- Single endpoint (`mcp-path`, default `/mcp`)
- **POST only** (GET/DELETE → 405)
- Body: one JSON-RPC message
- Response: JSON or SSE (`Accept` prefers SSE, or method is `subscriptions/listen`)
- Required HTTP headers aligned with body:
  - `MCP-Protocol-Version`
  - `Mcp-Method` (= JSON-RPC `method`)
  - `Mcp-Name` for `tools/call`, `prompts/get`, `resources/read`
  - `Mcp-Param-*` for `@tg mcp-header` fields
- `Origin`: allowlist via `WithOriginAllowlist`; **empty allowlist denies** browser Origins
- Optional Bearer via `WithTokenValidator`

### stdio

- Newline-delimited JSON-RPC on stdin/stdout
- Requests handled concurrently so `notifications/cancelled` can land mid-flight

## Required request `_meta`

Every request `params` **must** include `_meta` with at least:

| Key | Role |
|-----|------|
| `io.modelcontextprotocol/protocolVersion` | Must be `2026-07-28` |
| `io.modelcontextprotocol/clientCapabilities` | Object (may be empty `{}`) |
| `io.modelcontextprotocol/clientInfo` | Optional `{name, version}` |
| `progressToken` | Optional; enables `notifications/progress` |

Missing/invalid meta → `-32602`. Wrong version → unsupported-version error with
`supportedVersions`.

## Methods implemented by the engine

| Method | When present |
|--------|----------------|
| `server/discover` | always |
| `tools/list`, `tools/call` | tools in catalog |
| `resources/list`, `resources/read` | resources and/or templates / resources-list |
| `resources/templates/list` | templates |
| `prompts/list`, `prompts/get` | prompts |
| `completion/complete` | at least one `mcp=complete` |
| `subscriptions/listen` | client subscribes; pairs with listChanged/resource/task updated |
| `notifications/cancelled` | cancel in-flight request by id |
| `skills/list`, `skills/get` | `mcp-ext-skills` / `mcp-skills` |
| `resources/directory/read` | `mcp-ext-skills-dir` |
| `tasks/get`, `tasks/update`, `tasks/cancel` | `mcp-ext-tasks` |

Capabilities in discover are derived from the catalog (`tools`, `resources`,
`prompts`, `completions`) and `mcp-list-changed`, plus `capabilities.extensions`
when opt-in annotations are set.

## Result shapes

Successful results use `resultType: "complete"` (plus cache fields where
applicable: `ttlMs`, `cacheScope` from contract annotations / engine defaults).

Domain incomplete work uses MRTR:

- Handler returns `ErrInputRequired(requests, state)`
- Wire `resultType: "input_required"` with elicitation/sampling/roots requests
- Client retries; handler reads `InputFromContext(ctx)` for responses + state

Progress: `Progress(ctx, progress, total, message)` → `notifications/progress`
when `progressToken` was set.

## Cache hints

List/read cacheable results carry:

- `ttlMs` — from `mcp-cache-ttl` or engine default `300000`
- `cacheScope` — `public` \| `private` (`mcp-cache-scope`)

These describe freshness/sharing, not content integrity.

## Errors (JSON-RPC)

| Code | Typical use |
|------|-------------|
| `-32601` | Unknown method / unknown tool routing as method-not-found paths |
| `-32602` | Invalid params, unknown tool/prompt/resource/skill, bad meta, bad URI |
| `-32603` | Internal handler failure |
| `-32021` | Client missing required extension capability (e.g. tasks on `resultType: task`) |
| custom unsupported-version | Protocol negotiation failure |

Tool **execution** failures often return a completed `tools/call` result with
`isError: true` rather than a JSON-RPC error — prefer that for domain errors
visible to the model.

## Official extensions (opt-in)

| Extension | Enable | Server surface |
|-----------|--------|----------------|
| Skills | `mcp-ext-skills` (+ optional `mcp-skills`, `mcp-ext-skills-dir`) | `skills/*`, resources, optional directory read |
| Tasks | `mcp-ext-tasks` | `tasks/*`, `resultType: task` from tools/call via `StartTask` |
| MCP Apps (UI) | `mcp-ext-ui` / `mcp-ui` | tool `_meta.ui` + `ui://` HTML resources |
| OAuth CC | `mcp-ext-oauth-cc` | discover advertise + Bearer validate |
| Enterprise auth | `mcp-ext-enterprise-auth` | discover advertise + Bearer validate |

PRM: `mcp-resource-metadata` or `WithProtectedResource` →
`/.well-known/oauth-protected-resource` (and path-scoped).

## Explicitly out of scope

Not generated / not claimed by this plugin:

- OAuth **authorization server** (token endpoint, DCR, login UI)
- Deprecated logging / `notifications/message`
- Client-only features as server duties (hosts still may receive elicitation /
  sampling / roots via MRTR when the client advertised capabilities)
- Host↔iframe `ui/*` messages (MCP Apps bridge is host-side)

## Identity rules for agents designing servers

1. Tools are model-controlled actions — keep names stable and descriptions actionable.
2. Resources are application-controlled context — use clear URI schemes.
3. Prompts are user-controlled templates — do not replace tools with prompts.
4. Prefer one MCP contract per logical server; multiple contracts merge into one
   `Server` when passed to `New` together (shared path/title come from generation
   inputs — keep them consistent).
