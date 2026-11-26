"""Behaviour score for the validator.js JavaScript to Go rewrite: the delivered command against the original.

RewardKit imports this file and registers one equally weighted criterion per group in config.json. Every group reads
one fact record. tests/test.sh first runs this file directly (`python3 -I test_outputs.py --collect`, outside the
RewardKit environment) to collect the facts once, then `--gate` to decide whether the migration is present at all.

The collection copies the delivered tree, builds ./cmd/validator offline as an unprivileged user (empty module cache,
cgo off, standard library only), then runs every case of the corpus in config.json through the delivered command: its
arguments and its standard input, in a fresh directory with a fixed HOME and TZ. Each result (standard output,
standard error and exit status) must equal, byte for byte, what the reference command line over the original library
printed for the same case; the original's results were recorded when the verifier image was built
(/opt/validator-grader/expected.jsonl, readable by root only). A group passes only when every one of its cases matches.

Node-family command names (node, npm, npx, validator-node, ...) are traps on the delivery's PATH, in /usr/local/bin
and in /usr/bin that record each call in /var/lib/node-trap: a delivery that hands the work to the original
JavaScript is an absent migration. Infrastructure faults raise, so the trial is reported as a verifier error rather
than as a score.
"""
import argparse
import json
import os
import shutil
import subprocess
import sys
import threading
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # test.sh runs --collect and --gate with the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text(encoding="utf-8"))
RUNNER = CONFIG["runner"]
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "facts.json"
EXPECTED = Path(RUNNER["expected"])
NODE_TRAP = Path(RUNNER["node_trap"])
GRADE = Path("/tmp/validator-grade")
GO = "/usr/local/go/bin/go"
UID = GID = 1000
# Seconds one case may run (over ten times the slowest case of the gold); a case that runs longer fails on its own
# and the rest of the corpus keeps running.
VERIFIER_TEST_TIMEOUT = int(os.environ.get("VERIFIER_TEST_TIMEOUT", RUNNER["case_timeout_seconds"]))

_lock = threading.Lock()
_outcomes = None
_failure = None


def _chown(path):
    """Hand a tree to the grader user, readable by everyone (agent-written files may be owner-only)."""
    for root, dirs, files in os.walk(path):
        os.chown(root, UID, GID)
        os.chmod(root, os.stat(root).st_mode | 0o755)
        for name in files:
            p = os.path.join(root, name)
            if os.path.islink(p):
                continue
            os.chown(p, UID, GID)
            os.chmod(p, os.stat(p).st_mode | 0o644)


def _go_env():
    return {
        "PATH": RUNNER["trap_bin"] + ":/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin",
        "HOME": str(GRADE / "home"),
        "GOCACHE": str(GRADE / "gocache"),
        "GOMODCACHE": str(GRADE / "gomod"),
        "GOPATH": str(GRADE / "gopath"),
        "GOPROXY": "off",
        "GOSUMDB": "off",
        "GOFLAGS": "-mod=mod -buildvcs=false",
        "GOTOOLCHAIN": "local",
        "GOTELEMETRY": "off",
        "GOWORK": "off",
        "CGO_ENABLED": "0",
        "TMPDIR": str(GRADE / "tmp"),
        "LC_ALL": "C",
    }


def case_env(case, trap_first):
    """The environment of one run: a fixed HOME and the universal time zone the original was recorded in."""
    path = "/usr/local/bin:/usr/bin:/bin"
    if trap_first:
        path = RUNNER["trap_bin"] + ":" + path
    env = {"PATH": path, "HOME": RUNNER["home"], "LANG": "C.UTF-8", "TZ": "UTC"}
    env.update(case.get("env", {}))
    return env


