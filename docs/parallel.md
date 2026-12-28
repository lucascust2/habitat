# Parallel City

28 December 2026 · [Open the local concept](../app/parallel/index.html) · [Current handoff](memory.md) · [Session history](history.md)

On macOS run `open app/parallel/index.html`. No backend, network map calls or account required. Drag to pan, zoom, rotate or switch to an overhead view. Use arrow keys on a focused map and Enter to inspect near the center. Click a price or building to inspect it. Play history or select a year. Change the starting year in the legend. **What if?** opens synchronized before and after maps. Back or Escape returns to the single map.

During playback, the timeline advances through each available year. Roof colors blend between annual bands and construction rises gradually. Direct date jumps interpolate only between the two selected dates. Intermediate colors, values and construction timing are visual transitions. Pause settles on the nearest endpoint. Reduced motion keeps the annual steps without interpolation.

## From the map to the investigation

The mission sidebar compares the selected market reference with its inflation benchmark. On narrow screens the introduction sits above the map. **Read the full story** opens an offline article with indexed prices for both markets from 1995 and the shared auction results. **How to solve it** opens the policy section directly. Its simulation starts with resident priority and keeps the selected neighborhood, camera and dates. The sidebar switches to the scenario selector, assumptions, price change and Back button as the second map enters. Auction scenarios also show resident buyer counts on desktop. On narrow screens the simulation panel sits below the maps. Browsers without view transitions and readers who prefer reduced motion get the same controls immediately.

## Interpretation

The headline shows the change in a market index after inflation. A 100% gap means prices doubled in purchasing power. The share caused by investor demand remains unknown. Land values, credit, construction and changes in the housing available can also affect the gap.

**Roof prices, histories and local differences are fictional.** Contemporary footprints and street geometry come from geographic data. A residential outline represents an example home and may contain multiple units. The [frontend](../app/parallel/app.js) varies the market reference by a fixed starting multiplier and a growth rate derived from coordinates and an outline number. This creates repeatable examples without using sales, owner information, building age or height. Even a new building uses the common starting year as a hypothetical benchmark. Undated buildings stay visible during replay. Later dated buildings disappear and demolished stock is missing.

Each gap equals 100 × (example price / starting-year example price − 1) in constant money. Green covers anything below 10%, including declines. Yellow starts at 10%, orange at 30%, red at 60% and purple at 100%. Gray indicates no residential example.

## Optional comparisons

Inflation only restores each example to its starting price in constant money. The other scenarios apply one percentage change to every example, preserving the same benchmark and color scale. The comparison cards show market references. Roof tags show individual examples.

