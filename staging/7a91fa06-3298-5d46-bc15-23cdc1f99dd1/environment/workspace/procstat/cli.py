"""Command line front door for procstat.

Exit contract:
    0  success
    2  usage error (unknown flag, unknown subcommand, bad --limit)
    3  malformed record; stderr names the one-based line number
    4  input path could not be read
"""

import json
import sys

from . import stats

USAGE = "procstat [--since TS] [--format FORMAT] <summarise|tail|verify> [PATH...]"
REQUIRED_FIELDS = ("proc", "uptime_ms", "restart_seed", "ts")


class Malformed(Exception):
    def __init__(self, line_number: int, reason: str) -> None:
        super().__init__(reason)
        self.line_number = line_number
        self.reason = reason


def parse_args(argv: list[str]) -> dict:
    opts = {"since": "", "format": "json", "limit": 3, "command": "", "paths": []}
    index = 0
    while index < len(argv):
        token = argv[index]
        if token == "--since":
            index += 1
            if index >= len(argv):
                raise SystemExit(2)
            opts["since"] = argv[index]
        elif token == "--format":
            index += 1
            if index >= len(argv) or argv[index] not in ("json", "text"):
                raise SystemExit(2)
            opts["format"] = argv[index]
        elif token == "--limit":
            index += 1
            if index >= len(argv):
                raise SystemExit(2)
            try:
                opts["limit"] = int(argv[index])
            except ValueError:
                raise SystemExit(2) from None
        elif token.startswith("-"):
            raise SystemExit(2)
        elif not opts["command"]:
            opts["command"] = token
        else:
            opts["paths"].append(token)
        index += 1

    if opts["command"] not in ("summarise", "tail", "verify"):
        raise SystemExit(2)
    return opts


def read_records(paths: list[str], since: str) -> list[dict]:
    payload = ""
    if paths:
        chunks = []
        for path in paths:
            try:
                with open(path, "r", encoding="utf-8") as handle:
                    chunks.append(handle.read())
            except OSError:
                sys.stderr.write("procstat: cannot read " + path + "\n")
                raise SystemExit(4) from None
        payload = "".join(chunks)
    else:
        payload = sys.stdin.read()

    records = []
    for offset, raw in enumerate(payload.splitlines()):
        line_number = offset + 1
        if not raw.strip():
            continue
        try:
            record = json.loads(raw)
        except json.JSONDecodeError:
            raise Malformed(line_number, "not valid json") from None
        if not isinstance(record, dict):
            raise Malformed(line_number, "record is not an object")
        for field in REQUIRED_FIELDS:
            if field not in record:
                raise Malformed(line_number, "missing field " + field)
        if since and str(record["ts"]) < since:
            continue
        records.append(record)
    return records


def render_text(summary: dict) -> str:
    lines = []
    for proc, body in summary.items():
        lines.append(
            proc
            + " count=" + str(body["count"])
            + " p50=" + format(body["p50"], ".1f")
            + " p90=" + format(body["p90"], ".1f")
            + " colours=" + ",".join(str(colour) for colour in body["colours"])
        )
    return "\n".join(lines)


def main(argv: list[str] | None = None) -> int:
    argv = list(sys.argv[1:] if argv is None else argv)
    opts = parse_args(argv)

    try:
        records = read_records(opts["paths"], opts["since"])
    except Malformed as err:
        sys.stderr.write(
            "procstat: malformed record at line "
            + str(err.line_number)
            + ": "
            + err.reason
            + "\n"
        )
        return 3

    summary = stats.summarise(records)

    if opts["command"] == "verify":
        sys.stdout.write(str(len(records)) + "\n")
        return 0

    if opts["command"] == "tail":
        rows = stats.tail(summary, opts["limit"])
        sys.stdout.write(json.dumps(rows, separators=(",", ":")) + "\n")
        return 0

    if opts["format"] == "text":
        text = render_text(summary)
        sys.stdout.write(text + "\n" if text else "")
        return 0

    sys.stdout.write(json.dumps(summary, separators=(",", ":")) + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
