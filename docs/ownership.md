# Home prices, investor demand and access to ownership

Research update, 28 December 2026 · [Database and methods](../research/database.md) · [Queries](../research/questions.sql) · [Earlier explanation](housing.md)

**Our goal is to identify and remove the part of residential prices caused by speculative and investor bids.** This study looks at the consequences for households, including whether a family could buy near work. A person who prefers to rent should also have a secure place to live. A high national ownership rate can conceal young people living with parents, families displaced far from work and households that own a home somewhere else.

## 1. How many renters could afford a reference home?

Imagine that every renter gets the down payment tomorrow. Who earns enough to make the payments?

I used 2025 household income data from [IBGE](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Anual/Microdados/Visita/Visita_1/) and the [US Census Bureau](https://www.census.gov/data/tables/time-series/demo/income-poverty/cps-hinc/hinc-01.html). I paired them with end-of-2025 prices and rates because that is the latest full income year in the database. Each household gets 30 years to pay, puts 20% down and spends at most 30% of gross income on principal and interest. These choices are illustrations, not mortgage approval rules.

| Reference home | Price | Deposit assumed available | Monthly income needed | Share of renter households with enough income |
|---|---:|---:|---:|---:|
| São Paulo, 60 m² at city average asking price | R$713,818 | R$142,764 | R$17,102 | 13% |
| Belo Horizonte, same size at local asking price | R$639,977 | R$127,995 | R$15,333 | 15% |
| US, national median new house sold in December | $429,100 | $85,820 | $6,971 | 35–39% |

This measures the ability to pay for **one reference home**. There may be cheaper homes, different terms and local programs. Insurance, condominium fees, maintenance, taxes, debts and the difficulty of saving the deposit are excluded. US incomes come in bands, hence the range. The Brazilian samples include 723 renting households in São Paulo and 439 in Belo Horizonte, weighted to represent local renters. These three examples cannot rank the countries.

### What if we could eliminate a huge amount of the price?

I kept the same renters and changed the price or the interest rate. The lower rate is the December 2019 observation for that country. No claim is made that investors caused the difference or that a ban would achieve it.

| Share clearing the payment test | São Paulo | Belo Horizonte | US |
|---|---:|---:|---:|
| 2025 reference | 13% | 15% | 35–39% |
| Price down 20% | 17% | 22% | 45–48% |
| Price down 30% | 21% | 26% | 51–55% |
| Same price, 2019 rate | 19% | 25% | 48–51% |
| Price down 20% and 2019 rate | 24% | 34% | 55–59% |

The strongest conclusion is about scale. Even an unusually large 30% reduction still leaves about four out of five São Paulo renter households below the income needed for this example. Eliminating speculative bids could help without making broad ownership possible by itself.

We can also work backward. At December 2025 rates, what price could the indicated share cover under the same assumptions?

| Illustrative target | São Paulo | Belo Horizonte | US |
|---|---:|---:|---:|
| Half of renter households | R$209,000 | R$250,000 | $308,000–333,000 |
| Four out of five | R$104,000 | R$104,000 | $103,000–128,000 |
| Nine out of ten | R$64,000 | R$67,000 | $51,000–77,000 |

These are financing limits from the income distribution. A safe home near employment may cost more to produce. To close that gap, someone has to provide land, lower costs, subsidize financing or pay part of the price. Simply requiring sellers to accept those limits could stop construction.

**A concrete alternative for São Paulo.** At R$250,000 and 10.78%, about 46% clear the income test. At R$250,000 and 5%, about 68% do. At R$200,000 and 5%, about 77% do, with R$40,000 down and roughly R$848 a month. These are scenarios. We have no evidence that enough homes are available at these prices near jobs or that those families have the deposit. A subsidized loan also has a funding cost. [Minha Casa, Minha Vida](https://www.gov.br/cidades/pt-br/acesso-a-informacao/acoes-e-programas/habitacao/programa-minha-casa-minha-vida/mcmv-fgts) already combines discounts and cheaper credit under income, location, underwriting and property-value rules. The large reference apartment above exceeds multiple program limits.

**Could someone actually build it for R$200,000?** The [IBGE SINAPI state construction average](https://apisidra.ibge.gov.br/values/t/2296/n3/31,35/v/48/p/all) for São Paulo in December 2025 was R$1,989.49 per m². Multiplying by 60 gives R$119,369. That leaves about R$80,631 for the unit's share of land, common areas, approvals, financing, infrastructure and everything else. For a hypothetical R$1 million site split among ten homes, land alone takes R$100,000 each. With 25 homes it takes R$40,000 each, leaving R$40,631. More floors can also cost more to build. This is a first feasibility check using a state average, without a design, site appraisal or construction quote. At the R$104,000 income target even the simple construction allowance exceeds the price. Public land by itself may be insufficient.

## 2. Were the 1980s and 1990s actually cheaper?

I compared the [São Paulo historical asking-price series](https://downloads.fipe.org.br/indices/fipezap/historico-fipezap-01.xlsx) to [US and New York repeat-property indices](https://www.fhfa.gov/data/hpi/datasets). The final common quarter ends in September 2026. Each number shows how far prices rose above or below consumer inflation from December of the given year.

| Starting year | São Paulo | New York metro division | United States |
|---|---:|---:|---:|
| 1980 | +26% | +211% | +77% |
| 1985 | +64% | +106% | +80% |
| 1990 | +227% | +77% | +73% |
| 1995 | +114% | +100% | +72% |
| 1999 | +104% | +79% | +60% |
| 2008 | +50% | +14% | +30% |
| 2015 | −16% | +30% | +40% |
| 2019 | −6% | +20% | +24% |

São Paulo has unusually large swings around hyperinflation. The earlier index comes from archived ads. The sample changed as listings moved online. These are three distinct series. Brazil's broader financed-home appraisal measure starts in 2001. It rose 89% above inflation from December 2001 to September 2026 and was nearly flat in real terms starting in December 2019.

**What does that mean in money?** In November 2026, the latest available month for both price examples, a 60 m² apartment at São Paulo's city average advertised price was about R$737,387. Back-calculating from that price along the index and then following only inflation from December 1995 gives R$343,595. The R$393,792 difference includes everything that changed. A US new house at the [December 1995 median](https://www.census.gov/construction/nrs/xls/price_cust.xlsx) of $138,600 becomes $303,421 following inflation. The November 2026 median was $411,800. New homes can differ in location, size and quality.

We tested the same question a second way by matching older homes across two records. Their approximate construction dates and sizes stay fixed. Each earlier observation is from 2008–12, the later one from January–November 2026.

| Construction years | BH apartments | Staten Island one-family houses |
|---|---:|---:|
| 1980–89 | +18.5% (252 pairs) | +25.7% (28 pairs) |
| 1990–99 | +16.2% (428 pairs) | +24.7% (22 pairs) |

For BH houses built in 1980–99 we found only 17 pairs, with a much higher median increase of 68.7%. Brooklyn had too few houses of these vintages for this comparison. The municipal files do not give us original 1980s purchase receipts. The public record history starts in 2008 for BH and 2003 for NYC. Renovations and transfers within families can remain in the sample.

### How much did location add? Can prices rise forever?

There is no fixed ceiling on the amount in currency. In purchasing-power terms there are genuine limits. Buyers need financing, renters have income limits, and people can share a home, move or decide a commute is worth it. Wealthier newcomers can replace local households. That means prices can become unaffordable to many residents well before the market runs out of buyers.

- **Land.** For BH vacant urban lots of 300–450 m², the median declared amount rose from R$103,486 in 2008 to R$377,896 in January–November 2026, both in December 2025 reais. Among 21 groups sharing neighborhood and recorded zoning, all 21 had higher declared prices per m². The middle ratio was 4.13 using declarations and 3.03 using tax bases. Starting in 2019, the ratios were only 1.03 and 0.995. The early increase is the stronger finding. We could not establish identical building rights, utilities or lot boundaries across years.
- **Transit.** [Researchers studying New York's Second Avenue Subway](https://www.nber.org/papers/w26789) estimated an 8% property-price increase and found shorter commutes. On an $800,000 building that would mean $64,000. [Loft's analysis of 307,530 listings near São Paulo's Yellow Line](https://portal.loft.com.br/proximidade-com-metro-valoriza-imoveis-em-sao-paulo-dados-loft/) found about 4% lower prices per extra 500 meters on average in 2019–22, with the pattern reversing at some stations. The São Paulo comparison can also reflect differences among buildings and neighborhoods. Neither percentage applies to every address.
- **The cost of leaving.** In September 2026, 60 m² at average asking prices was about R$732,362 in São Paulo, R$523,916 in Osasco and R$452,506 in Guarulhos. If a move adds one hour per workday, that costs 220 hours a year at 220 days. Compare the savings with transport, childcare, lost time and job access. These are different city averages and an assumed commute. They do not establish why households moved.
- **Reversals.** From December 2006 to December 2012 the New York division fell 27% after inflation. São Paulo declined 22% in real terms from December 2014 to September 2026. Falling real prices can coexist with painful monthly payments.

A practical way to estimate the value of a location change is to compare similar homes near and just outside a new station's walking area, measure their trends before the announcement, and track sales, rents and travel times afterward. Exclude major renovations and check changes in building rights. A premium that already existed before the station is weak evidence of what the station caused.

## 3. What if investors buy 60 of 100 apartments?

There is a real source for the often-repeated 60% number. [A 2025 paper](https://lares.architexturez.net/system/files/lares-2025-114.pdf) attributes it to [Monique Genari's USP dissertation](https://teses.usp.br/teses/disponiveis/3/3153/tde-23052024-084803/publico/MoniqueGenariCorr24.pdf). I checked the original survey. Genari surveyed **127 studio residents** in 2023 using a convenience sample. She reports that 70% rented. Among renters, 76% wanted to buy a home, 29% said they could buy their current studio, 47% said they could not and 24% were unsure (pp. 133, 176–178, 189–190). I could not substantiate a citywide investor purchase share from this work. People renting today and the motives of original buyers are different measurements.

**Start with an already completed building.** One person buys 60 apartments and leases them long term. Forty households buy the apartments where they live. All 100 can be occupied. Yet one owner controls renewal decisions and future sale timing for most households, subject to leases and local law. The owner receives the remaining rental income and any appreciation and bears vacancy, financing, repair and loss risk. Tenants pay for the use of a home without acquiring the owner's equity. Concentrated control can matter even when that owner never plans to resell.

If owner-occupiers have priority for 80 units and 40 more households can finance a purchase, 80 families become owners and 20 apartments remain for rent. If the extra 40 buyers were local renters, they also free 40 rentals elsewhere. If they move from elsewhere, that offset may vanish. Local rental pressure depends on **who buys and where they came from**. One landlord holding 60 apartments also has different bargaining power from 60 independent landlords, especially if renters have few other options in the area.

**Before construction**, the outcome can change. If only 20 additional families have the money, the developer may have 20 unsold apartments, build just 80, redesign the project or cancel. Investor presales may help finance construction. On the other hand, a developer catering to short-term rentals may choose small studios instead of homes families need. The tradeoff is between how many homes exist, who can buy them and whether the homes fit residents.

### I ran a bidding experiment

In a simulated building of 100 completed homes, 60 investor bids win initially. Limit investors to 20 winning bids. All units sell at the lowest winning price. The price effect depends on the offers from families previously pushed out.

| How much the 100th family can offer relative to today's price | Families owning before and after | Modeled price change |
|---|---:|---:|
| 97% | 40 to 80 | −2% |
| 85% | 40 to 80 | −10% |
| 70% | 40 to 80 | −20% |

This is arithmetic under [invented bids](../research/ownership.py), not an empirical range. The main lesson is that residents can gain many ownership opportunities even when prices barely move. The investor share alone cannot tell us the discount. We would need prices offered by losing resident buyers, information about financing and evidence about what would have been built.

## 4. Can we separate speculation from the other costs?

The same São Paulo 60 m² example in December 2025 cost R$713,818 at average asking prices. Three approaches produce different answers.

| Benchmark | Result | Interpretation |
|---|---:|---|
| Follow consumer inflation from December 2019 | R$750,018 | The actual asking amount was lower. |
| Preserve the ratio to local mean worker pay from 2019 | R$780,163 | Earnings grew faster than the asking price in this period. |
| Assume flat real net rent forever | R$601,815–902,723 | At R$3,761 asking rent per month, 20% operating costs and a required real return of 6% to 4%. |

At a 5% required return, the rental calculation gives R$722,179. With 30% expenses instead of 20%, it gives R$631,906. Neither tells us the precise amount that would disappear without speculation. Expensive rent alone can support a high sale price. From 2019 to September 2026, São Paulo advertised rents rose 13.7% after inflation. BH rents rose 51%.

Why did ownership still feel harder? For two mean São Paulo earners, the modeled payment rose from R$2,874 per month in 2019 to R$5,131 in 2025. At 2019's rate, the new price would have cost R$3,807. The other R$1,324 per month comes from the rate change in that calculation. The same exercise for a US median-income household and the December median new home goes from $1,219 to $1,588 at the original rate and $2,091 at the new rate. Different assumptions about deposits or loan type change the amounts.

**Working conclusion.** I see a case for protecting ownership access regardless of how much appreciation was speculative. I found no defensible percentage of today's price caused by speculation and no evidence that it is always the largest obstacle. Survey evidence, rental cash flow, land scarcity and financing tell us why restricting investors alone could fall short.

## 5. What governments achieved and what to adopt

### China and Singapore reached high ownership in different ways

[An IMF study using Chinese censuses and household surveys](https://www.elibrary.imf.org/view/journals/001/2026/193/article-A001-en.xml) explains how roughly 90% ownership nationally can coexist with difficulty buying where jobs are. In 2020, about 42% of urban households occupied market-purchased homes. Roughly another 40% lived in older arrangements such as privatized former work-unit housing or self-built homes. There were 61.7 million urban renter households. A household can own a rural home and rent in a city. China expanded ownership on a huge scale. Those figures do not establish that a young migrant can afford a home in the city where they work.

[Singapore's official 2025 survey](https://www.singstat.gov.sg/files/29bce4c5-9d5d-4833-acb9-3ba8742f5adb.pdf) reports 91.2% owner-occupation among resident households and 77.2% living in HDB housing. Many public flats involve [long leases](https://www.hdb.gov.sg/-/media/hdb-pulse/reports/annual-reports-and-financial-statements/HDB-KeyStats-2026.pdf). Singapore combines subsidized construction with [minimum occupancy periods](https://www.mnd.gov.sg/our-work/housing-a-nation/bto-classification) of five years for new Standard flats and ten for Plus and Prime. Plus and Prime owners cannot rent out the whole flat even after that period. Eligible exceptions and resale conditions matter. [Singapore citizens generally face an extra 20% purchase duty on a second home and 30% from the third](https://www.iras.gov.sg/taxes/stamp-duty/for-property/buying-or-acquiring-property/additional-buyer's-stamp-duty-%28absd%29). Those policies coexist with high ownership. The survey does not isolate the contribution of the tax.

### Taxes and restrictions target different behavior

- **Canada.** British Columbia [raised its tax](https://www2.gov.bc.ca/gov/content/taxes/speculation-vacancy-tax/how-tax-works/tax-rates) for the 2026 use year to 1% of assessed value for affected Canadian citizens and permanent residents outside the untaxed worldwide earner group, and 3% for affected foreign owners and untaxed worldwide earners. It covers designated areas. [Qualifying tenancy for at least six months](https://www2.gov.bc.ca/gov/content/taxes/speculation-vacancy-tax/exemptions-speculation-and-vacancy-tax/individuals/tenancy-requirements) can exempt a home. A landlord with many occupied units can qualify. Separately, a [Vancouver city tax evaluation](https://cdhowe.org/publication/ripple-effects-impact-empty-homes-tax-housing-market/) found less vacancy and no detectable average rent effect.
- **Netherlands and Beijing.** The [Dutch restrictions](https://sites.google.com/view/matthijskorevaar/research) shifted purchases toward first-time buyers with a weak positive price effect and fewer opportunities for lower-income newcomers. [Beijing's wider purchase rules](https://dspace.mit.edu/handle/1721.1/111622) reduced estimated resale prices 17–24% and transaction volume 50–75% during the study window. Neither experiment establishes the effect of a universal two-home cap.
- **England and Wales.** A [conference study](https://eres.architexturez.net/system/files/P_20230714185823_4500.pdf) of the additional three percentage point transaction tax estimated about 2% lower prices and 6% higher rents for affected buy-to-let housing, relative to separate comparison groups. The authors infer buy-to-let from a rental within a year. The results depend on that classification. They are not a national forecast for Brazil.
- **US.** [Redfin](https://www.redfin.com/news/investor-report-q1-2026/) classified 19% of Q1 2026 purchases across 39 metros as investor purchases. That proxy includes smaller firms and some trusts. [Federal Reserve researchers](https://www.federalreserve.gov/econresdata/feds/2015/files/2015084pap.pdf) found a five percentage point greater large buy-to-rent share associated with two percentage points more appreciation in 2012–14. [Another study](https://www.philadelphiafed.org/-/media/frbp/assets/working-papers/2019/wp19-45.pdf) found shorter post-foreclosure vacancies alongside lower homeownership. The new [federal purchase restriction, section 1001](https://www.govinfo.gov/content/pkg/PLAW-119publ101/pdf/PLAW-119publ101.pdf), is scheduled for January 2027, with a 350-home control threshold among other tests and exceptions. Our results cannot measure its effect.

### Three priorities for Brazil and the US

1. **Reserve homes for people who live in them.** Start where public land, tax relief or subsidized finance is involved. Require a period of owner-occupancy, give resident buyers time to arrange financing and allow hardship exceptions for work, illness and family changes. Audit actual occupancy and common control. For broader investor restrictions, measure first-time purchases, rents, evictions and completed construction together. A two-home limit could include a family with a small inherited share while missing control through companies. Prefer a rule tied to control of existing units and use of public benefits.
2. **Make each public subsidy last through the next sale.** A community land trust can hold the land while the household buys the building. A resale formula lets the seller build some equity while keeping part of the subsidy in the home. A [US study of 58 shared-equity programs and 4,108 properties](https://www.lincolninst.edu/publications/working-papers/tracking-growth-evaluating-performance-shared-equity-homeownership/) found 95% priced affordably for households at or below 80% of local median income, including affordability on resale. Median subsidy depth was 31%. These are selected programs. The explicit tradeoff is less private resale upside in return for lower prices for future buyers.
3. **Build near employment and share the gains from public investment.** Permit more homes on serviced land, use public sites, recover some publicly created land value for housing and finance first purchases within the affordable stock. [São Paulo's transit corridor reform](https://www.aeaweb.org/articles?id=10.1257/pol.20230542) led to more multifamily filings. The study models a 1.6% supply increase and 0.4% citywide price reduction. Brazil's [City Statute](https://www2.camara.leg.br/legin/fed/lei/2001/lei-10257-10-julho-2001-327901-normaatualizada-pl.html) provides tools for development obligations, progressive IPTU after required steps and charges for additional building rights. A [study of Minha Casa, Minha Vida lotteries](https://www.usp.br/nereus/wp-content/uploads/TD_Nereus_11_2019.pdf) found reduced formal employment among beneficiaries in two cities. That does not isolate commute effects, but reinforces why job access belongs in the outcome.

**How to judge success.** Estimate the effect of reducing investor demand on comparable sale prices. Then compare first-time purchases by local income group, deposit years, all-in payments, rental availability, travel time to work, actual move-ins and whether the next buyer can still afford the home. A policy that raises ownership while excluding lower-income households from the city misses the goal.
