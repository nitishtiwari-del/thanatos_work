"""Behaviour score: recorded cases replayed against the submitted JavaScript port of bump-my-version.

RewardKit imports this file and registers one equally weighted criterion per group in config.json. All groups share
one measurement, cached behind a lock:

* the submission is copied to a root-owned, read-only folder (permissions opened a+rX) and its command
  `node bin/bump-my-version.js` is run by the case runner (config.json source_files, the same runner that recorded the
  original when the verifier image was built) as uid 1000, offline, one group at a time;
* every case prepares its folder (files and optionally a git repository with a bare remote), runs the command with
  the case's arguments, environment and fixed clock (libfaketime), and records exit code, stdout, stderr, every file
  and the git state; it passes when that record equals the original's after the one normalisation the instruction
  states (runs of consecutive "add changes in file" log lines compared as sorted runs);
* a group passes when every one of its cases passes;
* ported_tests runs `node --test --test-reporter=tap` in a writable copy as uid 1000 (exit 0, and every upstream test
  name of config.json required_test_names reported as a test or subtest); repository checks the files the
  instruction names (config.json repository_rules) against the pristine original in /opt/original.

Every case has a 30 second limit (its process group is killed), every group run has its own limit and nothing starts
after deadline_seconds, so a hanging submission fails only the affected groups. A delivery that hands work to a
Python interpreter (traps first on the delivery's PATH log every call) fails every group. Failing case ids per group
go to /logs/verifier/native-summary.json. Infrastructure problems (no node, no reference records, records that do not match
the case list) raise RuntimeError so the trial is a verifier error, not a score.
"""
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
LOGS = Path(os.environ.get("REWARDKIT_LOG_DIR", "/logs/verifier"))
EXPECTED = Path(os.environ.get("BMV_EXPECTED", "/opt/bmv-reference/expected.json"))
TRAP_LOG = Path(os.environ.get("BMV_TRAP_LOG", "/var/log/bmv-trap/calls.log"))
PYTHON = os.environ.get("BMV_RUNNER_PYTHON", "/opt/py312/bin/python3.12")
# The delivery runs with the Python traps first on its PATH.
DELIVERY_PATH = os.environ.get("BMV_DELIVERY_PATH", "/opt/bmv-trap:/usr/local/bin:/usr/bin:/bin")

_lock = threading.Lock()
_outcomes = None
_started = 0.0


def _remaining() -> float:
    return CONFIG["deadline_seconds"] - (time.monotonic() - _started)


def _run(cmd, limit, log):
    """Runs cmd with a hard limit (process group killed); returns the exit code, or None on timeout."""
    limit = max(1.0, min(limit, _remaining()))
    proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace",
                            start_new_session=True)
    try:
        out, _ = proc.communicate(timeout=limit)
        code = proc.returncode
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        out, _ = proc.communicate()
        code = None
    with open(LOGS / log, "a", encoding="utf-8") as fh:
        fh.write(f"$ {' '.join(map(str, cmd))}  (exit {code})\n{out[-20000:]}\n")
    return code


def _load_runner(work: Path):
    path = work / "runner.py"
    path.write_text(CONFIG["source_files"]["runner.py"])
    path.chmod(0o644)
    namespace = {"__name__": "bmv_runner"}
    exec(compile(path.read_text(), str(path), "exec"), namespace)  # the runner's compare view, shared with recording
    return path, namespace["view"]


def _copy_delivery(workspace: Path, dest: Path):
    shutil.copytree(workspace, dest, symlinks=False, ignore=shutil.ignore_patterns(".git", "node_modules"))
    for root, dirs, files in os.walk(dest):
        for name in dirs:
            (Path(root) / name).chmod(0o755)
        for name in files:
            path = Path(root) / name
            path.chmod((path.stat().st_mode | 0o444) & ~0o222)


