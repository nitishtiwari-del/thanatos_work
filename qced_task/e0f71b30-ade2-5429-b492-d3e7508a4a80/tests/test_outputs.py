"""Behaviour score for the JSONata JavaScript to Go migration (Harbor RewardKit criteria).

Every graded behaviour is differential. When the verifier image is built, the original library (the base commit's
src/jsonata.js on Node 22.20.0) answers every case of the corpus in config.json through the reference command line
(source_files reference/jsonata-cli.js), and the answers are stored root-only in /opt/expected/recorded.jsonl. No
expected value is written down anywhere in the bundle.

tests/test.sh runs this file once with --collect. It copies the delivered /workspace, builds the delivered command
line (`go build ./cmd/jsonata`) offline as the unprivileged `grader` user, runs every corpus case through it as
`grader` (arguments, standard input, TZ=UTC) and compares exit status, standard output and, for JSONata errors,
standard error with the recording. --ast output is compared as JSON with sorted keys, which is the only
normalisation. RewardKit then registers one equal-weight criterion per group of config.json: a group passes only
when every case in it matches.

A failure of the verifier side (no recording, a missing toolchain, a case list that does not match the recording)
raises RuntimeError: the trial is a verifier error, never a score.
"""
import concurrent.futures
import json
import os
import pwd
import shutil
import signal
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
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
EXPECTED = Path(os.environ.get("TASK_EXPECTED", RUNNER["expected"]))
GO = os.environ.get("TASK_GO", "/usr/local/go/bin/go")
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam("grader") if AS_ROOT else None

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


def user_env(extra=None):
    """The environment of every delivered process: no credentials, offline Go, UTC."""
    env = {"PATH": str(Path(GO).parent) + ":/usr/local/bin:/usr/bin:/bin", "HOME": str(GRADE / "home"), "TZ": "UTC",
           "LANG": "C.UTF-8", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOENV": "off", "GOSUMDB": "off",
           "GOTELEMETRY": "off", "GOPROXY": "off", "GOFLAGS": "-mod=mod", "CGO_ENABLED": "0",
           "GOCACHE": str(GRADE / "gocache"), "GOMODCACHE": str(GRADE / "gomodcache"), "GOPATH": str(GRADE / "gopath")}
    if (GRADE / "ws" / "vendor" / "modules.txt").is_file():
        env["GOFLAGS"] = "-mod=vendor"
    env.update(extra or {})
    return env


