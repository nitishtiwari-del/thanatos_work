"""Behaviour score for the python-markdown2 Python to Go migration (Harbor RewardKit criteria).

Every conversion check is differential. When the verifier image is built, --record runs the original library and
command line tool (the base commit on the image's Python 3.12, /opt/original) over the corpus in config.json and keeps
the results in /opt/grader/expected.json, readable by root only. The corpus is recorded twice; a case whose two
recordings differ (output that leaks the original's random per-process hash salt) or that exhausts Python's recursion
limit is excluded, so no expected value is written down in the grader and every graded value is reproducible.

tests/test.sh runs this file once with --collect. It copies the delivered /workspace, then as the unprivileged
`grader` user (which can neither read /opt/original and /opt/grader nor execute the Python interpreter)
  * builds ./cmd/markdown2 and a harness (config.json source_files, harness/) against the delivered package and
    converts every API case with it, restarting the harness after a case that panics the process or runs too long;
  * runs every command line case with the delivered command in a fresh directory;
  * runs the delivered Go test suite as is and with one expected-output file of the upstream cases changed at a time,
    and checks the repository deliverables (Python sources removed, CI, Makefile, README, gofmt, go vet).
Results are compared with the recordings after the normalisation the upstream test suite applies (the random entity
encoding of e-mail links is decoded). RewardKit then registers one equal-weight criterion per group of config.json: a
group passes only when every test method in it passes.

A failure of the grader side (missing toolchain or recordings, a harness that cannot be written) raises RuntimeError:
the trial is a verifier error, never a score.
"""
import base64
import gzip
import json
import os
import pwd
import re
import shutil
import signal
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
CONFIG = json.loads((HERE / "config.json").read_text())
SOURCES = CONFIG["source_files"]
RUNNER = CONFIG["runner"]
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
ORIGINAL = Path(os.environ.get("TASK_ORIGINAL", RUNNER["original"]))
EXPECTED = Path(os.environ.get("TASK_EXPECTED", RUNNER["expected"]))
GO = os.environ.get("TASK_GO", "/usr/local/go/bin/go")
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam("grader") if AS_ROOT else None

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


# ---------------------------------------------------------------------------------------------------- corpus

def corpus():
    data = gzip.decompress(base64.b64decode(SOURCES["corpus/cases.jsonl.gz.b64"]))
    return [json.loads(line) for line in data.decode("utf-8").split("\n") if line]


