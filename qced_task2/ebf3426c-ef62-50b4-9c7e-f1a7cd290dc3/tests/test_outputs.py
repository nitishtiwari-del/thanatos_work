"""Behaviour score for the sqlite-utils Python to Rust rewrite (Harbor RewardKit criteria).

Every graded behaviour is differential. The verifier image installs the original sqlite-utils 3.39.1 (on Python 3.12
with SQLite 3.53.2 built from the same amalgamation and options as rusqlite's bundled build) and, at image build
time, runs it once over the case corpus in config.json (`--record`); the recordings stay in a root-only directory.
No expected value is written down anywhere in the grader.

A case prepares a scratch directory (input files, fixture databases built with the verifier's own sqlite3 module,
file modification times), then runs one or more `sqlite-utils` command lines in it. What is compared, after
folding the random 12-hex-digit suffixes the original gives temporary tables and columns: each command's standard
output, standard error and exit status, and a canonical dump of every database file left in the directory
(journal mode, the schema rows, every row of every table, and the logical contents of full-text indexes).

tests/test.sh runs this file once with --collect, which copies the delivered tree (build scripts and cargo
configuration left out), builds it offline with the vendored crates as the unprivileged `grader` user, runs every
case with the delivered binary as that user and writes one fact record. RewardKit then registers one equally
weighted criterion per group of config.json: a group passes only when every case in it matches. Infrastructure
faults raise, so the trial is reported as a verifier error rather than as a score.

--collect exits 10 for an absent migration, which test.sh scores 0 without the judge: the `sqlite-utils` binary
does not build, or the delivered build or binary hands the work to Python or the original. The grader user can
execute neither Python nor the original (tests/Dockerfile), and Python command names are traps that record each
call in /var/lib/py-trap: /opt/py-trap/bin (`python`, `python3`, `python3.12`, `pip`, `pip3`, `pip3.12`,
`sqlite-utils`) comes first on the PATH of the delivered build and of every delivered case, and the same names in
/opt/original/bin (the original's location in the task image) are traps too. In the copy that is built and run, an
executable carrying a Python interpreter (a frozen Python program) becomes such a trap as well, and the delivered
tree is closed to the grader user while the build and the cases run. A recorded call, or a binary
that embeds a Python interpreter (links or loads libpython), is an absent migration. Python files left in the tree
are not an absent migration; they cost the judge's criteria.
"""
import base64
import concurrent.futures
import json
import os
import re
import shutil
import sqlite3
import stat
import subprocess
import sys
import tempfile
import threading
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # test.sh runs --collect with the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text(encoding="utf-8"))
RUNNER = CONFIG["runner"]
CASES = json.loads(CONFIG["source_files"]["corpus/cases.json"])
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
SUMMARY = LOGS / "grading-summary.json"
RECORDINGS = Path(RUNNER["recordings"])
ORIGINAL = RUNNER["original"]
CASE_ROOT = RUNNER["case_root"]
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/sqlu-grade"))
VENDOR = RUNNER["vendor"]
GRADER_UID = GRADER_GID = 1000
STEP_TIMEOUT = 60
BUILD_TIMEOUT = 2400
# Build scripts and cargo/toolchain configuration of the delivery are not used: the grader builds with the
# toolchain and vendored crates of the image.
IGNORED = shutil.ignore_patterns("target", ".git", "build.rs", ".cargo", "config.toml", "config", "rust-toolchain",
                                 "rust-toolchain.toml")
BASE_ENV = {"PATH": "/usr/local/bin:/usr/bin:/bin", "LANG": "C.UTF-8", "TZ": "UTC"}
TRAP_BIN = "/opt/py-trap/bin"
TRAP_LOG = Path("/var/lib/py-trap")
# Markers of a Python interpreter in an executable: libpython linked or loaded, the embedding API's entry points.
PY_MARKERS = (b"libpython", b"Py_Initialize", b"Py_BytesMain", b"PyRun_SimpleString")
PY_TRAP = (b'#!/bin/sh\n: > "/var/lib/py-trap/$(id -u).$$.frozen-python"\n'
           b'echo "Python is not available to the delivery" >&2\nexit 127\n')
RANDOM_HEX = re.compile(r"_[0-9a-f]{12}(?![0-9a-f])")
# Full-text index storage whose layout depends on transaction boundaries; the index contents are compared
# through fts5vocab/fts4aux instead.
FTS_LAYOUT_TABLES = ("_data", "_idx", "_segments", "_segdir")

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


