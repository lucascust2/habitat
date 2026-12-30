# Research data

Source manifests, database schema and study notes. The commands below rebuild datasets with `go run ./cmd/research <command>` (Go 1.27 or later) from inside the repository. Run without arguments to list commands. Raw downloads must stay outside the repository.

| File | Purpose |
|---|---|
| [globe_sources.txt](globe_sources.txt) | Inputs for the map aggregates |
| [history_sources.txt](history_sources.txt), [building_sources.txt](building_sources.txt) | Long local histories and building studies |
| [city_sources.json](city_sources.json) | Price breakdown inputs |
| [housing_sources.txt](housing_sources.txt), [housing.sql](housing.sql), [questions.sql](questions.sql) | [History database](database.md) |
| [footprints](footprints/) | Dated building outlines for Pinheiros and Park Slope |
| [inflation.md](inflation.md) | Inflation comparison study |
| [inputs.txt](inputs.txt) | Municipal files for the repeat-transfer counts |

Manifests pin checksums. NYC CSV digests cover the header and sorted parsed rows, because the API can reorder records.

## Updating a dataset

Publishers revise their files, so updating follows the same steps for every source:

1. Run the build command for the dataset. A revised file stops it and prints the new digest.
2. Open the source and confirm the release is the expected one.
3. Replace the digest for that file in its manifest.
4. Run the command again, review the data diff, then run `npm test` and `go test ./...`.

## Map aggregates

The pipeline needs the history database for its price indices, so build it first.

```sh
inputs=$(mktemp -d)
go run ./cmd/research housing -download "$inputs/market" research/housing.sqlite
go run ./cmd/research refresh -check
```

The database output path must be unused. `refresh` downloads to a temporary directory, or takes `-inputs <dir>` outside the repository to reuse a copy. It rebuilds the aggregates in isolation and runs the data tests. With `-check`, any difference fails; without it, validated changed files are replaced. Stop the dev server first. Recheck the reference month, exclusions, code matches, sample counts, article text and tests after each refresh.

The stages can also run one at a time on a source directory: `markets`, `places`, `new-york`, `sao-paulo` and `roofs` (which takes no argument).

## Building histories and price breakdown

These commands also use `research/housing.sqlite`.

```sh
work=$(mktemp -d)
go run ./cmd/research history "$work"
cmp "$work/history.json" app/globe/data/history.json
cmp "$work/pinheiros-study.json" app/globe/data/pinheiros-study.json
cmp "$work/brooklyn-study.json" app/globe/data/brooklyn-study.json

go run ./cmd/research city-inputs "$work"
go run ./cmd/research city-study "$work"
go run ./cmd/research city-publish "$work"
```

`history` writes the three long-history files into the working directory; review differences before copying them into the app. Footprint order determines local building keys, so regenerate after changes to geometry, ordering or source vintages. `city-study` writes a private `city.sqlite` in the working directory and `city-publish` writes the app summaries and compressed tiles.

## Repeat transfers

```sh
work=$(mktemp -d)
go run ./cmd/research transfers -download "$work/files" "$work/transfers.json"
```

Writes quarterly counts for Porto Alegre apartments and Brooklyn one-family homes and prints the address and arm's-length checks. The rolling NYC file rotates and publishers amend past years, so a later download may not match the manifest.

## Footprint samples

`go run ./cmd/research footprints <dir>` regenerates `footprints/`. The directory holds:

- `bk.geojson`: [NYC Building Footprints](https://data.cityofnewyork.us/resource/5zhs-2jue.geojson?$where=within_box%28the_geom,40.678,-73.987,40.665,-73.972%29&$limit=15000).
- `units`: [PLUTO extract](https://data.cityofnewyork.us/resource/64uk-42ks.json?$select=bbl,unitsres,yearbuilt&$where=latitude%20between%2040.662%20and%2040.681%20and%20longitude%20between%20-73.990%20and%20-73.969&$limit=30000).
- `sp.gz`: [Microsoft Global ML Building Footprints](https://github.com/microsoft/GlobalMLBuildingFootprints), Brazil quadkey 210311121, February 2026 release (ODbL).
- `IPTU_2026.csv` and `lots.zip` (`SIRGAS_SHP_LOTES_62_PINHEIROS.zip` from `shapes-sp.zip`): [community mirrors](https://github.com/imobsp/itbi-sp/releases) of São Paulo municipal data.

In Pinheiros, heights are estimated at 3 m per recorded floor and matches between outlines and parcels have not been checked against surveyed heights. Attribution terms are in the [source catalog](../docs/data.md#rights-and-attribution).

## Atlanta (not published)

`go run ./cmd/research atlanta <dir>` summarizes one- and two-family DeKalb County sales inside Atlanta into `app/globe/data/atl.json`, using `research/housing.sqlite` for price indices. The file is not committed or loaded by the app, because Fulton County, which holds most of the city, publishes no open sales data with date and living area. The DeKalb sales layer also keeps one row per parcel, so earlier sales are lost.

## Neighborhood histories

`go run ./cmd/research neighborhoods <private inputs>` rebuilds `rio.json`, `bh.json`, `recife.json`, `fortaleza.json`, `chicago.json`, `philadelphia.json`, `washington.json` and `milwaukee.json`, and reports Porto Alegre without publishing it. The inputs and checksums are the `rio*`, `bh*`, `recife*`, `poa*`, `fortaleza.csv`, `bairros_*`, `chi-*`, `phl-*`, `dc-*` and `mke-*` lines of `globe_sources.txt`. ArcGIS layer queries are paged into one CSV on download. Raw files contain street addresses, names and, in places, registry numbers: keep them outside the repository.
