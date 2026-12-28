const test = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const vm = require("node:vm");
const sources = ["concepts/snapshot.js","habitat/groups.js","habitat/model.js","habitat/city.js"];
const api = vm.runInNewContext(sources.map(file => readFileSync(join(__dirname,file),"utf8")).join("\n")+
  "\n({scenario,replay,ledger,priceAt,realChange,housingData,groups,makeCity,localMetrics,miniature})");
const baseline = api.scenario({bid:85,premium:10,tax:0,limit:60});
const policy = api.scenario({bid:85,premium:10,tax:0,limit:20});

test("all nine original auctions are reproducible with adjustable bids", () => {
  for (const [limit,bid,owners,change] of api.housingData.bids) {
    const result = api.scenario({limit,bid,tax:0,premium:10});
    assert.equal(result.owners,owners);
    assert.equal(Math.round(100*(result.price/baseline.price-1))||0,change);
    assert.equal((api.miniature(owners).match(/fill="#55dfbb"/g)||[]).length,owners);
  }
});

test("purchase duty lowers the offer and collects revenue only from investors who win", () => {
  const result = api.scenario({limit:60,bid:85,tax:20,premium:10});
  assert.ok(result.owners>baseline.owners);
  assert.ok(Math.abs(result.duty-result.price*(100-result.owners)*.2)<1e-6);
  assert.equal(api.scenario({limit:0,bid:85,tax:20,premium:10}).duty,0);
});

test("replay respects adoption and coverage, using historical real prices", () => {
  const rows=api.replay(2008,80,baseline,policy);
  assert.equal(rows[0].observed,api.priceAt(1995));
  assert.ok(rows.every(r=>r.year>=2008||r.modeled===r.observed));
  assert.ok(Math.abs(rows.at(-1).modeled/rows.at(-1).observed-.92)<1e-9);
  assert.ok(api.replay(1995,0,baseline,policy).every(r=>r.observed===r.modeled));
});

test("resale ledger balances even with a shortfall", () => {
  for (const year of [1995,2015]) {
    const r=api.ledger(api.priceAt(2026),api.priceAt(year),40000,5);
    assert.equal(r.residual>0,year===1995);
    assert.ok(Math.abs(r.costs+r.initial+r.residual+r.improvements-r.value)<1e-5);
  }
});

test("aggregate records separate markets and respect reporting thresholds", () => {
  assert.equal(new Set(api.groups.map(row=>row[0])).size,3);
  assert.equal(api.groups.length,61);
  for(const [,year,pairs,above,,,,,change] of api.groups) {
    assert.ok(year<2025 && pairs>=10 && pairs>=above && Number.isFinite(change));
  }
});

test("generated buildings have stable IDs and physically possible percentage changes", () => {
  const city=api.makeCity(0);
  assert.equal(new Set(city.towers.map(t=>t.id)).size,city.towers.length);
  const growth=api.realChange(0,1986,2026);
  for(const t of city.towers) assert.ok(api.localMetrics(t,2026,1986,growth)[0]>-100);
});
