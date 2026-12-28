function period(quarters, year, metric, countQuarters = 4) {
  const rows = Array.from({ length: countQuarters }, (_, i) => quarters[`${year} Q${i + 1}`]);
  if (rows.some(row => !row?.total || !Number.isFinite(row[metric]))) {
    return null;
  }
  const sum = key => rows.reduce((acc, row) => acc + row[key], 0);
  const count = sum(metric);
  const total = sum("total");
  return { count, total, rate: count / total * 100 };
}

function budget({ income, price, cash, rate, extras, share }) {
  const r = rate / 1200;
  const factor = r ? r / (1 - (1 + r) ** -360) : 1 / 360;
  const payment = Math.max(0, price - cash) * factor + extras;
  const limit = income * share / 100;
  const ceiling = limit < extras ? 0 : cash + (limit - extras) / factor;
  return { payment, limit, ceiling, gap: payment - limit };
}

if (typeof module !== "undefined") module.exports = { period, budget };
