"""Fold a tabular cell forward through the whole interpreter chain.

The folder applies one link at a time, in CHAIN order, carrying the prior link's
accumulator into the next link. The terminal state after 3.12 is the graded
value; no single link's intermediate state is reported.
"""

from collections import OrderedDict
from datetime import datetime
from decimal import Decimal, ROUND_HALF_EVEN

from . import links


def _parse_stamp(raw, link):
    """Parse an ISO-8601 stamp under the link's fromisoformat rule.

    A space date-time separator is accepted only from the terminal link; earlier
    links raise and the cell is treated as unparseable (returns None).
    """
    text = raw
    if " " in text:
        if not links.active_at(links.FROMISOFORMAT_SPACE_FROM, link):
            return None
    try:
        parsed = datetime.fromisoformat(text)
    except ValueError:
        return None
    return parsed


def _round_mean(total, seen, link):
    """Round a running decimal mean half-to-even to two places at this link.

    agate reduces every numeric cell through decimal.Decimal with
    ROUND_HALF_EVEN. The mean is re-rounded at every link, so a half-way value
    folds to the even neighbour and the rounding compounds across the chain. A
    port that lets a binary float stand in rounds the ties the wrong way.
    """
    if seen == 0:
        return Decimal("0")
    mean = Decimal(total) / Decimal(seen)
    return mean.quantize(Decimal("0.01"), rounding=ROUND_HALF_EVEN)


def _order_tag(current, accumulated, link):
    """Tag the accumulated seen-value map ordered under the link's dict-eq rule.

    From the 3.8 link an insertion-order dict compares equal to an OrderedDict
    with the same items, so the folder unifies the two representations and tags
    the map with the EARLIEST link that could unify them, which is why the tag is
    sticky: once set it is never overwritten by a later link. On the 3.6 floor
    OrderedDict equality is order-sensitive and the plain-dict projection already
    differs, so the floor cannot unify and the tag is left at its prior value. A
    port that reads the terminal always-equal default would tag 3.6, the floor.
    """
    if current != "floor":
        return current
    plain = dict(accumulated)
    ordered = OrderedDict(accumulated)
    if links.active_at(links.DICT_ORDER_EQ_FROM, link):
        # From 3.8 the two representations are interchangeable; record the link.
        if plain == dict(ordered):
            return link
    return current


def _fold_weight(running, weight, link):
    """Fold a weight into the running accumulator.

    math.prod lands at the 3.8 link, so from 3.8 the fold is a product; on the
    3.6 floor the fallback sums instead.
    """
    if links.active_at(links.MATH_PROD_FROM, link):
        import math

        return int(math.prod([running, weight]))
    return running + weight


def _sort_labels(labels, link):
    """Sort a label set under the link's casefold-versus-lower default.

    From the 3.10 link the key is str.casefold; before it the key is str.lower.
    A label pair that casefold orders differently from lower lands one way at the
    floor and the other from 3.10, so the terminal order depends on the chain.
    """
    if links.active_at(links.CASEFOLD_SORT_FROM, link):
        return sorted(labels, key=lambda text: text.casefold())
    return sorted(labels, key=lambda text: text.lower())


def fold(cells):
    """Run every cell forward through the whole chain and return terminal state.

    Each cell is re-processed at every link, because a real interpreter upgrade
    re-runs the ORIGINAL input under the next interpreter rather than inheriting a
    permanently dropped row. A cell SURVIVES into the terminal column iff it
    parses at the TERMINAL link, so a cell that only the terminal interpreter can
    read (a space-separated timestamp) still lands. Side effects accumulate only
    at the links where the cell is live: its weight joins the fold once per live
    link and its value joins the running mean once per live link, so the terminal
    fold and the terminal rounded mean depend on the WHOLE chain, not on any
    single hop.

    The row count and the running mean accumulate once per surviving cell, where
    a cell survives iff the terminal link can parse its stamp. The weight fold,
    the order tag and the label sort are the chain-dependent parts: the fold
    multiplies from the 3.8 link and sums on the 3.6 floor, the order tag records
    the earliest link that could unify the dict representations, and the labels
    are ordered under the terminal casefold default. A cell live only from the
    terminal link (a space-separated stamp) still contributes its weight once per
    live link, so even the fold of a late-surviving cell depends on which links
    read it.

    Returns a dict with the terminal row count, the terminal rounded mean, the
    terminal sorted label set, the terminal order tag, and the terminal fold.
    """
    total = 0
    rows = 0
    fold_acc = 1
    labels = []
    seen_map = {}
    tag = "floor"
    terminal_link = links.CHAIN[-1]
    for cell in cells:
        raw_stamp = cell["stamp"]
        value = cell["value"]
        weight = cell.get("weight", 1)
        label = cell.get("label", "")
        live_links = [link for link in links.CHAIN if _parse_stamp(raw_stamp, link) is not None]
        if terminal_link not in live_links:
            # Even the terminal interpreter cannot read it, so it never lands.
            continue
        rows += 1
        total += value
        if label:
            seen_map[label] = seen_map.get(label, 0) + 1
            if label not in labels:
                labels.append(label)
        for link in live_links:
            # The weight joins the fold once per live link and the order tag is
            # evaluated once per live link, so both depend on the whole chain.
            fold_acc = _fold_weight(fold_acc, weight, link)
            tag = _order_tag(tag, seen_map, link)
    mean = _round_mean(total, rows, terminal_link)
    sorted_labels = _sort_labels(labels, terminal_link)
    return {
        "rows": rows,
        "mean": str(mean),
        "labels": sorted_labels,
        "order": tag,
        "fold": fold_acc,
    }
