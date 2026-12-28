"""Build the local research database from a verified external data directory."""
import argparse
import os
import sqlite3
import tempfile
from pathlib import Path

from download import download, file_digest
from market_data import SERIES, markets
from ownership import scenarios
from property_data import brazil, municipal, new_york
from renter_access import access


HERE = Path(__file__).resolve().parent
MANIFEST = HERE / "housing_sources.txt"


def verify(folder):
    for line in MANIFEST.read_text().splitlines():
        name, digest, url = line.split()
        actual = file_digest(folder / name)
        if digest != actual:
            raise ValueError(f"Changed source {name}. Review the new release before rebuilding.")
        yield name, digest, url, "2026-12-28"


def build(folder, output):
    if folder.resolve().is_relative_to(HERE.parent):
        raise ValueError("Raw data must be outside the repository")
    if output.exists():
        raise FileExistsError(f"Choose an unused output filename: {output}")
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        staged = Path(tmp) / "research.sqlite"
        db = sqlite3.connect(staged)
        try:
            db.executescript((HERE / "housing.sql").read_text())
            db.executemany("INSERT INTO inputs VALUES(?,?,?,?)", verify(folder))
            db.executemany("INSERT INTO series VALUES(?,?,?,?,?)", SERIES)
            db.executemany("INSERT INTO observations VALUES(?,?,?,?)",
                           (row for row in markets(folder) if 198001 <= row[2] <= 202611))
            scenarios(db)
            access(db, folder)

            def index(code):
                return dict(db.execute("SELECT ym,value FROM observations WHERE measure=?", (code,)))
            print("Processing Belo Horizonte", flush=True)
            municipal(db, "Belo Horizonte", "BRL", brazil(folder), index("cpi_br"))
            for borough, area in [(5, "Staten Island"), (3, "Brooklyn")]:
                print("Processing", area, flush=True)
                municipal(db, area, "USD", new_york(folder, borough), index("cpi_us"))
            if db.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
                raise ValueError("Failed database integrity check")
            if db.execute("PRAGMA foreign_key_check").fetchall():
                raise ValueError("Unlinked market series")
            db.commit()
        finally:
            db.close()
        os.link(staged, output)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("external_folder", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--download", action="store_true", help="Retrieve inputs in a fresh external folder")
    args = parser.parse_args()
    if args.download:
        download(args.external_folder.resolve(), MANIFEST)
    build(args.external_folder, args.output)
