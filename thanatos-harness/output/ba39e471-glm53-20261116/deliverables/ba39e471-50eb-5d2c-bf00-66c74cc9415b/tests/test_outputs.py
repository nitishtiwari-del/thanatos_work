"""Reward-kit native-suite plugin for the signified Python to Rust migration.

The delivered package is built offline (the Rust extension via maturin) and its
own pytest suite is run. Executed tests are bucketed by test-file path into
independent all-or-nothing behaviour groups. A group passes only if every test
matched to it passed.

Verifier-internal failures (missing toolchain, a build that cannot start, a
report that pytest says it wrote but that is not there) raise RuntimeError so
the trial is marked as a verifier error rather than scored 0. Genuine model
outcomes (build failure, test failure, absent migration, and a suite that
cannot run because the delivered package does not import, collection errors
out, or the run hangs) return False for the affected groups, which the build
gate in test.sh turns into reward 0.0.
"""

import json
import os
import re
import shutil
import subprocess
import threading
import xml.etree.ElementTree as ET
from pathlib import Path

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
LOGS = Path(os.environ.get("REWARDKIT_LOG_DIR") or "/logs/verifier")
NATIVE = CONFIG["native"]
GROUPS = CONFIG["groups"]
ABSENT = CONFIG.get("absent_when", [])
BUILD_TIMEOUT = int(CONFIG.get("build_timeout_seconds", 2400))
TEST_TIMEOUT = int(CONFIG.get("test_timeout_seconds", 3000))

IGNORE = shutil.ignore_patterns(
    ".venv", "__pycache__", ".git", ".pytest_cache", "._*", ".DS_Store",
    "*.egg-info", "target", "dist"
)

# Auto-loaded test hooks and config files this repository does not ship; dropped
# from the grading copy so a planted one cannot rewrite the restored suite.
PLANTABLE = (
    "conftest.py", "pytest.ini", "tox.ini", "sitecustomize.py", "usercustomize.py",
)

# pytest exit codes for a suite that never ran: interrupted, internal error,
# usage error (a conftest ImportError lands here), nothing collected.
DID_NOT_RUN_CODES = frozenset({2, 3, 4, 5})

_lock = threading.Lock()
_outcomes = None
_REFERENCE = os.environ.get("TASK_REFERENCE", "/opt/reference")


def _write_summary(obj):
    try:
        LOGS.mkdir(parents=True, exist_ok=True)
        (LOGS / "native-summary.json").write_text(json.dumps(obj, indent=2))
    except OSError:
        pass


def _command(argv, cwd, name, timeout, env=None, timeout_is_fatal=True):
    try:
        proc = subprocess.run(
            argv, cwd=cwd, capture_output=True, text=True, timeout=timeout,
            env={**os.environ, **env} if env else None,
        )
    except FileNotFoundError as exc:
        raise RuntimeError(f"Measurement unavailable: {argv[0]} not found: {exc}")
    except subprocess.TimeoutExpired as exc:
        if timeout_is_fatal:
            raise RuntimeError(f"Measurement unavailable: {name} timed out: {exc}")
        _log(name, (exc.stdout or b"").decode(errors="replace"), f"timed out after {timeout}s")
        return None
    _log(name, proc.stdout or "", proc.stderr or "")
    return proc


def _log(name, stdout, stderr):
    try:
        LOGS.mkdir(parents=True, exist_ok=True)
        (LOGS / name).write_text(stdout + "\n" + stderr)
    except OSError:
        pass


def _absent(reason):
    _write_summary({"classification": "migration_absent", "reason": reason})
    return {group: False for group in GROUPS}


def _did_not_run(reason, returncode):
    _write_summary(
        {
            "classification": "tests_did_not_run",
            "reason": reason,
            "returncode": returncode,
            "groups": {g: False for g in GROUPS},
        }
    )
    return {group: False for group in GROUPS}


def _toolchain_present():
    if shutil.which("uv") is None:
        raise RuntimeError("Measurement unavailable: uv not on PATH")
    if shutil.which("cargo") is None and shutil.which("rustc") is None:
        raise RuntimeError("Measurement unavailable: rust toolchain not on PATH")


def _check_absent(workspace):
    for rule in ABSENT:
        target = Path(workspace) / rule["path_glob"]
        if target.is_file():
            try:
                text = target.read_text(errors="replace")
            except OSError:
                text = ""
            found = bool(re.search(rule["regex"], text))
        else:
            found = False
        if rule.get("present_means_absent") and found:
            return rule.get("reason", "migration absent")
        if rule.get("missing_means_absent") and not found:
            return rule.get("reason", "migration absent")
    return None


