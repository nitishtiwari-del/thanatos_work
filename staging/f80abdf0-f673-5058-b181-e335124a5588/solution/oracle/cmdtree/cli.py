"""Command line front door for the cmdtree port.

Mirrors the Go source's argument grammar and exit contract exactly:

    0  success
    2  usage error (unknown flag, bad --budget or --step integer, no command)
    3  unknown command name on the resolve path
    4  plan file could not be read
"""

import json
import sys

from . import tree

USAGE = "cmdtree: usage: cmdtree [--budget N] [--step N] <list|tree|plan|resolve> [PATH...]"


def build():
    """Register the fixed command tree in first-seen order."""
    root = tree.Command("cmdtree", 0)
    srv = root.add("serve")
    srv.add("start")
    srv.add("stop")
    root.add("auth")
    db = root.add("db")
    db.add("migrate")
    db.add("seed")
    root.add("version")
    return root


def parse_int(text):
    """Reproduce Go's strconv.Atoi: a leading sign and decimal digits only, and
    the int64 range Go's int carries. Python's int is unbounded, so a value past
    the signed 64-bit limit must be rejected as Go's Atoi rejects an overflow,
    returning the usage error rather than silently accepting an out-of-range int.
    """
    body = text[1:] if text[:1] in "+-" else text
    if not body or not body.isdigit():
        return None
    value = int(text)
    if value < -(2 ** 63) or value > 2 ** 63 - 1:
        return None
    return value


def parse_args(argv):
    budget = 0
    step = 1
    command = ""
    paths = []
    i = 0
    while i < len(argv):
        token = argv[i]
        if token == "--budget":
            i += 1
            if i >= len(argv):
                return None
            n = parse_int(argv[i])
            if n is None:
                return None
            budget = n
        elif token == "--step":
            i += 1
            if i >= len(argv):
                return None
            n = parse_int(argv[i])
            if n is None:
                return None
            step = n
        elif token.startswith("-"):
            return None
        elif command == "":
            command = token
        else:
            paths.append(token)
        i += 1
    if command not in ("list", "tree", "plan", "resolve"):
        return None
    return budget, step, command, paths


def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    parsed = parse_args(argv)
    if parsed is None:
        sys.stderr.write(USAGE + "\n")
        return 2
    budget, step, command, paths = parsed

    root = build()

    if command == "list":
        sys.stdout.write(json.dumps(root.order(), separators=(",", ":")) + "\n")
        return 0

    if command == "tree":
        sys.stdout.write(
            json.dumps(tree.tree_by_depth(root), separators=(",", ":")) + "\n"
        )
        return 0

    if command == "resolve":
        node, unknown = root.resolve(paths)
        if unknown != "":
            sys.stderr.write('cmdtree: unknown command "' + unknown + '"\n')
            return 3
        sys.stdout.write(node.name + " depth=" + str(node.depth) + "\n")
        return 0

    if command == "plan":
        if paths:
            try:
                with open(paths[0], "r", encoding="utf-8") as handle:
                    handle.read()
            except OSError:
                sys.stderr.write("cmdtree: cannot read " + paths[0] + "\n")
                return 4
        q, r = tree.divmod_go(budget, step)
        count = len(root.order())
        w = tree.weight(budget, count)
        sys.stdout.write("q=" + str(q) + " r=" + str(r) + " weight=" + w + "\n")
        return 0

    return 2


if __name__ == "__main__":
    raise SystemExit(main())
