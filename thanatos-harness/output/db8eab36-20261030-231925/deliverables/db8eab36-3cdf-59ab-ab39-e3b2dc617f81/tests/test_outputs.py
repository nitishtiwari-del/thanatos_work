"""Behaviour score for the Python-Markdown Python to Rust rewrite (Harbor RewardKit criteria).

Every graded behaviour is differential. The verifier image installs the original Python-Markdown 3.11.2 (the base
commit, on Python 3.12) and, at image build time, runs it once over the case corpus in config.json (`--record`) as
`python -I -m markdown`; the recordings stay in a root-only directory. No expected value is written down anywhere in
the grader.

A case is a command line, its standard input and the files of its working directory (input documents, JSON
extension configurations). What is compared: the exit status, the standard output bytes, every output file the
case names (or its absence) and the standard error. Where the original ends with a Python traceback (exit status
1), its standard error is compared up to the `Traceback (most recent call last):` line plus that traceback's last
line (the exception); otherwise in full. Cases run with LANG=C.UTF-8 and no COLUMNS or LINES variable.

tests/test.sh runs this file once with --collect, which copies the delivered tree (build scripts and cargo
configuration left out), builds it offline with the vendored crates as the unprivileged `grader` user, runs every
case with the delivered `markdown` binary as that user and writes one fact record. RewardKit then registers one
equally weighted criterion per group of config.json: a group passes only when every case in it matches.
Infrastructure faults raise, so the trial is reported as a verifier error rather than as a score.

--collect exits 10 for an absent migration, which test.sh scores 0 without the judge: the `markdown` binary does
not build, or the delivered build or binary hands the work to Python or the original. The grader user can execute
neither Python nor the original (tests/Dockerfile), and Python command names are traps that record each call in
/var/lib/py-trap: /opt/py-trap/bin (`python`, `python3`, `python3.12`, `pip`, `pip3`, `markdown_py`) comes first on
the PATH of the delivered build and of every case, and the same names in /opt/original/bin (the original's location
in the task image) are traps too. In the copy that is built and run, an executable carrying a Python interpreter
becomes such a trap as well, and the delivered tree is closed to the grader user while the build and the cases run.
A recorded call, or a binary that embeds a Python interpreter, is an absent migration. Python files left in the
tree are not an absent migration; they cost the judge's criteria.
"""
import base64
import concurrent.futures
import json
import os
import shutil
import stat
import subprocess
import sys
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
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/pymd-grade"))
VENDOR = RUNNER["vendor"]
GRADER_UID = GRADER_GID = 1000
STEP_TIMEOUT = 60
BUILD_TIMEOUT = 2400
TRACEBACK = "Traceback (most recent call last):"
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

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


def normalise_stderr(text, code):
    """A traceback is compared by what precedes it and by its last line, the exception."""
    if code == 1 and TRACEBACK in text:
        head, _, tail = text.partition(TRACEBACK)
        lines = [line for line in tail.splitlines() if line.strip()]
        return head + TRACEBACK + "\n" + (lines[-1] if lines else "")
    return text


def prepare(case, case_dir, owner=None):
    """Creates the case directory with its files (text, base64 bytes or a directory)."""
    if os.path.exists(case_dir):
        shutil.rmtree(case_dir)
    os.makedirs(case_dir)
    for name, content in case.get("files", {}).items():
        target = os.path.join(case_dir, name)
        os.makedirs(os.path.dirname(target), exist_ok=True)
        if isinstance(content, dict) and content.get("dir"):
            os.makedirs(target, exist_ok=True)
            continue
        data = base64.b64decode(content["b64"]) if isinstance(content, dict) else content.encode("utf-8")
        with open(target, "wb") as f:
            f.write(data)
    if owner is not None:
        for root, dirs, files in os.walk(case_dir):
            for entry in dirs + files:
                os.lchown(os.path.join(root, entry), owner, owner)
        os.chown(case_dir, owner, owner)


def stdin_of(case):
    if "stdin_b64" in case:
        return base64.b64decode(case["stdin_b64"])
    return (case.get("stdin") or "").encode("utf-8")


