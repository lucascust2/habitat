# Project memory

Updated 2026-12-28 · Local prototype and research · Independent proposal, unsubmitted

## Goal and audience

**Homes are for living, not investing.** Identify and remove the extra price caused by investor and speculative demand in Brazil and the United States. Measure the inflation gap first, then test causal explanations. Broad affordability and being able to live near work are outcomes. Evaluate investor activity against access to ownership, rent, displacement and supply. Distinguish this value judgment from claims about market causes. Protect households and avoid converting weak signals into accusations.

Investor demand includes buying to rent. Speculation means buying or holding primarily for expected price gains. They can overlap. A rental, an empty building or a quick resale alone cannot tell us the buyer's motive.

## Resume here

- **Current product** · [Habitat, Parallel City](../app/parallel/index.html) runs offline with `open app/parallel/index.html` on macOS. [Field notes](parallel.md) cover the data, interactions and limitations. Earlier concepts and the [withdrawn proposal](proposal.md) remain in the [session history](history.md).
- **Current evidence** · Read [ownership and land](ownership.md) for results, [the economics primer](housing.md) for explanations and [database methods](../research/database.md) to reproduce them. The [source catalog](data.md) and [brief audit](research.md) preserve leads and corrections.
- **Main unknown** · We can measure changes after inflation. We have no defensible estimate of what a particular home would cost without investor bids. E04 below is the next research test. No new observations came from the frontend work.

### What the map can say

| Layer | Meaning | Limit |
|---|---|---|
| Headline | Market change after inflation. December 1995 to September 2026 was +114.2% for São Paulo asking prices and +100.1% for the New York metro division index. | Change the start to December 2015 and the results become −15.9% and +29.7%. Neither index measures just the mapped neighborhood. |
| Streets and buildings | Real outlines in Pinheiros and Park Slope. Dates and heights have gaps. | Replay uses surviving stock. Growth and intermediate colors are animation. |
| Roof prices and colors | Fictional local variation around market indices. Gray means no residential example. | No property-level valuation, buyer motive or measured investor premium. |
| What if? | Inflation only holds purchasing power constant. Three policy scenarios change bidding in a fixed supply of 100 homes. | The 60 investor bids are an assumption. The auction cannot predict rents, construction or the price effect of an actual law. |

**Keep dates aligned.** The [map snapshot](../app/concepts/snapshot.js) uses September 2026. Its 60 m² São Paulo example is R$732,362 against R$341,884 following inflation from 1995. The R$390,478 difference includes every source of real appreciation. The [November example](ownership.md) uses a later observation. Historical indices reach back to 1980. Matches of homes built in the 1980s and 1990s use later transfer records.

### Product direction

Open on one navigable map with roof prices and colors showing the inflation gap. Keep the explanation short. The mission sidebar links to the illustrated article and solutions. **What if?** switches the sidebar to simulation controls and opens synchronized maps. Keep Back and the explanation in that panel. On phones the panel sits below the maps. The article starts resident priority directly. Preserve smooth annual playback and reduced motion. Keep sliders, buyer budgets, age coloring and policy controls out of the opening view.

**Next usability check** · Ask a new reader what a purple roof means and how much of its price came from investors. If they treat a simulated price as a sale or attribute the entire gap to speculation, revise the labels before expanding the map.

## Research questions

