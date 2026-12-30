# Source catalog, rights and attribution

Reviewed December 2026. The datasets the application ships are pinned in the [source manifests](../research/README.md) and described in [application methods](globe.md) and [city evidence](city-evidence.md). This page records further sources and what they can and cannot support.

**Reviewed** means the file, API response or publication was inspected. **Catalog** means only the provider's description or schema was reviewed. **Lead** needs verification or access.

## Rights and attribution

Availability is separate from redistribution rights. Before hosting any data publicly, record its license, attribution, retention and permissible outputs.

| Material | Terms and obligations |
|---|---|
| Mapa Imóveis SP (ITBI, IPTU, GeoSampa) | Prefeitura de São Paulo, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). Community archive. |
| IBGE (districts, Censo 2022, statistics) | Credit IBGE; review [terms](https://www.ibge.gov.br/termos-de-uso.html). |
| NYC Open Data, NYC Department of City Planning 2020 NTAs | Credit the agencies; review [terms](https://opendata.cityofnewyork.us/overview/#termsofuse). |
| US Census, BLS | Federal sources; give credit. |
| Natural Earth | Public domain. |
| OpenStreetMap, OpenMapTiles, OpenFreeMap | Preserve [OpenStreetMap](https://www.openstreetmap.org/copyright) (ODbL), [OpenMapTiles](https://openmaptiles.org/) and [OpenFreeMap](https://openfreemap.org/) attribution. |
| [Microsoft Global ML Building Footprints](https://github.com/microsoft/GlobalMLBuildingFootprints) | ODbL, including share-alike obligations. |
| FipeZAP | © Fipe, all rights reserved. Included for non-profit research and education, outside the Apache 2.0 license. Other uses require Fipe's authorization. |
| Other commercial indices | Redistribution rights have not been obtained. Review before publishing derived series. |
| BIS, community mirrors, municipal search data | Review provider terms before publishing. |
| Belo Horizonte ITBI | CC BY, Prefeitura de Belo Horizonte, Secretaria Municipal de Fazenda. |
| [Rio de Janeiro ITBI](https://fazenda.prefeitura.rio/itbi-valores-medios-por-m2-de-transacoes-imobiliarias-por-trecho-de-logradouro) | Prefeitura do Rio de Janeiro, Secretaria Municipal de Fazenda. No license stated on the page: confirm reuse terms before publishing. |
| [Fortaleza ITBI](https://dados.fortaleza.ce.gov.br/dataset/dados_abertos_itbi_transacoes_imobiliarias) | CC BY, Prefeitura de Fortaleza. |
| IBGE 2022 neighborhood boundaries | IBGE, free use with attribution. |
| Porto Alegre ITBI | CC Attribution, Prefeitura de Porto Alegre, Secretaria Municipal da Fazenda. |
| Recife ITBI, BCB IVG-R | ODbL. |
| DeKalb County and City of Atlanta ArcGIS layers | Parcel layer CC0; sales and join layers state no terms. Not published. |
| Cook County Assessor sales, characteristics and parcels | No license stated on the datasets; [county terms](https://www.cookcountyil.gov/terms-use) give no warranty. Confirm reuse before hosting publicly. |
| Chicago community areas | [Data terms of use](https://www.chicago.gov/city/en/narr/foia/data_disclaimer.html): the required disclaimer is in the map credits; users indemnify the City, which may require display to stop. |
| Philadelphia transfers, properties and planning districts | City of Philadelphia license: rights reserved, no warranty. The [published terms](https://github.com/CityOfPhiladelphia/terms-of-use) for City GIS data require agreement, including indemnification, before download or sharing. The API has no acceptance step. Review and accept, or remove the city, before hosting. |
| Washington, DC CAMA, owner polygons and neighborhood clusters | CC BY 4.0, District of Columbia. |
| Milwaukee sales, parcels and neighborhoods | CC BY, City of Milwaukee. |
| Detroit sales and parcels | City states the data can be re-used and redistributed. Not published. |
| Inter font, Lucide icons | [Inter license](../app/globe/inter-license.txt), [Lucide license](../app/globe/lucide-license.txt). |
| Geometry code derived from JTS | [License notice](../internal/geo/LICENSE-JTS.txt). |

Original publications and data retain their providers' terms. The project stores derived aggregates and source links.

## Brazil: transfers and values

A separate adapter per city is more credible than combining incompatible ITBI (real estate transfer tax) fields; the relevant date and value depend on the publisher.

| Source and status | Observation | Use and exclusions |
|---|---|---|
| [Porto Alegre ITBI](https://dadosabertos.poa.br/dataset/itbi) and [dictionary](https://dadosabertos.poa.br/dataset/dd8ee5be-06f4-4107-a3bf-5e15aebba6c1/resource/b0fe9643-82bb-4b91-be26-b6292b7aeac7/download/dicionario-de-dados.pdf). Reviewed | Monthly revisions of yearly ZIPs, semicolon CSV. Registry zone and matrícula, payment date, guide number, transferred share. | Exclude bundled guides. The tax base can span multiple units and is not a verified price. Status values differ from the dictionary. |
| [Belo Horizonte ITBI](https://dados.pbh.gov.br/dataset/itbi-relatorios). Reviewed | Settlement date, declared amount, tax base, acquired area and fraction, finish, lot size; 2008 onward. | No verified unit ID. Tax base and declared amounts can diverge sharply. |
| [São Paulo Finance](https://prefeitura.sp.gov.br/web/fazenda/w/acesso_a_informacao/31501). Catalog | Monthly sheets in annual files from 2006, published by payment month. | Check cadastral key, transaction nature, shares, declared value against tax base and corrections. Excludes rural properties and PPI payments. 2019–21 files have been reissued. |
| [Recife ITBI](https://dados.recife.pe.gov.br/api/3/action/package_search?q=itbi). Reviewed | Annual CSVs with date, neighborhood, floor area, type, SFH and appraisal. | Appraisals only; no reliable unit key or paid price, so no address-based resale matching. |
| [BCB IVG-R, SGS 21340](https://dadosabertos.bcb.gov.br/dataset/21340-indice-de-valores-de-garantia-de-imoveis-residenciais-financiados-ivg-r). Reviewed | Monthly financed collateral index, 2001 onward. | National comparison only. Lending selection, appraisals and smoothing. |
| [São Paulo permit reports](https://prefeitura.sp.gov.br/web/licenciamento/w/servicos/156417). Catalog | SISSEL, Aprova Digital and Aprova Rápido. | A permit is permission; completion needs other evidence. |

A registry partnership could confirm arm's-length transfers without exposing CPF, names or addresses. [CIB and IBS/CBS law](https://www.planalto.gov.br/ccivil_03/leis/lcp/lcp214.htm) (articles 59 and 251) does not establish speculative intent or grant public access to an ownership graph.

## Brazil: household capacity

| Source and status | Use and exclusions |
|---|---|
| [PNAD Contínua](https://www.ibge.gov.br/estatisticas/sociais/trabalho/17270-pnad-continua.html), [SIDRA 6821](https://servicodados.ibge.gov.br/api/v3/agregados/6821/metadados). Reviewed metadata | Income and tenure with survey weights. Do not assign neighborhood averages to individuals. |
| [Fundação João Pinheiro](https://fjp.mg.gov.br/deficit-habitacional-no-brasil/). Reviewed | Annual deficit components with lag. Municipal results on that page refer to 2010. |
| [FipeZAP](https://www.fipe.org.br/pt-br/indices/fipezap/). Reviewed | Asking prices and rents from portal samples; composition changes. |
| [BCB SGS](https://dadosabertos.bcb.gov.br/api/3/action/package_search?q=taxa%20m%C3%A9dia%20de%20juros%20financiamento%20imobili%C3%A1rio). Reviewed | Series 20774 (directed household housing finance), 20773 (regulated), 20772 (market). Averages cannot price a contract. |
| [Minha Casa, Minha Vida data](https://dadosabertos.cidades.gov.br/api/3/action/package_show?id=dados-do-programa-minha-casa-minha-vida-pmcmv) and [program guidance](https://www.gov.br/cidades/pt-br/acesso-a-informacao/acoes-e-programas/habitacao/programa-minha-casa-minha-vida/mcmv-fgts). Catalog | Contracted, handed over and occupied are different states. |
| [IPCA](https://servicodados.ibge.gov.br/api/v3/agregados/1737/metadados), [SINAPI](https://www.ibge.gov.br/estatisticas/economicas/precos-e-custos/9270-sistema-nacional-de-pesquisa-de-custos-e-indices-da-construcao-civil.html). Reviewed | Deflator and construction costs. Neither measures land value or rehabilitation budgets. |

## Brazil: vacancy and use

| Source and status | Use and exclusions |
|---|---|
| [SIDRA 9866](https://apisidra.ibge.gov.br/values/t/9866/n1/all/n6/3550308/v/13063/p/2022/c3/all), [municipal geometry](https://servicodados.ibge.gov.br/api/v3/malhas/municipios/4314902?formato=application/vnd.geo+json). Reviewed | 2022 census, vacant (487) and occasional use (486). Needs an all-dwelling denominator for rates. |
| [São Paulo CEPEUC](https://prefeitura.sp.gov.br/web/licenciamento/w/desenvolvimento_urbano/funcao_social_da_propriedade/172133), [November 2026 register](https://prefeitura.sp.gov.br/documents/d/licenciamento/tab-site_cepeuc_novembro_2026-xlsx). Reviewed | Distinguish expiry, suspension, cancellation and tax action, and land from buildings. Do not publish a property watchlist. |
| [Imóvel da Gente](https://www.gov.br/gestao/pt-br/assuntos/patrimonio-da-uniao/imoveldagente). Catalog | Federal asset destinations; no open occupancy feed verified. |
| [Inside Airbnb](https://insideairbnb.com/get-the-data/). Catalog | [Unavailable dates](https://insideairbnb.com/data-assumptions/) include blocked dates; listings can be duplicated or seasonal. Does not count homes removed from long-term use. |
| [MapBiomas](https://plataforma.mapbiomas.org/projects/mapbiomas/brazil), utility partnerships. Lead | Never infer occupancy from imagery or a household meter. |

## United States: sales and ownership

| Source and status | Observation | Use and exclusions |
|---|---|---|
| [NYC Finance annualized](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page) and [rolling sales](https://www.nyc.gov/site/finance/property/property-rolling-sales-data.page). Reviewed | Borough, block, lot, class, units, date, amount; headers differ. | Filter nominal amounts. Cooperatives share lots. Lot splits, class changes and related parties remain. |
| [ACRIS](https://www.nyc.gov/site/finance/property/acris.page), [Master](https://data.cityofnewyork.us/api/views/bnx9-e6tj), [Legals](https://data.cityofnewyork.us/api/views/8h5j-fqxa). Reviewed schemas | Join on `document_id`; one document can map to many lots. | Do not count a document price once per lot. |
| [Philadelphia transfers](https://opendataphilly.org/datasets/real-estate-transfers/). Catalog | Documents since December 1999. | Documents are not purchases. |
| [FHFA HPI](https://www.fhfa.gov/data/hpi/datasets). Reviewed | Method varies by product. | A repeat-sales index is not resale frequency. |
| [Redfin investor studies](https://www.redfin.com/news/data-center/investor-home-purchases/). Reviewed | Business-name and deed-code proxies for selected metros. | Trusts, small firms and large funds can overlap. |

No reviewed source establishes the [§1001 exceptions](https://www.govinfo.gov/content/pkg/PLAW-119publ101/pdf/PLAW-119publ101.pdf). Several states limit public price disclosure.

## United States: borrowing, inventory and availability

| Source and status | Use and exclusions |
|---|---|
| [Freddie Mac PMMS](https://www.freddiemac.com/pmms). Reviewed | National fixed-rate benchmarks. Taxes, insurance and closing costs are local. |
| [ACS](https://www.census.gov/programs-surveys/acs/news/data-releases/2025/release.html) and [PUMS](https://www.census.gov/programs-surveys/acs/microdata.html). Catalog | Income, burden and tenure tables. Preserve margins of error; overlapping five-year estimates cannot support monthly updates. |
| [HMDA](https://ffiec.cfpb.gov/). Lead | Loan applications; misses cash purchases, and an investment loan does not prove speculation. |
| [FHFA NMDB](https://www.fhfa.gov/data/nmdb), [Freddie Mac loan data](https://www.freddiemac.com/research/datasets/sf-loanlevel-dataset). Catalog | Covered mortgages only. Avoid reidentification. |
| HUD [Fair Market Rents](https://www.huduser.gov/portal/datasets/fmr.html), [income limits](https://www.huduser.gov/portal/datasets/il.html), [LIHTC](https://www.huduser.gov/portal/datasets/lihtc.html). Catalog | Program benchmarks, not live offers. |
| [HVS](https://www.census.gov/housing/hvs/data/histtabs.html), [ACS B25004](https://api.census.gov/data/2024/acs/acs5/groups/B25004.json), [NYCHVS](https://www.nyc.gov/site/hpd/about/research.page). Reviewed | Keep vacancy categories separate and preserve uncertainty. |
| [HUD USPS](https://www.huduser.gov/portal/datasets/usps.html). Catalog, restricted | Registered governmental and nonprofit users only. |
| [Philadelphia vacant property indicators](https://opendataphilly.org/datasets/vacant-property-indicators/). Catalog | Model output, not ground truth. |
| [Building Permits](https://www.census.gov/construction/bps/), [New Residential Construction](https://www.census.gov/construction/nrc/). Catalog | A permitted unit is not yet available. |
| NYC [DOB permits](https://data.cityofnewyork.us/api/views/ipu4-2q9a), [occupancy certificates](https://data.cityofnewyork.us/api/views/bs8b-p36w), [HPD violations](https://data.cityofnewyork.us/api/views/wvxf-dwi5). Reviewed schemas | Reporting intensity affects violations; a certificate is not a move-in. |
| [NYC short-term rental register](https://data.cityofnewyork.us/d/abkk-hidd). Reviewed | Status totals only, no comparable decade. |
| [TIGER/Line](https://www.census.gov/geographies/mapping-files/time-series/geo/tiger-line-file.html), [HUD crosswalks](https://www.huduser.gov/portal/datasets/usps_crosswalk.html). Catalog | ZIP, ZCTA, neighborhood and tract cover different populations. |

## Data handling rules

1. Record publisher, URL, retrieval time, observation dates, checksum, rights and known exclusions for each source. Keep raw files outside Git, access-controlled, with a deletion schedule.
2. Keep reported price, tax base, appraisal and asking price in separate fields. Report unmatched keys and schema changes as aggregate counts.
3. Publish area-period measures with definition, numerator, denominator, unit, coverage, uncertainty and provenance. Distinguish zero, missing, stale, suppressed and inapplicable. Suppress small or reconstructible groups.
4. Keep underlying records out of the browser.
5. Request statistics before microdata. Document lawful basis, purpose, access limits and deletion under applicable Brazilian and US rules. Never send household budgets to analytics or use individual records to select buyers or tenants.
