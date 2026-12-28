# E02 · Do older homes and vacant lots simply track inflation?

Exploratory results, 28 December 2026. [Plain-language explanation](../docs/housing.md) · [Research log](../docs/memory.md) · [Earlier turnover study](README.md)

**Result.** In the samples below, real price changes vary by location, starting year and measure. Inflation alone misses large changes in both directions. It cannot identify their causes. We selected two places with accessible historical records and useful physical descriptions. Neither sample represents a country. We end in 2025 to cover the same complete calendar year.

## Calculation

For each apparent match, use the local currency and the national monthly consumer price index. Do the calculation for each pair before taking medians. A median is the middle observation after sorting, or the mean of the two middle observations.

```text
benchmark = earlier amount × index in later month / index in earlier month
gap in later currency = later amount − benchmark
real change in percent = 100 × (later amount / benchmark − 1)
```

These are cumulative changes, without rental income, financing, tax, renovation or selling costs. The median gap generally differs from the difference between two medians. A positive number describes appreciation above inflation. No row assigns any amount to speculation.

| Local sample, ending in 2025 | Start | Pairs | Above benchmark | Median real change | Middle half of changes | Median gap |
|---|---:|---:|---:|---:|---:|---:|
| Belo Horizonte apartments | 2008 | 332 | 316 | +57.82% | +29.3% to +107.4% | +R$126,588 |
| | 2015 | 197 | 55 | −13.36% | −24.7% to +4.4% | −R$59,722 |
| | 2019 | 174 | 114 | +9.96% | −7.1% to +34.3% | +R$31,618 |
| Staten Island one-family houses | 2008 | 36 | 28 | +14.77% | +0.8% to +34.1% | +$90,730 |
| | 2015 | 62 | 54 | +29.30% | +16.5% to +47.2% | +$136,391 |
| | 2019 | 57 | 47 | +9.97% | +2.4% to +22.5% | +$57,622 |

Middle halves use exclusive quartiles. They show variation between homes, not confidence intervals. The different starting groups may overlap. Among the **17 Belo Horizonte keys with one qualifying record in each of 2008, 2015 and 2025**, median real changes to 2025 were +55.04% from 2008 and −16.80% from 2015. These unusually frequent transactions are especially selective.

### How to repeat the comparison

