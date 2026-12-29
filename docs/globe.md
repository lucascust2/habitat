# Habitat housing observatory

Data snapshot: December 2026. [Open questions and decisions](memory.md) · [Application source](../app/globe/)

## Run

Use Node.js 22.18 or later and a browser with WebGL 2. Run `npm ci`, then `npm run dev` from the repository root. For a production build run `npm run build`, then `npm run preview`. Serve the generated `dist/` directory as static files over HTTP, and use HTTPS for clipboard support outside localhost. No account, server database, API key or tracking is required.

## Using the map

- Search for a place or press **/**. Pinheiros and Park Slope open building examples. Choose a roof or tag to select a building. The building number is a footprint key local to the data snapshot. Breadcrumbs lead to the neighborhood, city or metro, and country.
- **Price breakdown** opens the [city evidence](city-evidence.md): a monetary comparison, market indicators, measured buyer activity and an optional land-share illustration. In NYC, housing-type buttons appear where several histories qualify.
- A series needs at least ten elapsed years between valid endpoints. In the 2026 snapshot only buildings with recorded construction after 2016 can use shorter histories, with two or more observations since construction, and the recorded year is shown. The rule applies to search, map, simulation and shared links. Earlier years of a qualifying history can be replayed.
- Search shows the real change from each location's earliest observation through 2026. 5,515 Brazilian and 19,075 US municipal anchors without a matching city or principal metro series appear under **No data**, although a regional series may cover the area. This directory loads on demand.
- Choose English, Brazilian Portuguese or Spanish from the language menu, or set `?lang=en`, `?lang=pt` or `?lang=es`. **Our mission** explains the methods and links to **The problem**, an illustrated report on ownership, competing bids and policy evidence.
- The inline chart starts at 100. Play or pick an end year. Each series keeps its own first year, and tags show dates when it differs from the selection. For São Paulo before 2006 and New York before 2010, the city or metro view colors the background with the broader market index and individual roof prices are unavailable. Missing observations stay gray.
- **What if?** switches the sidebar to the inflation reference and five [policy scenarios](policies.md) and opens synchronized maps. **Back** or Escape returns.
- **Share** copies the link or sends it to WhatsApp, X, LinkedIn or Facebook. Links preserve place, camera, year and scenario. A localhost link works only where the app is served.
- Market and sample summaries ship with the application. MapLibre fetches street tiles and fonts from [OpenFreeMap](https://openfreemap.org/), which reveals the tiles being viewed to that provider.

## What is measured

Each change is 100 × (ending inflation-adjusted level / starting inflation-adjusted level − 1). A 100% gap means a doubling. The map does not estimate how much of a change was caused by investors. Years between observations are animated and add no measured values. Broad market indices use Q2 or June, and local transfers use January to August.

| Layer | Scope and period | Interpretation |
|---|---|---|
| National | Brazil (2001 onward) and the United States (1980 onward) from [BIS selected residential property prices](https://data.bis.org/topics/RPP), Q2 real index through 2026 | Definitions differ by market. Boundaries are simplified [Natural Earth](https://www.naturalearthdata.com/) 1:50m administrative polygons. |
| Brazil | 25 of 56 [FipeZAP](https://www.fipe.org.br/pt-br/indices/fipezap/) city histories, June asking prices adjusted by IPCA | São Paulo joins historic newspaper listings to the modern series. Nominal advertised BRL/m² levels exist only for the modern period. Markers use [municipal coordinates](https://github.com/kelvins/Municipios-Brasileiros). |
| US | 410 [FHFA](https://www.fhfa.gov/data/hpi/datasets) all-transactions metros and divisions, Q2 adjusted by June CPI-U | Includes refinancing appraisals. Markers use principal city, county or central ZIP Code Tabulation Area points from the [2024 Census Gazetteer](https://www.census.gov/geographies/reference-files/time-series/geo/gazetteer-files.2024.html). Broader geographic levels are excluded. |
| São Paulo | 96 districts, 88 with qualifying histories, 630,951 contributing records, January to August 2006–26 | Apartment declarations per built m² in August 2026 reais. |
| New York City | 197 residential neighborhood areas, 170 with qualifying histories across dwelling types, 166 with a 2026 reading, January to August 2010–26 (Staten Island since 2016) | One- and two-family sale amounts per gross square foot in August 2026 dollars. Condo and co-op prices use separate whole-unit medians. |

Markers are camera anchors. Five county-named divisions use county points. Municipal reference points near a coast can fall in water, so central ZCTAs are used for Boston (02108), Corpus Christi (78401), Panama City (32401), Portland, Maine (04101) and San Francisco (94102). The statistical series still applies to the whole metro or division. Outside São Paulo and New York, zooming in adds geographic detail only.

### Local prices

[São Paulo history](../internal/city/history.go) processes 96 district files from [Mapa Imóveis SP](https://github.com/gtvsantos/mapa-imoveis-sp/tree/7d606908aa1dc449659ee9f23244bf9835f3d34c), a community archive derived from [São Paulo ITBI](https://prefeitura.sp.gov.br/web/fazenda/w/acesso_a_informacao/31501) and GeoSampa (Prefeitura de São Paulo, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)). It has not been reconciled against the municipal workbooks. District names are checked against IBGE codes and district assignment follows the archive. Eligible records are apartments (type 0, price flag 1) with equal declared and full values, price above R$10,000, area of 20–400 m² and R$500–100,000 per m². Transaction dates are recovered as days from 1 January 2006, restricted to January to August, and each transfer is deflated by monthly IPCA. The archive ends 7 September 2026, so later registrations may change the newest period. Current parcels, reconstructed land records and upstream exclusions can bias earlier prices.

A [separate payment-date pipeline](../internal/globe/sp.go) supplies the geometry and a short comparison. Its 2023–26 Pinheiros change is +0.5%, while the archive gives −1.8% for the same calendar window. Transaction dates, filters and parcel assignment differ, so the two series are not spliced.

NYC Finance workbooks from a [community mirror](https://github.com/Ahmed-Gomaa1/NYC-Property-Sales-Data-Pipeline/tree/ab8962a993f890bbfb16a77eb56a69993f3f75b8/Data) supply 2010–15 for Brooklyn, Queens, the Bronx and Manhattan. The mirror lacks Staten Island. In the 2016 overlap all 105 comparable neighborhood summaries matched the official API down to the exported fields. Only the API series contributes from 2016 onward. Current block locations can differ from earlier boundaries.

The [NYC pipeline](../internal/globe/ny.go) uses [annual Finance sales](https://data.cityofnewyork.us/d/w2pb-icbu) through 2025 and the [rolling file](https://data.cityofnewyork.us/d/usep-8jbt) for 2026. It includes categories 01 and 02, gross area of 500–8,000 ft², prices of at least $10,000 and $40–5,000 per ft², adjusted by the sale month's CPI-U. Borough and block are located by mean [PLUTO](https://data.cityofnewyork.us/d/64uk-42ks) coordinates and assigned to the containing [2020 Neighborhood Tabulation Area](https://data.cityofnewyork.us/d/9nt8-h7nd), keeping residential areas (NTAType 0). NYC Planning defines these for statistical reporting, and they only approximate neighborhood names and boundaries. The rolling file changes monthly.

[Area assignment](../internal/globe/areas.go) uses one boundary vintage for all years. Coordinates are snapped to 0.0000001 degrees, shared edges are validated and block points are joined before simplification. Points exactly on boundaries or outside the study are excluded. For display, shared edges are simplified together with a tolerance of 0.000045 degrees. Map clicks and roof colors use these display outlines, including holes and disconnected parts. A block can straddle a border.

Both pipelines publish median adjusted unit prices per area and year, with at least 30 records and at least two qualifying years per area. The interface applies the ten-year rule to each dwelling type separately. These are sample thresholds, not uncertainty estimates. Duplicate transactions, related parties, block changes and shifts in sale mix can remain. No household names, tax codes, street addresses or per-home transactions are exported. The two cities differ in dwelling type, currency and floor area unit and should not be ranked against each other.

### Comparing similar sizes

The [summary step](../internal/globe/summary.go) computes inclusive 25th and 75th percentiles and repeats the median within a fixed size range. Each restricted sample needs at least 30 records of its own. Missing subset results stay blank. The quartiles describe dispersion across transactions.

| Local study | Comparison | Areas with both years | Size range | Areas with both size samples | Direction reversed |
|---|---|---:|---|---:|---:|
| São Paulo | 2006 to 2026 | 79 | 40–90 m² | 68 | 0 |
| New York City | 2010 to 2026 | 91 | 1,200–2,500 ft² | 76 | 0 |

A reversal means opposite signs for the two changes in median unit price. Pinheiros rose from R$3,328.49 to R$8,166.42 per m² (+145.3%, 534 and 844 records); its size subset rose from R$3,071.73 to R$7,919.35 (+157.8%, 93 and 209 records). Park Slope rose from $952.82 to $1,582.53 per ft² (+66.1%, 48 and 75 records). [Tests](../app/globe.test.cjs) check these comparisons.

## Rendering

[MapLibre GL JS](https://maplibre.org/) draws a continuous globe and loads vector tiles on demand. From zoom 14 the [tile worker](../app/globe/tiles.ts) splits grouped polygons in São Paulo and NYC and matches them against [nearby-sale estimates](city-evidence.md). Gray roofs have no qualifying match or price. Pinheiros and Park Slope also use dated [footprint samples](../research/footprints/). Known construction years drive animation. Undated buildings remain visible and demolished stock is missing. Neighborhood medians stay at area scale.

Above zoom 15.25 a [WebGL detail layer](../app/globe/facades.ts) adds window patterns, floor lines, projected shadows and roof trim; roof fixtures fade in above 15.7. All of these details, including lit windows and floor counts, are illustrative and carry no information on occupancy, vacancy, value or investment. Picking, price colors and height use the original footprints. If windows float above a missing building or change with a policy, the layer has lost alignment.

Both maps share a 24 MiB cache of processed street tiles. If the street service is unreachable, local summaries and dated outlines remain available. Without WebGL, the inline chart, search, scenario values and timeline still work.

## Scenarios

The [scenario model](../app/globe/scenarios.ts) applies a published low and high effect to each observed series and shows the range. Map colors use the midpoint. See [sources and limits](policies.md). Scenarios do not predict construction or rents.

## What a home costs

The sidebar compares a home at the selected year's real price with the same size at the starting year's real price. Local areas use 60 m² in São Paulo or 2,000 ft² for NYC houses at the area median. Condos and co-ops use the full median sale price. Building estimates use the sample's reference size. Brazilian city examples multiply 60 m² by the June 2026 asking price per m² and the ratio of the selected real index to its June 2026 level, which also covers years before the real became Brazil's currency. National and US metro series lack price levels, so their simulation shows an income index starting at 100.

[Monthly income needed](../app/globe/model.ts) is the first monthly principal and interest payment divided by 0.30. The term of 360 months and the November 2026 reference rates are held fixed across historical prices and scenarios, which isolates the price change. Actual lending conditions vary.

| Example | Down payment | Rate and payment |
|---|---:|---|
| Brazil | 20% assumed | [BCB 20774, November 2026](https://api.bcb.gov.br/dados/serie/bcdata.sgs.20774/dados?formato=json&dataInicial=01/11/2026&dataFinal=30/11/2026), 10.85% annual effective. SAC first payment equals principal × (1/360 + monthly effective rate). |
| US | 3% for an eligible one-unit purchase under [HomeReady](https://singlefamily.fanniemae.com/originating-underwriting/mortgage-products/homeready-mortgage) | [Freddie Mac PMMS, 25 November 2026](https://www.freddiemac.com/pmms/docs/PMMS_history.csv), 7.21% annual nominal. Level monthly payments use the annual rate divided by 12. |

These are financing examples. Loan limits, income tests, property type and lender rules can rule out these terms, especially for high-value or two-family homes. Insurance, taxes, fees, indexation, other debts and deposit savings are excluded.

## Building estimates

[Citywide estimates](city-evidence.md) cover 17,416 São Paulo and 331,710 NYC candidate locations. Only unambiguous live map matches receive a price. Pinheiros and Park Slope also have dated pilot samples: the ten-year rule keeps 153 Pinheiros and 1,786 Brooklyn estimates, including 15 newer Pinheiros buildings with shorter histories. Each opens on the building nearest the starting point with complete annual estimates. The estimates describe comparable housing on surviving parcels. They do not measure a particular apartment sale.

The [model and validation](../internal/city/history.go) work as follows.

- Pinheiros uses the 2006–26 archive, a unique matched footprint and a parcel with at least five registered apartments. The reference size is the most common registered apartment size, limited to 30–200 m². Ambiguous matches and multipart lots are excluded.
- Brooklyn uses [PLUTO](https://data.cityofnewyork.us/d/64uk-42ks) residential A/B lots, [footprints](https://data.cityofnewyork.us/d/5zhs-2jue) and January to August transfers in 2010–26, requiring one footprint per lot and 800–5,000 ft² gross. The price covers the whole house, including both units of a two-family structure.
- Each eligible parcel contributes one median rate per period. Excluding the target parcel, 30 other parcels are taken within 2.5 km and 35% of the target size, ranked by squared distance in meters plus squared age difference (capped at 60 years and multiplied by 12 before squaring) and squared proportional size difference scaled by 1,500 before squaring. These weights are assumptions. The app stores the rounded median, quartiles and maximum distance. Quartiles describe comparable prices. There are no estimates before the recorded building year, and two usable years are required.

| Pilot | Roofs | Both endpoints | Validation parcel-years | Median absolute price error vs pool | Repeat parcels | Median absolute change error vs pool |
|---|---:|---:|---:|---:|---:|---:|
| Pinheiros | 154 | 125 | 1,082 | 16.7% vs 16.8% | 136 | 31.8 vs 33.5 percentage points |
| Brooklyn | 1,789 | 1,783 | 590 | 15.8% vs 32.8% | 90 | 22.3 vs 31.2 percentage points |

Validation checks contemporaneous unit rates against excluded parcels whose observed median size is within 35% of target size, including cases with one estimated year. The baseline is the median of all other eligible study parcels in that year. Change checks compare the earliest and latest matched parcel medians, one pair per parcel, over varying intervals. Different units, improvements, current tax attributes and sample selection can distort results. The errors describe the sample and give no confidence bounds for an individual building. In Pinheiros the price-level improvement over the simple median is only 0.1 percentage point, and the errors in change are large enough that the direction for a single home should not be inferred. Independent future-period performance against the simple median is required before either model is promoted.

## Release and research limits

The application runs locally. There is no public deployment or live alert feed. Review [rights and attribution](data.md#rights-and-attribution) before publishing, and plan tile hosting and provider capacity for public traffic.

**Disconfirming test.** Geographic results depend on boundaries. Replacing a 1.5 km square with the Park Slope NTA changed the estimated sign from −3.5% to +11.9%, and in the payment-date comparison a Pinheiros square rose 5.8% against 0.5% for the district. Repeat with building-age controls and compare blocks away from borders. If signs reverse or stable samples disappear, withhold geographic conclusions. [E04](memory.md#next-experiment-e04-did-an-investor-restriction-change-prices) is the separate test for causal investor effects.

## Rebuild the data

See [data commands](../research/README.md).
