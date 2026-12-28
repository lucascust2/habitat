"""Retrieve public source files into an empty external directory."""
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path


def file_digest(path):
    data = path.read_bytes()
    if re.fullmatch(r"c(19|20)\d{2}\.json", path.name):
        # BLS includes the server's elapsed milliseconds even for identical observations.
        response = json.loads(data)
        response.pop("responseTime", None)
        data = json.dumps(response, sort_keys=True, separators=(",", ":")).encode()
    return hashlib.sha256(data).hexdigest()


def download(destination, manifest=Path(__file__).with_name("inputs.txt")):
    if destination.is_relative_to(Path(__file__).resolve().parents[1]):
        raise SystemExit("Choose a temporary directory outside the repository.")
    destination.mkdir(parents=True, exist_ok=True)
    for entry in manifest.read_text().splitlines():
        name, expected, url = entry.split()
        target = destination / name
        with target.open("xb") as output:
            try:
                subprocess.run(["curl", "--fail", "--silent", "--show-error", "--location", "--compressed",
                                "--user-agent", "OpenHouse/0.1 (housing research)",
                                "--proto", "=https", "--max-time", "300", "--retry", "2", url],
                               stdout=output, check=True)
            except subprocess.CalledProcessError:
                target.unlink()
                raise
        digest = file_digest(target)
        print(name, "matched" if digest == expected else f"source changed: {digest}")


if __name__ == "__main__":
    download(Path(sys.argv[1]).resolve())