The [shared auction](../app/habitat/model.js) compares 100 family bids and 60 investor bids for 100 homes with three alternatives. Resident priority caps investor bids at 20. A 20% duty reduces investors' offers within a fixed budget, inspired by [Singapore's published rates](https://www.iras.gov.sg/taxes/stamp-duty/for-property/buying-or-acquiring-property/additional-buyer's-stamp-duty-%28absd%29). Residents only excludes investor bids. The 100th winning bid sets the price, with ties favoring residents. See [auction notes](habitat.md). These simulations hold supply fixed and cannot forecast rents, construction or displacement.

## Sources and scope

Retrieved 28 December 2026 for local research. Review terms before redistribution, especially index-derived data and third-party mirrors. No municipal endorsement or verification of mirror completeness is implied.

- The [market snapshot](../app/concepts/snapshot.js) and [database notes](../research/database.md) cover FipeZAP, IPCA, FHFA and CPI-U. São Paulo uses the 60 m² city asking example in September 2026 reais. The Brooklyn comparison scales the 2025 sample median using the New York metro division index, in 2025 dollars. One- and two-family properties differ from the Brazilian apartment reference. Neither comparison measures local investor effects.
- Pinheiros uses [Microsoft Global ML Building Footprints](https://github.com/microsoft/GlobalMLBuildingFootprints) (ODbL, Brazil quadkey 210311121, February 2026 release) plus the Pinheiros parcel archive, IPTU 2026 and January to August 2026 ITBI payment sheets from [community mirrors](https://github.com/imobsp/itbi-sp/releases). Direct [city downloads](https://prefeitura.sp.gov.br/web/fazenda/w/acesso_a_informacao/31501) timed out during the feasibility check. The 223 qualifying declarations have Pinheiros as the neighborhood, full apartment transfers, purchase type 1 and value over R$10,000. Their median of R$790,000 is context only.
- Of 3,299 mapped São Paulo outlines, 2,080 have a single centroid match on their parcel and 465 have a height assigned to the largest footprint on a shared parcel. Each estimated floor adds 3 m. The municipal corrected year and floor count are lower medians on the parcel. The 754 remaining outlines use a low placeholder. The map crop differs from the wider feasibility sample.
- Park Slope uses [NYC Building Footprints](https://data.cityofnewyork.us/d/5zhs-2jue), [PLUTO](https://data.cityofnewyork.us/d/64uk-42ks) for residential indications and [NYC Finance](https://www.nyc.gov/assets/finance/downloads/pdf/rolling_sales/annualized-sales/2025/2025_brooklyn.xlsx). Of 4,372 cropped outlines, 4,370 have positive roof heights, converted from feet. In the wider query window, 54 sale rows had a class A or B at sale, at least $10,000 and a lot key with one footprint in the extract. The $4,367,500 median is sample dependent. This filter cannot establish arm's-length transactions.
- Street names and lines, land cover and water © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright), ODbL, via [OpenFreeMap](https://openfreemap.org/) and [OpenMapTiles](https://openmaptiles.org/). Local Inter and Lucide licenses are in [Habitat](../app/habitat/).

## Local rebuild

Use `python3 app/parallel/prepare.py /path/to/private/extracts`. The generator needs Python 3, mapbox-vector-tile 2.3.0, openpyxl 3.1.5, pyproj 3.7.1, pyshp 3.2.0 and shapely 2.1.2. Keep raw files outside the repository.

- Save [Brooklyn footprints](https://data.cityofnewyork.us/resource/5zhs-2jue.geojson?$where=within_box%28the_geom,40.678,-73.987,40.665,-73.972%29&$limit=15000) as `bk.geojson`, [PLUTO](https://data.cityofnewyork.us/resource/64uk-42ks.json?$select=bbl,unitsres,yearbuilt&$where=latitude%20between%2040.662%20and%2040.681%20and%20longitude%20between%20-73.990%20and%20-73.969&$limit=30000) as `units` and the 2025 sales file as `bk.xlsx`.
- Use the Microsoft tile as `sp.gz`. From the mirrors above, use `IPTU_2026.csv`, rename `itbi_2026.xlsx` to `mirror.xlsx`, and extract `SIRGAS_SHP_LOTES_62_PINHEIROS.zip` from shapes-sp.zip as `lots.zip`. The code reads only selected byte windows from the 937,865,216-byte sorted IPTU mirror. Recheck block coverage before refreshing any inputs.
- Use decompressed OpenFreeMap MVT files from `https://tiles.openfreemap.org/planet/20261220_080001_pt/14/{x}/{y}.pbf` named `{x}_{y}.pbf`. Use all combinations of x 6066–6067 and y 9295–9296, plus x 4824–4825 and y 6161–6163. The snapshot provider may rotate historical files.
- Regenerate the existing market snapshot via [the previous export](../app/concepts/export.py). Run `node --test app/*.test.cjs` and `python3 -m unittest discover -s research`. Check both maps, all presets, year changes and inspector on wide and narrow screens.
- Next test the footprint links against independent surveyed heights, especially on parcels with multiple buildings. Drop heights from the comparison if the links do not hold. Test whether readers mistake simulated buyers for real observations. The separate [E04 research plan](memory.md) is still needed to estimate a causal premium.
