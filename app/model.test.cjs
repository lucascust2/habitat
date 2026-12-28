const test = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const { period, budget } = require("./model.js");

const data = JSON.parse(readFileSync(join(__dirname, "pilot.js"), "utf8")
  .replace(/^const pilot = /, "").replace(/;\s*$/, ""));

test("annual shares use pooled counts with complete coverage", () => {
  const x = period(data.br, 2025, "year");
  assert.equal(x.total, 12876);
  assert.equal(x.count, 553);
  assert.equal(x.rate.toFixed(2), "4.29");
  assert.equal(period(data.us, 2026, "short"), null);
  const partial = { ...data.us, "2025 Q1": { total: 0, short: 0 } };
  assert.equal(period(partial, 2025, "short"), null);
});

test("Brooklyn direction depends on the interval", () => {
  const change = key => period(data.us, 2025, key).rate - period(data.us, 2024, key).rate;
  assert.ok(change("short") > 0);
  assert.ok(change("year") < 0);
});

const loan = { income: 6000, price: 320000, cash: 20000, rate: 7.21, extras: 300, share: 30 };

test("price ceiling and monthly outlay are inverses", () => {
  const { payment, ceiling } = budget(loan);
  assert.equal(payment.toFixed(2), "2338.40");
  assert.ok(Math.abs(budget({ ...loan, price: ceiling }).gap) < 0.0001);
});

test("zero interest, all cash and infeasible carrying costs", () => {
  assert.equal(budget({ ...loan, rate: 0, price: 380000 }).payment, 1300);
  assert.equal(budget({ ...loan, cash: 400000 }).payment, 300);
  assert.equal(budget({ ...loan, extras: 1900 }).ceiling, 0);
});

test("partial years require like-for-like periods and exclude Q4", () => {
  assert.equal(period(data.br, 2026, "year"), null);
  assert.equal(period(data.br, 2026, "year", 3).count, 622);
  assert.equal(period(data.br, 2025, "year", 3).total, 9542);
  assert.equal(period(data.us, 2026, "year", 3).total, 1328);
  assert.equal(period(data.us, 2026, "short", 3).count, 26);
});
