---
name: tgp-mcp-server
description: >-
  Generates a Go MCP server (stdio + Streamable HTTP, protocol 2026-07-28) from
  @tg mcp-server contracts: tools, resources, templates, prompts, completion,
  MRTR, subscriptions, and opt-in extensions (skills, tasks, UI, auth advertise).
  Use when creating or regenerating MCP transport, writing MCP contracts/annotations,
  wiring Handler/ServeStdio, or diagnosing validate and generation errors.
  Do not use for Fiber HTTP/JSON-RPC or Kafka.
license: Apache-2.0
metadata:
  protocol: "2026-07-28"
  plugin: mcp-server
  extension-format: agentskills.io
---

# tgp-mcp-server

Skill format follows [Agent Skills](https://agentskills.io/specification)
(transport binding: [MCP Skills extension](https://github.com/modelcontextprotocol/ext-skills)).
Generated servers target MCP base protocol **2026-07-28**.

## Goal

Ship a correct MCP server from tgp contracts: edit `@tg mcp-server` interfaces,
generate into a Go package, implement handlers outside `--out`, wire
`New` + options. Never hand-edit generated files.

## Workflow

Copy and track:

```
- [ ] 1. Contracts: @tg mcp-server (+ methods with @tg mcp=…)
- [ ] 2. Inspect model: tg astg json -o .tg/project.json
- [ ] 3. Generate: tg mcp -o internal/mcp
- [ ] 4. Implement contract interfaces outside --out
- [ ] 5. Wire New(…Contract(impl), options…) and run HTTP and/or stdio
- [ ] 6. Compile + smoke server/discover and one tool/resource/prompt path
```

### Generate

```bash
tg mcp -o internal/mcp
# optional: --contracts-dir=contracts --contracts=WeatherMCP
# pinned model (astg-db): --from-db name@version
```

Depends on `astg`. `--out` basename becomes the package name and must sit inside
a Go module.

### Contract layout

Same as `tgp-contracts`:

- `contracts/*.go` — flat `@tg` interfaces only
- `contracts/dto/*.go` — DTO types (`package dto`)
- MCP contracts **must not** mix `http-server` / `jsonRPC-server` / `ws-server` /
  `sse-server` / `stream` / `kafka`

Minimal sketch:

```go
// @tg mcp-server
// @tg title=`Weather`
// @tg version=`1.0.0`
// @tg mcp-instructions=`file:docs/mcp-instructions.md`
type WeatherMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=echo
	// @tg desc=`Echo text; Region arrives as Mcp-Param-Region`
	Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error)
}
```

`mcp-instructions` accepts inline text or ASTG `file:path` /
`file:path#Section` (project root) — same as `desc` in other plugins. Short
lines stay inline; long discover guidance belongs in markdown.

Full annotation catalog: [references/annotations.md](references/annotations.md).  
End-to-end contracts by kind: [references/examples.md](references/examples.md).

## Choose method kind

| Need | Annotation | Required extras | Wire methods |
|------|------------|-----------------|--------------|
| Model-callable action | `mcp=tool` | optional `mcp-name` | `tools/list`, `tools/call` |
| Fixed document/blob | `mcp=resource` | `mcp-uri` | `resources/list`, `resources/read` |
| URI with `{vars}` | `mcp=template` | `mcp-uri` template | `resources/templates/list`, `resources/read` |
| User-invoked messages | `mcp=prompt` | optional `mcp-name` | `prompts/list`, `prompts/get` |
| Arg autocomplete | `mcp=complete` | `mcp-ref` = prompt name or resource URI | `completion/complete` |
| Dynamic resources | `mcp=resources-list` | at most one per project | dynamic `resources/list` |
| Agent Skills (static) | `mcp-ext-skills` + `mcp-skills=`dirs`` | dirs under `contractsDir` with `SKILL.md` | `skills/list`, `skills/get`, `resources/read` |
| Agent Skills (dynamic) | `mcp=skills-list` + `mcp=skill-get` | `mcp-ext-skills`; get or `mcp-skills` required | same + handwritten catalog |
| Skill directories | `mcp-ext-skills-dir` | requires skills extension | `resources/directory/read` (+ optional `mcp=directory`) |
| Long-running tools | `mcp-ext-tasks` + `mcp-task` on tool | return `CallToolResult` via `StartTask` | `tasks/get\|update\|cancel` |
| Interactive UI | `mcp-ui` on tool + `ui://` resource | `mcp-ext-ui` auto if any `mcp-ui` | Apps `_meta.ui` |
| Auth advertise | `mcp-ext-oauth-cc` / `mcp-ext-enterprise-auth` | + `WithTokenValidator`; optional PRM | discover extensions + well-known |

Decision rules:

1. Side effect or computation → **tool**. Prefer structured DTO in/out.
2. Read-only addressable content → **resource** (static URI) or **template**.
3. Prompt template for the host UI → **prompt** (not a tool).
4. Suggest argument values → **complete** with `mcp-ref` matching the target
   prompt `mcp-name` or resource/template URI.
5. Resource set changes at runtime → one **resources-list** method.
6. Ship Agent Skills over MCP → **`mcp-ext-skills`**; prefer static
   **`mcp-skills=`path``** (embed + sha256). Dynamic only when content is not fixed.
7. Long-running work → **`mcp-ext-tasks`** + **`mcp-task`**; tool returns
   `resultType: task` through `Engine.StartTask` (client must advertise the extension).
8. Tool-linked HTML app → **`mcp-ui=`ui://…``** matching a `mcp=resource` URI
   with mime `text/html;profile=mcp-app`.

Protocol surface, `_meta`, capabilities, errors, out-of-scope:
[references/protocol.md](references/protocol.md).

## Wire implementation

```go
srv := mcp.New(
	mcp.WeatherMCP(impl),
	mcp.WithOriginAllowlist("https://app.example"), // HTTP: empty allowlist denies browser Origins
	mcp.WithTokenValidator(validator),              // optional Bearer
	mcp.WithRequestStateKey(hmacKey),               // MRTR requestState
	mcp.WithListPageSize(50),                       // optional list pagination
)

_ = http.ListenAndServe(":8080", srv.Handler()) // if mcp-http (default)
_ = srv.ServeStdio(ctx)                         // if mcp-stdio (default)
```

Both transports are on unless the contract sets only `mcp-http` or only
`mcp-stdio`.

Runtime helpers (`ErrInputRequired`, `Progress`, content builders, notify):
[references/runtime.md](references/runtime.md).

## Design rules (quality)

- **Descriptions are product surface.** `desc` / `summary` / `mcp-instructions`
  become discover text and list metadata — write for agents, not for yourself.
  Long `mcp-instructions` → `` file:docs/….md `` (or `#Section`); do not paste
  multi-paragraph prose into the contract comment.
- **Stable wire names.** Set `mcp-name` / `mcp-uri` explicitly; defaults are
  LowerCamel(method) and must stay unique across the project.
- **Headers for transport context.** Mark header-bound fields with
  `@tg mcp-header=Name` (→ `Mcp-Param-Name`); only `string|bool|integer`.
- **Tool results.** Default `mcp-content=both` (structured + text). Use
  `structured` or `text` when the client contract demands one shape. Return
  `[]Content` / `CallToolResult` when you need images, audio, or resource links.
- **Resources.** `[]byte` → blob; other values → JSON text
  (`mcp-mime` default `application/json`).
- **Prompts.** Return values normalized to `PromptMessage[]` (strings, role
  structs, or already-shaped messages).
- **MRTR.** Return `ErrInputRequired(requests, state)` for
  `resultType: input_required`; on retry read `InputFromContext(ctx)`. Seal
  opaque state with `SealState` when using `WithRequestStateKey`.
- **List changes.** `@tg mcp-list-changed` + `NotifyToolsChanged` /
  `NotifyResourcesChanged` / `NotifyPromptsChanged` / `NotifyResourceUpdated`.
- **Skills extension (SEP-2640).** Prefer `@tg mcp-ext-skills` +
  `@tg mcp-skills=`dir`` — generator reads dirs relative to `contractsDir`,
  requires `SKILL.md` frontmatter `name`+`description` with `name` == directory
  basename, embeds bytes, digests, wires `skills/list|get` + `resources/read`.
  Optional `@tg mcp-ext-skills-dir` → `directoryRead` /
  `resources/directory/read`. Dynamic: `mcp=skills-list` / `mcp=skill-get`
  (and `mcp=directory` when dir listing is dynamic). Do not confuse the IDE
  skill `tgp-mcp-server` with skills **served by** the generated MCP server.
- **Tasks.** `@tg mcp-ext-tasks` + `@tg mcp-task` on the tool. Return
  `CallToolResult` from `engine.StartTask` / `NewWorkingTask`. Without client
  extension → `-32021`. Optional `WithTaskStore` for durable storage.
- **UI (MCP Apps).** `mcp-ui` must equal a `mcp=resource` `ui://` URI.
- **Auth.** Advertise + `WithTokenValidator` + optional
  `mcp-resource-metadata` / `WithProtectedResource` (PRM well-known).
  Do not generate an authorization server.

## Verify

```bash
tg astg json -o .tg/project.json
jq '.contracts[] | select(.annotations["mcp-server"] != null)' .tg/project.json
go test ./...
```

- [ ] Contract option exists (`mcp.WeatherMCP`)
- [ ] `server/discover` returns `2026-07-28`, expected capabilities/extensions, instructions
      (`tg astg json` shows resolved `mcp-instructions` when using `file:`)
- [ ] Each tool/prompt/resource/template name or URI matches annotations
- [ ] If skills: `skills/list` entries + `resources/read` of `SKILL.md` match digests
- [ ] If tasks: `tools/call` → `resultType: task`, then `tasks/get` works
- [ ] If UI: tool `_meta.ui.resourceUri` reads the HTML resource
- [ ] HTTP: `Mcp-Method` (+ `Mcp-Name` when required) match body; Origin allowlist works
- [ ] stdio: newline JSON-RPC; cancel via `notifications/cancelled` works under load
- [ ] MRTR / progress paths exercised if used

## Diagnose

| Symptom | Likely cause |
|---------|----------------|
| validate: cannot combine with http/kafka/stream | Wrong family on the same interface |
| validate: invalid mcp-name / duplicate URI | Wire identity collision or bad characters |
| validate: mcp-ref required / unknown kind | Missing `@tg mcp=` or `mcp-ref` on complete |
| validate: mcp-ext-skills-dir requires… | Set `mcp-ext-skills` or `mcp-skills` |
| validate: mcp-ui must match resource | Missing `mcp=resource` with same `ui://` URI |
| validate: mcp-task requires mcp-ext-tasks | Task flag without contract extension |
| generate panic / skill load error | Bad `SKILL.md` frontmatter or name≠dirname |
| Method not found at runtime | Stale generate, or kind/extension not enabled |
| `-32021` on task tool | Client omitted `io.modelcontextprotocol/tasks` |
| `params._meta` / unsupported version | Client omitted required meta or wrong protocol |
| Origin / 401 on HTTP | Empty allowlist or failing `WithTokenValidator` |
| input_required loop | Handler ignores `InputFromContext` or bad `requestState` |
| Empty resources/list | No static resources and no `resources-list` impl registered |

## Never

- Hand-edit files under `--out`
- Put business implementations inside the generated package
- Mix MCP with HTTP-family / kafka / `stream` on one contract
- Patch dispatch instead of fixing contracts and regenerating
- Expect a full OAuth authorization server or deprecated logging from this plugin
- Serve skills only as ad-hoc `mcp=resource` when you need SEP-2640 discovery —
  use `mcp-ext-skills` / `mcp-skills` instead
- Invent generator flags — `tg plugin doc mcp-server` is authoritative

## Dig deeper

| File | When to read |
|------|----------------|
| [references/annotations.md](references/annotations.md) | Every annotation and signature constraint |
| [references/protocol.md](references/protocol.md) | MCP 2026-07-28 methods, meta, errors, scope |
| [references/runtime.md](references/runtime.md) | Generated API, options, MRTR, headers, notify |
| [references/examples.md](references/examples.md) | Full multi-kind contract + wiring |

Also: `tg plugin doc mcp-server` · skills `tgp-contracts`, `tgp-astg-json`,
`tgp-astg-db`, `tgp-pipeline`.
