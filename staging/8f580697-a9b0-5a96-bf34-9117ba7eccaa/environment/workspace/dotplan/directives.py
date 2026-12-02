"""Aggregation primitives for dotplan.

The priority and lane helpers are deliberately explicit: they are the
observable contract of the installer's planning surface, not an implementation
detail.
"""

STRIDE = 10
LANES = 6


def bucket_for(weight: int) -> int:
    """Return the priority bucket for a directive.

    weight goes negative for deprioritised directives. Python's // floors
    toward negative infinity, so -1 // 10 is -1, not 0.
    """
    return weight // STRIDE


def lane_for(weight: int) -> int:
    """Return the install lane for a directive.

    Python's % takes the sign of the divisor, so the result is always in
    [0, LANES) even when weight is negative.
    """
    return weight % LANES


def mean(values: list[float]) -> float:
    """Arithmetic mean, reported to one decimal place.

    round() is round-half-to-even, so .25 reports .2 and .35 reports .3.
    """
    if not values:
        return 0.0
    return round(sum(values) / len(values), 1)


def plan(records: list[dict]) -> dict:
    """Group directives by target, preserving first-seen target order."""
    grouped: dict[str, list[dict]] = {}
    for record in records:
        grouped.setdefault(record["target"], []).append(record)

    out: dict[str, dict] = {}
    for target, rows in grouped.items():
        weights = [int(row["weight"]) for row in rows]
        scores = [float(row["score"]) for row in rows]
        out[target] = {
            "count": len(rows),
            "bucket": bucket_for(weights[0]),
            "mean": mean(scores),
            "lanes": sorted({lane_for(weight) for weight in weights}),
        }
    return out


def rank(planned: dict, limit: int) -> list[dict]:
    """Targets by descending priority bucket.

    sorted() is stable, so equal buckets keep first-seen order.
    """
    rows = [{"target": target, "bucket": body["bucket"]} for target, body in planned.items()]
    rows.sort(key=lambda row: -row["bucket"])
    return rows[:limit]
