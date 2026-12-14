# forge-terminal — Forge Agent Instructions

## Hard rules

These win over everything else in this file. The "Hard rules" check fails a pull request that breaks them.

1. **Never mention Claude or Anthropic** in code, comments, docs, commit messages or pull requests. No `Co-Authored-By` or "Generated with" lines. The only exceptions are tool file names like this one and product features that need the name.
2. **Never put company data in this repository**: company or org names, people, ticket numbers, tenant values, site addresses. Company details live only in the company org repo's Actions variables and secrets. Use made-up examples such as `example.atlassian.net`.
3. **New code:** folders mirror the names in the app's UI, every new file starts with a "Where this appears / What it does" header, and `APP_MAP.md` at the top folder maps screens to folders. Update it whenever folders change.

> Claude Code reads this file automatically at every session start.
> The binding rules for this project live in the tool-agnostic constitution,
> imported below. This file intentionally does NOT import Copilot's
> `.github/copilot-instructions.md` — a Claude session is never routed through
> another tool's instruction file (FR-011, consistent with PR #162).

@.specify/memory/constitution.md

<!-- SPECKIT START -->
Active feature: @specs/014-comprehension-first-workflow/plan.md
<!-- SPECKIT END -->