| Question | Working answer and confidence | Next observation that could change it |
|---|---|---|
| Q4 · How much would a home cost without speculation? | [E02](../research/inflation.md) compares prices with inflation. Starting years can reverse the answer. High confidence in the arithmetic, low in population coverage. No causal price premium identified. | Compare similar markets affected differently by a specific rule, checking earlier trends, spillovers, interest rates, supply and rent changes. |
| Q7 · Can most renter households afford a home? | [E03](ownership.md) finds about 13% in São Paulo, 15% in BH and 35–39% in the US clear income-only tests for distinct example homes, even with deposits assumed. No national ranking or loan approvals inferred. | Use actual starter stock, commutes, liquid savings, fees and loan terms by income group. |
| Q8 · Do investors buy 60% of São Paulo studios? | The cited USP research surveyed residents. It cannot establish purchase intent. In [illustrations](../research/ownership.py), priority for residents can increase ownership substantially with little price relief. | Measure initial purchaser type, actual occupancy, losing bids, vacancies and presale financing. |
| Q5 · Did land become inaccessible to new generations? | BH declared amounts for vacant urban lots of similar size were 3.69 times as high after inflation in 2025 as in 2008. Tax bases give 2.87 times. Different plots, smaller samples and conflicting results since 2015 limit generalization. | Hold location, access to utilities and buildable area constant. Follow the same age group across years, including renters and those living with parents. |
| Q6 · Should someone be limited to two homes? | [Evidence](housing.md) shows ownership access, prices and occupancy can move differently. No reviewed study tested that exact ceiling. [Singapore](ownership.md) combines public housing, occupancy conditions and duties. Its ownership rate cannot isolate the tax effect. | Estimate which homes would be affected, the losing bids, what happens to tenants and whether new construction changes. |
| Q1 · Do rapid resales crowd out residents? | [E01](../research/README.md) found an increase in Porto Alegre in Jan–Sep 2026, concentrated at 181–365 days. Brooklyn edged down. High confidence in arithmetic for these files. Low confidence in intent or buyer displacement. | Match deeds, corrections and permits, then compare first-time access in similar areas. |
| Q2 · Can a household buy? | [E03](../research/database.md) separates deposit, local earnings and financing effects. A budget illustrates consequences only. | Track first-time access for similar households, deposit in months of pay and all-in costs near work. |
| Q3 · Could existing stock help? | [Evidence](research.md) supports targeted investigation. São Paulo compliance and NYC survey reasons do not identify affordable occupancy. | Obtain cohort counts of additional households still housed after 12 months. |

## Next experiment E04 · How much did an investor restriction change prices?

**First deliverable** · A feasibility check for one rule. Document the legal scope, adoption and enforcement dates, exceptions, observable buyer classification, completed sales coverage and an unaffected comparison group. For the [US §1001 lead](ownership.md), recheck implementation around 2027-01-07 and preserve pre-policy observations. The [source catalog](data.md) flags missing control and exception data. If exposure cannot be measured, record the gap and move to another candidate.

Choose a specific policy with a verifiable adoption date and comparison group in Brazil or the US. Define exposure before looking at post-policy changes. Check that investor purchases actually fell, that comparable homes followed similar prior trends and that market composition stayed stable. Estimate the change in completed sales prices relative to the comparison group, with uncertainty. Test for diversion to nearby areas, concurrent credit changes, rental losses and construction responses. If trends diverged before adoption or the result vanishes under these tests, withhold the estimate. Even a credible effect applies only to that intervention.

## Deferred work

### After D08 · What could a renter buy near work?

Measure the distribution of prices for suitable entry-level homes within defined travel times to jobs. Compare with the renter income thresholds in E03. Include initial cash, fees, transport and financing options. Separate the effect of lowering the price from moving farther away. If the gap largely disappears for suitable existing starter homes, revise the interpretation of city averages. If it persists, estimate the land and financing subsidy needed to keep homes affordable at resale.

### E03 · How much land does a home need?

[E03](../research/database.md) found a long-run increase even within matched neighborhood and zoning groups. Both tax and declared values were close to flat from 2019 to partial 2026 within groups. Separate maps exist for both zoning regimes, but no reliable historical linkage to building rights, infrastructure and lot boundaries was established. Cost per permitted m² remains unresolved. An unchanged zoning label cannot answer it.

### E01 · Is the repeat key trustworthy?

Start with Porto Alegre. Investigate the increase in 181–365 day repeats, compare payment and instrument dates where possible, and estimate the effect of amended guides. In Brooklyn 27 of 78 longer-window repeats had different address text in Jan–Sep 2026. Compare normalized formatting and lot history locally, then mark ambiguous multi-lot or amended ACRIS documents. Keep the original measure intact. Report unmatched and uncertain shares, both window directions, and whether the conclusion changed. Stop at aggregate results. No named cases.

## Decisions and rationale

