"""Reproduce aggregate repeat records from municipal downloads. No row output."""
import argparse
import csv
import datetime as dt
import io
import json
import zipfile
from collections import Counter, defaultdict
from pathlib import Path

from openpyxl import load_workbook


def porto_alegre(path):
    with zipfile.ZipFile(path) as archive:
        member, = archive.namelist()
        with archive.open(member) as stream:
            rows = list(csv.DictReader(io.TextIOWrapper(stream, encoding="utf-8-sig"), delimiter=";"))
    # A guide covering multiple units may include parking or an entire building.
    counts = Counter(row["numero_guia"] for row in rows)
    for row in rows:
        guide = row["numero_guia"]
        if not guide or counts[guide] != 1 or not row["data_pagamento"]:
            continue
        if row["finalidade_construcao"] != "APARTAMENTO" or float(row["perc_transmitido"] or 0) != 100:
            continue
        key = (row["n_zona_reg_imoveis"], row["n_matricula_reg_imoveis"])
        if all(part.isdigit() and int(part) > 0 for part in key):
            address = row["logradouro"], row["n_endereco"], row["n_unidade"]
            yield tuple(map(int, key)), dt.date.fromisoformat(row["data_pagamento"]), address


def brooklyn(path, *, header_row=7, arms_length=False):
    workbook = load_workbook(path, read_only=True, data_only=True)
    try:
        rows = workbook.worksheets[0].iter_rows(min_row=header_row, values_only=True)
        header = [" ".join(str(label).split()) for label in next(rows)]
        for values in rows:
            row = dict(zip(header, values))
            if str(row["BOROUGH"]) != "3" or not str(row["BUILDING CLASS CATEGORY"]).startswith("01 "):
                continue
            if row["RESIDENTIAL UNITS"] != 1 or row["COMMERCIAL UNITS"] != 0:
                continue
            if (row["SALE PRICE"] or 0) < 10000:
                continue
            if arms_length and row["Conditionoftransfer_1"] != "A":
                continue
            key = row["BOROUGH"], row["BLOCK"], row["LOT"]
            if all(part and int(part) > 0 for part in key):
                yield tuple(map(int, key)), row["SALE DATE"].date(), row["ADDRESS"]
    finally:
        workbook.close()


def summarize(events):
    by_key = defaultdict(dict)
    for key, day, address in events:
        if day < dt.date(2026, 10, 1):
            by_key[key][day] = address
    changed = Counter()
    quarters = {f"{year} Q{q}": dict(total=0, short=0, year=0)
                for year in range(2022, 2027) for q in range(1, 5) if (year, q) < (2026, 4)}
    for dates in by_key.values():
        previous = None
        for day in sorted(dates):
            if day.year >= 2022:
                bucket = quarters[f"{day.year} Q{(day.month - 1) // 3 + 1}"]
                bucket["total"] += 1
                if previous and 31 <= (day - previous).days <= 365:
                    bucket["year"] += 1
                    if dates[day] != dates[previous]:
                        changed[day.year] += 1
                    if (day - previous).days <= 180:
                        bucket["short"] += 1
            previous = day
    return quarters, changed


def rolling_sales(path, *, arms_length=False):
    events = [event for event in brooklyn(path, header_row=5, arms_length=arms_length)
              if event[1].year == 2026 and event[1].month <= 9]
    if {day.month for _, day, _ in events} != set(range(1, 10)):
        raise ValueError("Rolling file does not cover January through September 2026")
    return events


def run(folder):
    report = {}
    br = (row for y in range(20, 27) for row in porto_alegre(folder / f"poa{y}"))
    report["br"], br_changes = summarize(br)
    history = [row for y in range(21, 26) for row in brooklyn(folder / f"bk{y}b.xlsx")]
    rolling = folder / "bk26b.xlsx"
    report["us"], us_changes = summarize(history + rolling_sales(rolling))
    sensitivity, _ = summarize(history + rolling_sales(rolling, arms_length=True))
    for name, changes in [("br", br_changes), ("us", us_changes)]:
        if any(not row["total"] for row in report[name].values()):
            raise ValueError(f"Empty quarter in {name}. Check source schema and coverage.")
        print(name, "repeats with different address text", dict(sorted(changes.items())))
    print("Brooklyn 2026 arm's-length sensitivity",
          {key: row for key, row in sensitivity.items() if key.startswith("2026")})
    return "const pilot = " + json.dumps(report, indent=2) + ";\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("downloads", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.write_text(run(args.downloads), encoding="utf-8")
