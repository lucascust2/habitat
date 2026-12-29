# Building estimates and price breakdown

Data snapshot: December 2026. [Application](globe.md) · [Source manifest](../research/city_sources.json) · [Breakdown code](../app/globe/breakdown.ts)

## What one building can tell us

The opening Pinheiros example is a 126 m² apartment. Its 2006 estimate in August 2026 money is R$353,934 and its 2026 estimate is R$897,246, a gap of **R$543,312**. Applying the district's real change to the initial amount accounts arithmetically for R$514,440 of the gap; the building estimate is R$28,872 above that path. Both figures can include investor demand, improvements, changing sales mix and model error, and neither identifies a cause. The area calculation requires matching endpoints at least ten years apart and the same type of home. A missing house series is not replaced with condos.

The optional illustration in **Price breakdown** uses one common period, 2016–26, where both building estimates exist. It assumes land was 20% or 50% of the initial real price, applies the city vacant land change to that fraction and the construction series to the balance, and subtracts both from the modeled change. The unexplained remainder can switch sign with the assumption. No land allocation, site value or renovation cost has been measured for the home. Population, credit, infrastructure and investment overlap with land and structure prices, so the investor amount stays unknown.

## Building and apartment evidence

The [study builder](../internal/city/study.go) reads the [local archives](globe.md#local-prices), [NYC Finance](https://data.cityofnewyork.us/d/w2pb-icbu), [rolling sales](https://data.cityofnewyork.us/d/usep-8jbt), [PLUTO](https://data.cityofnewyork.us/d/64uk-42ks) and the [Housing Database](https://data.cityofnewyork.us/d/kyz5-72x5). Local transactions use January to August, monthly IPCA or CPI-U, in August 2026 money. Building ages use current records; in São Paulo an effective year may reflect cadastral adjustments.

- **São Paulo.** A single parcel outline, five or more apartments and a reference size of 30–200 m², using the most common unit size. District history can start in 2006. There are 17,416 eligible candidate points across 87 districts.
- **New York.** Residential class A/B lots with one building and gross area of 800–5,000 ft². Reference sales are classes 01 and 02, using gross size for the whole building. Coverage can start in 2010, or 2016 on Staten Island. The 331,710 candidate points span 172 residential NTAs. Repeat-sale records from 2003 cannot supply building-level time series.
- **NYC apartments.** Separate whole-unit medians for condos (04, 12, 13, 15) and co-ops (09, 10), with at least $10,000 per sale, 30 observations per published year and a qualifying 2026 endpoint, located by current block mean point. Across all 130 qualifying 2016 archive groups the sorted adjusted prices agreed with the city API. The resulting 67 condo and 69 co-op series cover 97 neighborhoods. Sizes, condition and share of new units can vary. Unit-level or building-specific condo prices are unavailable.
- **Coverage gate.** Ten years must elapse between the first and last valid observation. A building completed after 2016 can qualify with two distinct years since construction. The pilot samples take precedence inside their map windows; their 153 and 1,786 roofs overlap the citywide study, so the counts should not be added. Gray roofs may have no reliable match even inside a covered district.

The spatial model takes the median rate and size of each parcel with valid sales in each period. It picks the 80 nearest candidates by combined Euclidean distance over meters, log size difference multiplied by 1,500 and age difference multiplied by 12, removes the subject parcel and requires size within 35% and distance within 2.5 km. It takes the first 30 remaining parcels or suppresses the result, scales each rate by (comparable size / target size) raised to 0.25 and takes the median. The ranking and exponent are assumptions.

| Median absolute error (count) | São Paulo | NYC |
|---|---:|---:|
| 2025–26 level, unscaled → scaled | 15.51% → 15.39% (18,419) | 14.86% → 14.57% (12,645) |
| Change over at least ten years, unscaled → scaled | 27.78 → 27.83 pp (12,572) | 30.45 → 30.61 pp (1,710) |

Validation hides each target's sales from its own estimate. The second test compares the first and last observed parcel rates with the corresponding estimates, once per parcel. Size scaling improves levels slightly and does **not** improve change accuracy. Current stock, changes to properties and different apartments sold on the same lot can bias the comparison. There is no independent future-period or footprint-accuracy validation. Reject the adjustment if the level advantage disappears on a separate vintage, and do not infer the sign of a small change for one home.

The [tile worker](../app/globe/tiles.ts) checks visible OpenFreeMap polygons, including holes, and rejects tile-edge shapes, ambiguous matches, point and area disagreement and hidden geometry. A coordinate can still land on the wrong structure. The 414 compressed files contain only derived comparable estimates, size, year, map anchor, area code and local ordinal, and load on demand. Snapshot IDs are unsuitable for linking people or later snapshots.

## Cost and market indicators

| Indicator | São Paulo | New York |
|---|---:|---:|
| Real median land unit price, 2016 to 2026 | R$971.25 to R$1,458.63 per m² (296 to 465 sales) | $105.98 to $295.90 per ft² (283 to 246 sales) |
| Real rent, August 2016 to August 2026 | +15.63% advertised | −1.71% metro rent CPI |
| Real construction, same dates | +17.84% state cost | +18.82% national inputs |
| Real pay | +8.31% city mean, 2015–25 | −5.80% private hourly mean, August 2016–26 |
| National mortgage rate, August 2016 to August 2026 | 11.22% to 11.28% | 3.43% to 6.66% |
| Census population since 2010 | +1.76% to 2022 | +7.69% to 2020 |
| Census vacancy since 2010 | 7.47% to 11.80% in 2022 | 7.75% to 6.86% in 2020 |

Vacant lots are different parcels in each year. They use São Paulo type 5 with eligible full value above R$10,000 and 100–500 m², or NYC class 05 with at least $10,000 and 1,000–5,000 ft². The series does not control for zoning or location. São Paulo supply counts surviving sample units with recorded construction in 2016–25. NYC figures are annual net completions for those years, accounting for conversions and demolitions, using the Housing Database's 2020 NTA codes despite its `nta2010` field name. The two supply totals are not comparable.

The [history database](../research/database.md) supplies CPI, FipeZAP, SINAPI, PNAD (December deflator for the annual mean), BCB and Freddie Mac. BLS series [CUURS12ASEHA](https://data.bls.gov/timeseries/CUURS12ASEHA), [SMU36935610500000003](https://data.bls.gov/timeseries/SMU36935610500000003) and [WPUIP231100](https://data.bls.gov/timeseries/WPUIP231100) cover metropolitan rent, NYC private hourly earnings and US residential construction inputs excluding labor, capital and imports. Check inflation, credit and income on the same dates before attributing differences to investors.

Vacancy counts homes over all private dwellings, separating occasional use, from [IBGE 1310](https://sidra.ibge.gov.br/tabela/1310) and [4711](https://sidra.ibge.gov.br/tabela/4711). Population comes from IBGE [200](https://sidra.ibge.gov.br/tabela/200) and [4709](https://sidra.ibge.gov.br/tabela/4709). US Census [2010](https://www2.census.gov/programs-surveys/decennial/2010/data/01-Redistricting_File--PL_94-171/New_York/) and [2020](https://www2.census.gov/programs-surveys/decennial/2020/data/01-Redistricting_File--PL_94-171/New_York/) PL 94-171 tables P1 and H1 use place 3651000, and US vacancy includes seasonal use. Neither census measures deliberate withholding or affordability.

## Investor activity

- **São Paulo resales.** A [community transfer study](https://github.com/gtvsantos/mapa-imoveis-sp/blob/7d606908aa1dc449659ee9f23244bf9835f3d34c/pipeline/build_flips.py) provides aggregate repeat counts. Combining both apartment groups for the first half of each year, 3–12 month resales were 370/15,772 in 2016 and 730/32,230 in 2026 (2.35% and 2.26%). Including resales under three months gives 558 and 1,004, with more risk of registration artifacts. Payment dates need checking before quick transfers are treated as resales. Long-term landlords are invisible to this test.
- **NYC house resales.** First eight months, excluding Staten Island, counting each qualifying lot and day once with full prior-year lookback. A previous sale 31–365 days earlier appears for 1,133/11,485 in 2016 and 574/8,983 in 2026; at 180 days the counts are 440 and 211. There are 95 local comparisons with at least 30 sales in both years. A sale may involve renovation, a changed lot or a related party.
- **NYC buyers.** [ACRIS deeds](https://data.cityofnewyork.us/d/bnx9-e6tj) of at least $10,000 are intersected with [legal descriptions](https://data.cityofnewyork.us/d/8h5j-fqxa) D1, D2, RG or SC by document ID, and [party type 2](https://data.cityofnewyork.us/d/636b-3b5g) grantees ending in LLC, L.L.C. or L.L.C without the final dot are counted. January to August is taken from ID prefixes, which can differ from sale or recording dates. Staten Island is excluded. The LLC share rose from 3,174/19,559 to 3,227/16,816 (16.23% to 19.19%). Deeds with a recurring uppercase LLC name fell from 489 to 325 (2.50% to 1.93% of qualifying deeds); at a threshold of five instead of two the counts are 106 and 54. Joint deeds count once. Exact names can split or merge groups. This measures repeated filings and says nothing about motives, beneficial control or the stock of homes owned.
- **Short stays.** [NYC registrations](https://data.cityofnewyork.us/d/abkk-hidd) are a status snapshot without ten-year history or booked nights, and no equivalent São Paulo decade has been verified. The layer is withheld. A removed listing does not show that a home returned to a resident.
- **Policy exposure.** [Federal §1001](https://www.govinfo.gov/content/pkg/PLAW-119publ101/pdf/PLAW-119publ101.pdf) is scheduled for January 2027, so there is no post-treatment window, and LLC names cannot establish 350-home control, statutory exceptions or enforcement. [São Paulo PEUC](https://prefeitura.sp.gov.br/web/licenciamento/w/desenvolvimento_urbano/funcao_social_da_propriedade/172133) notices signal administrative action, but compliance cannot be linked to a verified occupant or a comparable untreated group. Neither identifies an investor premium. [E04](memory.md#next-experiment-e04-did-an-investor-restriction-change-prices) remains open.

## Reproduction and privacy

See [data commands](../research/README.md). Keep raw downloads, deed IDs, parcel keys and corporate source strings outside version control. Do not publish an ownership directory. Attribution and redistribution terms are in the [source catalog](data.md#rights-and-attribution).
