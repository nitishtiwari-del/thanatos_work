"""The interpreter-chain link table, re-created faithfully and offline.

The chain is 3.6 -> 3.8 -> 3.10 -> 3.12. Each link carries the CPython version
defaults that are observable at that interpreter and that differ from an adjacent
link. The link order is load-bearing: a cell is folded forward through the links
in THIS order, with the prior link's accumulator as the next link's input, so an
effect introduced at one link compounds into every later link.
"""

# The pinned chain, in order. The terminal link is the one a checker grades.
CHAIN = ("3.6", "3.8", "3.10", "3.12")

# The link at which each version default lands. A default is ACTIVE at a link if
# the link's version is at or past the landing link in CHAIN order.
DICT_ORDER_EQ_FROM = "3.8"     # insertion-order dict frozen as a guarantee in 3.7
CASEFOLD_SORT_FROM = "3.10"    # tightened casefold special-casing across the chain
FROMISOFORMAT_SPACE_FROM = "3.12"  # fromisoformat accepts a space separator from 3.11
MATH_PROD_FROM = "3.8"         # math.prod lands in 3.8


def _index(link):
    return CHAIN.index(link)


def active_at(landing, link):
    """True when a default that lands at ``landing`` is active at ``link``."""
    return _index(link) >= _index(landing)
