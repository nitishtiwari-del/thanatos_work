"""Command line front door for agatechain.

It reads a tabular-cell stream (one JSON object per non-blank line), folds each
cell forward through the whole pinned interpreter chain, and prints the terminal
per-column aggregate. The terminal aggregate is one line per field in a fixed
order followed by a final fold line.

Exit contract:
    0  the stream folded (cells may be dropped as unparseable)
    2  usage error (unknown flag, unknown subcommand)
    3  a cell line is not a JSON object; stderr names the one-based line
    4  input path could not be read
    5  a migration step named with --apply is out of chain order; stderr names it
"""

import json
import sys

from . import links
from . import fold as folder

USAGE = "agatechain [--apply LINK] [--format FORMAT] <fold|links> [PATH...]"
REQUIRED_FIELDS = ("value", "stamp")


class Malformed(Exception):
    def __init__(self, line_number, reason):
        super().__init__(reason)
        self.line_number = line_number
        self.reason = reason


class OutOfOrder(Exception):
    def __init__(self, link):
        super().__init__("out of order")
        self.link = link


def parse_args(argv):
    opts = {"apply": [], "format": "line", "command": "", "paths": []}
    index = 0
    while index < len(argv):
        token = argv[index]
        if token == "--apply":
            index += 1
            if index >= len(argv):
                raise SystemExit(2)
            opts["apply"].append(argv[index])
        elif token == "--format":
            index += 1
            if index >= len(argv) or argv[index] not in ("line", "json"):
                raise SystemExit(2)
            opts["format"] = argv[index]
        elif token.startswith("-"):
            raise SystemExit(2)
        elif not opts["command"]:
            opts["command"] = token
        else:
            opts["paths"].append(token)
        index += 1

    if opts["command"] not in ("fold", "links"):
        raise SystemExit(2)
    return opts


def check_order(applied):
    """A step applied with --apply must name links in CHAIN order.

    The chain is folded forward; naming 3.10 before 3.8 is a step applied out of
    order, which the source contract exits 5 for.
    """
    seen = -1
    for link in applied:
        if link not in links.CHAIN:
            raise OutOfOrder(link)
        position = links.CHAIN.index(link)
        if position <= seen:
            raise OutOfOrder(link)
        seen = position


def read_lines(paths):
    if paths:
        chunks = []
        for path in paths:
            try:
                with open(path, "r", encoding="utf-8") as handle:
                    chunks.append(handle.read())
            except OSError:
                sys.stderr.write("agatechain: cannot read " + path + "\n")
                raise SystemExit(4) from None
        return "".join(chunks)
    return sys.stdin.read()


def parse_cells(payload):
    cells = []
    for offset, raw in enumerate(payload.splitlines()):
        line_number = offset + 1
        if not raw.strip():
            continue
        try:
            decoded = json.loads(raw)
        except json.JSONDecodeError:
            raise Malformed(line_number, "cell line is not valid json") from None
        if not isinstance(decoded, dict):
            raise Malformed(line_number, "cell line is not an object")
        for field in REQUIRED_FIELDS:
            if field not in decoded:
                raise Malformed(line_number, "missing field " + field)
        cells.append(
            {
                "value": int(decoded["value"]),
                "stamp": str(decoded["stamp"]),
                "weight": decoded.get("weight", 1),
                "label": str(decoded.get("label", "")),
            }
        )
    return cells


def render(state, fmt):
    if fmt == "json":
        return json.dumps(state, separators=(",", ":"), sort_keys=True)
    lines = [
        "rows=" + str(state["rows"]),
        "mean=" + state["mean"],
        "labels=" + json.dumps(state["labels"], separators=(",", ":")),
        "order=" + str(state["order"]),
        "fold=" + str(state["fold"]),
    ]
    return "\n".join(lines)


def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    opts = parse_args(argv)

    if opts["command"] == "links":
        sys.stdout.write("\n".join(links.CHAIN) + "\n")
        return 0

    try:
        check_order(opts["apply"])
    except OutOfOrder as err:
        sys.stderr.write("agatechain: migration step out of order at link " + err.link + "\n")
        return 5

    try:
        payload = read_lines(opts["paths"])
        cells = parse_cells(payload)
    except Malformed as err:
        sys.stderr.write(
            "agatechain: malformed cell at line "
            + str(err.line_number)
            + ": "
            + err.reason
            + "\n"
        )
        return 3

    state = folder.fold(cells)
    text = render(state, opts["format"])
    sys.stdout.write(text + "\n" if text else "")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