- **Time and inflation.** [IBGE IPCA table 1737, variable 2266](https://apisidra.ibge.gov.br/values/t/1737/n1/all/v/2266/p/all), national index. US [BLS CPI-U CUUR0000SA0](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2016&endyear=2025), all items, national urban average, unadjusted. Use [2006 to 2015](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2006&endyear=2015) and [1996 to 2005](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=1996&endyear=2005) for earlier periods. The BLS marks October 2025 unavailable due to a funding lapse. Omit affected pairs in the main estimate.
- **Belo Horizonte.** Prefeitura de Belo Horizonte, Secretaria Municipal de Fazenda, [ITBI Relatórios](https://dados.pbh.gov.br/dataset/itbi-relatorios), CC BY. Use the combined January 2008 to May 2024 file plus all 12 monthly 2025 files from the [catalog](https://dados.pbh.gov.br/api/3/action/package_search?q=itbi). Parse 14-field UTF-8 CSVs with semicolon delimiters and Brazilian decimals. Read the [earlier](https://ckan.pbh.gov.br/dataset/0e13bf71-5355-47ce-8607-966413b08c0a/resource/f925acff-c470-41f0-b4aa-a0e6bece5f20/download/dicionario_de_dados_atualizado_2024_05.pdf) and [updated](https://ckan.pbh.gov.br/dataset/0e13bf71-5355-47ce-8607-966413b08c0a/resource/2e0419d2-068b-43a7-8b3b-ad3b4f3fefd9/download/dicionario_de_dados_atualizado_2025_01.pdf) dictionaries. Use the ITBI payment month and taxpayer's *Valor Declarado* of at least R$10,000. Payment can lag the sale. *Valor Base Cálculo* is a tax measure with different wording across dictionaries.
- **Apartment filters.** Require AP, RESIDENCIAL, completion in 1800–2000, positive lot area and acquired ideal fraction, and 30–200 m² acquired built area equal to the summed acquired area. Uppercase the address and neighborhood and collapse whitespace. Require a nonempty neighborhood and a unit marker matching `\bAP(T|TO)?[ .]*\d`. Match the entire normalized address, neighborhood, construction year, lot area, built area, finish code and acquired ideal fraction exactly. Equal acquired fractions do not guarantee a full-unit sale. No verified parcel identity.
- **Staten Island.** NYC Department of Finance [annualized sales](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page), borough 5, first worksheet each year. Use sale month, amount at least $10,000, one residential and zero commercial units, construction in 1800–2000, positive land and gross building area, and [class at sale](https://www.nyc.gov/assets/finance/jump/hlpbldgcode.html) starting with A. Match block, lot, construction year, both areas in square feet and exact class at sale.
- **Pair selection.** For each start window and 2025 separately, group eligible rows by the match fields. Keep keys with exactly one qualifying row in each window, regardless of intervening sales. Discard pairs lacking either monthly index. Exclusions can favor homes whose records changed little. Neither file reliably rules out major interior work, underreporting, distress, related buyers or corrected filings.

### Checks that matter

| Change to the method | 2008 start | 2015 start | 2019 start |
|---|---:|---:|---:|
| BH declared value at least 80% of tax base at both dates | +55.24% (276) | −16.75% (140) | **+2.02% (118)** |
| NYC both amounts at least $100,000 | +14.77% (36) | +29.95% (60) | +9.77% (55) |
| NYC use December indices for everyone, retaining October sales | +14.33% (40) | +27.99% (75) | +9.80% (61) |

The 80% screen is a diagnostic chosen for this study. It may discard genuine sales. Pooling 2008–10 as one earlier window gives BH +28.61% (800) and NYC +19.61% (84). That changes both timing and sample. A separate implementation reproduced all six single-year pair counts, medians and currency gaps using the same original files. This checks arithmetic and filtering, leaving identity and source accuracy unresolved.

## Vacant urban lots and paychecks in Belo Horizonte

Use the same ITBI files and declared amount floor. Select LV, TERRITORIAL, acquired fraction 1, 300–450 m² total lot area and no recorded construction in either area field, treating blank as zero. Count records, without attempting a sale-to-sale match. Convert each record to December 2025 reais with its payment month's IPCA, then take medians. Median lot size was 360 m² in each row.

| Year | Records | Declared, that year's reais | Declared, Dec 2025 reais | Tax base, Dec 2025 reais | Mean monthly pay that year | Months of pay for declared median |
|---|---:|---:|---:|---:|---:|---:|
| 2008 | 1,663 | R$40,000 | R$103,486 | R$155,230 | unavailable here | unknown |
| 2015 | 426 | R$160,600 | R$277,919 | R$507,038 | R$2,736 | 58.7 |
| 2019 | 343 | R$250,000 | R$354,032 | R$487,035 | R$3,030 | 82.5 |
| 2025 | 240 | R$377,500 | R$381,393 | R$445,493 | R$5,072 | 74.4 |

- **Price definitions matter.** From 2008 to 2025 the real ratios are 3.69 and 2.87. From 2015 to 2025 the declared median rose about 37% in real terms while the tax base fell about 12%. The median ratio of declaration to tax base moved from about 0.70 to 1.00 over the latter period. A tax base can reflect the declaration itself. These are two diagnostics, neither an independent estimate of a true price.
- **Changing mix matters.** The sample shrank substantially. For exactly 360 m² the declared medians in December 2025 reais were R$89,284 in 2008 (758) and R$342,675 in 2025 (104). For each of 23 nonempty neighborhoods with three or more qualifying positive-tax-base records in each endpoint year, calculate the median real price per m² in each year, then divide 2025 by 2008. The unweighted median of those ratios was 3.87 for declared values, 3.07 for tax bases. Neither test controls for precise location, site work, terrain, utilities, rights to build or changes in reporting.
- **Zoning check.** Repeat the neighborhood test grouping by both neighborhood and nonempty *Zona Uso ITBI*. With at least three records per group in both 2008 and 2025, 21 of 23 groups had higher real declarations per m² (545 early and 113 late records). The median ratio was 3.85, or 3.58 using the tax base. Starting in 2015, 11 of 22 groups rose and the median ratio was 1.00, or 0.81 using the tax base. Restricting to the same 12 groups with three records or more in **each** of the four years yields declared ratios of 3.64, 0.94 and 0.78 for 2025 relative to 2008, 2015 and 2019 respectively. This is a small, selective subset. The same code can cover different building rights over time.
- **Income comparison.** [IBGE PNAD Contínua annual table 4660](https://apisidra.ibge.gov.br/values/t/4660/n6/3106200,3550308/n1/all/v/all/p/2015,2019,2025), city 3106200, variable 5929, mean usual nominal monthly earnings across all jobs for employed people aged 14+ with work income. Divide the nominal lot median by that year's mean. Holding the 2015 ratio fixed gives R$160,600 × 5,072 / 2,736 = R$297,720 in 2025. The difference from R$377,500 is R$79,780. These are ratios of two different populations. Survey error, taxes, living costs, household size and savings capacity are outside this calculation.
- **Construction.** [IBGE SINAPI 2296](https://apisidra.ibge.gov.br/values/t/2296/n3/31/v/all/p/200812,201512,201912,202512), Minas Gerais, variable 48, average construction cost per m² was R$891.55 in December 2015 and R$1,811.64 in December 2025. Divide the growth factor by IPCA growth to get +23.33%. The state average cannot price an individual project. The 2008 monetary observation was unavailable in this query.

## Wider comparisons

Use December observations, dividing each housing index growth factor by its country's inflation factor. The numbers are cumulative to December 2025. They measure different populations.

| December start | Brazil IVG-R | US FHFA | IPCA level | CPI-U level |
|---|---:|---:|---:|---:|
| 2001 | +87.19% | +54.04% | 1,812.65 | 176.700 |
| 2008 | +24.04% | +47.58% | 2,892.86 | 210.228 |
| 2015 | −14.10% | +45.23% | 4,493.17 | 236.525 |
| 2019 | −0.86% | +25.80% | 5,320.25 | 256.974 |
| 2025 reference | 0% | 0% | 7,403.29 | 324.054 |

- [Banco Central do Brasil IVG-R](https://dadosabertos.bcb.gov.br/dataset/21340-indice-de-valores-de-garantia-de-imoveis-residenciais-financiados-ivg-r), ODbL, [series 21340](https://api.bcb.gov.br/dados/serie/bcdata.sgs.21340/dados?formato=json&dataInicial=01/01/1999&dataFinal=01/12/2025). Smoothed collateral valuations on financed homes in 11 metro areas, expanding to 13 in 2014. Revisions possible. [FHFA file](https://www.fhfa.gov/hpi/download/monthly/hpi_master.csv) uses USA, traditional, monthly, purchase-only, index_nsa. Repeat transactions with qualifying mortgage coverage miss cash and other purchases.
- [FipeZAP workbook](https://downloads.fipe.org.br/indices/fipezap/fipezap-serieshistoricas.xlsx), city worksheets, residential sale and rent indices in C and W. Real asking-price changes from December 2019 to December 2025 were −4.83% and +12.60% in São Paulo, +13.37% and +48.41% in Belo Horizonte, −8.65% and +27.60% in Porto Alegre. Different listing samples can move differently from signed leases or sale records.
- **São Paulo illustration.** Multiply average asking R$/m² in column R by 60 m². December 2008 gives R$183,131 or R$468,661 adjusted to December 2025. December 2015 gives R$508,596 or R$838,001 adjusted. December 2025 gives R$713,818. That is R$245,157 above one benchmark and R$124,183 below the other. This uses city averages throughout.
- **US illustration.** A hypothetical $250,000 house tracking FHFA from December 2019 to December 2025 reaches $396,594 against $315,260 tracking CPI. With 20% down and 360 fixed payments, use the final December [Freddie Mac weekly rate](https://www.freddiemac.com/pmms/docs/PMMS_history.csv) each year. At 3.74% the old price costs $925 monthly in principal and interest. At the same rate the new price costs $1,468. At 6.15% the new price costs $1,933. Those first and last payments equal 16.2% and 26.5% of [US median household income](https://www2.census.gov/programs-surveys/cps/tables/time-series/historical-income-households/h08.xlsx) of $68,700 and $87,460 divided by 12. No taxes, insurance or maintenance included. Different households, deposit amounts and loan terms could give very different burdens.
- **US age comparison.** [Census HVS table 19](https://www.census.gov/housing/hvs/data/histtab19.xlsx), Q4 householders under 35, owner-occupied share. Q4 2025 includes only November and December. The quarter has higher uncertainty. These are cross-sections, without tracking individual households or people unable to form a household.

## Scope and reuse

Accessed 28 December 2026. The [chapter](../docs/housing.md) links the policy studies. The four international policy summaries use publication abstracts or the authors' research summaries. We did not replicate the policy estimates. Original data and articles retain their provider terms. We report derived aggregates and source links only. Verify permissions before redistributing files, especially commercial indices. This exploratory study records the method and results, without a packaged importer or a frozen copy of municipal records. Future releases may revise the numbers.

**What could change our conclusion?** Validate the long-run land comparison against stable parcel boundaries, fully transferred interests, confirmed sale prices, infrastructure and permitted floor area. If similarly serviced plots show little real increase per buildable m², the apparent rise per lot may largely reflect what the lot can support. Even a persistent gap would leave investor intent unresolved.