def _ported_tests(workspace: Path, work: Path, checks):
    """node --test in a writable copy as uid 1000; exit 0 and every required upstream test name reported."""
    checks["ported_tests#exit_zero"] = False
    checks["ported_tests#names"] = False
    copy = work / "suite"
    shutil.copytree(workspace, copy, symlinks=False, ignore=shutil.ignore_patterns(".git", "node_modules"))
    for root, dirs, files in os.walk(copy):
        for name in dirs + files:
            os.chown(Path(root) / name, 1000, 1000)
    os.chown(copy, 1000, 1000)
    out_dir = work / "suite-out"
    out_dir.mkdir()
    os.chown(out_dir, 1000, 1000)
    tap = out_dir / "tap.txt"
    env = ["env", "-i", f"PATH={DELIVERY_PATH}", "HOME=/tmp", "LANG=C.UTF-8", "LC_ALL=C.UTF-8", "TZ=UTC"]
    code = _run(["setpriv", "--reuid=1000", "--regid=1000", "--clear-groups", "--", *env, "sh", "-c",
                 f"cd '{copy}' && exec node --test --test-reporter=tap --test-timeout=120000 > '{tap}' 2>&1"],
                CONFIG["suite_timeout_seconds"], "ported-tests.log")
    output = tap.read_text(errors="replace") if tap.is_file() else ""
    with open(LOGS / "ported-tests-tap.txt", "w", encoding="utf-8") as fh:
        fh.write(output[-200000:])
    reported = set()
    for line in output.splitlines():
        match = re.match(r"^\s*(?:not )?ok \d+ - (.*?)(?:\s+#\s+(?:SKIP|TODO)\b.*)?$", line)
        if match:
            reported.add(match.group(1).strip().replace("\\#", "#"))
    missing = [n for n in CONFIG["required_test_names"] if n not in reported]
    checks["ported_tests#exit_zero"] = code == 0
    checks["ported_tests#names"] = not missing
    with open(LOGS / "ported-tests-missing.txt", "w", encoding="utf-8") as fh:
        fh.write("\n".join(missing))


def _same_tree(a: Path, b: Path) -> bool:
    if not a.is_dir() or not b.is_dir():
        return a.is_dir() == b.is_dir()
    files_a = sorted(str(p.relative_to(a)) for p in a.rglob("*") if p.is_file())
    files_b = sorted(str(p.relative_to(b)) for p in b.rglob("*") if p.is_file())
    return files_a == files_b and all((a / f).read_bytes() == (b / f).read_bytes() for f in files_a)


