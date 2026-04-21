# Contributing

## Development Approach

This project welcomes both human-written and AI-assisted changes, but we want the resulting history to stay understandable.

Use these defaults:

- keep changes small and focused
- explain why, not just what
- update docs alongside code when decisions change
- prefer follow-up issues over hidden scope creep

## Before You Change Code

1. Read the relevant code and docs.
2. Check whether an existing ADR already covers the decision.
3. If the change is large, create a TRD from `docs/trd/TEMPLATE.md`.
4. If the change alters a durable technical choice, add an ADR.

## Branch Guidance

- Do not assume old local `main` is the best integration base.
- Check [PROJECT_RECOVERY.md](/home/uadmin/zone01/forum/PROJECT_RECOVERY.md) before doing branch cleanup or merges.

## Commit Guidance

- Prefer one logical change per commit.
- Mention tradeoffs when using AI to explore multiple options.
- Avoid commit messages like `update`, `fix stuff`, or `ai changes`.

Good examples:

- `add session repository tests`
- `document sqlite3 cgo requirement`
- `record adr for forum branch recovery baseline`

## AI Usage Guidance

- Verify generated code against the actual repository state.
- Do not invent files, routes, or packages that do not exist.
- Do not silently replace required dependencies.
- Keep prompts, scratch notes, or generated plans out of the codebase unless they are useful project artifacts.

## Documentation Checklist

- `README.md` for developer-facing setup changes
- `ARCHITECTURE.md` for high-level structure changes
- `docs/adr/` for durable technical decisions
- `docs/trd/` for larger features or redesigns
