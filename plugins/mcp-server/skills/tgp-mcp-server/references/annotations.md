# MCP annotations (`2026-07-28`)

Values with spaces or special characters use backticks:
`` // @tg mcp-uri=`weather://{city}/current` ``

## Interface

| Tag | Required | Effect |
|-----|----------|--------|
| `mcp-server` | yes | MCP contract family; enables generation |
| `title` | recommended | `serverInfo.name` (fallback: contract name) |
| `version` | recommended | `serverInfo.version` |
| `mcp-instructions` | no | `server/discover.instructions` (fallback: `desc`); inline or `file:` / `file:#Section` |
| `desc` | no | Fallback instructions / docs; same `file:` form as other annotations |
| `mcp-path` | no | Streamable HTTP path (default `/mcp`) |
| `mcp-http` | no | Enable HTTP only when used alone or with `mcp-stdio` |
| `mcp-stdio` | no | Enable stdio only when used alone or with `mcp-http` |
| `mcp-cache-ttl` | no | `ttlMs` for cacheable list/read results (`>= 0`) |
| `mcp-cache-scope` | no | `public` (default) or `private` |
| `mcp-list-changed` | no | Advertise `listChanged` + enable subscribe notify path |
| `mcp-ext-skills` | no | `io.modelcontextprotocol/skills` (`skills/list`, `skills/get`) |
| `mcp-ext-skills-dir` | no | `directoryRead: true` → `resources/directory/read` |
| `mcp-skills=`path,…`` | no | Static skill dirs (relative to `contractsDir`); embed + digests |
| `mcp-ext-tasks` | no | `io.modelcontextprotocol/tasks` |
| `mcp-ext-ui` | no | `io.modelcontextprotocol/ui` (also auto if any `mcp-ui`) |
| `mcp-ext-oauth-cc` | no | Advertise `oauth-client-credentials` |
| `mcp-ext-enterprise-auth` | no | Advertise `enterprise-managed-authorization` |
| `mcp-resource-metadata` | no | PRM URL or JSON for `/.well-known/oauth-protected-resource` |

Transport default: **both** HTTP and stdio when neither `mcp-http` nor
`mcp-stdio` is set. Setting only one narrows to that transport.

Forbidden on the same contract: `http-server`, `jsonRPC-server`, `ws-server`,
`sse-server`, `stream`, `kafka`. At least one method required.

## Method

| Tag | Applies to | Effect |
|-----|------------|--------|
| `mcp=tool\|resource\|template\|prompt\|complete\|resources-list\|skills-list\|skill-get\|directory` | all | Role (required) |
| `mcp-name` | tool, prompt | Wire name; default `LowerCamel(MethodName)`; pattern `[A-Za-z0-9._-]{1,128}` |
| `mcp-uri` | resource, template | Static URI or URI template with `{var}` segments |
| `mcp-mime` | resource, template | Content MIME (default `application/json`; `ui://` → `text/html;profile=mcp-app`) |
| `mcp-title` | list items | Display title (fallback: `summary`) |
| `mcp-content` | tool | `both` (default) \| `structured` \| `text` |
| `mcp-annotations` | tool | Tool annotations map string (hint metadata for clients) |
| `mcp-icons` | tool | JSON array for `tools/list` `icons` |
| `mcp-ref` | complete | Prompt `mcp-name` **or** resource/template URI used as completion target |
| `mcp-ui` | tool | `_meta.ui.resourceUri` (`ui://…`); must match a `mcp=resource` URI |
| `mcp-ui-visibility` | tool | comma list `model,app` → `_meta.ui.visibility` |
| `mcp-task` | tool | tool may return `resultType: task` (requires `mcp-ext-tasks`) |
| `desc` / `summary` | any | List/get descriptions |

Project-wide uniqueness:

- tool `mcp-name`
- prompt `mcp-name`
- resource URI
- template URI
- at most one `resources-list` / `skills-list` / `skill-get` / `directory`

## Field / argument

| Tag | Effect |
|-----|--------|
| `mcp-header` | Bind value to HTTP `Mcp-Param-<name>`; only `string`, `bool`, integer types; unique per method (case-insensitive) |
| `omitempty` | Optional tool/prompt JSON argument |
| `desc` / `example` / `enums` / `required` | Schema and docs (same sub-annotation style as other tgp contracts) |

Sub-annotation form: `// @tg <arg>.desc=`…`` or field comment on DTO.

## Signature expectations

| Kind | Args (after `context.Context`) | Results (before `error`) |
|------|--------------------------------|---------------------------|
| `tool` | 0..n JSON args or one DTO | 0..1 value (DTO, scalar, `[]Content`, `CallToolResult`) |
| `resource` | usually none (URI fixed) | value or `[]byte` (blob) |
| `template` | one `string` per `{var}` name | value or `[]byte` |
| `prompt` | string/DTO args from `arguments` map | messages payload (see runtime) |
| `complete` | `(ref CompletionRef, argument CompleteArgument, completeCtx CompleteContext)` | `Completion` |
| `resources-list` | `(cursor string)` | `(resources, nextCursor string)` |
| `skills-list` | `(cursor string)` | `(skills []Skill, nextCursor string)` |
| `skill-get` | `(uri string)` | `(skill Skill)` |
| `directory` | `(uri, cursor string)` | `(resources, nextCursor string)` |

Always: first parameter `context.Context`; last result `error` when present.

## Extensions sketch

```go
// @tg mcp-server
// @tg mcp-ext-skills
// @tg mcp-ext-skills-dir
// @tg mcp-skills=`skills/code-review`
// @tg mcp-ext-tasks
// @tg mcp-ext-ui
// @tg mcp-ext-oauth-cc
// @tg mcp-resource-metadata=`https://mcp.example.com`
type OpsMCP interface {
	// @tg mcp=tool
	// @tg mcp-ui=`ui://ops/panel`
	// @tg mcp-task
	Run(ctx context.Context, in dto.RunIn) (out dto.RunOut, err error)

	// @tg mcp=resource
	// @tg mcp-uri=`ui://ops/panel`
	// @tg mcp-mime=`text/html;profile=mcp-app`
	Panel(ctx context.Context) (html string, err error)
}
```

Static skills: directory must contain `SKILL.md` with YAML frontmatter
`name` + `description`; `name` MUST equal the directory basename. Generator
embeds files, computes sha256 digests, wires `resources/read`.

## Long text: `file:` refs

Same ASTG mechanism as OpenAPI `desc` / `summary` / `tagDesc`: any annotation
value may be `file:path` or `file:path#Section` (path relative to **project
root**). Resolved into the model before generators run — including
`mcp-instructions` and fallback `desc`.

```go
// @tg mcp-instructions=`file:docs/mcp-instructions.md`
// @tg mcp-instructions=`file:docs/mcp-instructions.md#Overview`
```

Use `file:` for multi-paragraph discover guidance. Keep short instructions inline.

## Related docs tags

Package/interface `title`, `version`, `desc` and method `summary`/`desc` feed
agent-facing text. Prefer explicit `mcp-instructions` for discover guidance that
should not be buried in a long `desc`. Long prose → `file:` (see above), not a
hand-edited generated package.
