import io
import sqlite3
import unittest
from collections import defaultdict
from pathlib import Path
from zipfile import ZipFile

from market_data import linked
from ownership import auction, monthly_factor, scenarios
from property_data import br_number, group_ratios, matched, summarize_homes
from renter_access import income_floor, renters, sufficient


SCHEMA = Path(__file__).with_name("housing.sql").read_text()


class HousingTests(unittest.TestCase):
    def setUp(self):
        self.db = sqlite3.connect(":memory:")
        self.db.executescript(SCHEMA)
        self.addCleanup(self.db.close)

    def insert(self, measure, area, year, value):
        self.db.execute("INSERT OR IGNORE INTO series VALUES(?,?,?,?,?)",
                        (measure, "BR", "unit", "test", "fixture"))
        self.db.execute("INSERT INTO observations VALUES(?,?,?,?)", (measure, area, year, value))

    def test_price_currency_and_inflation(self):
        self.assertEqual(br_number("1.275.234,56"), 1275234.56)
        self.assertEqual(br_number(" - "), 0)
        for ym, price, cpi in [(198512, 2e-9, 1e-8), (202609, 40, 100)]:
            self.insert("sp_long", "São Paulo", ym, price)
            self.insert("cpi_br", "BR", ym, cpi)
        benchmark, change = self.db.execute("SELECT inflation_only,real_pct FROM growth").fetchone()
        self.assertAlmostEqual(benchmark, 20)
        self.assertAlmostEqual(change, 100)

    def test_link_rejects_incompatible_series(self):
        old = {198512: 1.2e-8, 200812: 72, 200912: 82}
        self.assertEqual(linked(old, {200812: 72, 200912: 82, 202609: 200})[198512], old[198512])
        with self.assertRaises(ValueError):
            linked(old, {200812: 72, 200912: 90})

    def test_matching_rejects_ambiguous_keys_and_missing_inflation(self):
        prices = {201903: 100, 202509: 150}
        early = {(1991, n): [(201903, 200)] for n in range(4)}
        late = {(1991, n): [(202509, 420)] for n in range(4)}
        early[1991, 0] *= 2
        late[1991, 1] *= 2
        late[1991, 2] = [(202510, 420)]
        sample = list(matched(early, late, prices))
        self.assertEqual(len(sample), 1)
        self.assertEqual(sample[0][1][1:4], (300, 420, 120))
        self.assertAlmostEqual(sample[0][1][4], 40)

    def test_cohorts_and_suppression(self):
        homes = defaultdict(dict)
        for year, price in ((2008, 200), (2025, 300)):
            for i in range(11):
                homes[year][1989 if i else 1990, i] = [(year * 100 + 12, price)]
        summarize_homes(self.db, "test", "house", "USD", homes, {200812: 1, 202512: 2})
        found = dict(self.db.execute("SELECT built,pairs FROM repeats WHERE first_year=through_year"))
        self.assertEqual(found, {"1800-2000": 11, "1980-1999": 11, "1980-1989": 10})
        self.assertEqual(self.db.execute("SELECT max(median_real_pct) FROM repeats").fetchone()[0], -25)

    def test_zoning_groups_require_three_in_each_period(self):
        first = {i: [(10, 8)] * 3 for i in range(12)}
        final = {i: [(20, 24)] * 3 for i in range(11)}
        final[10].pop()
        self.assertEqual(group_ratios(first, final), (10, 10, 2, 3))

    def test_loan_and_rent_scenarios(self):
        self.assertAlmostEqual(monthly_factor(0, "USD") * 360, 1)
        self.assertAlmostEqual(monthly_factor(3.74, "USD") * 200000, 925.10, places=2)
        for measure, value in (("asking_sale", 12000), ("asking_rent", 50), ("br_pay", 5000)):
            self.insert(measure, "São Paulo", 202512, value)
        self.insert("br_rate", "BR", 202512, 10.78)
        scenarios(self.db)
        price, pay = self.db.execute("SELECT reference_price,monthly_income FROM affordability").fetchone()
        self.assertEqual((price, pay), (720000, 10000))
        self.assertAlmostEqual(self.db.execute(
            "SELECT flat_rent_value FROM rent_scenarios WHERE real_yield=.05 AND expense_share=.2"
        ).fetchone()[0], 576000)

    def test_owner_priority_can_change_allocation_without_a_big_price_change(self):
        self.assertEqual(auction(100, 97, 60)[:3], (40, 60, 100))
        self.assertEqual(auction(100, 97, 20)[:3], (80, 20, 98))
        self.assertEqual(auction(100, 70, 20)[:3], (80, 20, 80))
        for investors, owners, unsold, built in self.db.execute("SELECT * FROM allocation"):
            self.assertEqual(investors + owners + unsold, built)
            self.assertGreaterEqual(min(investors, owners, unsold), 0)

    def test_renter_income_weights_and_unknowns_within_bands(self):
        exact = [(100, 100, 20), (500, 500, 70), (900, 900, 10)]
        self.assertEqual(income_floor(exact, 0.8), (500, 500))
        self.assertEqual(sufficient(exact, 500), (80, 80))
        bands = [(0, 500, 20), (500, 1000, 70), (1000, float("inf"), 10)]
        self.assertEqual(sufficient(bands, 750), (10, 80))
        self.assertEqual(income_floor(bands, 0.9), (0, 500))

    def test_pnad_selects_one_reference_person_and_excludes_owner_households(self):
        lines = []
        for person, tenure in [(b"01", b"3"), (b"02", b"3"), (b"01", b"2")]:
            row = bytearray(b" " * 3699)
            row[:4], row[7:9], row[57:72] = b"2025", b"35", b"1.5".rjust(15)
            row[91:93], row[490:491], row[665:673] = person, tenure, b"4000".rjust(8)
            lines.append(row)
        archive = io.BytesIO()
        with ZipFile(archive, "w") as zipped:
            zipped.writestr("PNADC_2025_visita1.txt", b"\r\n".join(lines))
        self.assertEqual(list(renters(archive)), [("São Paulo", 4000, [1.5])])
