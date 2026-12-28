# Housing history database

Snapshot prepared 28 December 2026 for [the homeownership investigation](../docs/ownership.md). The working SQLite file is `research/housing.sqlite` on the local machine. It contains **96,883 observations** across 14 series, **398 grouped resale comparisons**, vacant lot comparisons and scenario tables. These are overlapping summaries, so do not add their sample sizes. No individual records or addresses are stored.

## Read it

From the project root, run the prepared [queries](questions.sql) or use a SQLite client. The queries work offline.

```sh
sqlite3 -readonly -header -column research/housing.sqlite < research/questions.sql
sqlite3 -readonly -header -column research/housing.sqlite \
  "SELECT area, kind, built, pairs, round(median_real_pct,1) AS real_pct
   FROM repeats WHERE first_year=2008 AND through_year=2012
   AND last_year=2026 AND built='1980-1999'"
```

| Table or view | How to read it |
|---|---|
| `inputs`, `series` | Source URL, SHA-256, snapshot, source file patterns and units. The municipal extracts below follow their own filename conventions. |
| `observations` | One value per series, area and YYYYMM. US geographic labels follow FHFA. BR and US denote broad measures. Annual income has a December key, not a December-only sample. |
| `adjusted`, `growth` | Divide by national consumer prices. Select the desired starting month and December 2025, September 2026 or November 2026 as endpoint. `inflation_only` preserves the starting series' units, which can be index points. `real_pct` is cumulative. Missing CPI gives NULL. |
| `sp_example` | Back-calculate a 60 m² price following the São Paulo index from the modern asking price, compare to inflation and statutory minimum pay. Historical unit prices are constructed illustrations. |
| `repeats` | Older homes, with the build cohort distinct from the first observation window and final year. The amounts in each row are separate medians. Use `median_gap` for the middle within-pair difference. |
| `lots`, `lot_groups` | Selected urban land records by year, and within-neighborhood and recorded zoning comparisons in Belo Horizonte. Amounts in local currency. Adjusted land values all use December 2025 money, even for 2026. |
| `affordability`, `income_benchmark` | Historical financing scenarios and a price keeping the starting ratio to earnings constant. |
| `rent_scenarios`, `interventions` | Flat real net rental income and changes to prices or mortgage rates. |
| `allocation`, `bids` | Two different illustrations for a hypothetical 100-unit development. One allows construction to change. The other fixes quantity and lets the winning bid change. |
| `renter_access`, `access_target` | Share of 2025 renter households meeting the modeled payment threshold and the reverse calculation for a 50%, 80% or 90% target. Prices and annual rates are scenarios. |

## How the history was assembled

All sources accessed 28 December 2026. The [input manifest](housing_sources.txt) lists the 98 exact download URLs. Keep this database for local analysis. The provider terms apply separately. We have not obtained redistribution rights to the commercial indices. The binary is excluded from Git. The calculations, provenance, research findings and tests can be reviewed independently.