def normalise(text):
    return RANDOM_HEX.sub("_RANDOM", text)


def dump_db(path):
    """A canonical, layout-independent text dump of an SQLite database file (read from a copy)."""
    if not os.path.exists(path):
        return "<missing>"
    size = os.path.getsize(path)
    tmp = tempfile.mkdtemp(prefix="sqlu-dump-")
    try:
        copy = os.path.join(tmp, "db")
        shutil.copyfile(path, copy)
        for suffix in ("-wal", "-shm"):
            if os.path.exists(path + suffix):
                shutil.copyfile(path + suffix, copy + suffix)
        lines = ["size-zero" if size == 0 else "size-nonzero"]
        try:
            conn = sqlite3.connect(copy)
            lines.extend(_dump(conn))
            conn.close()
        except sqlite3.DatabaseError as e:
            lines.append("error: {}: {}".format(type(e).__name__, e))
        return "\n".join(lines)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


def _dump(conn):
    out = ["journal_mode: {}".format(conn.execute("PRAGMA journal_mode").fetchone()[0])]
    master = conn.execute("select type, name, tbl_name, sql from sqlite_master").fetchall()
    out.extend("master: " + repr(tuple(row)) for row in master)
    virtual = {}
    for type_, name, _, sql in master:
        if type_ == "table" and sql and sql.upper().startswith("CREATE VIRTUAL TABLE"):
            m = re.search(r"USING\s+(\w+)", sql, re.I)
            virtual[name] = m.group(1).lower() if m else "?"
    for type_, name, _, sql in master:
        if type_ != "table" or name in virtual:
            continue
        if any(name == v + suffix for v in virtual for suffix in FTS_LAYOUT_TABLES):
            continue
        ident = name.replace("]", "]]")
        cols = [r[1] for r in conn.execute("PRAGMA table_xinfo([{}])".format(ident)).fetchall()]
        try:
            rows = conn.execute("select rowid, * from [{}] order by rowid".format(ident)).fetchall()
        except sqlite3.OperationalError:
            rows = sorted(conn.execute("select * from [{}]".format(ident)).fetchall(), key=repr)
        out.append("table {}: {}".format(name, repr(cols)))
        out.extend("  " + repr(tuple(row)) for row in rows)
    for name, module in virtual.items():
        quoted = name.replace('"', '""')
        try:
            if module == "fts5":
                conn.execute("CREATE VIRTUAL TABLE temp.__vocab USING fts5vocab(main, \"{}\", 'instance')".format(quoted))
            elif module in ("fts4", "fts3"):
                conn.execute("CREATE VIRTUAL TABLE temp.__vocab USING fts4aux(main, \"{}\")".format(quoted))
            else:
                continue
            rows = conn.execute("select * from temp.__vocab").fetchall()
            conn.execute("DROP TABLE temp.__vocab")
            out.append("index {}:".format(name))
            out.extend("  " + repr(tuple(row)) for row in sorted(rows, key=repr))
        except sqlite3.DatabaseError as e:
            out.append("index {}: error {}".format(name, e))
    return out


def _b64(text):
    return base64.b64decode(text) if text is not None else b""


def prepare(case, case_dir, owner=None):
    """Creates the case directory: input files, fixture databases and modification times."""
    if os.path.exists(case_dir):
        shutil.rmtree(case_dir)
    os.makedirs(case_dir)
    for name, data in case.get("files", {}).items():
        target = os.path.join(case_dir, name)
        os.makedirs(os.path.dirname(target), exist_ok=True)
        with open(target, "wb") as f:
            f.write(_b64(data))
    for name, sql in case.get("db", {}).items():
        conn = sqlite3.connect(os.path.join(case_dir, name))
        conn.executescript(sql)
        conn.close()
    for name, mtime in case.get("mtime", {}).items():
        os.utime(os.path.join(case_dir, name), (mtime, mtime))
    if owner is not None:
        for root, dirs, files in os.walk(case_dir):
            for entry in dirs + files:
                os.lchown(os.path.join(root, entry), owner, owner)
        os.chown(case_dir, owner, owner)


