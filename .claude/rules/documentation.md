---
paths:
  - "docs/**"
  - "*.md"
  - ".agent/**"
---

# Documentation

| Where | What |
|---|---|
| `README.md` | Short product overview for users: what it is, install, quick start, pipeline definition |
| `CONTRIBUTING.md` | Contribution rules: checks, branches, commits, pull requests, releasing |
| `AGENTS.md` | Agent workflow only. Never duplicates the constitution |
| `CLAUDE.md` | How Claude Code works in this repo. Imports `AGENTS.md` |
| `docs/MILESTONE.md` | Release scope |
| `docs/GLOSSARY.md` | Terms for contributors and agents. Use them exactly; do not add synonyms. Not on the site |
| `docs/agents.md` | The agent setup: roster, flow, gates, hooks |
| `docs/decisions/` | `NNNN-title.md` decision records (ADRs) |
| `CHANGELOG.md` | Keep a Changelog, `[Unreleased]` until a tag |
| `specs/` | Spec Kit artifacts, generated only by `/speckit-*` |

- Plain language, short sentences, active voice. Lead with the point. Write for a reviewer on a phone.
- Link, do not copy: one source of truth per fact.
- A decision record is half a page: Status, Date, Context, Decision, Consequences. Status is
  `Proposed` until the maintainer approves the PR.
- The docs site (`site/`) is for users: install, guides, reference, Desktop, help. It does not
  carry the glossary, the architecture, the daemon API, decisions or specs; those stay in `docs/`.
  Write user pages as technical guidance only: no background story, no internals.
- Update docs in the same PR as the behavior they describe.
- No secrets, tokens or personal data in docs or examples.
