# Git workflow

How agents should handle git operations in this repo.

## Permission gate

**Never run git commands without explicit permission.** Before any `git` operation (commit, push, branch, merge, rebase, etc.), ask the user for explicit approval and state exactly what you intend to run.

## Pull requests only

All changes land via **pull requests** — never push directly to the default branch.

Every PR must reference the issue(s) it relates to in its description:

- `closes #123` — the PR resolves the issue (use when the issue is fully addressed).
- `related to #123` — the PR is connected to the issue but doesn't resolve it (use for partial work, research, or follow-ups).

## PR titles

PR titles follow the same conventional-commit format as commit messages:

```
<type>(<scope>): <description>
```

- The title summarizes the overall change, not necessarily the first commit's message.
- Do not put the issue number in the title — reference the issue in the PR description (`closes #123` / `related to #123`).
- Examples:

  - `feat(shares): add the shared folder resource`
  - `fix(provider): keep the pinned fingerprint on re-auth`
  - `docs: document the user import format`
  - `ci: sign release checksums`

## Branch naming

Use git flow naming convention, with a scope when applicable:

```
<type>/<scope>/<ISSUE_NUMBER>-<DESCRIPTION>
```

Examples:

- `feat/shares/3-shared-folder-resource`
- `feat/iscsi/5-lun-resource`
- `docs/9-agent-conventions`
- `ci/7-sign-releases`

Types follow conventional commits: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, `perf`, `build`, `ci`, `revert`.

## Commit messages

Use conventional commits, with a scope when applicable:

```
<type>(<scope>): <description>
```

Rules:

- `<type>` follows conventional commits (see list above).
- `<scope>` is optional; use it when the change is confined to one area (e.g. `users`, `provider`, `ci`). See [Scopes](#scopes) for the closed list.
- `<description>` is imperative, lowercase, and concise.
- Reference the issue in the PR description, not necessarily in the commit body.

## Scopes

Use the closed list below — do not invent new scopes. If you think a scope is missing, raise it in the issue or PR discussion before using it.

### Resource scopes

One per resource family; use when the change is confined to a single area:

`users`, `groups`, `shares`, `volumes`, `iscsi`

### Cross-cutting scopes

Use when the change touches shared code or spans multiple areas:

`provider`, `docs`, `ci`, `test`

### No scope

If no scope fits, omit it: `feat: ...`, `chore: ...`.

Note that `client`, `models`, and `validate` are **not** scopes here: those
packages belong to the SDK repo.

## The SDK boundary

The provider calls [`lareira/ugreen-go`](https://github.com/lareira/ugreen-go)
for every NAS operation. Two rules follow:

- **No raw HTTP in this repo.** If a resource needs an endpoint or a response
  field the SDK does not expose, open an issue in `ugreen-go` first and bump
  the dependency here once it ships.
- **SDK fixes do not happen here.** A wire-contract bug, an error code, or a
  missing validator is an SDK change; this repo only maps the SDK's typed API
  onto Terraform state.
