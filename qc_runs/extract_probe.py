#!/usr/bin/env python3
"""Pull the judge-probe JSON payload out of a `codex exec --json` event log."""
import json
import re
import sys


def strings(obj):
    """Yield every string anywhere inside a nested structure."""
    if isinstance(obj, str):
        yield obj
    elif isinstance(obj, dict):
        for v in obj.values():
            yield from strings(v)
    elif isinstance(obj, list):
        for v in obj:
            yield from strings(v)


def payloads(raw):
    """Yield candidate JSON texts that look like a probe result, last-first."""
    found = []
    for line in raw.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            ev = json.loads(line)
        except Exception:
            continue
        for s in strings(ev):
            if '"criteria"' in s:
                found.append(s)
    # direct dicts (payload already structured, not a JSON-in-string)
    for line in raw.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            ev = json.loads(line)
        except Exception:
            continue

        def walk(o):
            if isinstance(o, dict):
                if "criteria" in o and isinstance(o["criteria"], list):
                    found.append(json.dumps(o))
                for v in o.values():
                    walk(v)
            elif isinstance(o, list):
                for v in o:
                    walk(v)

        walk(ev)
    return list(reversed(found))


def coerce(text):
    try:
        obj = json.loads(text)
    except Exception:
        m = re.search(r'\{.*"criteria".*\}', text, re.S)
        if not m:
            return None
        try:
            obj = json.loads(m.group(0))
        except Exception:
            return None
    if isinstance(obj, dict) and isinstance(obj.get("criteria"), list):
        return obj
    if isinstance(obj, dict):
        for v in obj.values():
            if isinstance(v, dict) and isinstance(v.get("criteria"), list):
                return v
    return None


def main():
    log, res, uuid, arm = sys.argv[1:5]
    raw = open(log, errors="replace").read()
    obj = None
    for cand in payloads(raw):
        obj = coerce(cand)
        if obj:
            break
    if not obj:
        print(f"PARSE_FAIL {uuid} {arm}")
        return 3
    obj.setdefault("bundle", uuid)
    obj.setdefault("arm", arm)
    json.dump(obj, open(res, "w"), indent=2)
    c = obj["criteria"]
    yes = sum(1 for x in c if x.get("verdict") == "yes")
    und = sum(1 for x in c if x.get("decidable") is False)
    uns = sum(1 for x in c if x.get("stated") is False)
    print(f"PARSED n={len(c)} yes={yes} no={len(c) - yes} undecidable={und} unstated={uns}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