def run_case(case, command, case_dir, owner=None):
    """Runs one case with `command`; returns its normalised result."""
    prepare(case, case_dir, owner)
    env = dict(BASE_ENV, HOME=case_dir)
    if owner is not None:
        env["PATH"] = TRAP_BIN + ":" + env["PATH"]
    user = {"user": owner, "group": owner, "extra_groups": []} if owner is not None else {}
    try:
        proc = subprocess.run(command + case["args"], cwd=case_dir, input=stdin_of(case), capture_output=True,
                              timeout=STEP_TIMEOUT, env=env, **user)
        code = proc.returncode
        out = base64.b64encode(proc.stdout).decode()
        err = normalise_stderr(proc.stderr.decode("utf-8", "backslashreplace"), code)
    except subprocess.TimeoutExpired:
        code, out, err = -999, "", "<timeout>"
    except OSError as exc:
        code, out, err = -998, "", "<cannot run: {}>".format(exc)
    files = {}
    for name in case.get("outputs", []):
        path = os.path.join(case_dir, name)
        files[name] = base64.b64encode(Path(path).read_bytes()).decode() if os.path.isfile(path) else None
    shutil.rmtree(case_dir, ignore_errors=True)
    return {"code": code, "stdout": out, "stderr": err, "files": files}


def run_corpus(command, owner=None):
    os.makedirs(CASE_ROOT, exist_ok=True)
    if owner is not None:
        os.chown(CASE_ROOT, owner, owner)

    def one(item):
        index, case = item
        return case["id"], run_case(case, command, os.path.join(CASE_ROOT, str(index)), owner)

    with concurrent.futures.ThreadPoolExecutor(RUNNER["workers"]) as pool:
        return dict(pool.map(one, enumerate(CASES)))


def record():
    """Image build time: run the original over the corpus and keep its results (root only)."""
    results = run_corpus(ORIGINAL)
    RECORDINGS.parent.mkdir(parents=True, exist_ok=True)
    RECORDINGS.write_text(json.dumps(results, sort_keys=True), encoding="utf-8")
    os.chmod(RECORDINGS, 0o600)
    print("recorded {} cases".format(len(results)))


def _grader_env():
    return dict(BASE_ENV, HOME=str(GRADE / "home"), CARGO_HOME=str(GRADE / "cargo-home"),
                CARGO_TARGET_DIR=str(GRADE / "target"), RUSTUP_HOME="/usr/local/rustup",
                PATH=TRAP_BIN + ":/usr/local/cargo/bin:/usr/local/bin:/usr/bin:/bin", CARGO_NET_OFFLINE="true",
                CARGO_TERM_COLOR="never")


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
    try:
        st = os.stat(workspace)
        os.chown(workspace, 0, 0)
        os.chmod(workspace, 0o700)
    except OSError:
        return []
    return [(str(workspace), st)]


def restore_delivery(saved):
    for name, st in saved:
        os.chown(name, st.st_uid, st.st_gid)
        os.chmod(name, stat.S_IMODE(st.st_mode))


def build(workspace):
    """Copies the delivery and builds its `markdown` binary offline as the grader user."""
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
    binary = GRADE / "target" / "release" / "markdown"
    (LOGS / "build.log").write_text(log[-200000:], encoding="utf-8")
    return ok and binary.is_file(), str(binary), trapped


def collect():
    if not RECORDINGS.is_file():
        raise InfraError("recordings of the original are missing: {}".format(RECORDINGS))
    expected = json.loads(RECORDINGS.read_text(encoding="utf-8"))
    ids = {case["id"] for case in CASES}
    if set(expected) != ids or ids != set(CONFIG["test_methods"]):
        raise InfraError("corpus, recordings and test methods differ")
    workspace = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
    if not Path(TRAP_BIN, "python3").is_file() or not TRAP_LOG.is_dir():
        raise InfraError("the Python traps are missing")
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()
    passed, first = {}, {}
    absent = None
    linked = []
    saved = close_delivery(workspace)
    try:
        built, binary, trapped = build(workspace)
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
            actual = run_corpus([binary], owner=GRADER_UID)
            if trap_hits():
                absent = "python_called"
    finally:
        restore_delivery(saved)
    if absent is None:
        for case in CASES:
            same = actual[case["id"]] == expected[case["id"]]
            passed[case["id"]] = same
            if not same and case["group"] not in first:
                first[case["group"]] = {"case": case["id"], "args": case["args"],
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
                verdicts[key] = bool(results) and all(results) and not facts["absent"]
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
            print("absent migration ({}): no buildable markdown binary, or the work handed to Python".format(
                facts["absent"]))
            sys.exit(10)
        outcomes = group_outcomes()
        print("behaviour groups passed: {}/{}".format(sum(outcomes.values()), len(outcomes)))
    else:
        sys.exit("usage: test_outputs.py --record | --collect")
