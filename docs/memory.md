# Open questions, decisions and next tests

Updated December 2026.

## Goal

**Why do homes cost so much more than inflation explains, and which rules could close the gap?** Brazil and the United States. Measure the inflation gap first, then test causal explanations. "Homes are for living, not investing" is the value behind the project, not a finding about causes. Broad affordability and being able to live near work are outcomes. Evaluate investor activity against access to ownership, rent, displacement and supply. The goal is a value judgment and is kept distinct from claims about market causes. Protect households and avoid turning weak signals into accusations.

Investor demand includes buying to rent. Speculation means buying or holding primarily for expected price gains. They can overlap. A rental, an empty building or a quick resale alone does not show the buyer's motive.

## Causes under study

| Cause | What the reviewed evidence supports |
|---|---|
| Land and location | About [80% of the post-war real price rise in 14 advanced economies](https://www.aeaweb.org/articles?id=10.1257/aer.20150501). Not a local estimate. |
| Credit and interest rates | Move prices and payment capacity. See [policy scenarios](policies.md) and [affordability](research.md#can-renters-afford-to-buy). |
| Supply and zoning | Relevant; not measured by this project. |
| Construction costs | Rose in the reviewed local series; see [land and location](research.md#land-and-location). |
| Investor and speculative demand | Present; price effect unmeasured. Investment purchases include renting out, so they overstate speculation. |

## Current state

- 30 December 2026: [US neighborhood histories](globe.md#us-neighborhood-cities) added for Chicago, Philadelphia, Washington and Milwaukee with New York's limits, withholding years where the $40 floor cuts more than 10% of sales. Next test: rerun Chicago and Philadelphia with a CPI-indexed floor and see whether signs change; confirm Cook County and Philadelphia reuse terms.
- 30 December 2026: [neighborhood histories](globe.md#neighborhood-only-cities) added for Rio de Janeiro and Belo Horizonte (declared values), Recife (appraisal) and Fortaleza (tax base). Porto Alegre stays unlisted: its public ITBI files start in 2020. Reopen with a ten-year series. Next test: confirm Rio's reuse terms and compare Recife's 2026 declared values with its appraisals before trusting appraisal trends.
- The [Habitat observatory](globe.md) shows real price changes, building estimates, a [price breakdown](city-evidence.md) and five [policy scenarios](policies.md).
- There is no defensible estimate of what a particular home would cost without investor bids. E04 is the research test aimed at it.
- Building estimates use 17,416 São Paulo and 331,710 NYC candidate points. Only unambiguous footprint matches are colored. Median absolute errors in long-term change are 27.83 and 30.61 percentage points respectively, separate from the two pilot validations.
- Atlanta is not on the map. DeKalb County sales are open, but Fulton County has no open sales data with date and living area.

| Map layer | Evidence | Limit |
|---|---|---|
| National | BIS real housing indices, Brazil and the United States | Coverage and dwelling definitions vary. |
| Market points | FipeZAP/IPCA for 25 of 56 Brazilian cities and FHFA/CPI-U for 410 US metros and divisions | Listings differ from appraisal and transaction indices. US points stand for large areas. |
| Local prices | 88 of 96 São Paulo districts and 170 of 197 NYC residential areas | Medians in August 2026 money, at least 30 observations per area-year. Composition can change. |
| Roofs | Comparable-sale estimates | Substantial errors. Gray means unknown. Surviving buildings do not reconstruct demolished stock. |
| What if? | Inflation reference and five published ranges | Transferred estimates, mostly short-run. Land is a ceiling. No local causal premium. |

Keep dates aligned when quoting gaps: examples with different start and end months are not interchangeable, and every gap includes all sources of real appreciation.

## Research questions

| Question | Working answer and confidence | Observation that could change it |
|---|---|---|
| Q0. Why do prices outrun inflation, and what would close the gap? | Several causes overlap; no local split between them exists. | A local decomposition, or intervention studies for more than one cause. |
| Q1. Do rapid resales crowd out residents? | [Repeat transfers](research.md#repeat-transfers-e01) rose in Porto Alegre in January to September 2026, concentrated at 181–365 days. Brooklyn edged down. High confidence in the arithmetic, low in intent or displacement. | Match deeds, corrections and permits, then compare first-time access in similar areas. |
| Q2. Can a household buy? | [Financing examples](research.md#can-renters-afford-to-buy) separate deposit, earnings and rate effects. A budget illustrates consequences only. | Track first-time access for similar households, deposit in months of pay and all-in costs near work. |
| Q3. Could existing stock help? | [Evidence](research.md#existing-homes) supports targeted investigation. São Paulo compliance data and NYC survey reasons do not identify affordable occupancy. | Cohort counts of additional households still housed after 12 months. |
| Q4. What would a home cost without speculation? | [Inflation comparisons](../research/inflation.md) depend on starting year and, in some samples, on [which homes are included](globe.md#comparing-similar-sizes). High confidence in the arithmetic, low in population coverage. No causal premium identified. | Compare similar markets affected differently by a specific rule, checking earlier trends, spillovers, rates, supply and rents. |
| Q5. Did land become inaccessible to new generations? | Declared amounts for similar-size vacant urban lots in Belo Horizonte were [3.69 times as high](research.md#land-and-location) after inflation in 2025 as in 2008 (tax base 2.87 times). Different plots and conflicting results since 2015 limit generalization. | Hold location, utilities and buildable area constant; follow the same age group across years, including renters and people living with parents. |
| Q6. Should ownership be limited to two homes? | Ownership access, prices and occupancy can move differently. No reviewed study tested that ceiling. Singapore combines public housing, occupancy conditions and duties, so its ownership rate cannot isolate a tax effect. | Estimate which homes would be affected, the losing bids, the effect on tenants and on construction. |
| Q7. Can most renter households afford a home? | [About 13% in São Paulo, 15% in Belo Horizonte and 35–39% in the US](research.md#can-renters-afford-to-buy) pass an income-only test for distinct reference homes, even with the deposit assumed. No national ranking or loan approval follows. | Use actual starter stock, commutes, liquid savings, fees and loan terms by income group. |
| Q8. Do investors buy 60% of São Paulo studios? | The [cited research](research.md#investor-demand-and-ownership) surveyed residents and cannot establish purchase intent or a citywide share. | Measure initial purchaser type, occupancy, losing bids, vacancies and presale financing. |

## Next experiment E04: did an investor restriction change prices?

**Status.** A [feasibility check](city-evidence.md#investor-activity) of US §1001 and São Paulo PEUC found no post-treatment data for the former and no linked occupancy outcomes for the latter. Neither identifies an investor premium.

**Contrary evidence.** In four NYC boroughs the LLC buyer share rose from 16.23% to 19.19% between 2016 and 2026 while deeds with a repeating LLC name and rapid house resales both fell. São Paulo rapid apartment resales stayed near 2.3% at both endpoints. The definitions differ and long-term landlords may never resell quickly.

**Design.** Choose a specific policy with a verifiable adoption date and a comparison group in Brazil or the US. Document legal scope, enforcement dates, exceptions, observable buyer classification and sales coverage, and define exposure before looking at post-policy changes. Check that investor purchases actually fell, that comparable homes had similar prior trends and that market composition stayed stable. Estimate the change in completed sale prices relative to the comparison group, with uncertainty, and test for diversion to nearby areas, concurrent credit changes, rental losses and construction responses. Withhold the estimate if trends diverged before adoption or the result vanishes under these tests. A credible effect applies only to that intervention.

**Lead.** For US §1001, check implementation around 7 January 2027 and preserve pre-policy observations. Control and exception data are missing from public sources. If exposure cannot be measured, record the gap and move to another candidate.

## Other next tests

- **Reader comprehension.** Ask a new reader what a dark red roof means and how much of its price came from investors. If they treat an area median as an individual valuation or attribute the whole gap to speculation, revise the labels before expanding the map.
- **Starter homes near work.** Measure prices of suitable entry-level homes within defined travel times to jobs and compare with renter income thresholds, including initial cash, fees, transport and financing. If the affordability gap largely disappears for suitable existing homes, revise the reading of city averages.
- **Land per permitted square meter.** Link lots historically to building rights, infrastructure and boundaries. An unchanged zoning label is not enough.
- **Repeat-key quality (E01).** Reconcile normalized address differences and deed corrections, mark ambiguous multi-lot or amended documents, and report unmatched and uncertain shares in aggregate only.
- **Model validation.** Validate building matches and change errors on independent later sales, and test boundary sensitivity with building-age controls.

## Decisions

| Decision | Reason | Revisit when |
|---|---|---|
| The goal is the whole gap against inflation; investor and speculative demand is one cause (December 2026). | Starting from that demand assumed its answer, and the evidence does not show it is the largest cause. | A credible decomposition shows one cause dominates. |
| Inflation is the first benchmark, read alongside income, rents and construction costs. Every comparison carries dates and a plain reading. | It answers a purchasing-power question without implying a cause. | A credible intervention study adds a separate causal estimate. |
| Focus on Brazil and the United States. | Comparable coverage. | Comparable data for another market is available and wanted. |
| Areas are IBGE districts and NYC residential NTAs, with gray for missing data. | Square grid cells changed the sign of results with their boundaries. | Official finer boundaries have enough transactions. |
| Require ten elapsed years, except for recorded newer construction. Anchor each series at its first available year. | Short series and shifting baselines mislead. | Independent validation supports another window. |
| Keep building estimates, area medians, indices and scenarios visibly distinct. City indices never stand in for building sales. | They answer different questions. | Never merge without a validated model. |
| Show income needed at a 30% payment share with country-specific loan examples. | Makes a price change tangible. | Readers confuse the examples with lender approval. |
| Scenarios are [published ranges](policies.md) without sliders, stating who decided and who gained without naming a culprit. | Ranges reflect uncertainty that free parameters would hide. | A local evaluation contradicts a range, or a structural model passes a backtest. |
| Keep payment, sale, listing, vacancy, enforcement and ownership measures separate. | They measure different events. | A validated target, bias audit and out-of-sample evaluation support a specific combination. |
| Manual data snapshots; no tracking, household inputs, alerts or enforcement. | No tested signal, operating partner, consent process or correction workflow exists. | All four exist. |

## Rejected directions

| Direction | Reason | Reopen if |
|---|---|---|
| Detroit under New York's limits (December 2026) | The $40 per ft² floor removes 87% of qualifying sales in 2011 and 18% in 2026; no neighborhood keeps ten undistorted years. | A floor is validated for low-price markets. |
| DeKalb side of Atlanta (December 2026) | The county sales layer holds one row per parcel (264,105 rows, 264,105 parcels), so only the last sale survives. | A full sale history is published. |
| Minneapolis (December 2026) | No sales for 2016, 2018–20 or 2026 in the city layers, and validity flags differ between vintages. | A continuous series with one documented validity field appears. |
| King County (Seattle) (December 2026) | The download requires accepting terms; not fetched. | The owner accepts the terms and supplies the files. |
| Framing the project around investor demand alone | It presumes the main cause and reads investment purchases as speculation. | See the goal decision above. |
| A single speculation score | Mixes unlike measures and implies intent. | See the measures decision above. |
| A simulated auction of invented investor and family bids | The price effect follows mechanically from the assumed bids. | Observed losing bids are available. |
| Illustrative roof prices and synthetic city scenes | Readers could mistake them for measurements. | Not planned. |
| Public alerts from repeat-transfer shares | Repeat transfers cannot establish motive, and corrections or billing delays can move them. | A frozen rule passes a holdout year, revision and permit checks and human review. |