**Early prices.** [FipeZAP Histórico](https://downloads.fipe.org.br/indices/fipezap/historico-fipezap-01.xlsx) credits the O Estado de São Paulo archive, ZAP and IBGE. Its notes say that nominal values have already been converted to reais. [Contemporary coverage identifies São Paulo](https://www.infomoney.com.br/consumo/nos-ultimos-dez-anos-precos-dos-imoveis-em-sao-paulo-subiram-192/). We used the June and December observations from 1980 through June 2008 and the [modern city sheet](https://downloads.fipe.org.br/indices/fipezap/fipezap-serieshistoricas.xlsx), total residential sale index C from December 2008. We multiply the older segment by the ratio at December 2008. All common observations from that month to June 2015 agree within 0.1%. The earlier paper ads, current online listings and evolving apartment mix are different samples. The workbook flags June 2008 as estimated. Each anchor is sensitive to the exact month during hyperinflation. Do not round the tiny early IPCA or price index levels or apply currency conversions twice.

For 56 Brazilian cities the modern workbook provides advertised sale values per m² and for 36 it also provides advertised rent. Coverage varies by city and date. [BCB IVG-R 21340](https://dadosabertos.bcb.gov.br/dataset/21340-indice-de-valores-de-garantia-de-imoveis-residenciais-financiados-ivg-r), ODbL, covers smoothed metropolitan financed appraisals from 2001. It cannot extend the local 1980s series into a national one. [SINAPI 2296](https://sidra.ibge.gov.br/tabela/2296) supplies state construction costs in Minas Gerais and São Paulo where available.

**United States.** [FHFA HPI](https://www.fhfa.gov/data/hpi/datasets) traditional quarterly all-transactions, unadjusted, covers repeats including refinancing appraisals on qualifying properties. The database includes 471 area labels across national, division, state and metro series, with varying start dates. The New York example uses the New York-Jersey City-White Plains metropolitan division (35614), which extends beyond NYC. Use end-of-quarter CPI for these comparisons. The older [E02](inflation.md) used a different, purchase-only index. The [Census/HUD monthly new-home median](https://www.census.gov/construction/nrs/xls/price_cust.xlsx) includes land and changes in the homes sold. We use column B of the Monthly sheet. Neither measure identifies the first sale price of a specific 1980s house.

**Inflation, pay and rates.** Use [IBGE IPCA](https://apisidra.ibge.gov.br/values/t/1737/n1/all/v/2266/p/all) and [BLS CPI-U](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2020&endyear=2029) by transaction month. BLS October 2025 is missing. The monetary gap for a pair is the later amount less the earlier amount times the ratio of the price indices. Divide the later amount by that benchmark and subtract one for the real change. [IPEA minimum wage](https://www.ipeadata.gov.br/api/odata4/Metadados) series MTE12_SALMIN12 uses the highest statutory minimum before national unification in May 1984. [IBGE PNAD 4660](https://sidra.ibge.gov.br/tabela/4660) variable 5929 is the annual survey mean of usual monthly worker earnings, with unavailable years left out. [US Census H-8](https://www2.census.gov/programs-surveys/cps/tables/time-series/historical-income-households/h08.xlsx) is median annual household income in current dollars, taking the first column per year where versions overlap. US and Brazil income concepts differ.

**Municipal samples.** [Belo Horizonte ITBI](https://dados.pbh.gov.br/dataset/itbi-relatorios) (CC BY, Prefeitura de Belo Horizonte, Secretaria Municipal de Fazenda) uses bh3 through bh33. [NYC Finance](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page) uses bk and si annual sales from 2003, then January to November 2026 from the [rolling releases](https://www.nyc.gov/site/finance/property/property-rolling-sales-data.page). For all three places **2026 is partial**. The 2025 NYC samples omit pairs and lot sales missing CPI.

- Apply the [E02 matching criteria](inflation.md) for apartments in Belo Horizonte and class A houses in New York. In Belo Horizonte houses also require CA, residential use, acquired fraction one, 30–400 m², equal acquired area fields and exact agreement of normalized address, neighborhood, construction year, lot and building areas, finish and fraction. Exclude prices below 10,000 in local currency. A dash or blank in the area fields counts as no recorded area. NYC parcel and BH address matches can be mistaken and renovations remain possible.
- Require exactly one qualifying record per key in each time window. For the 2008–12 window a home appearing in both 2008 and 2012 is excluded. An intervening sale outside the windows is allowed. Count only unique matches with CPI at both endpoints. Suppress rows below ten pairs. This is a reporting choice, not a guarantee of precision. Cohorts, years and windows overlap.
- For BH, keep vacant urban lots 300–450 m² under the [earlier filters](inflation.md). Compare price per m² within groups sharing a neighborhood and recorded zoning code, with three or more positive-base records in each year. Take the unweighted median of group ratios, retaining comparisons with ten or more groups. For NYC, class V0 lots with no recorded floor area and 3,000–5,000 square feet give a small, volatile comparison. Related transfers, site work and development rights can dominate these prices. No citywide land index is inferred.
- We checked [current](https://dados.pbh.gov.br/dataset/zoneamento-lei-11181) and [older](https://dados.pbh.gov.br/dataset/zoneamento-lei-7166) zoning, the [transitional building coefficient](https://dados.pbh.gov.br/dataset/coeficiente-de-aproveitamento-basico-lei-11181) and the [lot catalog](https://dados.pbh.gov.br/dataset/lote-cadastro-tecnico-municipal). A stable parcel link and full historical entitlements were not verified in the transfer files. The official transition coefficient specifies free building potential for a three-year period. Using it as permanent maximum buildability would produce a false answer.

## Scenario assumptions

[Ownership calculations](ownership.py) use 20% down, 360 equal monthly payments and a 30% payment-to-gross-income illustration. For Brazil use two local mean earners, a 60 m² apartment at the city advertising average and the [BCB 20774 December directed lending rate](https://api.bcb.gov.br/dados/serie/bcdata.sgs.20774/dados?formato=json&dataInicial=01/01/2011&dataFinal=30/11/2026) treated as annual effective, converted to a monthly equivalent. For the US use a median-income household, the December median new home and [Freddie Mac's final December 30-year rate](https://www.freddiemac.com/pmms/docs/PMMS_history.csv) divided by 12. Taxes, fees, maintenance, insurance, other debts, Brazilian SAC payments and indexation are excluded. These are hypothetical loans. The 30% ceiling overstates what a family with other costs can borrow. The US and Brazilian cases cannot rank national affordability.

The interventions apply 0%, 10%, 20% and 30% price cuts and swap in 2019 rates at fixed 2025 pay. This assumes no price response to cheaper credit. Rent scenarios multiply asking rent by 12, deduct 20% or 30% operating costs and divide by a required real return, assuming constant real net rents indefinitely. Sale and rent samples differ. The scenarios are not independent appraisals.

For the auction, price 100 identical, already built units at the 100th highest accepted bid. The São Paulo December 2025 illustration sets the reference. Sixty investor bids offer 110% of it. Forty family bids range from 119.5% to 100%. The next 60 step down evenly to 97%, 85% or 70%. Vary how many investor bids are permitted. These assumed bids produce the results mechanically. No empirical forecast of a policy effect follows. See [SQL](housing.sql) for the fixed-price alternatives.

## How many current renters meet the payment threshold?

[Survey code](renter_access.py) applies the same modeled dollar or real payment to each household in a given place. Divide by 0.30 to obtain the minimum monthly income. A household reaching that income gets counted even if it has no deposit. The output describes potential payment capacity, not expected demand or probability of approval. For the reverse calculation, order weighted households by descending income. Locate the income where the cumulative share reaches the target. Solve for the home price at which the monthly payment is 30% of that income given the assumed down payment and rate.

- **Brazil.** [IBGE 2025 PNAD Contínua annual first visit](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Anual/Microdados/Visita/Visita_1/Dados/) and [September 2026 dictionary](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Anual/Microdados/Visita/Visita_1/Documentacao/dicionario_PNADC_microdados_2025_visita1_20260923.xls). Use one reference person (V2005 = 01), Capital 35 or 31, rented (S01017 = 3), calibrated annual weight V1032 and VD5007, household usual earnings plus effective income from other sources. Keep reported zeros. No missing income among the 723 São Paulo and 439 BH renter observations. Nominal income across the year is compared to December terms, without adjusting each interview month. Results can move with survey error, rounding and income timing.
- **Sensitivity.** Using the survey's 200 alternative weights (V1032001 through V1032200), the central 90% of replicate results for the reference purchase span 10.1–16.2% for São Paulo and 11.5–18.9% for BH. At R$200,000 and 5% the corresponding spans are 73.8–80.5% and 73.5–81.2%. These are descriptive spreads of replicates. No design-based confidence interval or forecast is claimed. The database contains point estimates for Brazil. Run the check below for these additional prices and spreads.
- **US.** [Census CPS ASEC 2026 HINC-01](https://www2.census.gov/programs-surveys/cps/tables/hinc-01/2026/hinc01_1.xlsx), 2025 household money income. Row 112, renter occupied, columns C through AQ, bands of $5,000 through $200,000 and over. Exclude the separate no-cash-rent category. Divide the published band totals by their sum to avoid discrepancies from rounding. For a threshold inside a band, count that entire band first as failing and then as passing. The range covers the unknown distribution inside the band, excluding survey uncertainty. US national new houses and Brazilian advertised city apartments are different reference products.

**Test that would change the conclusion.** Repeat with local prices for the least expensive suitable homes within a specified travel time, actual savings, fees and loan offers. A much larger share may clear the income test for smaller or subsidized homes. Lack of a deposit or high other costs could prevent many households that do clear it from buying.

## Rebuild and verify

Use Python 3.10+, curl and a fresh, private temporary directory. The destination must be unused. The input manifest enforces the snapshot. SHA-256 covers the downloaded bytes, except that BLS response time is omitted from its canonical sorted JSON. Changing statistical releases, rotating rolling data or repackaged workbooks can prevent a later byte-for-byte rebuild. Review new snapshots separately.

```sh
work=$(mktemp -d)
python3 -m venv "$work/venv"
"$work/venv/bin/python" -m pip install -r research/requirements.txt
"$work/venv/bin/python" -m unittest discover -s research
"$work/venv/bin/python" research/build_housing.py --download "$work/files" "$work/check.sqlite"
"$work/venv/bin/python" research/renter_access.py "$work/files/pnad25.zip"
sqlite3 -readonly "$work/check.sqlite" "PRAGMA integrity_check"
```

Omit `--download` to reuse verified files in a private external location. Remove the raw local files after the check. The only Excel warning during this snapshot concerned print header/footer formatting on the Census workbook. We checked the sheet names, price cells, coverage and output separately.

Two downloads of the 98 inputs matched after the BLS normalization. The resulting databases were byte-for-byte identical. The six earlier E02 single-year comparisons agreed on counts and median percentage changes to two decimals. SQLite integrity, foreign keys and all example queries were checked.
