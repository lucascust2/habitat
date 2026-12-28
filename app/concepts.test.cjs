const test = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const vm = require("node:vm");

const read = name => readFileSync(join(__dirname, "concepts", name), "utf8");
const { housingData, comparison, series, block } = vm.runInNewContext(
  [read("snapshot.js"), read("illustrations.js"), read("explore.js"),
   "({ housingData, comparison, series, block })"].join("\n")
);

test("September asking example changes sides of the inflation benchmark", () => {
  const early = comparison(1995);
  const late = comparison(2015);
  assert.equal(Math.round(early.price), 732362);
  assert.equal(Math.round(early.base), 341884);
  assert.equal(Math.round(early.gap), 390478);
  assert.equal(late.change.toFixed(1), "-15.9");
  assert.ok(late.gap < 0);
  for (let y = 1980; y <= 2025; y++) {
    const { price, base, gap, change } = comparison(y);
    assert.ok(base > 0 && Number.isFinite(gap));
    assert.ok(Math.abs(base + gap - price) < 1e-6);
    assert.equal(change, series("São Paulo", y).at(-1).change);
  }
});

test("real price charts start at zero and end in September for all six markets", () => {
  assert.equal(Object.keys(housingData.trends).length, 6);
  for (const city of Object.keys(housingData.trends)) {
    for (const y of [2010, 2015, 2019, 2021]) {
      const points = series(city,y);
      assert.equal(points[0].change, 0);
      assert.equal(points.length, 2027 - y);
      assert.equal(points.at(-1).date, 2025.75);
      assert.ok(points.every(p => Number.isFinite(p.change)));
    }
  }
  assert.equal(series("New York", 1995).at(-1).change.toFixed(1), "100.1");
  assert.equal(series("New York", 2015).at(-1).change.toFixed(1), "29.7");
});

test("the 100 flats and nine bidding scenarios follow the uniform price rule", () => {
  assert.equal(block().match(/class="flat"/g).length, 100);
  assert.equal(housingData.bids.length, 9);
  for (const limit of [0, 20, 60]) {
    for (const bid of [70, 85, 97]) {
      const row = housingData.bids.find(([n,b]) => n === limit && b === bid);
      assert.equal(row[2], 100 - limit);
      assert.equal(row[3], Math.round((bid - 100) * (60 - limit) / 60) || 0);
    }
  }
});
