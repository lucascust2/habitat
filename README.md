# Homes for Living

**Why do homes cost so much more than inflation explains, and which rules could close the gap?**

An independent research project on housing in Brazil and the United States. It starts from the gap between home prices and inflation. Land, credit, supply, construction costs and investor demand can all take part. Attributing any share to one of them requires separate causal evidence, and the project has not produced such an estimate.

[Watch the 90-second demo](demo/habitat-90s.mp4).

## Habitat, the housing observatory

[Habitat](docs/globe.md) is a browser application that opens in Pinheiros, São Paulo, and reads in English, Brazilian Portuguese or Spanish. It shows:

- inflation-adjusted price histories for 25 Brazilian city series, 410 US metro series, 88 São Paulo districts and 170 NYC neighborhoods (four of them without a 2026 result);
- estimated prices for individual buildings in São Paulo and New York, with the monthly income needed to buy;
- a [price breakdown](docs/city-evidence.md) covering land, rent, pay, construction, financing, vacancy and investor activity;
- **What if?**, which compares [five published policy ranges](docs/policies.md) on synchronized maps.

A price history must span at least ten years. Buildings under ten years old can qualify with two dated estimates since construction. Estimates carry [substantial error](docs/globe.md#building-estimates).

## Run it

Requires Node.js 22.18 or later and a browser with WebGL 2.

```sh
npm ci
npm run dev
```

Open the local address printed by Vite. `npm run build` and `npm run preview` produce and serve a static production build. No public deployment is configured.

## Repository layout

| Path | Contents |
|---|---|
| [app/globe](app/globe/) | TypeScript web application, translations and aggregate data |
| [cmd/research](cmd/research/main.go) | Go command that rebuilds the datasets |
| [internal](internal/) | Data pipeline packages |
| [research](research/README.md) | Source manifests, database schema and study notes |
| [docs](docs/) | Product, methods, findings and open questions |

## Documentation

- [Application and methods](docs/globe.md)
- [Building estimates and price breakdown](docs/city-evidence.md)
- [Policy scenarios](docs/policies.md)
- [Research findings](docs/research.md)
- [Source catalog, rights and attribution](docs/data.md)
- [Open questions, decisions and next tests](docs/memory.md)

To update data from any source, follow [updating a dataset](research/README.md#updating-a-dataset).

## Test

```sh
npm run typecheck
npm test
go test ./...
npm run build
npm run test:browser
```

The Go tools require Go 1.27 or later. Browser tests need an installed Chrome (or `CHROME_PATH`) and network access for street tiles.

## Contributing

[AGENTS.md](AGENTS.md) sets the working rules. The repository also defines a `housing_researcher` [Codex agent](.codex/agents/housing_researcher.toml).

## Licensing

The code is licensed under [Apache 2.0](LICENSE). Third-party data, fonts, icons and code keep their own terms; see [rights and attribution](docs/data.md#rights-and-attribution).

**FipeZAP data.** Brazilian city price series come from the [FipeZAP index](https://www.fipe.org.br/pt-br/indices/fipezap/), © Fipe (Fundação Instituto de Pesquisas Econômicas), all rights reserved. They are included for non-profit research and education. The Apache 2.0 license does not cover them and grants no right to reuse them; other uses require Fipe's authorization.
