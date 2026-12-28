"""Income-only screens for renter households. No individual data in outputs."""
from collections import defaultdict
from zipfile import ZipFile

from market_data import rows
from ownership import monthly_factor


def renters(path, replicates=False):
    # PNADC annual visit 1 dictionary released 2026-09-23, fixed-width, one reference person.
    cities = {b"31": "Belo Horizonte", b"35": "São Paulo"}
    with ZipFile(path) as archive, archive.open("PNADC_2025_visita1.txt") as data:
        for line in data:
            area = cities.get(line[7:9])
            if not area or line[91:93] != b"01" or line[490:491] != b"3":
                continue
            if line[:4] != b"2025" or len(line.rstrip(b"\r\n")) != 3699:
                raise ValueError("Review survey layout")
            income = line[665:673].strip()
            weights = [float(line[57:72])]
            if replicates:
                weights.extend(float(line[i:i+15]) for i in range(699, 3699, 15))
            yield area, (int(income) if income else None), weights


def renter_bins(path):
    table = list(rows(path))
    if table[111][0] != "Renter occupied" or table[7][42] != "$200,000 and over":
        raise ValueError("Review HINC-01 layout")
    for i, weight in enumerate(table[111][2:43]):
        yield i * 5000 / 12, ((i + 1) * 5000 / 12 if i < 40 else float("inf")), weight


def sufficient(records, minimum):
    # The fraction within a US income band is unknown. Bound it without interpolation.
    total = sum(w for _, _, w in records)
    return tuple(100 * sum(r[2] for r in records if r[i] >= minimum) / total
                 for i in (0, 1))


def income_floor(records, fraction):
    total = sum(w for _, _, w in records)
    seen = 0
    for low, high, weight in sorted(records, reverse=True):
        seen += weight
        if seen >= total * fraction:
            return low, high
    raise ValueError("No household income data")


def access(db, folder):
    samples = defaultdict(list)
    missing = defaultdict(int)
    for city, amount, weights in renters(folder / "pnad25.zip"):
        if amount is None:
            missing[city] += 1
        else:
            samples[city].append((amount, amount, weights[0]))
    samples["US"] = list(renter_bins(folder / "hinc.xlsx"))
    for area in ("US", "São Paulo", "Belo Horizonte"):
        records = samples[area]
        if area != "US" and len(records) < 100:
            raise ValueError("Insufficient sample")
        currency = "USD" if area == "US" else "BRL"
        for cut, rate, price, cost in db.execute("""
                SELECT price_cut_pct,annual_rate_pct,price,principal_interest
                FROM interventions WHERE area=? AND year=2025""", (area,)):
            lower, upper = sufficient(records, cost / 0.30)
            db.execute("INSERT INTO renter_access VALUES(?,?,?,?,?,?,?,?,?,?)",
                       (area, currency, cut, rate, price, cost / 0.30, lower, upper,
                        len(records) if area != "US" else None, missing[area] if area != "US" else None))
        for rate, in db.execute("SELECT DISTINCT annual_rate_pct FROM interventions WHERE area=?", (area,)):
            for share in (0.50, 0.80, 0.90):
                low, high = income_floor(records, share)
                factor = 0.30 / (0.8 * monthly_factor(rate, currency))
                db.execute("INSERT INTO access_target VALUES(?,?,?,?,?,?)",
                           (area, currency, rate, 100 * share, low * factor, high * factor))


def check_brazil(path):
    """Re-run fixed-price illustrations with all 200 replicate weights. Descriptive only."""
    from statistics import quantiles
    sample = defaultdict(list)
    for area, income, weights in renters(path, replicates=True):
        if income is not None:
            sample[area].append((income, weights))
    for area, group in sample.items():
        reference = {"São Paulo": 713817.745, "Belo Horizonte": 639976.671}[area]
        totals = [sum(column) for column in zip(*(weights for _, weights in group))]
        for price, rate in [(reference, 10.78), (250000, 10.78), (250000, 5), (200000, 5)]:
            threshold = price * 0.8 * monthly_factor(rate, "BRL") / 0.3
            columns = zip(*(weights for income, weights in group if income >= threshold))
            point, *replicates = [100 * sum(column) / total for column, total in zip(columns, totals)]
            spread = quantiles(replicates, n=20)
            print(area, round(price), rate, round(threshold), round(point, 2),
                  round(spread[0], 1), round(spread[-1], 1))


if __name__ == "__main__":
    import sys
    check_brazil(sys.argv[1])