def run_case(case, binary, case_dir, owner=None):
    """Runs the case's command lines with `binary`; returns the normalised outputs and database dumps.
    The delivered binary (run as `owner`) has the Python traps first on its PATH."""
    prepare(case, case_dir, owner)
    steps = []
    for step in case["steps"]:
        env = dict(BASE_ENV, HOME=case_dir, **step.get("env", {}))
        if owner is not None:
            env["PATH"] = TRAP_BIN + ":" + env["PATH"]
        user = {"user": owner, "group": owner, "extra_groups": []} if owner is not None else {}
        try:
            proc = subprocess.run([binary] + step["argv"], cwd=case_dir, input=_b64(step.get("stdin")),
                                  capture_output=True, timeout=STEP_TIMEOUT, env=env, **user)
            steps.append({"out": normalise(proc.stdout.decode("utf-8", "backslashreplace")),
                          "err": normalise(proc.stderr.decode("utf-8", "backslashreplace")),
                          "code": proc.returncode})
        except subprocess.TimeoutExpired:
            steps.append({"out": "", "err": "<timeout>", "code": -999})
        except OSError as exc:
            steps.append({"out": "", "err": "<cannot run: {}>".format(exc), "code": -998})
    names = case.get("check")
    if names is None:
        names = sorted(n for n in os.listdir(case_dir) if n.endswith(".db"))
    dbs = {name: normalise(dump_db(os.path.join(case_dir, name))) for name in names}
    shutil.rmtree(case_dir, ignore_errors=True)
    return {"steps": steps, "dbs": dbs}


def run_corpus(binary, owner=None):
    os.makedirs(CASE_ROOT, exist_ok=True)

    def one(item):
        index, case = item
        return case["id"], run_case(case, binary, os.path.join(CASE_ROOT, str(index)), owner)

    with concurrent.futures.ThreadPoolExecutor(RUNNER["workers"]) as pool:
        return dict(pool.map(one, enumerate(CASES)))


def record():
    """Image build time: run the original over the corpus and keep its results (root only)."""
    results = run_corpus(ORIGINAL)
    RECORDINGS.parent.mkdir(parents=True, exist_ok=True)
    RECORDINGS.write_text(json.dumps(results, sort_keys=True), encoding="utf-8")
    os.chmod(RECORDINGS, 0o600)
    print("recorded {} cases".format(len(results)))


def _grader_env(extra=None):
    env = dict(BASE_ENV, HOME=str(GRADE / "home"), CARGO_HOME=str(GRADE / "cargo-home"),
               CARGO_TARGET_DIR=str(GRADE / "target"), RUSTUP_HOME="/usr/local/rustup",
               PATH=TRAP_BIN + ":/usr/local/cargo/bin:/usr/local/bin:/usr/bin:/bin", CARGO_NET_OFFLINE="true",
               CARGO_TERM_COLOR="never")
    env.update(extra or {})
    return env


def carries_python(path):
    """An executable with a Python interpreter in it (ELF that links, loads or embeds libpython)."""
    try:
        with open(path, "rb") as f:
            if f.read(4) != b"\x7fELF":
                return False
            data = f.read()
    except OSError:
        return False
    return any(marker in data for marker in PY_MARKERS)


def trap_python_executables(tree):
    """Turns every executable of the copy that carries a Python interpreter into a trap."""
    trapped = []
    for root, _, files in os.walk(tree):
        for name in files:
            path = Path(root) / name
            if not path.is_symlink() and carries_python(path):
                path.write_bytes(PY_TRAP)
                path.chmod(0o755)
                trapped.append(str(path.relative_to(tree)))
    return sorted(trapped)


def trap_hits():
    try:
        return sorted(os.listdir(TRAP_LOG))
    except OSError:
        return []


def close_delivery(workspace):
    """Makes the uploaded tree root-only; returns what restore_delivery puts back."""
    saved = []
    for name in (str(workspace),):
        try:
            st = os.stat(name)
            os.chown(name, 0, 0)
            os.chmod(name, 0o700)
        except OSError:
            continue
        saved.append((name, st))
    return saved


def restore_delivery(saved):
    for name, st in saved:
        os.chown(name, st.st_uid, st.st_gid)
        os.chmod(name, stat.S_IMODE(st.st_mode))


