"""Command line front door for pgchain.

It reads a migration-record stream (one JSON object per non-blank line), folds
each record forward through the whole pinned interpreter chain, and prints one
terminal line per surviving key followed by a final accumulated-state line. The
terminal key line is the key, a space, and the compact-JSON terminal state.

Exit contract:
    0  the stream replayed (records may be dropped as unparseable)
    2  usage error (unknown flag, unknown subcommand, bad --limit)
    3  a record line is not a JSON object; stderr names the one-based line
    4  input path could not be read
    5  a migration step named with --apply is out of chain order; stderr names it
"""

import json
import sys

from . import links
from . import replay as replayer

USAGE = "pgchain [--apply LINK] [--format FORMAT] <replay|links> [PATH...]"
REQUIRED_FIELDS = ("key", "digits", "stamp")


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

    if opts["command"] not in ("replay", "links"):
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
                sys.stderr.write("pgchain: cannot read " + path + "\n")
                raise SystemExit(4) from None
        return "".join(chunks)
    return sys.stdin.read()


def parse_records(payload):
    records = []
    for offset, raw in enumerate(payload.splitlines()):
        line_number = offset + 1
        if not raw.strip():
            continue
        try:
            decoded = json.loads(raw)
        except json.JSONDecodeError:
            raise Malformed(line_number, "record line is not valid json") from None
        if not isinstance(decoded, dict):
            raise Malformed(line_number, "record line is not an object")
        for field in REQUIRED_FIELDS:
            if field not in decoded:
                raise Malformed(line_number, "missing field " + field)
        records.append(
            {
                "key": str(decoded["key"]),
                "digits": str(decoded["digits"]),
                "stamp": str(decoded["stamp"]),
                "weight": decoded.get("weight", 1),
                "over": decoded.get("over", {}),
            }
        )
    return records


def render(state, fmt):
    order = state["order"]
    terminal = state["terminal"]
    lines = []
    if fmt == "json":
        body = {
            "terminal": {key: terminal[key] for key in order},
            "overrides": state["overrides"],
            "fold": state["fold"],
        }
        return json.dumps(body, separators=(",", ":"))
    for key in order:
        lines.append(key + " " + json.dumps(terminal[key], separators=(",", ":")))
    lines.append(
        "overrides="
        + json.dumps(state["overrides"], separators=(",", ":"), sort_keys=True)
    )
    lines.append("fold=" + str(state["fold"]))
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
        sys.stderr.write("pgchain: migration step out of order at link " + err.link + "\n")
        return 5

    try:
        payload = read_lines(opts["paths"])
        records = parse_records(payload)
    except Malformed as err:
        sys.stderr.write(
            "pgchain: malformed record at line "
            + str(err.line_number)
            + ": "
            + err.reason
            + "\n"
        )
        return 3

    state = replayer.replay(records)
    text = render(state, opts["format"])
    sys.stdout.write(text + "\n" if text else "")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