def _restore_reference_tests(scratch):
    src = Path(_REFERENCE) / "tests"
    dst = scratch / "tests"
    if src.is_dir():
        if dst.exists():
            shutil.rmtree(dst)
        shutil.copytree(src, dst, ignore=IGNORE)


def _drop_planted_hooks(scratch):
    dropped = []
    for name in PLANTABLE:
        target = scratch / name
        if target.is_file():
            target.unlink()
            dropped.append(name)
    return dropped


def _parse_reports():
    report = Path(NATIVE["report_glob"])
    if not report.is_file():
        return None, f"report missing at {report}"
    try:
        tree = ET.parse(str(report))
    except ET.ParseError as exc:
        return None, f"cannot parse {report} ({exc})"
    root = tree.getroot()
    results = []
    for case in root.iter("testcase"):
        classname = case.get("classname", "")
        name = case.get("name", "")
        passed = True
        for child in case:
            if child.tag in ("failure", "error"):
                passed = False
                break
        results.append((classname, name, passed))
    if not results:
        return None, "no testcases in report"
    return results, None


def _norm(classname):
    # pytest junitxml classname is a dotted module path; normalise to a slash path.
    return classname.replace(".", "/")


def _match_group(classname):
    slashed = _norm(classname)
    best_group = None
    best_len = -1
    for group, meta in GROUPS.items():
        for tp in meta["test_paths"]:
            stem = tp[:-3] if tp.endswith(".py") else tp.rstrip("/")
            if stem in slashed or slashed.endswith(stem):
                if len(stem) > best_len:
                    best_len = len(stem)
                    best_group = group
    return best_group


def _measure(workspace):
    _toolchain_present()
    reason = _check_absent(Path(workspace))
    if reason:
        return _absent(reason)

    scratch = Path("/tmp/signified-grade")
    if scratch.exists():
        shutil.rmtree(scratch)
    shutil.copytree(workspace, scratch, ignore=IGNORE)
    _restore_reference_tests(scratch)
    dropped = _drop_planted_hooks(scratch)

    build = NATIVE["build_cmd"][:]
    proc = _command(build, str(scratch), "build.log", BUILD_TIMEOUT, timeout_is_fatal=False)
    if proc is None or proc.returncode != 0:
        _write_summary(
            {
                "classification": "build_failed",
                "reason": "timed out" if proc is None else "non-zero exit",
                "returncode": None if proc is None else proc.returncode,
                "groups": {g: False for g in GROUPS},
            }
        )
        return {group: False for group in GROUPS}

    test = NATIVE["test_cmd"][:]
    proc = _command(
        test, str(scratch), "pytest.log", TEST_TIMEOUT,
        env=NATIVE.get("test_env"), timeout_is_fatal=False,
    )
    returncode = None if proc is None else proc.returncode

    results, problem = _parse_reports()
    if results is None:
        if returncode is not None and returncode not in DID_NOT_RUN_CODES:
            raise RuntimeError(f"Measurement unavailable: {problem} (pytest exit {returncode})")
        return _did_not_run(problem, returncode)

    group_cases = {g: [] for g in GROUPS}
    unmatched = 0
    for classname, name, passed in results:
        group = _match_group(classname)
        if group is None:
            unmatched += 1
            continue
        group_cases[group].append((f"{classname}::{name}", passed))

    outcomes = {}
    failed = {}
    for group, cases in group_cases.items():
        if not cases:
            outcomes[group] = False
            failed[group] = ["<no matching tests executed>"]
            continue
        bad = [cid for cid, ok in cases if not ok]
        outcomes[group] = len(bad) == 0
        if bad:
            failed[group] = bad

    _write_summary(
        {
            "classification": "native_behavior",
            "total_tests": len(results),
            "unmatched_tests": unmatched,
            "returncode": returncode,
            "dropped_hook_files": dropped,
            "groups_passed": sum(1 for v in outcomes.values() if v),
            "groups_total": len(outcomes),
            "failed": failed,
            "outcomes": outcomes,
        }
    )
    return outcomes


def _group_outcomes(workspace):
    global _outcomes
    with _lock:
        if _outcomes is None:
            try:
                _outcomes = (_measure(workspace), None)
            except Exception as exc:
                _outcomes = (None, exc)
    measured, failure = _outcomes
    if failure is not None:
        raise failure
    return measured


@criterion(description="{summary}")
def behavior_group(workspace, group, summary):
    return _group_outcomes(workspace)[group]


for _key, _group in GROUPS.items():
    rk.behavior_group(_key, _group["description"], name=_key)
