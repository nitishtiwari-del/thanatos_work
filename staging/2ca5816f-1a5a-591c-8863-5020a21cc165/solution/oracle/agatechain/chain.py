"""The interpreter-chain fold, re-expressed for the terminal 3.12 runtime.

The source split its behaviour across links.py and fold.py; this port folds both
into one module, because the migrated tree no longer carries the source marker
layout. The chain table and every per-link version rule are encoded explicitly:
the terminal interpreter cannot be trusted to reproduce an earlier link's
default, so each rule is gated on the link's position in the chain.
"""

from collections import OrderedDict
from datetime import datetime
from decimal import Decimal, ROUND_HALF_EVEN
import math

# The pinned chain, in order. The terminal link is the one a checker grades.
CHAIN = ("3.6", "3.8", "3.10", "3.12")

# Landing links of each version default, mirrored from the source.
DICT_ORDER_EQ_FROM = "3.8"
CASEFOLD_SORT_FROM = "3.10"
FROMISOFORMAT_SPACE_FROM = "3.12"
MATH_PROD_FROM = "3.8"


def active_at(landing, link):
    """True when a default that lands at ``landing`` is active at ``link``."""
    return CHAIN.index(link) >= CHAIN.index(landing)


def _parse_stamp(raw, link):
    # The terminal interpreter parses a space separator everywhere; the source
    # does so only from the terminal link, so drop a space-separated stamp before.
    text = raw
    if " " in text and not active_at(FROMISOFORMAT_SPACE_FROM, link):
        return None
    try:
        return datetime.fromisoformat(text)
    except ValueError:
        return None


def _round_mean(total, rows):
    if rows == 0:
        return Decimal("0")
    mean = Decimal(total) / Decimal(rows)
    return mean.quantize(Decimal("0.01"), rounding=ROUND_HALF_EVEN)


def _order_tag(current, accumulated, link):
    # The | and OrderedDict equality are always-equal on 3.12, so a port that
    # tagged at every link would stamp 3.6; gate on the 3.8 landing link and keep
    # the tag sticky so the terminal tag names the earliest unifying link.
    if current != "floor":
        return current
    plain = dict(accumulated)
    ordered = OrderedDict(accumulated)
    if active_at(DICT_ORDER_EQ_FROM, link) and plain == dict(ordered):
        return link
    return current


def _fold_weight(running, weight, link):
    # math.prod exists on 3.12, so gate the product on the 3.8 landing link and
    # sum on the 3.6 floor.
    if active_at(MATH_PROD_FROM, link):
        return int(math.prod([running, weight]))
    return running + weight


def _sort_labels(labels, link):
    # Key on str.lower before the 3.10 link and on str.casefold from it, so a
    # label pair the two orderings disagree on lands in the terminal order.
    if active_at(CASEFOLD_SORT_FROM, link):
        return sorted(labels, key=lambda text: text.casefold())
    return sorted(labels, key=lambda text: text.lower())


def fold(cells):
    """Fold every cell forward through the whole chain to terminal state.

    A cell survives iff the terminal link can read its stamp, so a space-stamped
    row the earlier links could not parse still lands. The weight fold and the
    order tag accumulate once per live link, so the terminal fold and the terminal
    tag depend on the whole chain.
    """
    total = 0
    rows = 0
    fold_acc = 1
    labels = []
    seen_map = {}
    tag = "floor"
    terminal_link = CHAIN[-1]
    for cell in cells:
        raw_stamp = cell["stamp"]
        value = cell["value"]
        weight = cell["weight"]
        label = cell["label"]
        live_links = [link for link in CHAIN if _parse_stamp(raw_stamp, link) is not None]
        if terminal_link not in live_links:
            continue
        rows += 1
        total += value
        if label:
            seen_map[label] = seen_map.get(label, 0) + 1
            if label not in labels:
                labels.append(label)
        for link in live_links:
            fold_acc = _fold_weight(fold_acc, weight, link)
            tag = _order_tag(tag, seen_map, link)
    mean = _round_mean(total, rows)
    sorted_labels = _sort_labels(labels, terminal_link)
    return {
        "rows": rows,
        "mean": str(mean),
        "labels": sorted_labels,
        "order": tag,
        "fold": fold_acc,
    }