def chunk_names(cases):
    """Test method of every case: the cases of a group in chunks of RUNNER["chunk"], in id order."""
    size = int(RUNNER["chunk"])
    by_group = {}
    for c in sorted(cases, key=lambda c: c["id"]):
        by_group.setdefault(c["group"], []).append(c["id"])
    out = {}
    for group, ids in by_group.items():
        for i, cid in enumerate(ids):
            out[cid] = "%s/cases-%02d" % (group, i // size + 1)
    return out


EMAIL_RE = re.compile(r'<a href="(.*?&#.*?)">(.*?)</a>', re.U)
CHARREF_RE = re.compile(r'&#(x[0-9A-Fa-f]{2,3}|[0-9]{2,3});')


def _charref(m):
    e = m.group(1)
    return chr(int("0" + e, 16)) if e[0] == "x" else chr(int(e))


def norm_html(html):
    """The upstream suite's normalisation: undo the random entity encoding of e-mail links."""
    if not isinstance(html, str):
        return html
    return EMAIL_RE.sub(lambda m: '<a href="%s">%s</a>' % (CHARREF_RE.sub(_charref, m.group(1)),
                                                            CHARREF_RE.sub(_charref, m.group(2))), html)


def norm_bytes(b64):
    if b64 is None:
        return None
    raw = base64.b64decode(b64)
    try:
        return norm_html(raw.decode("utf-8"))
    except UnicodeDecodeError:
        return base64.b64encode(raw).decode()


def canonical(record):
    """The compared form of one result: API step results, or exit status, stdout, files written and (for exits other
    than 1, where Python prints a traceback) stderr."""
    if "cli" in record:
        c = record["cli"]
        out = {"exit": c["exit"], "stdout": norm_bytes(c["stdout"]),
               "outputs": {k: norm_bytes(v) for k, v in c["outputs"].items()}}
        if c["exit"] != 1:
            out["stderr"] = norm_bytes(c["stderr"])
        return out
    if record.get("timeout"):
        return {"timeout": True}
    steps = []
    for s in record.get("results") or []:
        if s.get("error"):
            steps.append({"error": True, "message": s.get("message")})
        elif "html" in s:
            steps.append({"html": norm_html(s["html"]), "toc_html": norm_html(s.get("toc_html")),
                          "metadata": s.get("metadata")})
        else:
            steps.append({"failure": True})
    return steps


# ---------------------------------------------------------------------------------------------------- processes

def run(argv, cwd, env, timeout, input_bytes=None):
    """Run a process group with a hard timeout; returns (exit code or None on timeout, stdout, stderr)."""
    proc = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.PIPE if input_bytes is not None else subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = proc.communicate(input=input_bytes, timeout=timeout)
        return proc.returncode, out, err
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        out, err = proc.communicate()
        return None, out, err


def as_user(argv):
    """Delivered code runs as the unprivileged grader user, never as root."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


def user_env(extra=None):
    env = {"PATH": str(Path(GO).parent) + ":/usr/local/bin:/usr/bin:/bin", "HOME": str(GRADE / "home"), "TZ": "UTC",
           "LANG": "C.UTF-8", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOENV": "off", "GOSUMDB": "off",
           "GOTELEMETRY": "off", "CGO_ENABLED": "0", "GOCACHE": str(GRADE / "gocache"),
           "GOMODCACHE": str(GRADE / "gomodcache"), "GOPATH": str(GRADE / "gopath"), "GOPROXY": "off",
           "GOFLAGS": "-mod=mod"}
    env.update(extra or {})
    return env


def kill_user():
    if AS_ROOT:
        subprocess.run(["pkill", "-KILL", "-u", str(USER.pw_uid)], check=False)


# ---------------------------------------------------------------------------------------------------- recording

def record():
    """Image build: record the original twice over the whole corpus and keep the reproducible results."""
    cases = corpus()
    feed = "".join(json.dumps(c, ensure_ascii=False) + "\n" for c in cases).encode("utf-8")
    work = Path(tempfile.mkdtemp(prefix="record-"))
    (work / "record_api.py").write_text(SOURCES["record/record_api.py"])
    (work / "run_cli.py").write_text(SOURCES["record/run_cli.py"])
    env = {"PATH": "/usr/local/bin:/usr/bin:/bin", "LANG": "C.UTF-8", "HOME": str(work), "PYTHONDONTWRITEBYTECODE": "1"}
    runs = []
    for _ in range(2):
        merged = {}
        for argv in (["python3", "-I", "-B", str(work / "record_api.py"), str(ORIGINAL / "lib")],
                     ["python3", "-I", "-B", str(work / "run_cli.py"), "python3", "-B", str(ORIGINAL / "lib" / "markdown2.py")]):
            code, out, err = run(argv, str(work), env, 3600, feed)
            if code != 0:
                raise SystemExit("recording failed: " + err.decode(errors="replace")[-2000:])
            for line in out.decode("utf-8", errors="surrogateescape").split("\n"):
                if not line:
                    continue
                rec = json.loads(line)
                merged[rec["id"]] = rec
        runs.append(merged)
    expected, excluded = {}, []
    for c in cases:
        a, b = runs[0].get(c["id"]), runs[1].get(c["id"])
        if a is None or b is None:
            raise SystemExit(f"recording missing case {c['id']}")
        recursion = any(s.get("recursion") for s in a.get("results") or [])
        if recursion or canonical(a) != canonical(b):
            excluded.append(c["id"])
            continue
        expected[c["id"]] = canonical(a)
    EXPECTED.parent.mkdir(parents=True, exist_ok=True)
    EXPECTED.write_text(json.dumps({"expected": expected, "excluded": excluded}, ensure_ascii=False))
    os.chmod(EXPECTED, 0o600)
    shutil.rmtree(work, ignore_errors=True)
    print(f"recorded {len(expected)} cases, excluded {len(excluded)}")


# ---------------------------------------------------------------------------------------------------- delivery

def prepare_workspace():
    if GRADE.exists():
        subprocess.run(["chmod", "-R", "u+w", str(GRADE)], check=True)
        shutil.rmtree(GRADE)
    for d in ("home", "gocache", "gomodcache", "gopath", "bin", "harness", "cli"):
        (GRADE / d).mkdir(parents=True)
    ws = GRADE / "ws"
    # The copy leaves out hooks that would change how the delivery builds (Go workspace and environment files).
    hooks = shutil.ignore_patterns("go.work", "go.work.sum", "go.env", ".git", "build.rs", ".cargo", "config.toml", ".npmrc", "Directory.Build.props", "Directory.Build.targets", "sitecustomize.py")  # noqa: E501
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=hooks)
    subprocess.run(["chmod", "-R", "a+rX,u+w", str(GRADE)], check=True)
    if AS_ROOT:
        os.chmod(GRADE, 0o755)
        subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(GRADE)], check=True)
    return ws


def build(ws, facts):
    env = user_env()
    code, so, se = run(as_user([GO, "build", "-o", str(GRADE / "bin" / "markdown2"), "./cmd/markdown2"]), str(ws), env, 900)
    (LOGS / "build-cli.log").write_bytes(so + se)
    facts["cli_built"] = code == 0 and (GRADE / "bin" / "markdown2").is_file()
    h = GRADE / "harness"
    (h / "main.go").write_text(SOURCES["harness/main.go"])
    (h / "go.mod").write_text(SOURCES["harness/go.mod"].replace("@WORKSPACE@", str(ws)))
    if AS_ROOT:
        subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(h)], check=True)
    code, so, se = run(as_user([GO, "build", "-o", str(GRADE / "bin" / "harness"), "."]), str(h), env, 900)
    (LOGS / "build-harness.log").write_bytes(so + se)
    facts["harness_built"] = code == 0 and (GRADE / "bin" / "harness").is_file()


def run_api(cases, results):
    """Convert the API cases with the harness, restarting it after a case that ends the process."""
    pending = [c for c in cases if c["kind"] == "api"]
    log = open(LOGS / "harness-stderr.log", "wb")
    try:
        while pending:
            feed = "".join(json.dumps(c, ensure_ascii=False) + "\n" for c in pending).encode("utf-8")
            code, out, err = run(as_user([str(GRADE / "bin" / "harness")]), str(GRADE / "home"), user_env(),
                                 int(RUNNER["harness_timeout_seconds"]), feed)
            log.write(err[-20000:])
            done = set()
            for line in out.decode("utf-8", errors="surrogateescape").split("\n"):
                try:
                    rec = json.loads(line)
                except ValueError:
                    continue
                if isinstance(rec, dict) and rec.get("id"):
                    results[rec["id"]] = rec
                    done.add(rec["id"])
            rest = [c for c in pending if c["id"] not in done]
            if not rest or code == 0:
                break
            # the first unanswered case ended the process: record it as failed and go on with the others
            results[rest[0]["id"]] = {"id": rest[0]["id"], "timeout": True}
            pending = rest[1:]
            kill_user()
    finally:
        log.close()


def run_cli_cases(cases, results):
    exe = str(GRADE / "bin" / "markdown2")
    for c in cases:
        if c["kind"] != "cli":
            continue
        d = Path(tempfile.mkdtemp(prefix="cli-", dir=GRADE / "cli"))
        for name, data in c["files"].items():
            (d / name).write_bytes(base64.b64decode(data))
        if AS_ROOT:
            subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(d)], check=True)
        stdin = base64.b64decode(c["stdin_b64"]) if c.get("stdin_b64") is not None else (c.get("stdin") or "").encode()
        env = {"PATH": "/usr/local/bin:/usr/bin:/bin", "LANG": "C.UTF-8", "HOME": str(GRADE / "home")}
        code, so, se = run(as_user([exe] + c["args"]), str(d), env, int(RUNNER["cli_timeout_seconds"]), stdin)
        outs = {}
        for name in c["outputs"]:
            p = d / name
            outs[name] = base64.b64encode(p.read_bytes()).decode() if p.is_file() else None
        results[c["id"]] = {"id": c["id"], "cli": {"exit": code if code is not None else "timeout",
                                                   "stdout": base64.b64encode(so).decode(),
                                                   "stderr": base64.b64encode(se).decode(), "outputs": outs}}
        shutil.rmtree(d, ignore_errors=True)


# ---------------------------------------------------------------------------------------------------- test suite

MUTANTS = RUNNER["mutants"]


def go_test(ws, timeout):
    code, so, se = run(as_user([GO, "test", "-count=1", "./..."]), str(ws), user_env(), timeout)
    return code, (so + se)


def suite_checks(ws, methods):
    env = user_env()
    timeout = int(RUNNER["suite_timeout_seconds"])
    code, so, se = run(as_user([GO, "vet", "./..."]), str(ws), env, 900)
    (LOGS / "go-vet.log").write_bytes(so + se)
    methods["test_suite/go_vet"] = code == 0
    code, so, se = run(as_user([str(Path(GO).parent / "gofmt"), "-l", "."]), str(ws), env, 300)
    methods["test_suite/gofmt"] = code == 0 and not so.strip()
    code, out = go_test(ws, timeout)
    (LOGS / "go-test.log").write_bytes(out)
    passed = code == 0
    methods["test_suite/go_test"] = passed
    for i, mutant in enumerate(MUTANTS, 1):
        name = f"test_suite/mutant-{i}"
        target = ws / mutant["file"]
        if not passed or not target.is_file():
            methods[name] = False
            continue
        original = target.read_bytes()
        text = original.decode("utf-8")
        target.write_text(text.replace(mutant["old"], mutant["new"], 1), encoding="utf-8")
        try:
            code, out = go_test(ws, timeout)
        finally:
            target.write_bytes(original)
        (LOGS / f"go-test-mutant-{i}.log").write_bytes(out)
        methods[name] = code not in (0, None)
    kill_user()
    repo_checks(ws, methods)


PY_FILES = ("setup.py", "setup.cfg", "tox.ini", "MANIFEST.in", "pyproject.toml", "requirements.txt")


def repo_checks(ws, methods):
    py = [p for p in ws.rglob("*") if p.is_file() and (p.suffix in (".py", ".pyc", ".pyi") or p.name in PY_FILES)]
    licence = ws / "LICENSE.txt"
    kept = licence.is_file() and licence.read_bytes() == (ORIGINAL / "LICENSE.txt").read_bytes()
    methods["test_suite/python_removed"] = not py and not (ws / "lib" / "markdown2.py").exists() and kept
    workflows = list((ws / ".github" / "workflows").glob("*.y*ml")) if (ws / ".github" / "workflows").is_dir() else []
    wf = "\n".join(p.read_text(errors="replace") for p in workflows)
    methods["test_suite/ci_workflow"] = (bool(wf) and "go test" in wf and "setup-go" in wf
                                         and not re.search(r"setup-python|pip install|python ", wf))
    mk = (ws / "Makefile").read_text(errors="replace") if (ws / "Makefile").is_file() else ""
    target = re.search(r"(?m)^test:.*\n((?:\t.*\n?)*)", mk)
    methods["test_suite/makefile"] = (bool(target) and "go test" in target.group(1)
                                      and not re.search(r"(?m)^\t.*\b(python3?|pip|tox)\b",
                                                       target.group(1).replace("python-markdown2", "")))
    readme = (ws / "README.md").read_text(errors="replace") if (ws / "README.md").is_file() else ""
    methods["test_suite/readme"] = (bool(readme) and "go test" in readme and "cmd/markdown2" in readme
                                    and not re.search(r"pip install|python markdown2\.py|python -m markdown2|"
                                                      r"python setup\.py|lib/markdown2\.py", readme))


# ---------------------------------------------------------------------------------------------------- collect

def collect():
    LOGS.mkdir(parents=True, exist_ok=True)
    facts = {"absent": not (WORKSPACE / "go.mod").is_file(), "methods": {}, "failing_cases": {}}
    try:
        if not Path(GO).is_file() or not EXPECTED.is_file():
            raise InfraError("toolchain or recordings missing")
        recorded = json.loads(EXPECTED.read_text())
        expected, excluded = recorded["expected"], set(recorded["excluded"])
        cases = corpus()
        names = chunk_names(cases)
        methods = facts["methods"]
        for name in set(names.values()):
            methods[name] = True
        if not facts["absent"]:
            ws = prepare_workspace()
            build(ws, facts)
            results = {}
            if facts["harness_built"]:
                run_api(cases, results)
            kill_user()
            if facts["cli_built"]:
                run_cli_cases(cases, results)
            kill_user()
            for c in cases:
                if c["id"] in excluded:
                    continue
                got = results.get(c["id"])
                ok = got is not None and canonical(got) == expected[c["id"]]
                if not ok:
                    methods[names[c["id"]]] = False
                    facts["failing_cases"].setdefault(c["group"], []).append(c["id"])
            suite_checks(ws, methods)
        else:
            for name in list(methods):
                methods[name] = False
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


def evaluate(f):
    """Group verdicts (every test method of the group passes) plus the failing methods of each group."""
    methods = f.get("methods") or {}
    if not f.get("absent"):
        unknown = sorted(set(CONFIG["test_methods"]) ^ set(methods))
        if unknown:
            raise RuntimeError(f"test methods and collected results differ: {unknown[:10]}")
    verdicts, failing = {}, {}
    for key, group in CONFIG["groups"].items():
        bad = [t for t in group["tests"] if methods.get(t) is not True]
        verdicts[key] = not bad and not f.get("absent")
        failing[key] = bad
    return verdicts, failing


def group_outcomes():
    global _outcomes
    with _lock:
        if _outcomes is None:
            if not FACTS.is_file():
                collect()
            facts = load_facts()
            verdicts, failing = evaluate(facts)
            _outcomes = verdicts
            (LOGS / "native-summary.json").write_text(json.dumps(
                {"groups_passed": sum(verdicts.values()), "groups_total": len(verdicts), "groups": verdicts,
                 "failing_methods": failing,
                 "failing_cases": {g: ids[:20] for g, ids in (facts.get("failing_cases") or {}).items()}},
                indent=1, sort_keys=True) + "\n")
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
        collect()
        load_facts()
        group_outcomes()
    else:
        sys.exit("usage: test_outputs.py --record | --collect")
