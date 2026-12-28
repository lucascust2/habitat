import csv
import datetime as dt
import io
import tempfile
import unittest
import zipfile
from pathlib import Path

from openpyxl import Workbook

from pilot import brooklyn, porto_alegre, rolling_sales, summarize


class PilotTests(unittest.TestCase):
    def test_rolling_file_overlap_and_missing_month(self):
        book = Workbook()
        sheet = book.active
        for _ in range(4):
            sheet.append(["metadata"])
        sheet.append(["BOROUGH", "BLOCK", "LOT", "BUILDING CLASS CATEGORY", "RESIDENTIAL UNITS",
                      "COMMERCIAL UNITS", "SALE PRICE", "SALE DATE", "ADDRESS", "Conditionoftransfer_1"])
        dates = [dt.date(2025, 12, 1)] + [dt.date(2026, month, 1) for month in range(1, 11)]
        for day in dates:
            sheet.append([3, 1, 2, "01 TEST", 1, 0, 200000, day, "", "A"])
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "rolling.xlsx"
            book.save(path)
            self.assertEqual([day for _, day, _ in rolling_sales(path)], dates[1:10])
            sheet.delete_rows(7)
            book.save(path)
            with self.assertRaisesRegex(ValueError, "January through September"):
                rolling_sales(path)

    def test_prior_window_boundaries_and_duplicate_dates(self):
        day = dt.date(2024, 1, 1)
        events = []
        for gap in (30, 31, 180, 181, 365, 366):
            events += [(gap, day, "new"), (gap, day, "new"),
                       (gap, day - dt.timedelta(days=gap), "old")]
        quarters, changed = summarize(events)
        self.assertEqual(quarters["2024 Q1"], {"short": 2, "year": 4, "total": 6})
        self.assertEqual(changed[2024], 4)

    def test_only_immediately_previous_record_counts(self):
        events = [(1, dt.date(2025, 1, d), "") for d in (31, 1, 2)]
        quarters, _ = summarize(events)
        self.assertEqual(quarters["2025 Q1"], {"short": 0, "year": 0, "total": 3})

    def test_skip_bundled_partial_unpaid_and_missing_registry(self):
        text = io.StringIO()
        writer = csv.writer(text, delimiter=";")
        writer.writerow("numero_guia data_pagamento finalidade_construcao perc_transmitido "
                        "n_zona_reg_imoveis n_matricula_reg_imoveis logradouro n_endereco n_unidade".split())
        for guide, date, share, key in [
            (1, "2025-01-01", 100, 1), (1, "2025-01-01", 100, 2), (2, "", 100, 3),
            (3, "2025-01-01", 50, 4), (4, "2025-01-01", 100, ""), (5, "2025-01-01", 100, 5),
        ]:
            writer.writerow([guide, date, "APARTAMENTO", share, 1, key, "", "", ""])
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "sample.zip"
            with zipfile.ZipFile(path, "w") as archive:
                archive.writestr("itbi.csv", text.getvalue())
            self.assertEqual([key for key, _, _ in porto_alegre(path)], [(1, 5)])

    def test_brooklyn_string_borough_and_nonmarket_filter(self):
        book = Workbook()
        sheet = book.active
        for _ in range(6):
            sheet.append(["metadata"])
        sheet.append(["BOROUGH", "BLOCK", "LOT", "BUILDING CLASS CATEGORY", "RESIDENTIAL\nUNITS",
                      "COMMERCIAL\nUNITS", "SALE PRICE", "SALE DATE", "ADDRESS"])
        for i, amount in enumerate((0, 9999, 10000)):
            sheet.append(["3", 1, i + 1, "01 TEST", 1, 0, amount, dt.date(2025, 1, 1), ""])
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "sample.xlsx"
            book.save(path)
            self.assertEqual([key for key, _, _ in brooklyn(path)], [(3, 1, 3)])
