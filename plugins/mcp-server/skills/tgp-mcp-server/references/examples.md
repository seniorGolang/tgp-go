# Contract examples

Layout: `contracts/weather.go` + `contracts/dto/weather.go`. Generate with
`tg mcp -o internal/mcp`.

## DTO

```go
package dto

type EchoIn struct {
	// @tg mcp-header=Region
	// @tg desc=`Tenant region; also sent as Mcp-Param-Region on HTTP`
	Region string `json:"region"`
	// @tg desc=`Text to echo`
	Text string `json:"text"`
}

type EchoOut struct {
	Text string `json:"text"`
}

type CityWeather struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Summary     string  `json:"summary"`
}
```

## Full MCP contract

```go
package contracts

import (
	"context"

	"example.com/app/contracts/dto"
	"example.com/app/internal/mcp"
)

// @tg mcp-server
// @tg title=`Weather`
// @tg version=`1.0.0`
// @tg mcp-path=`/mcp`
// @tg mcp-instructions=`file:docs/mcp-instructions.md`
// @tg mcp-cache-ttl=300000
// @tg mcp-cache-scope=public
// @tg mcp-list-changed
type WeatherMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=echo
	// @tg mcp-content=both
	// @tg desc=`Echo text. Region is a header-bound field.`
	Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error)

	// @tg mcp=resource
	// @tg mcp-uri=`weather://meta/about`
	// @tg mcp-mime=`application/json`
	// @tg summary=`Server about document`
	About(ctx context.Context) (out dto.EchoOut, err error)

	// @tg mcp=template
	// @tg mcp-uri=`weather://{city}/current`
	// @tg mcp-mime=`application/json`
	// @tg desc=`Current weather for city`
	ReadCurrent(ctx context.Context, city string) (out dto.CityWeather, err error)

	// @tg mcp=prompt
	// @tg mcp-name=brief
	// @tg desc=`Build a short weather briefing prompt`
	Brief(ctx context.Context, city string) (messages []string, err error)

	// @tg mcp=complete
	// @tg mcp-ref=`brief`
	// @tg desc=`Suggest city names for the brief prompt`
	CompleteBrief(ctx context.Context, ref mcp.CompletionRef, argument mcp.CompleteArgument, completeCtx mcp.CompleteContext) (completion mcp.Completion, err error)
}
```

Contracts import the generated mcp package for wire types (`CompletionRef`,
`CallToolResult`, …). Generated mcp defines a **private** copy of each service
interface and does not import `contracts` — that breaks the cycle
`contracts → mcp → contracts`.

`docs/mcp-instructions.md` (project root) becomes `server/discover.instructions`
after ASTG resolves `file:`. Short guidance can stay inline instead:

```go
// @tg mcp-instructions=`Use echo to verify connectivity, then read weather://{city}/current.`
```

Optional section anchor: `` file:docs/mcp-instructions.md#Overview ``.

### Dynamic resources/list (alternative)

Replace static-only listing when the catalog is computed at runtime. At most one
such method in the project:

```go
// @tg mcp=resources-list
ListResources(ctx context.Context, cursor string) (resources []ResourceDTO, nextCursor string, err error)
```

`ResourceDTO` must JSON-marshal to the MCP `Resource` shape (`uri`, `name`,
optional `mimeType`, `description`, …). When present, generated dispatch calls
this instead of returning only the static catalog.

## Implementation sketch

```go
package app

import (
	"context"
	"net/http"

	"example.com/app/contracts"
	"example.com/app/contracts/dto"
	"example.com/app/internal/mcp"
)

type weather struct{}

func (weather) Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error) {
	out.Text = in.Region + ":" + in.Text
	return out, nil
}

func (weather) About(ctx context.Context) (out dto.EchoOut, err error) {
	out.Text = "weather-mcp"
	return out, nil
}

func (weather) ReadCurrent(ctx context.Context, city string) (out dto.CityWeather, err error) {
	out = dto.CityWeather{City: city, Temperature: 21, Summary: "clear"}
	return out, nil
}

func (weather) Brief(ctx context.Context, city string) (messages []string, err error) {
	return []string{"Summarize weather for " + city}, nil
}

func (weather) CompleteBrief(ctx context.Context, ref mcp.CompletionRef, argument mcp.CompleteArgument, completeCtx mcp.CompleteContext) (completion mcp.Completion, err error) {
	completion = mcp.Completion{
		Values: []string{"berlin", "tokyo"},
	}
	return completion, nil
}

var _ contracts.WeatherMCP = weather{}

