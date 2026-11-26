"""Behaviour score for the nunjucks JavaScript to Go migration (Harbor RewardKit criteria).

Grading is differential and no expected value is written in the bundle. When the verifier image is built,
tests/Dockerfile runs the original nunjucks (the base commit on Node 22, through the reference command line
reference/render.js) over the whole corpus (config.json source_files corpus/cases.json) and keeps its stdout,
stderr and exit status per case in /opt/expected.json, readable by root only; Node is not part of the final image.

tests/test.sh runs this file with --collect: it copies the delivered /workspace, builds ./cmd/nunjucks-render
offline as the unprivileged `grader` user, then runs every corpus case through the delivered command in the same
working directory the original was recorded in (/tmp/njk-cases/<case>), as `grader`, and compares stdout, stderr
and exit status byte for byte. Node-family command names (on PATH and at /opt/node/bin) are traps installed by
tests/Dockerfile that record each call in /var/lib/node-trap. --gate exits 10 for an absent migration: the command
does not build, or the delivered build or command called Node (the work delegated to the original JavaScript).
RewardKit registers one equal-weight criterion per config.json group: a group passes only when every case in it
matches the original.

A failure of the verifier itself (missing recordings, a missing toolchain) raises RuntimeError: the trial is a
verifier error, never a score.
"""
import base64
import concurrent.futures
import json
import os
import pwd
import shutil
import signal
import subprocess
import sys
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
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
GO = os.environ.get("TASK_GO", "/usr/local/go/bin/go")
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam(RUNNER["user"]) if AS_ROOT else None
CASE_TIMEOUT = RUNNER["case_timeout_seconds"]
NODE_TRAP = Path(os.environ.get("TASK_NODE_TRAP", RUNNER["node_trap"]))
TRAP_BIN = RUNNER["trap_bin"]

_outcomes = None


def user_env(home, ws):
    env = {"PATH": TRAP_BIN + ":" + str(Path(GO).parent) + ":/usr/local/bin:/usr/bin:/bin", "HOME": str(home), "TZ": "UTC",
            "LANG": "C.UTF-8", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOENV": "off", "GOSUMDB": "off",
            "GOTELEMETRY": "off", "GOPROXY": "off", "GOFLAGS": "-mod=mod", "CGO_ENABLED": "0",
            "GOCACHE": str(GRADE / "gocache"), "GOPATH": str(GRADE / "gopath")}
    if (ws / "vendor" / "modules.txt").is_file():
        env["GOFLAGS"] = "-mod=vendor"
    return env