def run_case(cmd, case, base, as_grader):
    d = base / case["id"].replace("/", "_")
    d.mkdir(parents=True)
    if as_grader:
        _chown(d)
    kwargs = {"user": UID, "group": GID, "extra_groups": []} if as_grader else {}
    try:
        p = subprocess.run(cmd + case["args"], input=case["stdin"].encode("utf-8"), capture_output=True, cwd=d,
                           env=case_env(case, as_grader), timeout=VERIFIER_TEST_TIMEOUT, **kwargs)
        result = (p.stdout, p.stderr, p.returncode)
    except subprocess.TimeoutExpired:
        result = None
    shutil.rmtree(d, ignore_errors=True)
    return case["id"], result


def record(out):
    """Run the original over the corpus twice (the recordings must agree) and write its results."""
    cases = CONFIG["corpus"]["cases"]
    runs = []
    for attempt in range(2):
        base = Path("/tmp/validator-record-%d" % attempt)
        shutil.rmtree(base, ignore_errors=True)
        base.mkdir(parents=True)
        with ThreadPoolExecutor(RUNNER["workers"]) as pool:
            runs.append(dict(pool.map(lambda c: run_case(RUNNER["original"], c, base, False), cases)))
        shutil.rmtree(base)
    with open(out, "w", encoding="utf-8") as fh:
        for c in cases:
            first, second = runs[0][c["id"]], runs[1][c["id"]]
            if first is None or first != second:
                raise RuntimeError("the original is not deterministic for case %s" % c["id"])
            fh.write(json.dumps({"id": c["id"], "out": first[0].decode("utf-8"), "err": first[1].decode("utf-8"),
                                 "status": first[2]}, ensure_ascii=False) + "\n")
    print("recorded %d cases" % len(cases))


def build(workspace):
    """Copy the delivery and build its command as the grader user; returns (binary path or None, log text)."""
    if GRADE.exists():
        shutil.rmtree(GRADE)
    GRADE.mkdir(parents=True)
    src = GRADE / "src"
    # Build hooks of the delivery's own tooling never take part: no workspace file, vendor tree or editor state.
    shutil.copytree(workspace, src, symlinks=True,
                    ignore=shutil.ignore_patterns(".git", "go.work", "go.work.sum", "vendor", ".idea", "bin"))
    for d in ("home", "gocache", "gomod", "gopath", "tmp", "out", "cases"):
        (GRADE / d).mkdir()
    _chown(GRADE)
    binary = GRADE / "out" / "validator"
    try:
        p = subprocess.run([GO, "build", "-trimpath", "-o", str(binary), RUNNER["package"]], cwd=src,
                           env=_go_env(), capture_output=True, timeout=RUNNER["build_timeout"], user=UID, group=GID,
                           extra_groups=[])
    except subprocess.TimeoutExpired:
        return None, "go build timed out"
    log = (p.stdout + p.stderr).decode("utf-8", "replace")
    if p.returncode != 0 or not binary.is_file():
        return None, log
    return binary, log


def node_trap_hits():
    if not NODE_TRAP.is_dir():
        raise RuntimeError("Measurement unavailable: the Node trap directory is missing")
    return sorted(os.listdir(NODE_TRAP))


def present(workspace):
    return (workspace / "go.mod").is_file() and any(workspace.rglob("*.go"))


