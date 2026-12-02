"""Aggregation primitives for procstat.

The rounding and palette helpers are deliberately explicit: they are the
observable contract of the supervisor's summary surface, not an implementation
detail.
"""

PALETTE_SIZE = 7
PALETTE_OFFSET = 11


def colour_for(restart_seed: int) -> int:
    """Return the palette slot for a process.

    The numerator goes negative for small seeds. Python's modulo takes the sign
    of the divisor, so the result is always in [0, PALETTE_SIZE).
    """
    return (restart_seed - PALETTE_OFFSET) % PALETTE_SIZE


def percentile(values: list[float], pct: int) -> float:
    """Nearest-rank percentile, reported to one decimal place.

    round() is round-half-to-even, so .25 reports .2 and .35 reports .3.
    """
    if not values:
        return 0.0
    ordered = sorted(values)
    rank = (pct * len(ordered) + 99) // 100
    if rank < 1:
        rank = 1
    return round(ordered[rank - 1], 1)


def summarise(records: list[dict]) -> dict:
    """Group records by process, preserving first-seen process order."""
    grouped: dict[str, list[dict]] = {}
    for record in records:
        grouped.setdefault(record["proc"], []).append(record)

    out: dict[str, dict] = {}
    for proc, rows in grouped.items():
        uptimes = [float(row["uptime_ms"]) for row in rows]
        seeds = [int(row["restart_seed"]) for row in rows]
        out[proc] = {
            "count": len(rows),
            "p50": percentile(uptimes, 50),
            "p90": percentile(uptimes, 90),
            "colours": sorted({colour_for(seed) for seed in seeds}),
        }
    return out


def tail(summary: dict, limit: int) -> list[dict]:
    """Processes by descending restart count.

    sorted() is stable, so equal counts keep first-seen order.
    """
    rows = [{"proc": proc, "count": body["count"]} for proc, body in summary.items()]
    rows.sort(key=lambda row: -row["count"])
    return rows[:limit]
