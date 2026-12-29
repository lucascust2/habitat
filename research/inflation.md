# Do older homes and vacant lots track inflation? (E02)

Exploratory study, December 2026. [Findings](../docs/research.md) · [Open questions](../docs/memory.md)

**Result.** Real price changes vary by location, starting year and measure. Inflation alone misses large changes in both directions and cannot identify their causes. The two places were chosen for accessible historical records and physical descriptions; neither represents a country. Comparisons end in 2025, the last complete calendar year. `go run ./cmd/research inflation <inputs>` prints the figures below from a folder downloaded as described in the [history database](database.md). Municipal records are not stored in the repository, and publishers may revise the files.

## Calculation

For each apparent match, in local currency with the national monthly consumer price index, computed per pair before taking medians:

```text
benchmark = earlier amount × index in later month / index in earlier month
gap in later currency = later amount − benchmark
real change in percent = 100 × (later amount / benchmark − 1)
```

Changes are cumulative and exclude rental income, financing, tax, renovation and selling costs. The median gap generally differs from the difference between medians. A positive number means appreciation above inflation and assigns nothing to speculation.

| Sample, ending 2025 | Start | Pairs | Above benchmark | Median real change | Middle half of changes | Median gap |
|---|---:|---:|---:|---:|---:|---:|
| Belo Horizonte apartments | 2008 | 332 | 316 | +57.82% | +29.3% to +107.4% | +R$126,588 |
| | 2015 | 197 | 55 | −13.36% | −24.7% to +4.4% | −R$59,722 |
| | 2019 | 174 | 114 | +9.96% | −7.1% to +34.3% | +R$31,618 |
| Staten Island one-family houses | 2008 | 36 | 28 | +14.77% | +0.8% to +34.1% | +$90,730 |
| | 2015 | 62 | 54 | +29.30% | +16.5% to +47.2% | +$136,391 |
| | 2019 | 57 | 47 | +9.97% | +2.4% to +22.5% | +$57,622 |

Middle halves use exclusive quartiles and show variation between homes, not confidence intervals. The starting groups may overlap. Among the 17 Belo Horizonte keys with one qualifying record in each of 2008, 2015 and 2025, median real changes to 2025 were +55.04% from 2008 and −16.80% from 2015. These frequently traded homes are especially selective.

### Data and matching

