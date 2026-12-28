"""Read public series. Preserve index levels, prices, income and rates separately."""
import csv
import datetime as dt
import json

from openpyxl import load_workbook


SERIES = [
    ("cpi_br", "BR", "index", "IBGE IPCA, national, 1737 variable 2266", "ipca.json"),
    ("cpi_us", "US", "index", "BLS CPI-U, all items, unadjusted CUUR0000SA0", "c19*.json,c20*.json"),
    ("fhfa", "US", "index", "FHFA traditional all-transactions, quarterly NSA incl. appraisals", "fh.csv"),
    ("new_home", "US", "USD", "Census/HUD median new home sold, monthly, includes land", "census.xlsx"),
    ("us_income", "US", "USD/year", "Census CPS H-8 national median household income, current dollars", "income.xlsx"),
    ("us_rate", "US", "percent", "Freddie Mac 30-year fixed, last release of month", "pmms.csv"),
    ("sp_long", "BR", "index", "FipeZAP Histórico linked to São Paulo advertised sale index at Dec 2008", "hist.xlsx,fl.xlsx"),
    ("asking_sale", "BR", "BRL/m2", "FipeZAP advertised apartment sale, column R", "fl.xlsx"),
    ("asking_rent", "BR", "BRL/m2/month", "FipeZAP advertised apartment rent, column AL", "fl.xlsx"),
    ("ivgr", "BR", "index", "BCB 21340 smoothed metropolitan financed collateral values", "bcb.json"),
    ("construction", "BR", "BRL/m2", "IBGE SINAPI 2296 variable 48 state construction cost", "sin.json"),
    ("br_pay", "BR", "BRL/month", "PNAD 4660 variable 5929 mean usual worker earnings, annual survey", "earn.json"),
    ("minimum", "BR", "BRL/month", "Ipeadata MTE12_SALMIN12 statutory minimum, highest before unification", "minwage.json"),
    ("br_rate", "BR", "percent", "BCB 20774 directed household housing finance, annual rate", "brm.json"),
]


def rows(file, sheet=0):
    book = load_workbook(file, read_only=True, data_only=True)
    try:
        yield from book.worksheets[sheet].values
    finally:
        book.close()


def month(day):
    return day.year * 100 + day.month


def linked(history, modern):
    overlap = history.keys() & modern.keys()
    if 200812 not in overlap or any(abs(history[d] / modern[d] - 1) > 0.001
                                   for d in overlap if d >= 200812):
        raise ValueError("FipeZAP overlapping observations no longer agree")
    ratio = modern[200812] / history[200812]
    return {**{d: v * ratio for d, v in history.items() if d < 200812},
            **{d: v for d, v in modern.items() if d >= 200812}}


def markets(folder):
    def read(name):
        return json.loads((folder / name).read_text(encoding="utf-8-sig"))

    for r in read("ipca.json")[1:]:
        yield "cpi_br", "BR", int(r["D3C"]), float(r["V"])
    for start in range(1980, 2021, 10):
        for r in read(f"c{start}.json")["Results"]["series"][0]["data"]:
            if r["value"] != "-" and r["period"] != "M13":
                yield "cpi_us", "US", int(r["year"] + r["period"][1:]), float(r["value"])
    with (folder / "fh.csv").open() as f:
        for r in csv.DictReader(f):
            if (r["hpi_type"] == "traditional" and r["hpi_flavor"] == "all-transactions"
                    and r["frequency"] == "quarterly" and r["index_nsa"] not in ("", ".")):
                area = "US" if r["place_id"] == "USA" else r["place_name"]
                yield "fhfa", area, int(r["yr"]) * 100 + int(r["period"]) * 3, float(r["index_nsa"])
    for day, amount, *_ in rows(folder / "census.xlsx", 1):
        if isinstance(day, dt.datetime) and isinstance(amount, (int, float)):
            yield "new_home", "US", month(day), amount
    h8 = list(rows(folder / "income.xlsx"))
    if h8[9][0] != "United States" or h8[6][0] != "Current Dollars":
        raise ValueError("Unexpected CPS H-8 layout")
    incomes = {}
    for year, amount in zip(h8[7][1::2], h8[9][1::2]):
        incomes.setdefault(int(str(year)[:4]), amount)
    for year, amount in incomes.items():
        yield "us_income", "US", year * 100 + 12, amount
    with (folder / "pmms.csv").open() as f:
        rates = {}
        for r in csv.DictReader(f):
            day = dt.datetime.strptime(r["date"], "%m/%d/%Y")
            rates[month(day)] = max(rates.get(month(day), (dt.datetime.min, 0)), (day, float(r["pmms30"])))
        for ym, (_, rate) in rates.items():
            yield "us_rate", "US", ym, rate

    for file, measure in [("bcb.json", "ivgr"), ("brm.json", "br_rate")]:
        for r in read(file):
            yield measure, "BR", month(dt.datetime.strptime(r["data"], "%d/%m/%Y")), float(r["valor"])
    for r in read("minwage.json")["value"]:
        yield "minimum", "BR", int(r["VALDATA"][:7].replace("-", "")), r["VALVALOR"]
    for r in read("sin.json")[1:]:
        if r["MN"] == "Reais":
            yield "construction", r["D1N"], int(r["D3C"]), float(r["V"])
    for r in read("earn.json")[1:]:
        if r["V"] == "...":
            continue
        area = {"3106200": "Belo Horizonte", "3550308": "São Paulo", "1": "BR"}[r["D1C"]]
        yield "br_pay", area, int(r["D3C"]) * 100 + 12, float(r["V"])

    history = {month(day): value for day, value, *_ in rows(folder / "hist.xlsx")
               if isinstance(day, dt.datetime)}
    modern = {}
    book = load_workbook(folder / "fl.xlsx", read_only=True, data_only=True)
    try:
        for sheet in book.worksheets[3:]:
            for r in sheet.iter_rows(min_row=5, values_only=True):
                if not isinstance(r[1], dt.datetime):
                    continue
                ym = month(r[1])
                if sheet.title == "São Paulo" and isinstance(r[2], (float, int)):
                    modern[ym] = r[2]
                for measure, column in [("asking_sale", 17), ("asking_rent", 37)]:
                    if isinstance(r[column], (float, int)) and r[column] > 0:
                        yield measure, sheet.title, ym, r[column]
    finally:
        book.close()
    for ym, index in linked(history, modern).items():
        yield "sp_long", "São Paulo", ym, index
