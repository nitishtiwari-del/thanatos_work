"""Behaviour score for the java-html-sanitizer Java to Go migration (Harbor RewardKit criteria).

Grading is differential and no expected value is written in the bundle. When the verifier image is built,
tests/Dockerfile runs the original library (the base commit built with Maven on JDK 21, through the reference
command line reference/HtmlSanitizeCli.java and its batch driver grader/Record.java) over the whole corpus
(config.json source_files corpus/cases.json) in three separate JVMs. grader/merge_recordings.py keeps its exit
status, stdout and stderr per case in /opt/expected.json, readable by root only, and marks a case "unstable" when
the three runs disagree (the original reports some CSS schema errors in a per-JVM random order); an unstable case is
not graded. Java is not part of the final image.

tests/test.sh runs this file with --collect: it copies the delivered /workspace, builds ./cmd/html-sanitize offline
as the unprivileged `grader` user, then runs every corpus case through the delivered command in the same working
directory layout the original was recorded in (/tmp/ohsn-cases/<case>, holding the case's input and policy files),
as `grader`, and compares stdout, stderr and exit status byte for byte. JVM-family command names (on PATH and at
/opt/java/openjdk/bin) are traps installed by tests/Dockerfile that record each call in /var/lib/java-trap. --gate
exits 10 for an absent migration: the command does not build, or the delivered build or command called a JVM tool
(the work delegated to the original Java). RewardKit registers one equal-weight criterion per config.json group: a
group passes only when every graded case in it matches the original.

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
JAVA_TRAP = Path(os.environ.get("TASK_JAVA_TRAP", RUNNER["java_trap"]))
TRAP_BIN = RUNNER["trap_bin"]

_outcomes = None


def user_env(home, ws):
    env = {"PATH": TRAP_BIN + ":" + str(Path(GO).parent) + ":/usr/local/bin:/usr/bin:/bin", "HOME": str(home),
           "TZ": "UTC", "LANG": "C.UTF-8", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOENV": "off",
           "GOSUMDB": "off", "GOTELEMETRY": "off", "GOPROXY": "off", "GOFLAGS": "-mod=mod", "CGO_ENABLED": "0",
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
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=shutil.ignore_patterns(
        "go.work", "go.work.sum", "go.env", ".git", "sitecustomize.py"))
    for d in ("home", "gocache", "gopath", "bin"):
        (GRADE / d).mkdir()
    chown_tree(GRADE)
    return ws


def build(ws):
    code, out, err = run(as_user([GO, "build", "-o", str(GRADE / "bin" / "html-sanitize"), "./cmd/html-sanitize"]),
                         ws, user_env(GRADE / "home", ws), 900)
    log = (out + err).decode("utf-8", "replace")[-4000:]
    return code == 0 and (GRADE / "bin" / "html-sanitize").is_file(), log


def load_corpus():
    corpus = json.loads(CONFIG["source_files"]["corpus/cases.json"])
    return corpus["shared"], corpus["cases"]


def materialize(case, shared):
    d = CASE_ROOT / case["id"]
    shutil.rmtree(d, ignore_errors=True)
    d.mkdir(parents=True)
    for name, content in case["files"].items():
        if isinstance(content, dict):
            content = shared[content["shared"]]
        (d / name).write_bytes(content.encode("utf-8"))
    chown_tree(d)
    return d


def run_case(case, shared, binary, expected):
    want = expected[case["id"]]
    if want.get("unstable"):
        return case["id"], True, None
    d = materialize(case, shared)
    env = {"PATH": TRAP_BIN + ":/usr/bin:/bin", "HOME": "/tmp", "TZ": "UTC", "LANG": "C.UTF-8"}
    code, out, err = run(as_user([str(binary)] + case["args"]), d, env, CASE_TIMEOUT)
    ok = (code == want["code"] and out == base64.b64decode(want["out"]) and err == base64.b64decode(want["err"]))
    detail = None if ok else {"code": code, "want_code": want["code"], "stdout": out.decode("utf-8", "replace")[:300],
                              "want_stdout": base64.b64decode(want["out"]).decode("utf-8", "replace")[:300],
                              "stderr": err.decode("utf-8", "replace")[:300],
                              "want_stderr": base64.b64decode(want["err"]).decode("utf-8", "replace")[:300]}
    return case["id"], ok, detail


def java_trap_hits():
    try:
        return sorted(os.listdir(JAVA_TRAP))
    except OSError:
        return []


def collect():
    if not EXPECTED.is_file():
        raise RuntimeError(f"recordings of the original missing at {EXPECTED}")
    if not Path(GO).is_file():
        raise RuntimeError(f"Go toolchain missing at {GO}")
    expected = json.loads(EXPECTED.read_text())
    shared, cases = load_corpus()
    missing = [c["id"] for c in cases if c["id"] not in expected]
    if missing:
        raise RuntimeError(f"cases without a recording: {missing[:5]}")
    facts = {"absent": not (WORKSPACE / "go.mod").is_file(), "built": False, "build_log": "", "results": {},
             "failures": {}, "java_trap": []}
    if not facts["absent"]:
        ws = prepare_workspace()
        facts["built"], facts["build_log"] = build(ws)
    if facts["built"]:
        binary = GRADE / "bin" / "html-sanitize"
        shutil.rmtree(CASE_ROOT, ignore_errors=True)
        CASE_ROOT.mkdir(parents=True)
        with concurrent.futures.ThreadPoolExecutor(RUNNER["parallel"]) as pool:
            for cid, ok, detail in pool.map(lambda c: run_case(c, shared, binary, expected), cases):
                facts["results"][cid] = ok
                if detail:
                    facts["failures"][cid] = detail
        if AS_ROOT:
            subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)
    facts["java_trap"] = java_trap_hits()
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
            verdicts[key] = facts["built"] and not facts["java_trap"] and not bad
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
        if facts["absent"] or not facts["built"] or facts["java_trap"]:
            print("absent migration: no Go module at the root, ./cmd/html-sanitize does not build, or a JVM tool was called")
            print(facts.get("build_log", ""), facts["java_trap"][:10])
            sys.exit(10)
    else:
        sys.exit("usage: test_outputs.py --collect | --gate")
