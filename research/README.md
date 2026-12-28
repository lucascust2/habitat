# E01 · Can a repeat record support a public alert?

For the later study of historical prices, renter incomes and ownership scenarios, use the [database guide](database.md). This page documents only the earlier repeat-transfer pilot.

**Result on 28 December 2026.** Porto Alegre deserves closer review. The longer-window share rose year over year in all three completed quarters of 2026, peaking at 9.18% in Q1. Brooklyn’s pooled nine-month share slipped. Neither sample establishes intent, profit, causal effects or national prevalence. No warning issued.

| Local sample | Eligible property-days | Prior eligible day 31–365 days earlier | Prior eligible day 31–180 days earlier |
|---|---:|---:|---:|
| Porto Alegre apartments, Jan–Sep 2025 | 9,542 | 358 (3.75%) | 170 (1.78%) |
| Porto Alegre apartments, Jan–Sep 2026 | 9,266 | 622 (6.71%) | 177 (1.91%) |
| Brooklyn one-family homes, Jan–Sep 2025 | 1,313 | 79 (6.02%) | 40 (3.05%) |
| Brooklyn one-family homes, Jan–Sep 2026 | 1,328 | 78 (5.87%) | 26 (1.96%) |
| Porto Alegre apartments, full 2024 | 11,341 | 520 (4.59%) | 201 (1.77%) |
| Porto Alegre apartments, full 2025 | 12,876 | 553 (4.29%) | 228 (1.77%) |
| Brooklyn one-family homes, full 2024 | 1,764 | 110 (6.24%) | 44 (2.49%) |
| Brooklyn one-family homes, full 2025 | 1,767 | 102 (5.77%) | 51 (2.89%) |

**What changed in Brazil.** Between the two nine-month windows, repeats 181–365 days apart increased from 188 to 445. That accounts for 257 of 264 additional repeat records. The shorter share fell year over year in Q3, from 2.48% to 1.87%. Check billing delays and record corrections before attributing this to profitable flips. The January–September longer-window shares in 2022, 2023 and 2024 were 3.61%, 5.03% and 5.06%. The high 2026 reading also exceeds those baselines.

**Sensitivity in the US.** Restricting 2026 records to transfer condition A (arm’s length) gives 76 of 1,299, or 5.85%. Earlier annual files lack that field, so prior-year matches keep their original filters. The 2024–25 full-year direction changes between windows. Different sources, exclusions and housing types make a cross-city ranking inappropriate.

## Reproduce

Use Python 3.10 or later, curl and a private temporary directory. From the repository root on macOS or Linux, run the following. The first step installs one pinned analysis dependency in a temporary environment.

```sh
work=$(mktemp -d)
python3 -m venv "$work/venv"
"$work/venv/bin/python" -m pip install -r research/requirements.txt
"$work/venv/bin/python" -m unittest discover -s research
"$work/venv/bin/python" research/download.py "$work/files"
"$work/venv/bin/python" research/pilot.py "$work/files" "$work/pilot.js"
diff -u app/pilot.js "$work/pilot.js"
```

Expect the Python tests to pass, 13 matches against [the input manifest](inputs.txt), the address checks below and an empty diff. A changed digest can reflect a municipal revision or repackaging. Inspect the source dates and schema before interpreting different results. Never overwrite the recorded output silently. The downloader requires unused output filenames. If a provider blocks scripted access, download the listed public files manually into a fresh private directory with names from the manifest. Delete local records after analysis.

**Replay limit.** The rolling NYC URL rotates and the Brazilian publisher can amend prior years. After the rolling file loses January 2026, exact re-import requires the matching archived release. The importer rejects missing months. The frozen [quarterly aggregates](../app/pilot.js) remain usable offline. For updates, compare the eventual 2026 annual file with the snapshot and record revisions.

## Source and calculation

1. [Prefeitura de Porto Alegre, Secretaria Municipal da Fazenda, ITBI](https://dadosabertos.poa.br/dataset/itbi), CC Attribution. We transformed 2020–26 ZIPs into counts. These are tax payment events. We require a payment date, one row per guide number within the file, apartment use, a 100% transferred share, and positive numeric registry zone and matrícula. Bundles, including an apartment and parking, drop out. We do not count the tax base as a sale price. File year and payment year can differ in both directions. Adding the older and current files to the initial 2022–25 extract added one 2024 property-day and one 2025 property-day. The table incorporates the revision.
2. [NYC Department of Finance, annualized sales](https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page), Brooklyn XLSX 2021–25 plus [rolling sales](https://www.nyc.gov/site/finance/property/property-rolling-sales-data.page) December 2025 through November 2026. Use only January–September 2026 rows from the rolling file. We retained borough 3, class category 01, one residential and zero commercial units, positive block and lot, and recorded amount at least $10,000. This analyst-selected floor removes many nominal transactions. Related-party and distressed sales can remain.
3. Keep only the days with qualifying records per key. Collapse same-day duplicates, sort dates, and compare each day to the immediately preceding eligible day. The 31-day floor reduces quick corrections, also excluding genuine fast resales. A more recent excluded interval does not cause a search further back. Pre-2022 rows contribute history only. Divide repeat days by all eligible days in each reporting period, pooling counts before calculating annual rates.
4. Check raw address text *after* the registry or lot match. In January–September 2026, the Porto Alegre street, number or unit changed in **36/622** longer-window matches. Brooklyn ADDRESS changed in **27/78**. The last row on a duplicate day supplies the text for this diagnostic. Differences can be spelling, unit changes, lot changes or bad matches. Agreement alone cannot validate a sale. No address is written to the output.

## What would justify an alert?

The quarterly chart is a historical description. These files are incomplete for some types of deals and do not support live monitoring. A missing quarter stops the importer. Repeated parcel keys are correlated, so simple independent-trial errors could overstate precision.

For a future pilot, freeze the criteria before looking at a holdout year. Compare the same quarters across years, test 180 and 365 days, measure sensitivity to the price floor, bundles, seasonality, revisions and permit-linked work. Estimate uncertainty by resampling whole property histories. Test multiple-area false alarms before adding geographic detail. Require fresh coverage, a persistent change, independently worsening affordability and human review. If the direction reverses under defensible definitions, show the disagreement and withhold the alert. The example in the app is fictional.

The next falsification test is to reconcile normalized address differences and deed corrections locally, then compare the unexplained repeat share with the unfiltered result. Publish counts and uncertainty only. An adverse finding is a useful outcome.
