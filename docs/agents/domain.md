# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Where the domain lives

This repo is a Terraform layer: it maps [`ugreen-go`](https://github.com/lareira/ugreen-go)'s
typed API onto resources and data sources. The domain itself — the UGOS Pro
wire contract, the error codes, the reverse-engineering methodology — is
documented upstream:

- `ugreen-go/docs/api.md` — the endpoint inventory, envelope, auth headers, error table.
- `ugreen-go/docs/domains/` — one page per domain (users, groups, shares, volumes, iSCSI, ...).
- `ugreen-go/docs/adr/` — how the API was reverse-engineered and verified.

Read those before re-deriving anything about the NAS. Provider-specific
decisions (state model, import format, drift handling) belong here.

## Before exploring, read these

- **`CONTEXT.md`** at the repo root, or
- **`CONTEXT-MAP.md`** at the repo root if it exists: it points at one `CONTEXT.md` per context. Read each one relevant to the topic.
- **`docs/adr/`**: read ADRs that touch the area you're about to work in.

If any of these files don't exist, **proceed silently**. Don't flag their absence; don't suggest creating them upfront. The `/domain-modeling` skill creates them lazily when terms or decisions actually get resolved.

## File structure

Single-context repo:

```
/
├── CONTEXT.md
├── docs/adr/
│   ├── 0001-state-shape-for-user-resources.md
│   └── 0002-plan-modifiers-over-computed-lists.md
├── docs/agents/          ← this directory
├── docs/resources/       ← Registry documentation, one page per resource
└── internal/provider/
```

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `CONTEXT.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept you need isn't in the glossary yet, that's a signal: either you're inventing language the project doesn't use (reconsider) or there's a real gap (note it for `/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly rather than silently overriding:

> _Contradicts ADR-0002 (plan modifiers over computed lists), but worth reopening because…_
