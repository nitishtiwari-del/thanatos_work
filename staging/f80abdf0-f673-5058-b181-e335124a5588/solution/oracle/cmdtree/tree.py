"""A byte-for-byte port of the Go command-tree core cmdtree relies on.

Command registration order, the integer div/mod sign rules, the depth ordering
and the float rendering all match the Go source exactly rather than inheriting
Python's own defaults.
"""


class Command:
    """One node of the command tree."""

    def __init__(self, name, depth):
        self.name = name
        self.depth = depth
        self._children = {}
        self._order = []

    def add(self, name):
        """Register a child, preserving first-seen registration order.

        A Python dict already preserves insertion order, so the port keeps the
        explicit order list only to mirror the Go source one-to-one; it never
        sorts the names.
        """
        if name not in self._children:
            self._order.append(name)
        child = Command(name, self.depth + 1)
        self._children[name] = child
        return child

    def child(self, name):
        return self._children.get(name)

    def order(self):
        return list(self._order)

    def resolve(self, path):
        """Walk a path of command names, returning (node, unknown)."""
        node = self
        for name in path:
            nxt = node.child(name)
            if nxt is None:
                return None, name
            node = nxt
        return node, ""

    def flatten(self):
        """Return every descendant in first-seen pre-order as (name, depth)."""
        rows = []

        def walk(cmd):
            for name in cmd._order:
                ch = cmd._children[name]
                rows.append((ch.name, ch.depth))
                walk(ch)

        walk(self)
        return rows


def tree_by_depth(root):
    """Sort the flattened tree by descending depth, stably.

    Python's sorted is stable, so sorting on the depth key alone keeps equal-depth
    commands in registration order, reproducing Go's sort.SliceStable. Folding the
    name into the key would reorder ties and diverge.
    """
    flat = root.flatten()
    ordered = sorted(flat, key=lambda row: -row[1])
    return [{"name": name, "depth": depth} for name, depth in ordered]


def divmod_go(budget, step):
    """Go integer division and modulo.

    Go's / truncates toward zero and Go's % takes the dividend's sign. Python's //
    floors and Python's % takes the divisor's sign, so for a negative budget both
    differ. Implement truncation and dividend-signed remainder explicitly.
    """
    q = abs(budget) // abs(step)
    if (budget < 0) != (step < 0):
        q = -q
    r = budget - q * step
    return q, r


def weight(budget, count):
    """Render budget/count the way Go's %v prints a float64."""
    return go_float(float(budget) / float(count))


def go_float(v):
    """Reproduce strconv.FormatFloat(v, 'g', -1, 64) / fmt's %v for a float64.

    Python's repr already yields the shortest round-trip digits, so only Go's
    exponent/fixed choice and its dropping of a trailing ``.0`` have to be
    reimposed. Go uses exponent form iff the decimal exponent E is < -4 or > 20;
    otherwise fixed, with no trailing zero on a whole value.
    """
    if v != v:
        return "NaN"
    if v == float("inf"):
        return "+Inf"
    if v == float("-inf"):
        return "-Inf"
    if v == 0.0:
        return "0"
    neg = v < 0.0
    a = -v if neg else v
    r = repr(a)
    if "e" in r:
        mant, exp_s = r.split("e")
        exp10 = int(exp_s)
    else:
        mant, exp10 = r, 0
    if "." in mant:
        ip, fp = mant.split(".")
    else:
        ip, fp = mant, ""
    all_digits = ip + fp
    stripped = all_digits.lstrip("0")
    lead = len(all_digits) - len(stripped)
    sig = stripped.rstrip("0") or "0"
    # E is the base-ten exponent of the first significant digit.
    E = (len(ip) - 1 - lead) + exp10
    if E < -4 or E > 20:
        body = _format_e(sig, E)
    else:
        body = _format_f(sig, E)
    return "-" + body if neg else body


def _format_e(sig, E):
    if len(sig) == 1:
        mant = sig
    else:
        mant = sig[0] + "." + sig[1:]
    sign = "+" if E >= 0 else "-"
    return "%se%s%02d" % (mant, sign, abs(E))


def _format_f(sig, E):
    nd = len(sig)
    if E >= 0:
        if nd <= E + 1:
            return sig + "0" * (E + 1 - nd)
        return sig[: E + 1] + "." + sig[E + 1 :]
    return "0." + "0" * (-E - 1) + sig
