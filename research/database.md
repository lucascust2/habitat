# Housing history database

Snapshot: 28 December 2026. `research/housing.sqlite` is built locally and excluded from Git. It holds **96,883 observations** across 14 series. It also holds matched-home, vacant-lot, financing and renter-affordability summaries. It contains no individual records or addresses.

## Build and read

```sh
work=$(mktemp -d)
go run ./cmd/research housing -download "$work/files" research/housing.sqlite
sqlite3 -readonly -header -column research/housing.sqlite < research/questions.sql
go run ./cmd/research renters "$work/files/pnad25.zip"
```

`renters` prints the spread of renter shares over the survey's 200 replicate weights.

The output path must be unused. Omit `-download` to reuse verified files in an external folder. The [manifest](housing_sources.txt) pins the download URLs and checksums; BLS response time is left out of its checksum. Later releases may not match, and new snapshots need separate review.

| Table or view | Meaning |
|---|---|
| `inputs`, `series` | Source URL, checksum, snapshot, files and units. |
| `observations` | One value per series, area and YYYYMM. US area labels follow FHFA; BR and US denote national measures. Annual income is keyed to December. |
| `adjusted`, `growth` | Deflated by national consumer prices; endpoints December 2025, September 2026 or November 2026. `inflation_only` keeps the starting series' units; `real_pct` is cumulative. Missing CPI gives NULL. |
| `sp_example` | A 60 m² São Paulo price back-calculated along the index from the modern asking price, compared with inflation and minimum wages. Historical prices are constructed illustrations. |
| `repeats` | Older homes matched across two windows, by construction cohort. Amounts are separate medians; `median_gap` is the middle within-pair difference. Rows under ten pairs are omitted. |
| `lots`, `lot_groups` | Vacant lot records by year, and comparisons within Belo Horizonte neighborhood and zoning groups. Adjusted amounts use December 2025 money. |
| `affordability`, `income_benchmark` | Financing at 20% down over 360 payments, and a price that keeps the starting ratio to earnings. |
| `rent_scenarios`, `interventions` | Value of a flat real net rent, and the effect of price cuts or the December 2019 rate. |
| `allocation`, `bids` | Two illustrations of a hypothetical 100-unit development. |
| `renter_access`, `access_target` | Share of 2025 renter households meeting the payment threshold, and the price that reaches 50%, 80% or 90% of them. |

## Sources and assembly

**Brazil.** [FipeZAP Histórico](https://downloads.fipe.org.br/indices/fipezap/historico-fipezap-01.xlsx) credits the O Estado de São Paulo archive, ZAP and IBGE, with nominal values already in reais; [contemporary coverage identifies São Paulo](https://www.infomoney.com.br/consumo/nos-ultimos-dez-anos-precos-dos-imoveis-em-sao-paulo-subiram-192/). June and December observations from 1980 to June 2008 are linked to the [modern city sheet](https://downloads.fipe.org.br/indices/fipezap/fipezap-serieshistoricas.xlsx), residential sale index C, at December 2008. Common observations from then to June 2015 agree within 0.1%. Paper ads, online listings and the apartment mix are different samples, June 2008 is flagged as estimated, and anchors are sensitive to the month during hyperinflation. Do not round early index levels or convert currency twice.

The modern workbook gives advertised sale values per m² for 56 cities and rent for 36, with varying coverage. [BCB IVG-R 21340](https://dadosabertos.bcb.gov.br/dataset/21340-indice-de-valores-de-garantia-de-imoveis-residenciais-financiados-ivg-r) (ODbL) is a smoothed metropolitan appraisal index from 2001 and cannot extend São Paulo into a national 1980s series. [SINAPI 2296](https://sidra.ibge.gov.br/tabela/2296) supplies state construction costs.

**United States.** [FHFA HPI](https://www.fhfa.gov/data/hpi/datasets) quarterly all-transactions, unadjusted, includes refinancing appraisals; 471 area labels with different start dates. The New York example is the New York-Jersey City-White Plains division (35614), which extends beyond NYC, deflated by end-of-quarter CPI. The [inflation study](inflation.md) uses a purchase-only index instead. The [Census/HUD median new home](https://www.census.gov/construction/nrs/xls/price_cust.xlsx) (column B, Monthly sheet) includes land and changes in what is sold. Neither gives the first sale price of a specific house.

**Inflation, pay and rates.** [IBGE IPCA](https://apisidra.ibge.gov.br/values/t/1737/n1/all/v/2266/p/all) and [BLS CPI-U](https://api.bls.gov/publicAPI/v2/timeseries/data/CUUR0000SA0?startyear=2020&endyear=2029) by month (BLS October 2025 is missing). [Ipeadata](https://www.ipeadata.gov.br/api/odata4/Metadados) MTE12_SALMIN12 minimum wage, highest rate before May 1984 unification. [PNAD 4660](https://sidra.ibge.gov.br/tabela/4660) variable 5929, annual mean usual worker earnings. [US Census H-8](https://www2.census.gov/programs-surveys/cps/tables/time-series/historical-income-households/h08.xlsx), median household income, first column where versions overlap. US and Brazilian income concepts differ. Mortgage rates come from [BCB 20774](https://api.bcb.gov.br/dados/serie/bcdata.sgs.20774/dados?formato=json&dataInicial=01/01/2011&dataFinal=30/11/2026) and [Freddie Mac PMMS](https://www.freddiemac.com/pmms/docs/PMMS_history.csv).

**Municipal samples.** [Belo Horizonte ITBI](https://dados.pbh.gov.br/dataset/itbi-relatorios) (CC BY, Prefeitura de Belo Horizonte, Secretaria Municipal de Fazenda) and NYC Finance [annualized](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page) and [rolling](https://www.nyc.gov/site/finance/property/property-rolling-sales-data.page) sales for Brooklyn and Staten Island from 2003. 2026 covers January to November. The [inflation study](inflation.md) describes the matching filters. Belo Horizonte houses also require CA, residential use, acquired fraction one and 30 to 400 m².

**Renter households.** Brazil uses the [2025 PNAD Contínua annual first visit](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Anual/Microdados/Visita/Visita_1/Dados/): one reference person per rented home in each capital, weight V1032 and household income VD5007. The US uses [CPS ASEC HINC-01](https://www2.census.gov/programs-surveys/cps/tables/hinc-01/2026/hinc01_1.xlsx), where incomes come in bands, so each share is a range.

Commercial index redistribution rights have not been obtained; see [rights and attribution](../docs/data.md#rights-and-attribution).
