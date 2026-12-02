"""Fold a migration record forward through the whole interpreter chain.

The replayer applies one link at a time, in CHAIN order, carrying the prior
link's output into the next link. The terminal state after 3.12 is the graded
value; no single link's intermediate state is reported.
"""

from datetime import datetime, timezone

from . import links


def _parse_digits(raw, link):
    """Parse a decimal string to an int under the link's int-string-digit rule.

    From the terminal link the 4300-digit ceiling is active and an over-long
    string is rejected, so the parsed value collapses to the sentinel -1. Earlier
    links accept any length.
    """
    if links.active_at(links.INT_MAX_STR_DIGITS_FROM, link):
        if len(raw) > links.INT_MAX_STR_DIGITS:
            return -1
    try:
        return int(raw)
    except ValueError:
        return -1


def _parse_stamp(raw, link):
    """Parse an ISO-8601 stamp under the link's fromisoformat rule.

    A trailing Z is accepted only from the terminal link; earlier links raise and
    the record is treated as unparseable (returns None).
    """
    text = raw
    if text.endswith("Z"):
        if not links.active_at(links.FROMISOFORMAT_Z_FROM, link):
            return None
        text = text[:-1] + "+00:00"
    try:
        parsed = datetime.fromisoformat(text)
    except ValueError:
        return None
    return parsed


def _render_stamp(parsed, link):
    """Render a parsed stamp under the link's naive-versus-aware default.

    From the terminal link the aware path is used and the ISO string carries a
    +00:00 suffix; earlier links strip tzinfo and render naive.
    """
    if links.active_at(links.AWARE_RENDER_FROM, link):
        if parsed.tzinfo is None:
            parsed = parsed.replace(tzinfo=timezone.utc)
        return parsed.isoformat()
    return parsed.replace(tzinfo=None).isoformat()


def _merge_overrides(accumulated, over, link):
    """Merge a link's overrides into the accumulated map, stamped with the link.

    The | dict-union operator is only available from the 3.10 link, so a record's
    overrides cannot be absorbed at 3.7 or 3.8 at all; the earliest link that can
    absorb them is 3.10. Each override value is replaced by the link at which it
    was first absorbed, so the terminal map records 3.10 for an override on a
    record live from the floor, never 3.7. A port that merges at every link would
    stamp 3.7, which is the observable divergence. The | operator right-merges, so
    a key already present keeps its earliest stamp.
    """
    if not over:
        return accumulated
    if not links.active_at(links.DICT_UNION_FROM, link):
        return accumulated
    stamped = {name: link for name in over if name not in accumulated}
    return accumulated | stamped


def _fold_weight(running, weight, link):
    """Fold a weight into the running accumulator.

    math.prod lands at the 3.8 link, so from 3.8 the fold is a product; on the
    3.7 floor the fallback sums instead.
    """
    if links.active_at(links.MATH_PROD_FROM, link):
        import math

        return int(math.prod([running, weight]))
    return running + weight


def replay(records):
    """Run every record forward through the whole chain and return terminal state.

    Each record is re-processed at every link, because a real interpreter upgrade
    re-runs the ORIGINAL input under the next interpreter rather than inheriting a
    permanently dropped row. A record SURVIVES into the terminal key set iff it
    parses at the TERMINAL link, so a row that only the terminal interpreter can
    read (a Z-stamped row) still lands. Side effects accumulate only at the links
    where the record is live: its weight joins the fold once per live link and its
    override merges once per live link, so the terminal fold and the terminal
    override map depend on the WHOLE chain, not on any single hop.

    Returns a dict with the surviving per-key terminal state in first-seen key
    order, the terminal override map, and the terminal accumulated fold.
    """
    order = []
    terminal = {}
    overrides = {}
    fold = 1
    terminal_link = links.CHAIN[-1]
    for record in records:
        key = record["key"]
        raw_value = record["digits"]
        raw_stamp = record["stamp"]
        weight = record.get("weight", 1)
        over = record.get("over", {})
        for link in links.CHAIN:
            parsed_stamp = _parse_stamp(raw_stamp, link)
            if parsed_stamp is None:
                # Not readable at this link: it contributes no side effect here
                # and is not carried, but a later link may still read it.
                continue
            overrides = _merge_overrides(overrides, over, link)
            fold = _fold_weight(fold, weight, link)
        terminal_stamp = _parse_stamp(raw_stamp, terminal_link)
        if terminal_stamp is None:
            # Even the terminal interpreter cannot read it, so it never lands.
            continue
        value = _parse_digits(raw_value, terminal_link)
        rendered = _render_stamp(terminal_stamp, terminal_link)
        if key not in terminal:
            order.append(key)
        terminal[key] = {"value": value, "stamp": rendered}
    return {"order": order, "terminal": terminal, "overrides": overrides, "fold": fold}
