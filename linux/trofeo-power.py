"""Expose only one-second average package watts. No commands or client input."""
from pathlib import Path
import time

zone = Path("/sys/class/powercap/intel-rapl:0")
dest = Path("/run/trofeo-power/watts")
if (zone / "name").read_text().strip() != "package-0":
    raise SystemExit("Package 0 missing")


def sample():
    return int((zone / "energy_uj").read_text()), time.monotonic()


prev, then = sample()
while True:
    time.sleep(1)
    cur, now = sample()
    watts = (cur - prev) / 1e6 / (now - then)
    prev, then = cur, now
    if 0 <= watts <= 3000:
        tmp = dest.with_suffix(".new")
        tmp.write_text(f"{watts:.1f}\n")
        tmp.replace(dest)
    else:
        dest.unlink(missing_ok=True)
