# Homes for Living

**Earlier prototype.** Continue development in [Parallel City](parallel.md). See [project memory](memory.md) for current decisions.

28 December 2026 · [Open the interactive proposal](../app/concepts/index.html) · [Project memory](memory.md)

**Which part of a home's price would disappear if investors stopped bidding?** Each opening gives readers a different way to investigate this question. The goal is to remove any extra cost we can trace to that demand. The name is provisional.

| Opening | What the reader does | What we hope they learn | Main risk |
|---|---|---|---|
| [The apartment](../app/concepts/index.html#apartment) | Move a starting year from 1980 to 2025 and compare the same 60 m² example against inflation. Tap the highlighted window for the calculation. | The gap is measurable and can reverse sign. | A reader could still mistake the gap for a discount available under a ban. |
| [The atlas](../app/concepts/index.html#atlas) | Select one of six markets and a starting year. Follow prices after inflation. | Period and geography change the answer. | Comparing city asking prices and metro valuations as if they ranked speculative activity. |
| [100 homes](../app/concepts/index.html#building) | Limit investor purchases and change the offers from families who initially lost. Watch ownership and the lowest winning bid change. | The number of buyers displaced and the amount by which prices rise are distinct. | The 60 invented investor purchases could be mistaken for survey results. |

## Recommended path

Lead with **The apartment**. Readers can test a striking number without knowing any economics. Ask them to switch from 1995 to 2015. Let them explore a second city in the atlas, then use the 100-home experiment when the article introduces competing bids. End with Singapore's combined approach, evidence from other markets and three specific policy tests. Explain how a future study could rule out each claimed price effect.

The [story](../app/concepts/index.html#story) and [solutions](../app/concepts/index.html#solutions) are shared so that we can evaluate the choice of opening separately. The location and starting year on the atlas are independent of the historical comparison in the story.

## How to choose

Give each reader one opening without explanation. Ask what the gap measures, how much investors added, whether an occupied building can exclude buyers and what evidence would change their answer. Ask them to try a second starting year or bid, then explain Singapore's approach. Favor the opening that helps beginners reach those conclusions in their own words. If people quote the entire gap as speculation or treat the auction as city data, revise the opening before publication.

## Data and reproduction

- Run `python3 app/concepts/export.py` after [building the local database](../research/database.md). The export contains derived ratios and aggregate results for local review. Check provider terms before distributing any series. Browser use requires no server, tracking, online maps or external scripts.
- [Source definitions and dates](../research/database.md) cover FipeZAP, IPCA, FHFA, CPI-U and Belo Horizonte ITBI. Each ratio is the September 2026 inflation-adjusted index divided by the December observation. The apartment uses 60 times the September asking price per m², divided by this ratio for the inflation-only comparison. The full gap has no causal interpretation. Early advertisements, high inflation and changes in the listed properties matter.
- [Auction code](../research/ownership.py) creates 100 family bids and up to 60 investor bids for 100 finished units. The 40th family offers the reference price. Bids from the next 60 fall in equal steps to the selected minimum. Each permitted investor bid is 110% of the reference price. All winners pay the lowest winning offer. The model holds construction fixed, assumes all winners can pay and makes no rent prediction.
- [Policy evidence](ownership.md) records the sources for the article. The Singapore calculation uses the standard additional buyer's stamp duty for citizens on an illustrative S$500,000 taxable value, excluding ordinary duty and special cases.
- The globe uses Natural Earth 4.1.0 geometry via world-atlas 2.0.2 ([license](../app/concepts/map-license.txt)), projected with d3-geo 3.1.1. Orthographic projection uses rotation [78, −11], center [320, 300] in screen coordinates and radius 274. Pins refer to city centers and select broader market series.
- Run `node --test app/*.test.cjs` and `python3 -m unittest discover -s research`. See [E04](memory.md) for the next research test.