- **Inflation.** [IBGE IPCA table 1737, variable 2266](https://apisidra.ibge.gov.br/values/t/1737/n1/all/v/2266/p/all). [BLS CPI-U CUUR0000SA0](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2016&endyear=2025), with [2006–15](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2006&endyear=2015) and [1996–2005](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=1996&endyear=2005). October 2025 is unavailable, so affected pairs are omitted.
- **Belo Horizonte.** [ITBI Relatórios](https://dados.pbh.gov.br/dataset/itbi-relatorios) (CC BY, Prefeitura de Belo Horizonte, Secretaria Municipal de Fazenda): the January 2008 to May 2024 file plus the 12 monthly 2025 files from the [catalog](https://dados.pbh.gov.br/api/3/action/package_search?q=itbi); 14-field UTF-8, semicolons, Brazilian decimals; [earlier](https://ckan.pbh.gov.br/dataset/0e13bf71-5355-47ce-8607-966413b08c0a/resource/f925acff-c470-41f0-b4aa-a0e6bece5f20/download/dicionario_de_dados_atualizado_2024_05.pdf) and [updated](https://ckan.pbh.gov.br/dataset/0e13bf71-5355-47ce-8607-966413b08c0a/resource/2e0419d2-068b-43a7-8b3b-ad3b4f3fefd9/download/dicionario_de_dados_atualizado_2025_01.pdf) dictionaries. Uses the payment month and *Valor Declarado* of at least R$10,000. Payment can lag the sale.
- **Apartment filters.** AP, RESIDENCIAL, completion 1800–2000, positive lot area and acquired ideal fraction, and 30–200 m² acquired built area equal to the summed acquired area. Address and neighborhood uppercased with collapsed whitespace, nonempty neighborhood and a unit marker matching `\bAP(T|TO)?[ .]*\d`. Exact match on address, neighborhood, construction year, lot area, built area, finish code and acquired fraction. There is no verified parcel identity, and equal fractions do not guarantee a full-unit sale.
- **Staten Island.** NYC Finance [annualized sales](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page), borough 5: amount at least $10,000, one residential and no commercial units, construction 1800–2000, positive land and building area, [class at sale](https://www.nyc.gov/assets/finance/jump/hlpbldgcode.html) starting with A. Match on block, lot, construction year, both areas and class.
- **Pair selection.** Keep keys with exactly one qualifying row in each window, regardless of intervening sales, and discard pairs lacking either monthly index. This can favor homes whose records changed little. Neither file rules out interior work, underreporting, distress, related buyers or corrected filings.

### Sensitivity

| Change to the method | 2008 start | 2015 start | 2019 start |
|---|---:|---:|---:|
| Belo Horizonte declared value at least 80% of tax base at both dates | +55.24% (276) | −16.75% (140) | **+2.02% (118)** |
| NYC both amounts at least $100,000 | +14.77% (36) | +29.95% (60) | +9.77% (55) |
| NYC December indices for all, retaining October sales | +14.33% (40) | +27.99% (75) | +9.80% (61) |

The 80% screen is a diagnostic and may discard genuine sales. Pooling 2008–10 as one earlier window gives Belo Horizonte +28.61% (800) and NYC +19.61% (84), which changes both timing and sample. A separate implementation reproduced the six single-year pair counts, medians and gaps from the same files. That checks arithmetic and filtering, not identity or source accuracy.

## Vacant urban lots and paychecks in Belo Horizonte

Same ITBI files and price floor: LV, TERRITORIAL, acquired fraction 1, 300–450 m² lot area and no recorded construction (blank treated as zero). Records are counted without sale matching and converted to December 2025 reais. Median lot size was 360 m² in each row.

| Year | Records | Declared, that year's reais | Declared, Dec 2025 reais | Tax base, Dec 2025 reais | Mean monthly pay | Months of pay for declared median |
|---|---:|---:|---:|---:|---:|---:|
| 2008 | 1,663 | R$40,000 | R$103,486 | R$155,230 | not available | unknown |
| 2015 | 426 | R$160,600 | R$277,919 | R$507,038 | R$2,736 | 58.7 |
| 2019 | 343 | R$250,000 | R$354,032 | R$487,035 | R$3,030 | 82.5 |
| 2025 | 240 | R$377,500 | R$381,393 | R$445,493 | R$5,072 | 74.4 |

- **Price definitions matter.** 2008 to 2025 real ratios are 3.69 (declared) and 2.87 (tax base). From 2015 to 2025 the declared median rose about 37% while the tax base fell about 12%, and the median declaration-to-base ratio moved from about 0.70 to 1.00. A tax base can reflect the declaration itself; neither is an independent estimate of true price.
- **Mix matters.** The sample shrank substantially. For exactly 360 m² the declared medians in December 2025 reais were R$89,284 in 2008 (758) and R$342,675 in 2025 (104). Across 23 neighborhoods with three or more qualifying records at both ends, the median ratio of real price per m² was 3.87 (declared) and 3.07 (tax base). Neither controls for location, site work, terrain, utilities, building rights or reporting changes.
- **Zoning check.** Grouping by neighborhood and *Zona Uso ITBI* (at least three records in 2008 and 2025), 21 of 23 groups rose (545 early and 113 late records), median ratio 3.85 (3.58 tax base). From 2015, 11 of 22 rose, median ratio 1.00 (0.81). On the 12 groups with three or more records in all four years, declared ratios for 2025 against 2008, 2015 and 2019 are 3.64, 0.94 and 0.78. This is a small, selective subset, and one zoning code can cover different building rights over time.
- **Income.** [PNAD table 4660](https://apisidra.ibge.gov.br/values/t/4660/n6/3106200,3550308/n1/all/v/all/p/2015,2019,2025), variable 5929. Holding the 2015 months-of-pay ratio gives R$160,600 × 5,072 / 2,736 = R$297,720 in 2025, R$79,780 below the declared R$377,500. This measures distance from a chosen access target, using two different populations and ignoring survey error, taxes, living costs and savings capacity.
- **Construction.** [SINAPI 2296](https://apisidra.ibge.gov.br/values/t/2296/n3/31/v/all/p/200812,201512,201912,202512), Minas Gerais average per m²: R$891.55 in December 2015 and R$1,811.64 in December 2025, or +23.33% after IPCA.

## Wider comparisons

December index observations to December 2025, after national inflation.

| December start | Brazil IVG-R | US FHFA | IPCA level | CPI-U level |
|---|---:|---:|---:|---:|
| 2001 | +87.19% | +54.04% | 1,812.65 | 176.700 |
| 2008 | +24.04% | +47.58% | 2,892.86 | 210.228 |
| 2015 | −14.10% | +45.23% | 4,493.17 | 236.525 |
| 2019 | −0.86% | +25.80% | 5,320.25 | 256.974 |
| 2025 reference | 0% | 0% | 7,403.29 | 324.054 |

- [IVG-R series 21340](https://api.bcb.gov.br/dados/serie/bcdata.sgs.21340/dados?formato=json&dataInicial=01/01/1999&dataFinal=01/12/2025) (ODbL): smoothed valuations of financed homes in 11 metro areas, 13 from 2014. [FHFA file](https://www.fhfa.gov/hpi/download/monthly/hpi_master.csv): USA, traditional, monthly, purchase-only, unadjusted; misses cash purchases.
- [FipeZAP](https://downloads.fipe.org.br/indices/fipezap/fipezap-serieshistoricas.xlsx) real asking changes, December 2019 to December 2025, sale and rent: São Paulo −4.83% and +12.60%, Belo Horizonte +13.37% and +48.41%, Porto Alegre −8.65% and +27.60%.
- A 60 m² São Paulo apartment at average asking price was R$713,818 in December 2025: R$245,157 above the December 2008 price adjusted for inflation (R$468,661) and R$124,183 below the December 2015 one (R$838,001).

**What could change the conclusion.** Validate the land comparison against stable parcel boundaries, fully transferred interests, confirmed prices, infrastructure and permitted floor area. If similarly serviced plots show little real increase per buildable m², the rise per lot may largely reflect what the lot can support. Even a persistent gap would leave investor intent unresolved.
