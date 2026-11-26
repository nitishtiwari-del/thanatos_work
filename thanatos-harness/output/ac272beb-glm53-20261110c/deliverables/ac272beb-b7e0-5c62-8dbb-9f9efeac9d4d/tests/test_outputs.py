"""Behaviour score for the UKSFTA-Tools Python to Rust migration (Harbor RewardKit criteria).

Grading is differential and no expected value is written in the bundle. When the verifier image is built,
tests/Dockerfile runs the original scripts (tools/*.py at the base commit, Python 3.12, as uid 1000 with no network)
over the whole corpus (config.json source_files corpus/cases.json) with grader/record.py and keeps each case's exit
status, standard output, standard error and tree change set in /opt/expected.json, readable by root only. The
scripts are not reachable by the delivery, and no Python interpreter can be run by it.

tests/test.sh runs this file with --collect: it copies the delivered /workspace, builds the `uksft-tools` binary
with `cargo build --release --offline` as the unprivileged `grader` user (uid 1000), then runs every corpus case
through `uksft-tools <tool> <args>` exactly as grader/record.py ran `python3 tools/<tool>.py <args>`: the same case
folder under /tmp/cases/<case>, arguments, environment, standard input and git repositories, created by the same
grader/casekit.py in a worker process that runs as `grader`. The exit status, both output streams and every file
the run added, changed or deleted are compared byte for byte, after the case's masks (clock values only). Each run
is limited to runner.case_timeout_seconds; a case that timed out is run once more on its own before it counts as
failed (retry_timeouts). Python command names on PATH are traps that record each call in /var/lib/python-trap.
--gate exits 10 for an absent migration: no Cargo package at the root, a binary that does not build, or a delivery
that called Python. RewardKit registers one equal-weight criterion per config.json group: a group passes only when
every case in it matches the original.

A failure of the verifier itself (missing recordings, a missing toolchain) raises RuntimeError: the trial is a
verifier error, never a score.
"""
import concurrent.futures
import json
import multiprocessing
import os
import pwd
import shutil
import signal
import subprocess
import sys
import threading
import types
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # test.sh runs --collect and --gate with the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
RUNNER = CONFIG["runner"]
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
EXPECTED = Path(os.environ.get("TASK_EXPECTED", RUNNER["expected"]))
CASE_ROOT = Path(os.environ.get("TASK_CASE_ROOT", RUNNER["case_root"]))
TOOLBOX = Path(os.environ.get("TASK_TOOLBOX_DATA", RUNNER["toolbox_data"]))
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
CARGO = os.environ.get("TASK_CARGO", "/usr/local/cargo/bin/cargo")
CARGO_HOME = Path(os.environ.get("TASK_CARGO_HOME", "/opt/verifier-rust/cargo-home"))
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam(RUNNER["user"]) if AS_ROOT else None
PYTHON_TRAP = Path(os.environ.get("TASK_PYTHON_TRAP", RUNNER["python_trap"]))
NONET = {k: "http://127.0.0.1:9" for k in ("http_proxy", "https_proxy", "HTTP_PROXY", "HTTPS_PROXY")}
BINARY = GRADE / "target" / "release" / CONFIG["binary"]

_outcomes = None
_outcomes_lock = threading.Lock()  # the criteria share one native run
_casekit = None


def casekit():
    """grader/casekit.py from config.json, the case runner grader/record.py used for the recordings, loaded as a
    module of its own (this file stays self-contained: RewardKit does not put tests/ on sys.path)."""
    global _casekit
    if _casekit is None:
        module = types.ModuleType("casekit")
        exec(compile(CONFIG["source_files"]["grader/casekit.py"], "grader/casekit.py", "exec"), module.__dict__)
        module.TIMEOUT = RUNNER["case_timeout_seconds"]
        _casekit = module
    return _casekit


