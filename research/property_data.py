"""Match older homes in memory. Only grouped statistics reach the database."""
import csv
import datetime as dt
import re
from collections import defaultdict
from statistics import median

from market_data import month, rows


def br_number(value):
    value = value.strip()
    return 0 if value in ("", "-") else float(value.replace(".", "").replace(",", "."))


def normalized(value):
    return " ".join(value.upper().split())


def brazil(folder):
    for number in range(3, 34):
        with (folder / f"bh{number}.csv").open(encoding="utf-8-sig") as file:
            reader = csv.reader(file, delimiter=";")
            if len(next(reader)) != 14:
                raise ValueError("Changed ITBI header")
            for r in reader:
                if len(r) != 14 or r[8] not in ("LV", "AP", "CA"):
                    continue
                lot, floor, total, fraction, price, tax = map(br_number, (r[3], r[4], r[5], r[7], r[10], r[11]))
                if price < 10000 or lot <= 0 or fraction <= 0:
                    continue
                ym = int(r[13][-4:] + r[13][3:5])
                neighborhood = normalized(r[1])
                if r[8] == "LV" and r[9] == "TERRITORIAL" and floor == total == 0:
                    if 300 <= lot <= 450 and fraction == 1:
                        yield "lot", ym, price, (lot, tax, neighborhood, r[12].strip())
                    continue
                if r[9] != "RESIDENCIAL" or floor != total or not neighborhood:
                    continue
                built, address = br_number(r[2]), normalized(r[0])
                if not address or not 1800 <= built <= 2000:
                    continue
                if r[8] == "AP" and 30 <= floor <= 200 and re.search(r"\bAP(T|TO)?[ .]*\d", address):
                    kind = "apartment"
                elif r[8] == "CA" and fraction == 1 and 30 <= floor <= 400:
                    kind = "house"
                else:
                    continue
                yield kind, ym, price, (built, address, neighborhood, lot, floor, r[6], fraction)


def legacy_rows(path):
    import xlrd
    book = xlrd.open_workbook(path)
    sheet = book.sheet_by_index(0)
    for n in range(sheet.nrows):
        r = sheet.row_values(n)
        if len(r) >= 21 and isinstance(r[20], (float, int)):
            r[20] = xlrd.xldate_as_datetime(r[20], book.datemode)
        yield r


def new_york(folder, borough):
    prefix = {3: "bk", 5: "si"}[borough]
    for year in range(2003, 2027):
        path = folder / (f"{prefix}{year}.xls" if year < 2018 else f"{prefix}{year}.xlsx")
        records = legacy_rows(path) if year < 2018 else rows(path)
        months = set()
        for r in records:
            if len(r) < 21 or not isinstance(r[20], dt.datetime) or r[20].year != year:
                continue
            if int(r[0]) != borough:
                raise ValueError(f"Unexpected borough in {path.name}")
            months.add(r[20].month)
            price, size = r[19] or 0, r[14] or 0
            if price < 10000 or size <= 0:
                continue
            floor, built, code = r[15] or 0, r[16] or 0, str(r[18]).strip()
            if code == "V0" and not floor and 3000 <= size <= 5000:
                yield "lot", month(r[20]), price, (size * 0.09290304, None, "", "")
            if (code.startswith("A") and 1800 <= built <= 2000 and floor > 0
                    and r[11] == 1 and r[12] == 0 and r[4] and r[5]):
                yield "house", month(r[20]), price, (built, r[4], r[5], size, floor, code)
        if months != set(range(1, 12 if year == 2026 else 13)):
            raise ValueError(f"Missing or extra sale months in {path.name}: {sorted(months)}")


def matched(early, late, cpi):
    for key, previous in early.items():
        current = late.get(key, [])
        if len(previous) != 1 or len(current) != 1:
            continue
        (date, price), (end, sale) = previous[0], current[0]
        if date not in cpi or end not in cpi:
            continue
        benchmark = price * cpi[end] / cpi[date]
        yield key[0], (price, benchmark, sale, sale - benchmark, 100 * (sale / benchmark - 1))


def summarize_homes(db, area, kind, currency, years, cpi):
    windows = [(y, y) for y in sorted(years)] + [(2008, 2012), (2013, 2017), (2018, 2020)]
    for start, through in windows:
        earlier = defaultdict(list)
        for year in range(start, through + 1):
            for key, deals in years[year].items():
                earlier[key].extend(deals)
        for end in (2025, 2026):
            if through >= end:
                continue
            samples = defaultdict(list)
            for built, stats in matched(earlier, years[end], cpi):
                samples["1800-2000"].append(stats)
                if 1980 <= built <= 1999:
                    samples["1980-1999"].append(stats)
                    samples["1980-1989" if built < 1990 else "1990-1999"].append(stats)
            for cohort, sample in samples.items():
                if len(sample) < 10:
                    continue
                db.execute("INSERT INTO repeats VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
                           (area, kind, currency, cohort, start, through, end, len(sample),
                            sum(row[-1] > 0 for row in sample), *map(median, zip(*sample))))


def group_ratios(first, final):
    changes = []
    for key, records in first.items():
        other = final.get(key, [])
        if min(len(records), len(other)) < 3:
            continue
        changes.append(tuple(median(x[i] for x in other) / median(x[i] for x in records)
                             for i in (0, 1)))
    if len(changes) >= 10:
        return len(changes), sum(p > 1 for p, _ in changes), *map(median, zip(*changes))


def municipal(db, area, currency, events, cpi):
    homes = defaultdict(lambda: defaultdict(lambda: defaultdict(list)))
    lots = defaultdict(list)
    groups = defaultdict(lambda: defaultdict(list))
    months = set()
    for kind, ym, price, key in events:
        year = ym // 100
        months.add(ym)
        if kind != "lot":
            homes[kind][year][key].append((ym, price))
            continue
        if ym not in cpi:
            continue
        size, base, district, zoning = key
        multiplier = cpi[202512] / cpi[ym]
        tax = base * multiplier if base else None
        lots[year].append((size, price, price * multiplier, tax))
        if tax and district and zoning:
            groups[year][district, zoning].append((price * multiplier / size, tax / size))
    if currency == "BRL":
        expected = {100*y+m for y in range(2008, 2027) for m in range(1, 13) if 100*y+m <= 202611}
        if months != expected:
            raise ValueError(f"Unexpected BH coverage: {sorted(expected ^ months)}")
    for kind, years in homes.items():
        summarize_homes(db, area, kind, currency, years, cpi)
    for year, records in lots.items():
        if len(records) >= 10:
            stats = [median(v) if None not in v else None for v in zip(*records)]
            db.execute("INSERT INTO lots VALUES(?,?,?,?,?,?,?,?)", (area, year, currency, len(records), *stats))
    for year in sorted(groups):
        for end in (2025, 2026):
            if year < end:
                change = group_ratios(groups[year], groups[end])
                if change:
                    db.execute("INSERT INTO lot_groups VALUES(?,?,?,?,?,?)", (year, end, *change))
