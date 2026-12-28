# Homes for Living

**How much do investor and speculative bids add to the price of a home, and how can we remove that extra cost?** This independent research project studies Brazil and the United States for a possible [Tokens4Humanity](https://github.com/Tokens4Humanity) proposal. We measure the gap against inflation first. Isolating what caused it requires separate evidence. No organizational endorsement, submission or live alerts.

**Resuming work?** Read the [current handoff](docs/memory.md) for decisions, open questions and the next experiment. The [session history](docs/history.md) preserves earlier findings and checks.

## Explore Habitat · Parallel City

[Explore the price gap](app/parallel/index.html) or run `open app/parallel/index.html` on macOS. Navigate Pinheiros or Park Slope, inspect a roof and replay changes since 1995. The sidebar links to the full story and policy options. **What if?** opens synchronized before and after maps. The headline uses historical market indices. Building prices and colors are illustrative. The investor contribution remains unknown. See [the field notes](docs/parallel.md).

## Start with the problem

1. [Ownership, land and investor demand](docs/ownership.md) Read the results on 1980s and 1990s prices, land, investment, actual renter incomes, Singapore, China, Canada and the policy choices.
2. [Housing history database](research/database.md) describes the local SQLite file, its 98 public inputs and [example queries](research/questions.sql). For a quick look run `sqlite3 -readonly -header -column research/housing.sqlite < research/questions.sql` from the project root after creating the local snapshot.
3. [What would a home cost without speculation?](docs/housing.md) introduces the economics and the [first inflation experiment](research/inflation.md).
4. The [next experiment](docs/memory.md) asks whether comparable sale prices changed when a specific policy reduced investor purchases. The investor share of today’s price remains unknown.

## Supporting research

- [Earlier evidence review](docs/research.md) covers transfer records, access to credit, empty homes and an audit of the Brazilian context brief.
- [Source catalog](docs/data.md) describes available data and gaps in both countries.
- [E01 · Repeat transfers](research/README.md) documents the Porto Alegre and Brooklyn pilot and how to reproduce it. Repeat transfers alone cannot establish motive.

## Earlier product exploration

- [Habitat workspace](app/habitat/index.html) explored a synthetic city and a property ledger. See the [review guide](docs/habitat.md).
- [Editorial concepts](app/concepts/index.html) explored the apartment, atlas and 100-home auction. See the [concept notes](docs/concepts.md).

The [original discussion draft](docs/proposal.md) and [three offline prototypes](app/index.html) are kept for reference. The earlier recommendation has been withdrawn. A household budget can illustrate the consequences of price and rate changes. It cannot estimate how much of a price was caused by speculation.

## Verification

Run `node --test app/*.test.cjs` for existing calculation tests and `python3 -m unittest discover -s research` with [the research dependencies](research/requirements.txt) for the studies. Public sources retain their own terms. No project license has been selected.

## Keep the research current

[AGENTS.md](AGENTS.md) guides work in this repository. The [project-scoped Codex agent](.codex/agents/housing_researcher.toml) is named `housing_researcher`. In a trusted session with custom agents available, a request can look like this.

> Use the housing_researcher agent to investigate whether the price of land per permitted square meter rose faster than local pay. Explain the result with an example, look for a reason it could be wrong and update the project memory.

The agent works when invoked. It has no independent schedule. Its durable memory consists of the files in this repository. See [Codex custom agents](https://developers.openai.com/codex/subagents/) for configuration details.