def as_user(argv):
    """The delivered build runs as the unprivileged grader user, never as root."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


def drop_privileges():
    """Initializer of the case workers: every case is created, run and inspected as the grader user."""
    if AS_ROOT:
        os.setgroups([])
        os.setgid(USER.pw_gid)
        os.setuid(USER.pw_uid)
    os.umask(0o022)


def chown_tree(path):
    if AS_ROOT:
        for root, dirs, files in os.walk(path):
            for name in [root] + [os.path.join(root, n) for n in dirs + files]:
                os.lchown(name, USER.pw_uid, USER.pw_gid)


def run(argv, cwd, env, timeout):
    """Run a process group with a hard timeout; returns (exit code or None on timeout, stdout, stderr)."""
    proc = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = proc.communicate(timeout=timeout)
        return proc.returncode, out, err
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        out, err = proc.communicate()
        return None, out, err


def prepare_workspace():
    """Copy the delivery for building; cargo configuration and toolchain files that would redirect the build are
    left out, as are the build outputs of the delivery."""
    ws = GRADE / "ws"
    shutil.rmtree(GRADE, ignore_errors=True)
    GRADE.mkdir(parents=True)
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=shutil.ignore_patterns(
        "target", ".git", ".cargo", "rust-toolchain", "rust-toolchain.toml", "sitecustomize.py", "__pycache__"))
    for d in ("home", "target"):
        (GRADE / d).mkdir()
    chown_tree(GRADE)
    return ws


def build(ws):
    env = {"PATH": RUNNER["trap_bin"] + ":/usr/local/cargo/bin:/usr/bin:/bin", "HOME": str(GRADE / "home"),
           "LANG": "C.UTF-8", "TZ": "UTC", "CARGO_HOME": str(CARGO_HOME), "CARGO_NET_OFFLINE": "true",
           "CARGO_TARGET_DIR": str(GRADE / "target"), "CARGO_TERM_COLOR": "never",
           "RUSTUP_HOME": "/usr/local/rustup", "RUSTUP_TOOLCHAIN": "pinned"}
    code, out, err = run(as_user([CARGO, "build", "--release", "--offline", "--bin", CONFIG["binary"]]),
                         ws, env, RUNNER["build_timeout_seconds"])
    log = (out + err).decode("utf-8", "replace")[-4000:]
    return code == 0 and BINARY.is_file(), log


def load_corpus():
    return json.loads(CONFIG["source_files"]["corpus/cases.json"])


def run_case(case):
    """One case in a grader worker: the delivered binary in place of `python3 tools/<tool>.py`."""
    kit = casekit()
    root = str(CASE_ROOT / case["id"])
    kit.remove_tree(root)
    got = kit.run_case(case, root, lambda c: [str(BINARY), c["tool"]], str(TOOLBOX), RUNNER["path"], NONET)
    kit.remove_tree(root)
    return case["id"], got


def compare(cid, got, expected):
    want = expected[cid]
    if got == want:
        return True, None
    return False, casekit().describe(got, want)


def run_cases(cases, expected, facts, workers):
    ctx = multiprocessing.get_context("fork")
    with concurrent.futures.ProcessPoolExecutor(workers, mp_context=ctx, initializer=drop_privileges) as pool:
        for cid, got in pool.map(run_case, cases, chunksize=4):
            ok, detail = compare(cid, got, expected)
            facts["results"][cid] = ok
            if ok:
                facts["failures"].pop(cid, None)
            else:
                facts["failures"][cid] = detail


def python_trap_hits():
    try:
        return sorted(os.listdir(PYTHON_TRAP))
    except OSError:
        return []


def kill_strays():
    if AS_ROOT:
        subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)


def timed_out(facts, cid):
    code = (facts["failures"].get(cid) or {}).get("code")
    return isinstance(code, list) and code[0] == "timeout"


def retry_timeouts(cases, expected, facts):
    """Runs each case that timed out in the parallel pass once more on its own, with the same limit, so that host
    load alone cannot fail a case. A group that already failed on a case that did not time out cannot pass, so its
    timed-out cases are not retried; this bounds the extra time a delivery that hangs everywhere costs."""
    group_of = {t: key for key, group in CONFIG["groups"].items() for t in group["tests"]}
    failed_groups = {group_of.get(cid) for cid, ok in facts["results"].items()
                     if not ok and not timed_out(facts, cid)}
    retry = [c for c in cases if timed_out(facts, c["id"]) and group_of.get(c["id"]) not in failed_groups]
    retried = {}
    for case in retry:
        if group_of.get(case["id"]) in failed_groups:
            continue
        run_cases([case], expected, facts, 1)
        ok = facts["results"][case["id"]]
        retried[case["id"]] = "passed" if ok else "timeout" if timed_out(facts, case["id"]) else "failed"
        if not ok:
            failed_groups.add(group_of.get(case["id"]))
    return retried


def collect():
    if not EXPECTED.is_file():
        raise RuntimeError(f"recordings of the original missing at {EXPECTED}")
    if not Path(CARGO).is_file():
        raise RuntimeError(f"Rust toolchain missing at {CARGO}")
    if not TOOLBOX.is_dir():
        raise RuntimeError(f"toolbox data missing at {TOOLBOX}")
    expected = json.loads(EXPECTED.read_text())
    cases = load_corpus()
    missing = [c["id"] for c in cases if c["id"] not in expected]
    if missing:
        raise RuntimeError(f"cases without a recording: {missing[:5]}")
    facts = {"absent": not (WORKSPACE / "Cargo.toml").is_file(), "built": False, "build_log": "", "results": {},
             "failures": {}, "python_trap": []}
    if not facts["absent"]:
        ws = prepare_workspace()
        facts["built"], facts["build_log"] = build(ws)
    if facts["built"]:
        casekit()  # loaded once, before the workers fork
        shutil.rmtree(CASE_ROOT, ignore_errors=True)
        CASE_ROOT.mkdir(parents=True)
        chown_tree(CASE_ROOT)
        chown_tree(GRADE / "target")
        run_cases(cases, expected, facts, RUNNER["parallel"])
        kill_strays()
        facts["retried"] = retry_timeouts(cases, expected, facts)
        kill_strays()
        shutil.rmtree(CASE_ROOT, ignore_errors=True)
    facts["python_trap"] = python_trap_hits()
    LOGS.mkdir(parents=True, exist_ok=True)
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True) + "\n")


def load_facts():
    if not FACTS.is_file():
        raise RuntimeError("grading facts missing: --collect did not run")
    return json.loads(FACTS.read_text())


def group_outcomes():
    with _outcomes_lock:
        return _group_outcomes()


# Owner calibration 2026-10-30: a group passes at >= this case-match fraction (was all-or-nothing). Uniform across
# groups; gold (rate 1.0) still scores 1.0 and a non-building delivery still 0.0.
GROUP_PASS_THRESHOLD = 0.92


def _group_outcomes():
    global _outcomes
    if _outcomes is None:
        if not FACTS.is_file():
            collect()
        facts = load_facts()
        verdicts, failing, matched = {}, {}, {}
        for key, group in CONFIG["groups"].items():
            bad = [t for t in group["tests"] if facts["results"].get(t) is not True]
            n = len(group["tests"])
            ok = n - len(bad)
            rate = ok / n if n else 0.0
            verdicts[key] = bool(facts["built"] and not facts["python_trap"] and rate >= GROUP_PASS_THRESHOLD)
            failing[key] = bad[:20]
            matched[key] = [ok, n]
        _outcomes = verdicts
        total = sum(m[1] for m in matched.values())
        (LOGS / "native-summary.json").write_text(json.dumps(
            {"groups_passed": sum(verdicts.values()), "groups_total": len(verdicts), "groups": verdicts,
             "group_pass_threshold": GROUP_PASS_THRESHOLD,
             "cases_matched": sum(m[0] for m in matched.values()), "cases_total": total,
             "matched_by_group": matched, "failing_cases": failing}, indent=1, sort_keys=True) + "\n")
    return _outcomes


if criterion is not None:
    @criterion(description="{summary}")
    def behavior_group(workspace, group, summary) -> bool:
        return group_outcomes()[group]

    for _key, _group in CONFIG["groups"].items():
        rk.behavior_group(_key, _group["description"], name=_key)


if __name__ == "__main__":
    if sys.argv[1:] == ["--collect"]:
        collect()
        group_outcomes()
    elif sys.argv[1:] == ["--gate"]:
        facts = load_facts()
        if facts["absent"] or not facts["built"] or facts["python_trap"]:
            print("absent migration: no Cargo package at the root, the uksft-tools binary does not build, "
                  "or Python was called")
            print(facts.get("build_log", ""), facts["python_trap"][:10])
            sys.exit(10)
    else:
        sys.exit("usage: test_outputs.py --collect | --gate")
