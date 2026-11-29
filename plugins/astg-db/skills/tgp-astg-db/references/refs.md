# Contract DB refs

## Ref forms

| Ref | Meaning |
|-----|---------|
| `` (empty `--from-db`) | Interactive project (and possibly contract) pick |
| `key` | Latest index entry for that project (mutable “latest”) |
| `key@version` | Pinned version |
| `key:ContractA,ContractB@version` | Pin + filter contracts in the loaded model |
| `key@version:ContractA,ContractB` | Same filter, alternate order |

Examples: `myapi@v1.0.1`, `github.com.acme.api@main`,
`github.com.acme.api:UserService,OrderService@v1.2.0`.

## Project key

Not an arbitrary short name. It is whatever `astg-hook` wrote:

1. Prefer sanitized Git remote (`https://github.com/org/repo.git` → `github.com.org.repo`)
2. Else module path (slashes → dots; single-segment keys may become `local.<name>`)

If a ref “is not found”, list interactively (`tg astg json --from-db`) or read back
after a known save — do not invent the key.

## Version identity

Hook version priority: **Git tag → branch → `default`**.

A branch name is mutable: each successful local save on that branch overwrites the
same `(key, version)` entry. Prefer a Git tag for immutable release pins.

## Contract groups

The DB stores one snapshot **per contract group**: an isolated generation run of
one contracts package. The group name is the run's contracts dir normalized with
`/` → `.` (`contracts`, `contracts.external`, `internal.clients.interfaces`).
Groups are fully independent — generation always loads exactly one group; there
is no “all groups” mode.

Selection order after the version resolves:

1. `--contracts-group` given → must exist, otherwise an error lists available groups
2. exactly one group stored → selected automatically
3. several groups, no option → interactive group pick (fails in non-interactive environments)

Entries without groups (pre-group flat snapshots) do not resolve — re-save the
project via `astg-hook`.

## Filter layers

1. **Contract group** (`--contracts-group`) — which stored snapshot to load; groups never mix.
2. **Contracts in the ref** — `astg-db` filters the loaded snapshot (`FilterProject`).
   Related `services` follow; the `types` map is **not** trimmed.
3. **`--contracts` on a generator** — suppresses interactive DB contract UI; the
   command plugin filters its **copy** for generation. It does not rewrite the DB file.
4. **`all-contracts=true`** — keep full loaded model (default on `tg astg json`).

## Related

- Persist: skill `tgp-astg-hook`
- Inspect: `tg astg json --from-db …` / skill `tgp-astg-json`