def build(workspace):
    """Copies the delivery and builds its `sqlite-utils` binary offline as the grader user."""
    if GRADE.exists():
        shutil.rmtree(GRADE)
    (GRADE / "home").mkdir(parents=True)
    (GRADE / "cargo-home").mkdir()
    (GRADE / "cargo-home" / "config.toml").write_text(
        '[source.crates-io]\nreplace-with = "vendored-sources"\n\n'
        '[source.vendored-sources]\ndirectory = "{}"\n\n[net]\noffline = true\n'.format(VENDOR))
    shutil.copytree(workspace, GRADE / "ws", symlinks=True, ignore=IGNORED)
    trapped = trap_python_executables(GRADE / "ws")
    for root, dirs, files in os.walk(GRADE):
        for entry in dirs + files:
            os.lchown(os.path.join(root, entry), GRADER_UID, GRADER_GID)
    os.chown(GRADE, GRADER_UID, GRADER_GID)
    try:
        proc = subprocess.run(["cargo", "build", "--release", "--offline", "--bins"], cwd=GRADE / "ws",
                              env=_grader_env(), capture_output=True, timeout=BUILD_TIMEOUT,
                              user=GRADER_UID, group=GRADER_GID, extra_groups=[])
        log = (proc.stdout + proc.stderr).decode("utf-8", "replace")
        ok = proc.returncode == 0
    except subprocess.TimeoutExpired:
        log, ok = "build timed out", False
    binary = GRADE / "target" / "release" / "sqlite-utils"
    (LOGS / "build.log").write_text(log[-200000:], encoding="utf-8")
    return ok and binary.is_file(), str(binary), trapped


def collect():
    if not RECORDINGS.is_file():
        raise InfraError("recordings of the original are missing: {}".format(RECORDINGS))
    expected = json.loads(RECORDINGS.read_text(encoding="utf-8"))
    if set(expected) != {case["id"] for case in CASES}:
        raise InfraError("recordings do not match the corpus")
    workspace = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
    if not Path(TRAP_BIN, "python3").is_file() or not TRAP_LOG.is_dir():
        raise InfraError("the Python traps are missing")
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()
    passed = {}
    first = {}
    absent = None
    saved = close_delivery(workspace)
    try:
        built, binary, trapped = build(workspace)
        linked = []
        if built:
            data = Path(binary).read_bytes()
            linked = [m.decode() for m in PY_MARKERS if m in data]
        if trap_hits():
            absent = "python_called"
        elif not built:
            absent = "build_failed"
        elif linked:
            absent = "python_embedded"
        else:
            actual = run_corpus(binary, owner=GRADER_UID)
            if trap_hits():
                absent = "python_called"
    finally:
        restore_delivery(saved)
    if absent is None:
        for case in CASES:
            same = actual[case["id"]] == expected[case["id"]]
            passed[case["id"]] = same
            if not same and case["group"] not in first:
                first[case["group"]] = {"case": case["id"], "argv": [s["argv"] for s in case["steps"]],
                                        "expected": expected[case["id"]], "actual": actual[case["id"]]}
    else:
        passed = {case["id"]: False for case in CASES}
    facts = {"built": built, "absent": absent, "trap_hits": trap_hits()[:20], "trapped_executables": trapped[:20],
             "python_markers": linked, "passed": passed}
    FACTS.write_text(json.dumps(facts), encoding="utf-8")
    (LOGS / "first-mismatches.json").write_text(json.dumps(first, indent=1, ensure_ascii=False), encoding="utf-8")
    return facts


def group_outcomes():
    global _outcomes
    with _lock:
        if _outcomes is None:
            if not FACTS.is_file():
                collect()
            facts = json.loads(FACTS.read_text(encoding="utf-8"))
            passed = facts["passed"]
            verdicts, counts = {}, {}
            for key, group in CONFIG["groups"].items():
                results = [passed.get(case_id) is True for case_id in group["tests"]]
                verdicts[key] = bool(results) and all(results)
                counts[key] = "{}/{}".format(sum(results), len(results))
            _outcomes = verdicts
            SUMMARY.write_text(json.dumps({"built": facts["built"], "groups_passed": sum(verdicts.values()),
                                           "groups_total": len(verdicts), "groups": verdicts, "cases": counts},
                                          indent=1, sort_keys=True) + "\n", encoding="utf-8")
        return _outcomes


if criterion is not None:
    @criterion(description="{summary}")
    def behavior_group(workspace, group, summary) -> bool:
        return group_outcomes()[group]

    for _key, _group in CONFIG["groups"].items():
        rk.behavior_group(_key, _group["description"], name=_key)


if __name__ == "__main__":
    if sys.argv[1:] == ["--record"]:
        record()
    elif sys.argv[1:] == ["--collect"]:
        LOGS.mkdir(parents=True, exist_ok=True)
        facts = collect()
        if facts["absent"]:
            print("absent migration ({}): no buildable sqlite-utils binary, or the work handed to Python".format(
                facts["absent"]))
            sys.exit(10)
        outcomes = group_outcomes()
        print("behaviour groups passed: {}/{}".format(sum(outcomes.values()), len(outcomes)))
    else:
        sys.exit("usage: test_outputs.py --record | --collect")