def as_user(argv):
    """Delivered code runs as the unprivileged grader user, never as root."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


def run(argv, cwd, env, timeout, input_bytes=None):
    """Run a process group with a hard timeout; returns (exit code or None on timeout, stdout, stderr)."""
    proc = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = proc.communicate(input=input_bytes or b"", timeout=timeout)
        return proc.returncode, out, err
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        out, err = proc.communicate()
        return None, out, err


def prepare_workspace():
    """Copy the delivery; Go workspace and environment files are left out (GOWORK=off and GOENV=off ignore them)."""
    if GRADE.exists():
        subprocess.run(["chmod", "-R", "u+w", str(GRADE)], check=True)
        shutil.rmtree(GRADE)
    for d in ("home", "gocache", "gomodcache", "gopath", "bin", "cwd"):
        (GRADE / d).mkdir(parents=True)
    ws = GRADE / "ws"
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=shutil.ignore_patterns("go.work", "go.work.sum", "go.env", ".git", "build.rs", ".cargo", "config.toml", ".npmrc", "Directory.Build.props", "Directory.Build.targets", "sitecustomize.py"))
    subprocess.run(["chmod", "-R", "a+rX", str(GRADE)], check=True)
    if AS_ROOT:
        subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(GRADE)], check=True)
    return ws


def build(ws):
    """Build the delivered command line offline; returns the binary or None."""
    dest = GRADE / "bin" / RUNNER["binary"]
    code, out, err = run(as_user([GO, "build", "-trimpath", "-o", str(dest), RUNNER["package"]]), ws, user_env(), 1200)
    (LOGS / "build.log").write_bytes(out + err)
    return dest if code == 0 and dest.is_file() else None


def normalise(case, text):
    """--ast output is compared as JSON with sorted keys; everything else byte for byte."""
    if "--ast" in case["args"] and text:
        try:
            return json.dumps(json.loads(text), sort_keys=True)
        except ValueError:
            return text
    return text


def run_case(binary, case):
    stdin = case.get("stdin")
    code, out, err = run(as_user([str(binary)] + case["args"]), GRADE / "cwd", user_env(),
                         RUNNER["case_timeout_seconds"],
                         stdin.encode("utf-8", "surrogatepass") if stdin is not None else None)
    return {"status": code, "stdout": out.decode("utf-8", "replace"), "stderr": err.decode("utf-8", "replace")}


def matches(case, got, want):
    if got["status"] != want["status"]:
        return False
    if normalise(case, got["stdout"]) != normalise(case, want["stdout"]):
        return False
    # the error report of a JSONata error is part of the behaviour; usage messages are not
    return want["status"] != 1 or got["stderr"] == want["stderr"]


def load_corpus():
    lines = CONFIG["source_files"]["corpus/cases.jsonl"].split("\n")
    cases = [json.loads(line) for line in lines if line.strip()]
    if [c["id"] for c in cases] != CONFIG["test_methods"]:
        raise InfraError("corpus and test_methods differ")
    try:
        text = EXPECTED.read_text(encoding="utf-8")
        # JSON lines split at newlines only: recorded output may hold U+2028 and other line separators
        recorded = {r["id"]: r for r in map(json.loads, filter(None, text.split("\n")))}
    except (OSError, ValueError) as exc:
        raise InfraError(f"recording unreadable: {exc}") from exc
    if set(recorded) != set(CONFIG["test_methods"]):
        raise InfraError("recording and test_methods differ")
    return cases, recorded


def collect():
    LOGS.mkdir(parents=True, exist_ok=True)
    facts = {"absent": not (WORKSPACE / "go.mod").is_file(), "methods": {}, "built": False}
    try:
        if not Path(GO).is_file():
            raise InfraError("Go toolchain missing")
        cases, recorded = load_corpus()
        methods = facts["methods"]
        for c in cases:
            methods[c["id"]] = False
        if not facts["absent"]:
            ws = prepare_workspace()
            binary = build(ws)
            facts["built"] = binary is not None
            if binary is not None:
                mismatches = []
                with concurrent.futures.ThreadPoolExecutor(max_workers=int(RUNNER["workers"])) as pool:
                    results = dict(zip([c["id"] for c in cases], pool.map(lambda c: run_case(binary, c), cases)))
                for c in cases:
                    ok = matches(c, results[c["id"]], recorded[c["id"]])
                    methods[c["id"]] = ok
                    if not ok and len(mismatches) < 400:
                        mismatches.append({"id": c["id"], "args": c["args"], "got": results[c["id"]]})
                (LOGS / "mismatches.json").write_text(json.dumps(mismatches, indent=1, ensure_ascii=False))
            if AS_ROOT:
                subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)
    except InfraError as exc:
        facts["infra"] = str(exc)
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True))


def load_facts():
    try:
        facts = json.loads(FACTS.read_text())
    except (OSError, ValueError) as exc:
        raise RuntimeError(f"fact record unreadable: {exc}") from exc
    if facts.get("infra"):
        raise RuntimeError(f"verifier infrastructure failure: {facts['infra']}")
    return facts


def evaluate(facts):
    """Group verdicts (every case of the group matches) plus the number of failing cases of each group."""
    methods = facts.get("methods") or {}
    if set(CONFIG["test_methods"]) != set(methods):
        raise RuntimeError("test methods and collected results differ")
    verdicts, failing = {}, {}
    for key, group in CONFIG["groups"].items():
        bad = [t for t in group["tests"] if methods.get(t) is not True]
        verdicts[key] = not bad and not facts.get("absent")
        failing[key] = len(bad)
    return verdicts, failing


def group_outcomes():
    global _outcomes
    with _lock:
        if _outcomes is None:
            if not FACTS.is_file():
                collect()
            verdicts, failing = evaluate(load_facts())
            _outcomes = verdicts
            (LOGS / "behaviour-summary.json").write_text(json.dumps(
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
    else:
        sys.exit("usage: test_outputs.py --collect")