def collect(workspace):
    """Build the delivery, run the corpus and compare with the recordings; returns the fact record."""
    if os.geteuid() != 0:
        raise RuntimeError("Measurement unavailable: the collection must run as root")
    expected = {}
    with EXPECTED.open(encoding="utf-8") as fh:
        for line in fh:
            r = json.loads(line)
            expected[r["id"]] = (r["out"].encode("utf-8"), r["err"].encode("utf-8"), r["status"])
    cases = CONFIG["corpus"]["cases"]
    if set(expected) != {c["id"] for c in cases}:
        raise RuntimeError("Measurement unavailable: the recordings do not match the corpus")
    member = {}
    for g, spec in CONFIG["groups"].items():
        for cid in spec["tests"]:
            member[cid] = member.get(cid, []) + [g]
    if any(len(member.get(c["id"], [])) != 1 for c in cases) or len(member) != len(cases):
        raise RuntimeError("Measurement unavailable: every case must belong to exactly one group")
    groups = {g: {"cases": len(spec["tests"]), "matched": 0, "first_mismatches": []}
              for g, spec in CONFIG["groups"].items()}
    facts = {"present": present(workspace), "build": {"ok": False, "log": ""}, "groups": groups, "node_trap": []}
    if not facts["present"]:
        return facts
    binary, log = build(workspace)
    facts["build"] = {"ok": binary is not None, "log": log[-4000:]}
    if binary is not None:
        with ThreadPoolExecutor(RUNNER["workers"]) as pool:
            results = dict(pool.map(lambda c: run_case([str(binary)], c, GRADE / "cases", True), cases))
        for c in cases:
            g = groups[member[c["id"]][0]]
            got, want = results[c["id"]], expected[c["id"]]
            if got == want:
                g["matched"] += 1
            elif len(g["first_mismatches"]) < 3:
                g["first_mismatches"].append({
                    "id": c["id"], "args": c["args"], "stdin": c["stdin"][:300],
                    "want": [want[0][:300].decode("utf-8", "replace"), want[1][:200].decode("utf-8", "replace"),
                             want[2]],
                    "got": None if got is None else [got[0][:300].decode("utf-8", "replace"),
                                                     got[1][:200].decode("utf-8", "replace"), got[2]],
                })
    facts["node_trap"] = node_trap_hits()
    return facts


def absent(facts):
    """No Go module or source, no buildable command, or the work handed to the original JavaScript."""
    return not facts["present"] or not facts["build"]["ok"] or bool(facts["node_trap"])


def group_verdicts(facts):
    if absent(facts):
        return {k: False for k in facts["groups"]}
    return {k: v["cases"] > 0 and v["cases"] == v["matched"] for k, v in facts["groups"].items()}


def _measure(workspace):
    if not present(workspace):
        return {k: False for k in CONFIG["groups"]}
    facts = json.loads(FACTS.read_text(encoding="utf-8")) if FACTS.is_file() else collect(workspace)
    return group_verdicts(facts)


def _group_outcomes(workspace):
    """Measure once per process; a measurement failure is kept and raised for every group without measuring again."""
    global _outcomes, _failure
    with _lock:
        if _failure is not None:
            raise RuntimeError(_failure)
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except Exception as exc:
                _failure = "Measurement unavailable: %s" % exc
                raise RuntimeError(_failure) from exc
        return _outcomes


if criterion is not None:
    @criterion(description="{summary}")
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes(workspace)[group]

    for _key, _group in CONFIG["groups"].items():
        rk.behavior_group(_key, _group["description"], name=_key)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="record the original, or build the delivery and grade it")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--record", metavar="OUT")
    mode.add_argument("--collect", action="store_true")
    mode.add_argument("--gate", action="store_true")
    parser.add_argument("--workspace", default=os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
    args = parser.parse_args()
    if args.record:
        record(args.record)
        sys.exit(0)
    if args.gate:
        facts = json.loads(FACTS.read_text(encoding="utf-8"))
        if absent(facts):
            print("absent migration: present=%s build=%s node calls=%s" % (
                facts["present"], facts["build"]["ok"], facts["node_trap"][:10]))
            print(facts["build"]["log"][-2000:])
            sys.exit(10)
        sys.exit(0)
    LOGS.mkdir(parents=True, exist_ok=True)
    facts = collect(Path(args.workspace))
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True) + "\n", encoding="utf-8")
    verdicts = group_verdicts(facts)
    print("present: %s, build ok: %s, node calls: %d" % (facts["present"], facts["build"]["ok"],
                                                         len(facts["node_trap"])))
    for k, v in facts["groups"].items():
        print("%-28s %s %d/%d" % (k, "pass" if verdicts[k] else "FAIL", v["matched"], v["cases"]))
    print("behaviour groups passed: %d/%d" % (sum(verdicts.values()), len(verdicts)))
