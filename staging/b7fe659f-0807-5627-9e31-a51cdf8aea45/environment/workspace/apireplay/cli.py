"""Command line front door for apireplay.

It reads a request stream (one JSON request object per non-blank line), replays
each against a single shared store, and prints one response line per request
followed by a final persisted-state line. The response line is the status, a
space, and the compact-JSON body; a 405 also carries its Allow set.

Exit contract:
    0  the stream replayed (individual requests may carry 4xx responses)
    2  usage error (unknown flag, unknown subcommand, bad --limit)
    3  a request line is not a JSON object; stderr names the one-based line
    4  input path could not be read
"""

import json
import sys

from . import views

USAGE = "apireplay [--base PATH] [--format FORMAT] <replay|routes> [PATH...]"


class Malformed(Exception):
    def __init__(self, line_number, reason):
        super().__init__(reason)
        self.line_number = line_number
        self.reason = reason


def parse_args(argv):
    opts = {"base": "", "format": "line", "limit": 0, "command": "", "paths": []}
    index = 0
    while index < len(argv):
        token = argv[index]
        if token == "--base":
            index += 1
            if index >= len(argv):
                raise SystemExit(2)
            opts["base"] = argv[index]
        elif token == "--format":
            index += 1
            if index >= len(argv) or argv[index] not in ("line", "json"):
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

    if opts["command"] not in ("replay", "routes"):
        raise SystemExit(2)
    return opts


def read_lines(paths):
    if paths:
        chunks = []
        for path in paths:
            try:
                with open(path, "r", encoding="utf-8") as handle:
                    chunks.append(handle.read())
            except OSError:
                sys.stderr.write("apireplay: cannot read " + path + "\n")
                raise SystemExit(4) from None
        return "".join(chunks)
    return sys.stdin.read()


def parse_requests(payload, base):
    requests = []
    for offset, raw in enumerate(payload.splitlines()):
        line_number = offset + 1
        if not raw.strip():
            continue
        try:
            decoded = json.loads(raw)
        except json.JSONDecodeError:
            raise Malformed(line_number, "request line is not valid json") from None
        if not isinstance(decoded, dict):
            raise Malformed(line_number, "request line is not an object")
        method = str(decoded.get("method", "GET"))
        path = base + str(decoded.get("path", "/"))
        # A body that is present but not a mapping is a JSON parse error at the
        # request layer, which DRF answers with a 400 detail envelope.
        body = decoded.get("body", {})
        requests.append({"method": method, "path": path, "body": body})
    return requests


def render(response, fmt):
    body = json.dumps(response.body, separators=(",", ":"))
    if fmt == "json":
        envelope = {"status": response.status, "body": response.body}
        if response.allow is not None:
            envelope["allow"] = response.allow
        return json.dumps(envelope, separators=(",", ":"))
    line = str(response.status) + " " + body
    if response.allow is not None:
        line += " allow=" + response.allow
    return line


def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    opts = parse_args(argv)

    if opts["command"] == "routes":
        names = sorted(views.ROUTES)
        sys.stdout.write("\n".join(names) + "\n" if names else "")
        return 0

    try:
        payload = read_lines(opts["paths"])
        requests = parse_requests(payload, opts["base"])
    except Malformed as err:
        sys.stderr.write(
            "apireplay: malformed request at line "
            + str(err.line_number)
            + ": "
            + err.reason
            + "\n"
        )
        return 3

    store = views.Store()
    out = []
    for request in requests:
        if not isinstance(request["body"], dict):
            out.append(
                render(views.Response(400, {"detail": "JSON parse error."}), opts["format"])
            )
            continue
        response = views.dispatch(store, request["method"], request["path"], request["body"])
        out.append(render(response, opts["format"]))

    out.append("persisted=" + str(store.count()))
    sys.stdout.write("\n".join(out) + "\n" if out else "")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
