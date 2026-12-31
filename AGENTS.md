# Contributor and agent guide

Read [docs/memory.md](docs/memory.md) first. The goal is to find why homes cost more than inflation explains, how much each cause adds, and which rules would lower it. Investor and speculative demand is one cause to measure, with no presumption that it is the largest. Affordability and location are outcomes.

## Orientation

- [Application and methods](docs/globe.md): the web app in `app/globe`.
- [Building estimates and price breakdown](docs/city-evidence.md).
- [Policy scenarios](docs/policies.md).
- [Research findings](docs/research.md).
- [Source catalog, rights and attribution](docs/data.md).
- [Data commands and manifests](research/README.md), [history database](research/database.md), [inflation study](research/inflation.md).

## Rules

- Keep code, tests and documentation together in each substantive change.
- Preserve the goal, the question IDs and the reasons behind decisions in `docs/memory.md`. Update status and next test when evidence changes. Record a rejected direction once, with its reason and reopening condition.
- Write documentation and comments in English. Retain local names, field names and units. Include dates, coverage, source URLs, rights, key limitations and a disconfirming test. Check secondary claims against primary material.
- Keep raw downloads, addresses, owner keys, personal budgets and screenshots outside Git. Work with aggregate data. Never label a person a speculator or automate enforcement. Show missing data as unknown. Keep simulations distinct from measurements.
- Maintain English, Brazilian Portuguese and Spanish together.
- Before finishing, run `npm run typecheck`, `npm test`, `go test ./...`, `npm run build` and `npm run test:browser`. Check changed controls on narrow and wide screens. Report anything skipped or failing.
- Do not commit, push or publish without explicit direction.