def as_user(argv):
    """Delivered code (its build and the command) runs as the unprivileged grader user, never as root."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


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
    """Copy the delivery for building; Go workspace and environment files that would redirect the build are
    left out, as are the build caches of the delivery."""
    ws = GRADE / "ws"
    shutil.rmtree(GRADE, ignore_errors=True)
    GRADE.mkdir(parents=True)
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=shutil.ignore_patterns("go.work", "go.work.sum", "go.env", ".git", "build.rs", ".cargo", "config.toml", ".npmrc", "Directory.Build.props", "Directory.Build.targets", "sitecustomize.py"))
    for d in ("home", "gocache", "gopath", "bin"):
        (GRADE / d).mkdir()
    chown_tree(GRADE)
    return ws


def build(ws):
    code, out, err = run(as_user([GO, "build", "-o", str(GRADE / "bin" / "nunjucks-render"), "./cmd/nunjucks-render"]),
                         ws, user_env(GRADE / "home", ws), 900)
    log = (out + err).decode("utf-8", "replace")[-4000:]
    return code == 0 and (GRADE / "bin" / "nunjucks-render").is_file(), log


def load_corpus():
    corpus = json.loads(CONFIG["source_files"]["corpus/cases.json"])
    return corpus["filesets"], corpus["cases"]


def materialize(case, filesets):
    d = CASE_ROOT / case["id"]
    shutil.rmtree(d, ignore_errors=True)
    d.mkdir(parents=True)
    files = filesets[case["fileset"]] if case.get("fileset") else case.get("files", {})
    for name, content in files.items():
        p = d / "t" / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(content, encoding="utf-8", newline="")
    args = list(case["args"])
    if case.get("context") is not None:
        (d / "ctx.json").write_text(case["context"], encoding="utf-8", newline="")
        args = ["-c", "ctx.json"] + args
    chown_tree(d)
    return d, args


def run_case(case, filesets, binary, expected):
    d, args = materialize(case, filesets)
    env = {"PATH": TRAP_BIN + ":/usr/bin:/bin", "HOME": "/tmp", "TZ": "UTC", "LANG": "C.UTF-8"}
    code, out, err = run(as_user([str(binary)] + args), d, env, CASE_TIMEOUT)
    want = expected[case["id"]]
    ok = (code == want["code"] and out == base64.b64decode(want["out"]) and err == base64.b64decode(want["err"]))
    detail = None if ok else {"code": code, "want_code": want["code"], "stdout": out.decode("utf-8", "replace")[:300],
                              "want_stdout": base64.b64decode(want["out"]).decode("utf-8", "replace")[:300],
                              "stderr": err.decode("utf-8", "replace")[:300],
                              "want_stderr": base64.b64decode(want["err"]).decode("utf-8", "replace")[:300]}
    return case["id"], ok, detail


def node_trap_hits():
    try:
        return sorted(os.listdir(NODE_TRAP))
    except OSError:
        return []


def collect():
    if not EXPECTED.is_file():
        raise RuntimeError(f"recordings of the original missing at {EXPECTED}")
    if not Path(GO).is_file():
        raise RuntimeError(f"Go toolchain missing at {GO}")
    expected = json.loads(EXPECTED.read_text())
    filesets, cases = load_corpus()
    missing = [c["id"] for c in cases if c["id"] not in expected]
    if missing:
        raise RuntimeError(f"cases without a recording: {missing[:5]}")
    facts = {"absent": not (WORKSPACE / "go.mod").is_file(), "built": False, "build_log": "", "results": {},
             "failures": {}, "node_trap": []}
    if not facts["absent"]:
        ws = prepare_workspace()
        facts["built"], facts["build_log"] = build(ws)
    if facts["built"]:
        binary = GRADE / "bin" / "nunjucks-render"
        shutil.rmtree(CASE_ROOT, ignore_errors=True)
        CASE_ROOT.mkdir(parents=True)
        with concurrent.futures.ThreadPoolExecutor(RUNNER["parallel"]) as pool:
            for cid, ok, detail in pool.map(lambda c: run_case(c, filesets, binary, expected), cases):
                facts["results"][cid] = ok
                if detail:
                    facts["failures"][cid] = detail
        if AS_ROOT:
            subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)
    facts["node_trap"] = node_trap_hits()
    LOGS.mkdir(parents=True, exist_ok=True)
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True) + "\n")


def load_facts():
    if not FACTS.is_file():
        raise RuntimeError("grading facts missing: --collect did not run")
    return json.loads(FACTS.read_text())


def group_outcomes():
    global _outcomes
    if _outcomes is None:
        if not FACTS.is_file():
            collect()
        facts = load_facts()
        verdicts, failing = {}, {}
        for key, group in CONFIG["groups"].items():
            bad = [t for t in group["tests"] if facts["results"].get(t) is not True]
            verdicts[key] = facts["built"] and not facts["node_trap"] and not bad
            failing[key] = bad[:20]
        _outcomes = verdicts
        (LOGS / "native-summary.json").write_text(json.dumps(
            {"groups_passed": sum(verdicts.values()), "groups_total": len(verdicts), "groups": verdicts,
             "failing_cases": failing}, indent=1, sort_keys=True) + "\n")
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
        if facts["absent"] or not facts["built"] or facts["node_trap"]:
            print("absent migration: no Go module at the root, ./cmd/nunjucks-render does not build, or Node was called")
            print(facts.get("build_log", ""), facts["node_trap"][:10])
            sys.exit(10)
    else:
        sys.exit("usage: test_outputs.py --collect | --gate")
