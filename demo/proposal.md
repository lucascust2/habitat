Title: New project proposal: Why do homes cost so much more than inflation explains?

Category: Ideas

I'm proposing a new project, and I've already built much of it. [Habitat](https://github.com/lucascust2/habitat) is an open map (Apache 2.0) that compares home prices with inflation in Brazil and the United States. It can't yet say how much each cause adds to the gap, and that's where I'd like help.

[Drag habitat-90s.mp4 here]

### What question should we investigate?

**Why do homes cost so much more than inflation explains, and which rules could close the gap?**

In the New York metro area, homes cost about three times what inflation alone would give since 1980. Some neighborhoods:

| Place | Period | Change above inflation |
| --- | --- | --- |
| Pinheiros, São Paulo (apartments, per m²) | 2006 to 2026 | +145.3% |
| Park Slope, Brooklyn (one and two family homes, per ft²) | 2010 to 2026 | +66.1% |
| Parkchester, Bronx (condos, per unit) | 2010 to 2026 | +58.3% |

Land and location, interest rates and credit, zoning and supply, construction costs, investors and speculators can all play a part. The table shows how big the gap is, but not what caused it.

An answer would help families and renters see how far local prices have moved from inflation and what income they'd need to buy. City councils and housing agencies could pick a rule based on what it's likely to change. Journalists and researchers could check a claim like "investors are the reason" against public data.

### What could we test first?

Take one rule with a known start date (on zoning, land tax, credit or investor purchases), a city where it applies and a similar place it didn't reach. Compare sale prices in both, before and after.

Anyone can check the result, because the sources are public and the code rebuilds the price series. If the two places were already drifting apart before the rule, the test fails and we publish no estimate.

The Dutch limit on buying homes to rent out is a good one to start with. The [2026 national evaluation](https://zoek.officielebekendmakingen.nl/blg-1263822.pdf) found prices 2.8% to 4.8% lower for covered homes, while a [Rotterdam study](https://www.eur.nl/media/129413) found no significant change. Working out why they differ would be a useful first exercise.

### Who would like to help?

I would. So far there's the map, a data pipeline in Go with pinned sources, neighborhood sales data for 10 cities, and building estimates for São Paulo and New York (with substantial error). There are also "what if" scenarios that apply published ranges from other places. Treat those as borrowed estimates, not forecasts.

Still missing:

- a local estimate for any of the causes above
- open sales data for more cities
- a dated local rule with a fair comparison area
- records that identify company or repeat buyers without names
- a review of the data licenses and the methods (Recife and Fortaleza use municipal appraisal or tax values, not sale prices)

I think this belongs in a new repository. The code is at [lucascust2/habitat](https://github.com/lucascust2/habitat), and I'd like to develop it under Tokens4Humanity. Is that possible?
