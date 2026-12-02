"""The interpreter-chain fold, re-expressed for the terminal 3.12 runtime.

The source split its behaviour across links.py and replay.py; this port folds
both into one module, because the migrated tree no longer carries the source
marker layout. The chain table and every per-link version rule are encoded
explicitly: the terminal interpreter cannot be trusted to reproduce an earlier
link's default, so each rule is gated on the link's position in the chain.
"""

import math
from datetime import datetime, timezone

# The pinned chain, in order. The terminal link is the one a checker grades.
CHAIN = ("3.7", "3.8", "3.10", "3.12")

# Landing links of each version default, mirrored from the source.
INT_MAX_STR_DIGITS_FROM = "3.12"
FROMISOFORMAT_Z_FROM = "3.12"
AWARE_RENDER_FROM = "3.12"
DICT_UNION_FROM = "3.10"
MATH_PROD_FROM = "3.8"

INT_MAX_STR_DIGITS = 4300


def active_at(landing, link):
    """True when a default that lands at ``landing`` is active at ``link``."""
    return CHAIN.index(link) >= CHAIN.index(landing)


def _parse_digits(raw, link):
    # The terminal interpreter's 4300-digit ceiling is live at every link, so the
    # gate is explicit: accept any length before the terminal link, reject after.
    if active_at(INT_MAX_STR_DIGITS_FROM, link) and len(raw) > INT_MAX_STR_DIGITS:
        return -1
    try:
        return int(raw)
    except ValueError:
        return -1


def _parse_stamp(raw, link):
    # The terminal interpreter parses a trailing Z everywhere; the source does so
    # only from the terminal link, so normalise the Z only there and drop before.
    text = raw
    if text.endswith("Z"):
        if not active_at(FROMISOFORMAT_Z_FROM, link):
            return None
        text = text[:-1] + "+00:00"
    try:
        return datetime.fromisoformat(text)
    except ValueError:
        return None


def _render_stamp(parsed, link):
    # Do not call the deprecated utcnow(); gate the aware suffix on the link so
    # the terminal link renders +00:00 and earlier links render naive.
    if active_at(AWARE_RENDER_FROM, link):
        if parsed.tzinfo is None:
            parsed = parsed.replace(tzinfo=timezone.utc)
        return parsed.isoformat()
    return parsed.replace(tzinfo=None).isoformat()


def _merge_overrides(accumulated, over, link):
    if not over:
        return accumulated
    # The | operator exists on 3.12 at every link, so gate the merge on the 3.10
    # landing link and stamp each override with the earliest link that could
    # absorb it. A port that stamped 3.7 would diverge from the source.
    if not active_at(DICT_UNION_FROM, link):
        return accumulated
    stamped = {name: link for name in over if name not in accumulated}
    return accumulated | stamped


def _fold_weight(running, weight, link):
    # math.prod exists on 3.12, so gate the product on the 3.8 landing link and
    # sum on the 3.7 floor.
    if active_at(MATH_PROD_FROM, link):
        return int(math.prod([running, weight]))
    return running + weight


def replay(records):
    """Fold every record forward through the whole chain to terminal state.

    A record is re-processed at every link and survives iff the terminal link can
    read it, so a Z-stamped row the earlier links could not parse still lands.
    Side effects accumulate once per live link, so the terminal fold and override
    map depend on the whole chain.
    """
    order = []
    terminal = {}
    overrides = {}
    fold = 1
    terminal_link = CHAIN[-1]
    for record in records:
        key = record["key"]
        raw_value = record["value"]
        raw_stamp = record["stamp"]
        weight = record["weight"]
        over = record["over"]
        for link in CHAIN:
            parsed = _parse_stamp(raw_stamp, link)
            if parsed is None:
                continue
            overrides = _merge_overrides(overrides, over, link)
            fold = _fold_weight(fold, weight, link)
        terminal_stamp = _parse_stamp(raw_stamp, terminal_link)
        if terminal_stamp is None:
            continue
        value = _parse_digits(raw_value, terminal_link)
        rendered = _render_stamp(terminal_stamp, terminal_link)
        if key not in terminal:
            order.append(key)
        terminal[key] = {"value": value, "stamp": rendered}
    return {"order": order, "terminal": terminal, "overrides": overrides, "fold": fold}