def _repository(workspace: Path, checks):
    rules = CONFIG["repository_rules"]
    original = Path(os.environ.get("TASK_ORIGINAL", "/opt/original"))
    allowed = workspace / rules["python_allowed_dir"]
    stray = [p for p in workspace.rglob("*.py") if ".git" not in p.parts and "node_modules" not in p.parts
             and allowed not in p.parents]
    stray += [workspace / n for n in rules["python_root_files"] if (workspace / n).exists()]
    for pattern in rules["python_root_globs"]:
        stray += list(workspace.glob(pattern))
    checks["repository#no_python"] = not stray
    try:
        pkg = json.loads((workspace / "package.json").read_text())
        want = rules["package"]
        bins = pkg.get("bin") or {}
        target = bins.get(want["name"]) if isinstance(bins, dict) else None
        checks["repository#package_json"] = (
            pkg.get("name") == want["name"] and pkg.get("version") == want["version"]
            and isinstance(target, str) and target.removeprefix("./") == want["bin"]
            and "node --test" in str((pkg.get("scripts") or {}).get("test", ""))
            and not pkg.get("dependencies"))
    except (OSError, ValueError, AttributeError):
        checks["repository#package_json"] = False
    workflows = workspace / ".github" / "workflows"
    texts = [p.read_text(errors="replace") for p in sorted(workflows.glob("*.y*ml"))] if workflows.is_dir() else []
    checks["repository#workflows"] = (any(re.search(rules["workflow_runs"], t) for t in texts)
                                      and not any(re.search(rules["workflow_forbidden"], t) for t in texts))
    ok = True
    for name in ("Dockerfile", "action.yml"):
        path = workspace / name
        text = path.read_text(errors="replace") if path.is_file() else ""
        ok = ok and bool(text) and re.search(rules["docker_action_required"], text) is not None \
            and re.search(rules["docker_action_forbidden"], text, re.IGNORECASE) is None
    checks["repository#docker_action"] = ok
    kept = all((workspace / f).is_file() and (original / f).is_file()
               and (workspace / f).read_bytes() == (original / f).read_bytes() for f in rules["kept_files"])
    kept = kept and all(_same_tree(original / d, workspace / d) for d in rules["kept_dirs"])
    checks["repository#kept_files"] = kept


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which("node") is None:
        raise RuntimeError("node missing from the verifier image")
    if not EXPECTED.is_file():
        raise RuntimeError(f"reference records missing: {EXPECTED}")
    expected = {r["id"]: r for r in json.loads(EXPECTED.read_text())}
    cases = CONFIG["cases"]
    if set(expected) != {c["id"] for c in cases}:
        raise RuntimeError("reference records do not match the case list")

    present = all((workspace / m).is_file() for m in CONFIG["required_manifests"])
    checks = {}
    delegated = False
    if present:
        with tempfile.TemporaryDirectory(prefix="bmv-verify-") as tmp:
            work = Path(tmp)
            work.chmod(0o755)
            runner, view = _load_runner(work)
            delivery = work / "delivery"
            _copy_delivery(workspace, delivery)
            if TRAP_LOG.exists():
                TRAP_LOG.write_text("")
            program = ["env", f"PATH={DELIVERY_PATH}", "node", str(delivery / CONFIG["entry_point"])]
            for group in CONFIG["groups"]:
                mine = [c for c in cases if c["group"] == group]
                if not mine:
                    continue
                case_file = work / f"{group}.cases.json"
                out_file = work / f"{group}.out.json"
                case_file.write_text(json.dumps(mine, ensure_ascii=False))
                case_file.chmod(0o644)
                actual = {}
                if _remaining() > 0:
                    out_dir = work / f"out-{group}"
                    out_dir.mkdir()
                    os.chown(out_dir, 1000, 1000)
                    out_file = out_dir / "out.json"
                    code = _run(["setpriv", "--reuid=1000", "--regid=1000", "--clear-groups", "--", PYTHON, str(runner),
                                 str(case_file), str(out_file), str(CONFIG["workers"]), *program],
                                CONFIG["group_timeout_seconds"], "runner.log")
                    if code == 0 and out_file.is_file():
                        actual = {r["id"]: r for r in json.loads(out_file.read_text())}
                for case in mine:
                    got = actual.get(case["id"])
                    checks[case["id"]] = got is not None and view(expected[case["id"]]) == view(got)
            if _remaining() > 0:
                _ported_tests(workspace, work, checks)
            _repository(workspace, checks)
            delegated = TRAP_LOG.exists() and TRAP_LOG.read_text().strip() != ""
    if delegated:
        checks = {k: False for k in checks}

    groups, failed_by_group = {}, {}
    for key, group in CONFIG["groups"].items():
        failed = [t for t in group["tests"] if not checks.get(t, False)]
        groups[key] = not failed
        failed_by_group[key] = failed
    summary = {"migration_present": present, "handed_to_python": delegated,
               "elapsed_seconds": round(time.monotonic() - _started), "deadline_reached": _remaining() <= 0,
               "groups_passed": sum(groups.values()), "groups_total": len(groups), "groups": groups,
               "cases_passed": sum(1 for c in cases if checks.get(c["id"], False)), "cases_total": len(cases),
               "failed_tests": failed_by_group}
    (LOGS / "native-summary.json").write_text(json.dumps(summary, indent=2, ensure_ascii=False))
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _started
    with _lock:
        if _outcomes is None:
            _started = time.monotonic()
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description="{summary}")
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG["groups"].items():
    rk.behavior_group(_key, _group["description"], name=_key)