func main() {
	srv := mcp.New(
		mcp.WeatherMCP(weather{}),
		mcp.WithOriginAllowlist("https://app.example"),
	)
	_ = http.ListenAndServe(":8080", srv.Handler())
}
```

## MRTR tool pattern

```go
func (weather) Echo(ctx context.Context, in dto.EchoIn) (out dto.EchoOut, err error) {
	if bundle, ok := mcp.InputFromContext(ctx); ok {
		// continue using bundle.Responses / bundle.State
		out.Text = in.Text
		return out, nil
	}
	state, err := mcp.SealState(key, map[string]any{"text": in.Text}, time.Hour)
	if err != nil {
		return out, err
	}
	return out, mcp.ErrInputRequired(map[string]any{
		"elicitation": map[string]any{
			"mode": "form",
			// fields per client elicitation capability
		},
	}, state)
}
```

## Blob resource

```go
// @tg mcp=resource
// @tg mcp-uri=`weather://meta/logo`
// @tg mcp-mime=`image/png`
Logo(ctx context.Context) (png []byte, err error)
```

## Stdio-only server

```go
// @tg mcp-server
// @tg mcp-stdio
// @tg title=`LocalTools`
// @tg version=`1.0.0`
type LocalTools interface { /* … */ }
```

Wire with `srv.ServeStdio(ctx)` only (`Handler` is not generated).

## HTTP-only server

```go
// @tg mcp-server
// @tg mcp-http
// @tg mcp-path=`/v1/mcp`
```

## Skills extension (static, preferred)

Layout relative to `contracts/` (or `--contracts-dir`):

```
contracts/
  ops.go
  skills/
    code-review/
      SKILL.md
      references/
        checklist.md
```

`contracts/skills/code-review/SKILL.md`:

```markdown
---
name: code-review
description: Review diffs with the team checklist.
---

# Code review

Read `references/checklist.md`, then review the change.
```

Contract:

```go
// @tg mcp-server
// @tg title=`Ops`
// @tg version=`1.0.0`
// @tg mcp-ext-skills
// @tg mcp-ext-skills-dir
// @tg mcp-skills=`skills/code-review`
type OpsMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=ping
	Ping(ctx context.Context) (ok bool, err error)
}
```

Generate embeds files, computes `sha256:` digests, declares
`io.modelcontextprotocol/skills` (with `directoryRead: true`), and serves
`skills/list`, `skills/get`, `resources/read`, `resources/directory/read`.
URI scheme: `skill://code-review/SKILL.md`.

### Dynamic skills (when content is not fixed at generate time)

```go
// @tg mcp-server
// @tg mcp-ext-skills
// @tg mcp-ext-skills-dir
type DynamicSkillsMCP interface {
	// @tg mcp=skills-list
	ListSkills(ctx context.Context, cursor string) (skills []mcp.Skill, nextCursor string, err error)

	// @tg mcp=skill-get
	GetSkill(ctx context.Context, uri string) (skill mcp.Skill, err error)

	// @tg mcp=directory
	ListDirectory(ctx context.Context, uri string, cursor string) (resources []mcp.Resource, nextCursor string, err error)

	// @tg mcp=resource / templates as needed for file bodies
}
```

`skills-list` alone is invalid: provide `skill-get` and/or static `mcp-skills`.
Return `Skill` with `frontmatter` and either a full `resources` manifest
(`[]SkillFile` with uri/digest/size) or `"dynamic"`.

## Tasks extension

```go
// @tg mcp-server
// @tg mcp-ext-tasks
type JobsMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=ingest
	// @tg mcp-task
	Ingest(ctx context.Context, in dto.IngestIn) (result mcp.CallToolResult, err error)
}
```

Implementation holds `*mcp.Engine` (or `*mcp.Server`) and returns a task:

```go
func (j *jobs) Ingest(ctx context.Context, in dto.IngestIn) (result mcp.CallToolResult, err error) {
	task, err := mcp.NewWorkingTask(nil, 1000)
	if err != nil {
		return result, err
	}
	return j.engine.StartTask(ctx, task)
}
```

Client must advertise `io.modelcontextprotocol/tasks` or the engine returns
`-32021`. Optional: `mcp.WithTaskStore(store)` before/with `New`.

## UI (MCP Apps)

```go
// @tg mcp-server
// @tg mcp-ext-ui
type ChartMCP interface {
	// @tg mcp=tool
	// @tg mcp-name=chart
	// @tg mcp-ui=`ui://chart/view`
	// @tg mcp-ui-visibility=`model,app`
	Chart(ctx context.Context, in dto.ChartIn) (out dto.ChartOut, err error)

	// @tg mcp=resource
	// @tg mcp-uri=`ui://chart/view`
	// @tg mcp-mime=`text/html;profile=mcp-app`
	ChartView(ctx context.Context) (html string, err error)
}
```

`mcp-ui` URI must match a `mcp=resource` URI. Host↔iframe `ui/*` bridge is
host-side — not generated.

## Auth advertise + PRM

```go
// @tg mcp-server
// @tg mcp-ext-oauth-cc
// @tg mcp-resource-metadata=`https://mcp.example.com`
type SecureMCP interface { /* tools… */ }
```

```go
srv := mcp.New(
	mcp.SecureMCP(impl),
	mcp.WithTokenValidator(validator),
	mcp.WithOriginAllowlist("https://app.example"),
)
```

Serves `/.well-known/oauth-protected-resource` (and path-scoped). Does **not**
implement an OAuth authorization server.