| ID and date | Status | Decision | Revisit when |
|---|---|---|---|
| D01 · 2026-12-28 | Superseded by D05 | Use Open House as a working name. Lead with Market watch plus Buyer budget. Test Homes in use with an agency. | See D05. |
| D02 · 2026-12-28 | Implemented for E01 | Porto Alegre and Brooklyn supply accessible repeat keys. São Paulo ITBI downloads timed out. Recife supplies appraisal values. | An alternative feed passes the same date, key, rights and coverage checks in [the catalog](data.md). |
| D03 · 2026-12-28 | Implemented | Offline HTML, CSS, JS and one aggregate snapshot. No tracking, storage of household inputs, outbound alerts or enforcement. | A tested signal, operating partner, consent process and correction workflow exist. |
| D04 · 2026-12-28 | Implemented | Keep payment, sale, listing, vacancy, enforcement and ownership measures separate. Reject a single speculation score. | A validated target, bias audit and out-of-sample evaluation support a specific additional measure. |
| D05 · 2026-12-28 | Superseded by D08 | Pause product work. The earlier prototypes skipped the central question about causes. Explain mechanisms and competing evidence before choosing an intervention. | Resume building only when requested. |
| D06 · 2026-12-28 | Active | Use inflation as the first benchmark alongside income, rents and construction costs. Give every comparison a date and a plain-language interpretation. | A credible study of a particular intervention can add a separate causal estimate. |
| D07 · 2026-12-28 | Implemented | Keep the [SQLite database](../research/database.md) local and its reproducible scripts, manifest and grouped results in the project. Keep historical asking indices separate from actual repeated sales. | Recheck license terms before sharing source series. |
| D08 · 2026-12-28 | Active | Resume frontend concepts at the user's request. Lead with the price gap and investigate the contribution of investor bids. Keep the earlier affordability work as outcome evidence. | Test whether readers distinguish the inflation gap, simulated bids and causal evidence before choosing a design. |
| D09 · 2026-12-28 | Earlier concept | [Habitat](habitat.md) combines a map, policy experiment and investigation workspace. The earlier article alone gave readers too little room to investigate. Retain it as a guide. | Test understanding before selecting a product direction or connecting live sources. |
| D10 · 2026-12-28 | Revised by D11 | [Parallel City](parallel.md) uses synchronized maps and scenario choices. The prior slider controls interrupted geographical exploration. | Test whether people can identify the simulated buyer assignments and use the history controls unaided. |
| D11 · 2026-12-28 | Implemented | [Parallel City](parallel.md) opens on the inflation gap. D10 comparisons move behind What if? because scenarios distracted from the problem. | Check whether readers can distinguish the market index, illustrative roof prices and unknown investor contribution. |
| D12 · 2026-12-28 | Revised by D14 | [Mission sidebar and article](parallel.md) connect the map to the goal and to optional simulations. The sidebar gives way to the second map during comparison. | Check whether readers can explain the gap and find resident priority from the article unaided. |
| D13 · 2026-12-28 | Implemented | [Annual playback](parallel.md) blends colors and staggers building growth to avoid abrupt jumps. | Check whether viewers recognize intermediate frames as animation and can pause on a year. |
| D14 · 2026-12-28 | Implemented | Keep simulation controls and Back in the [sidebar](parallel.md) so both map views share a consistent place for actions. | Check whether readers can return to the original view without losing their place. |

## Maintaining the handoff

Keep current answers, decision IDs and the next test here. Put detailed verification history in [the dated log](history.md). Update [methods](../research/database.md), [sources](data.md) or [product notes](parallel.md) where the evidence or behavior changed. Preserve contrary findings, superseded decisions and reasons to reopen them. Keep raw prompts, private records and personal information out of these files.

### 2026-12-28 · D14, simulation sidebar

[Comparison](../app/parallel/index.html) keeps the scenario, impact and assumptions together. Checked four scenarios and Back in Chrome from 320 to 1440 pixels. No change to the model or E04.

### 2026-12-28 · Session close, Q4 and Q8, D11–D13

The [current prototype](../app/parallel/index.html) and [methods](parallel.md) reflect the map, article and comparison work. The [timeline tests](../app/parallel.test.cjs) bring the suite to 20 JavaScript and 14 Python tests, all passing. Chrome checks covered wide and narrow layouts, synchronized playback, rewind and reduced motion. The local database passed SQLite quick_check. Further work depends on validating exposure for E04 and testing reader understanding.
