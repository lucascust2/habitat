# Session history

[Current handoff and decisions](memory.md) · [Research findings](ownership.md) · [Current prototype](parallel.md)

These entries record what was true at each stage, newest first. Test counts and pending tasks belong to those stages. D08 replaced the earlier E04 idea with a policy study. D11 moved D10's comparison behind **What if?**. The original proposal remains withdrawn.

### 2026-12-28 · Q4 and Q8, D13

- [Timeline](../app/parallel/app.js) and [building rendering](../app/parallel/scene.js) share a clock across comparisons. No new observations or change to E04. Tested blending, rewind and mobile playback.

### 2026-12-28 · Q4 and Q8, D12

- The [offline article](../app/parallel/index.html) uses the existing market series and auction assumptions. [Policy evidence](ownership.md) remains unchanged. E04 still needs a causal comparison.
- Checked article links, simulated resident priority and the return to the map at five Chrome widths from 320 to 1440 pixels.

### 2026-12-28 · Q4 and Q8, D11

- [Single-map prototype](../app/parallel/index.html) uses color for the inflation gap and shows example prices on roofs. [Methods](parallel.md) explain the synthetic variation and fixed-supply comparisons. No new market evidence.
- All 18 JavaScript and 14 Python tests passed. Checked both cities and four comparisons in Chrome at widths from 320 to 1440 pixels.
- E04 remains open. Test linked sales around a restriction against comparable untreated areas. Similar price changes would weaken the investor explanation.

### 2026-12-28 · Q4 and Q8, D10

- [Parallel City](../app/parallel/index.html) uses a local [geometry export](../app/parallel/prepare.py) for Pinheiros and Park Slope. See [coverage, sources and assumptions](parallel.md). Community mirrors made a São Paulo sample possible after direct city downloads timed out. No individual sales or owner identities are included.
- Reproduced both exports from the same extracts. Seventeen Node and 14 Python tests passed. Chrome exercised both places, dates, policy controls, all views and building inspection at widths 320, 390, 768, 1024 and 1366. Independently validate height matches before relying on them. E04 remains unresolved.

### 2026-12-28 · Q4 and Q8, D09

- Built [Habitat](../app/habitat/index.html) with [local aggregate exports](../app/habitat/export.py), synthetic geography, an auction replay and an illustrative property ledger. The 61 resale groups and six market histories are separate from local simulations. The app adds no evidence that investors caused a particular price premium.
- Fourteen Node and 14 Python tests passed. Checked browser interactions at widths 320, 390, 768 and 1366, including simulated sale handoff and export. Next assess whether readers can distinguish evidence and assumptions. See [the review guide](habitat.md).

### 2026-12-28 · Q4 and Q8, D08

- [Three interactive openings](../app/concepts/index.html) share a story and solutions section. [Concept notes](concepts.md) include the comparison test, sources, limitations and recommendation. The original request for a pause ended with this proposal. The contribution of investor demand remains unknown.
- Eight Node and 14 Python tests passed. Verified the year controls, six market selections, auction scenarios and Singapore duty examples in local Chrome across five widths. E04 now prioritizes estimating the price effect of an intervention. The older E04 suggestion is deferred.

### 2026-12-28 · Q2 and Q4–Q8, E03, D07

- Built the local database and [queries](../research/questions.sql). Fresh downloads of all 98 inputs matched the manifest and produced an identical database. Confirmed SQLite integrity and ran 14 Python and five Node tests. No app changes.
- [Findings](ownership.md) span historical market indices, age cohorts, land, renter income, financing, investor scenarios, the disputed studio statistic and international policy evidence. The 1980s and 1990s include area histories, with individual match windows beginning later. No share of prices attributed to speculation. E04 should replace the assumed reference homes with actual starter stock near work.

### 2026-12-28 · Q4–Q6, E02, D05–D06

- Renamed the [agent](../.codex/agents/housing_researcher.toml) to `housing_researcher`. The original planned repeat-key audit is deferred under E01. The new E02 tested the inflation question instead. No prototype changes.
- [E02](../research/inflation.md) records two implementations of the six single-year comparisons with matching results. A fixed group of 17 apparent BH apartments changed sign across starting years. Real declared values per m² rose in 21 of 23 neighborhood and zoning groups since 2008, versus 11 of 22 since 2015. Five Python and five Node tests passed for the existing project. The agent configuration and internal links were checked. E03 still needs verified development rights. Data quality, renovations, purchase motives and the actual effects of a two-home cap remain unknown.

### 2026-12-28 · Initial handoff

- Checked the [organization guide](https://github.com/Tokens4Humanity/.github/blob/main/CONTRIBUTING.md) and [Geowatch](https://github.com/Tokens4Humanity/geowatch). Use English for original material, preserve local names, disclose uncertainty and show coverage. Their [Ideas category](https://github.com/orgs/Tokens4Humanity/discussions/new?category=ideas) is the proposed destination for the [draft](proposal.md). Future PRs should report model/version, role, human verification, reproduction paths, gaps and external desktop/mobile screenshot attachments per the guide.
- Built [three local prototypes](../app/index.html), [six backend routes](data.md) and [E01](../research/README.md). Two independent downloads matched all 13 file digests and produced the same aggregates. Five Python and five Node tests passed. Local Chrome exercised both countries at 320, 390, 768 and 1360 pixels.
- Pending E02, lender review, local partner validation, Portuguese localization, name and license selection. No deployment, publication, production feed, automatic agent schedule or claim of approval.
