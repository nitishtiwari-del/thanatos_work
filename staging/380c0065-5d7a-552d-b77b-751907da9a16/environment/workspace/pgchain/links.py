"""The interpreter-chain link table, re-created faithfully and offline.

The chain is 3.7 -> 3.8 -> 3.10 -> 3.12. Each link carries the CPython version
defaults that are observable at that interpreter and that differ from an
adjacent link. The link order is load-bearing: a record is folded forward
through the links in THIS order, with the prior link's output as the next link's
input, so an effect introduced at one link compounds into every later link.
"""

# The pinned chain, in order. The terminal link is the one a checker grades.
CHAIN = ("3.7", "3.8", "3.10", "3.12")

# The link at which each version default lands. A default is ACTIVE at a link if
# the link's version is at or past the landing link in CHAIN order.
INT_MAX_STR_DIGITS_FROM = "3.12"   # int() rejects >4300-digit strings from 3.11
FROMISOFORMAT_Z_FROM = "3.12"      # fromisoformat accepts a trailing Z from 3.11
AWARE_RENDER_FROM = "3.12"         # utcnow() deprecated from 3.12, render aware
DICT_UNION_FROM = "3.10"           # the | dict-union operator lands in 3.9
MATH_PROD_FROM = "3.8"             # math.prod lands in 3.8

# The int-max-str-digits ceiling CPython enforces once the limit is active.
INT_MAX_STR_DIGITS = 4300


def _index(link):
    return CHAIN.index(link)


def active_at(landing, link):
    """True when a default that lands at ``landing`` is active at ``link``."""
    return _index(link) >= _index(landing)
