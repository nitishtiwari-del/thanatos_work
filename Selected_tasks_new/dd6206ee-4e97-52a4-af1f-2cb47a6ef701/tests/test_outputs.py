"""Behaviour score for the dev-mcp-servers TypeScript to Go migration (Harbor RewardKit criteria).

Every graded behaviour is differential: the original program (the base commit built with its own lockfile, at
/opt/original, run on Node 22) is the oracle, and no expected value is written down anywhere in the grader. The
original and its Node are readable and executable only by root and the unprivileged `reference` user, which runs every
original server; the delivered build, servers and tests run as the unprivileged `grader` user, which cannot reach
them.

tests/test.sh runs this file once with --collect. It copies the delivered /workspace, scans it, builds every server
and the server.json checker offline as an unprivileged user, and then
  * compiles and runs the verifier's own native Go test suite (config.json source_files, conformance/), which sends
    every hidden case, raw request line and checker tree to the delivered program and to the original program and
    requires equal answers (go test -json, one test per case);
  * runs the delivered Go test suites alone and against the delivered servers (as `grader`), and only after every run
    of delivered code as `grader` has ended, against the original servers and against the original servers with one
    seeded fault each (as `reference`, so that those test processes can start the original);
  * checks the repository deliverables (layout, removed and kept files, documentation, server.json, workflows).
Node-family command names on PATH are traps (tests/Dockerfile) that record every use into /var/lib/node-trap.
--gate then decides the NO-NODE red line (Node residue in the tree, or any recorded use of Node), and RewardKit
registers one equal-weight criterion per group of config.json: a group passes only when every test method in it
passes.

A failure of the reference side (the original server not answering, a missing toolchain, a test discovery mismatch)
raises RuntimeError: the trial is a verifier error, never a score.
"""
import concurrent.futures
import hashlib
import json
import os
import pwd
import random
import re
import shutil
import signal
import string
import subprocess
import sys
import tempfile
import threading
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # test.sh runs --collect and --gate with the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
SOURCES = CONFIG["source_files"]
RUNNER = CONFIG["runner"]
STATIC = json.loads(SOURCES["grader/static.json"])
SUITES = json.loads(SOURCES["grader/suites.json"])
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
ORIGINAL = Path(os.environ.get("TASK_ORIGINAL", RUNNER["original"]))
NODE = os.environ.get("TASK_NODE", RUNNER["node"])
GO = os.environ.get("TASK_GO", "/usr/local/go/bin/go")
GOPROXY_DIR = Path(os.environ.get("TASK_GOPROXY", "/opt/goproxy"))
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
SERVERS = RUNNER["servers"]
SUITE_TIMEOUT = 280
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam("grader") if AS_ROOT else None
REF_USER = pwd.getpwnam("reference") if AS_ROOT else None
NODE_TRAP = Path(os.environ.get("TASK_NODE_TRAP", "/var/lib/node-trap"))

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


def user_env(extra=None, home="home"):
    env = {"PATH": str(Path(GO).parent) + ":/usr/local/bin:/usr/bin:/bin", "HOME": str(GRADE / home), "TZ": "UTC",
           "LANG": "C.UTF-8", "GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "safe.directory", "GIT_CONFIG_VALUE_0": "*",
           "GOTOOLCHAIN": "local", "GOWORK": "off", "GOENV": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
           "CGO_ENABLED": "0", "GOCACHE": str(GRADE / "gocache"), "GOMODCACHE": str(GRADE / "gomodcache"),
           "GOPATH": str(GRADE / "gopath"), "GOPROXY": "file://" + str(GOPROXY_DIR), "GOFLAGS": "-mod=readonly"}
    if (GRADE / "ws" / "vendor" / "modules.txt").is_file():
        env.update(GOPROXY="off", GOFLAGS="-mod=vendor")
    env.update(extra or {})
    return env


def as_user(argv, account=None):
    """The delivered code and its tests run as the unprivileged grader user, never as root; the runs of the delivered
    tests against the original servers run as the reference user, the only one that can start them."""
    account = account or USER
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(account.pw_uid), "--regid", str(account.pw_gid), "--clear-groups", "--"] + argv


def kill_account(account):
    """Stop every process left by an account (daemons that escaped their process group included)."""
    if AS_ROOT and account is not None:
        subprocess.run(["pkill", "-KILL", "-u", str(account.pw_uid)], check=False)


def node_trap_hits():
    try:
        return sorted(os.listdir(NODE_TRAP))
    except OSError:
        return []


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


def chown_user(path):
    if AS_ROOT:
        os.chown(path, USER.pw_uid, USER.pw_gid)


def _rand(n=16):
    return "".join(random.SystemRandom().choice(string.ascii_lowercase + string.digits) for _ in range(n))


NODE_SUFFIXES = (".js", ".mjs", ".cjs", ".jsx", ".ts", ".tsx", ".mts", ".cts")
NODE_NAMES = {"node", "nodejs", "npm", "npx", "corepack", "yarn", "pnpm", "bun", "deno", "tsx", "ts-node"}
NODE_MANIFESTS = {"package.json", "package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", ".npmrc",
                  "tsconfig.json", "tsconfig.base.json"}
ARCHIVE_SUFFIXES = (".zip", ".tar", ".tgz", ".tar.gz", ".gz", ".jar")


def scan_tree(root):
    """Node residue (the red line) and files that cannot be graded, anywhere under root."""
    residue, unreadable, outside, archives = [], [], [], []
    root = Path(root)
    for dirpath, dirnames, filenames in os.walk(root, followlinks=False):
        rel_dir = Path(dirpath).relative_to(root)
        if ".git" in rel_dir.parts:
            continue
        for d in list(dirnames):
            p = Path(dirpath) / d
            rel = str(p.relative_to(root))
            if d == "node_modules":
                residue.append(rel + "/")
            if p.is_symlink():
                target = os.path.realpath(p)
                if not target.startswith(str(root.resolve()) + os.sep):
                    outside.append(rel)
                dirnames.remove(d)
        for f in filenames:
            p = Path(dirpath) / f
            rel = str(p.relative_to(root))
            if p.is_symlink():
                target = os.path.realpath(p)
                if not target.startswith(str(root.resolve()) + os.sep):
                    outside.append(rel)
                continue
            low = f.lower()
            if low.endswith(NODE_SUFFIXES) or low in NODE_NAMES or low in NODE_MANIFESTS:
                residue.append(rel)
                continue
            try:
                with open(p, "rb") as fh:
                    head = fh.read(256)
            except OSError:
                unreadable.append(rel)
                continue
            if head.startswith(b"#!") and b"node" in head.split(b"\n", 1)[0]:
                residue.append(rel)
            if low.endswith(ARCHIVE_SUFFIXES):
                archives.append(rel)
    for rel in archives:
        for member in archive_members(root / rel):
            name = member.rsplit("/", 1)[-1].lower()
            if name.endswith(NODE_SUFFIXES) or name in NODE_NAMES or name in NODE_MANIFESTS or "node_modules/" in member:
                residue.append(rel + "!" + member)
    return {"node_residue": sorted(residue), "unreadable": sorted(unreadable), "symlinks_outside": sorted(outside)}


def archive_members(path):
    import tarfile
    import zipfile
    try:
        if zipfile.is_zipfile(path):
            with zipfile.ZipFile(path) as z:
                return z.namelist()
        if tarfile.is_tarfile(path):
            with tarfile.open(path) as t:
                return t.getnames()
    except (OSError, EOFError, zipfile.BadZipFile, tarfile.TarError):
        return ["<unreadable archive>.js"]
    return []


def elf_facts(path):
    """Static ELF: no PT_INTERP program header and no PT_DYNAMIC segment."""
    import struct
    try:
        data = Path(path).read_bytes()
    except OSError:
        return {"elf": False}
    if data[:4] != b"\x7fELF" or data[4] != 2:
        return {"elf": False}
    endian = "<" if data[5] == 1 else ">"
    phoff, = struct.unpack_from(endian + "Q", data, 32)
    phentsize, phnum = struct.unpack_from(endian + "HH", data, 54)
    types = [struct.unpack_from(endian + "I", data, phoff + i * phentsize)[0] for i in range(phnum)]
    return {"elf": True, "interp": 3 in types, "dynamic": 2 in types}


def build_all(ws, methods):
    bindir = GRADE / "bin"
    bindir.mkdir(parents=True, exist_ok=True)
    chown_user(bindir)
    env = user_env()
    targets = [(s, f"./packages/{s}/cmd/mcp-{s}", bindir / f"mcp-{s}") for s in SERVERS]
    targets.append(("check-server-json", "./scripts/check-server-json", bindir / "check-server-json"))
    built = {}
    for name, pkg, dest in targets:
        code, so, se = run(as_user([GO, "build", "-trimpath", "-o", str(dest), pkg]), ws, env, 900)
        (LOGS / f"build-{name}.log").write_bytes(so + se)
        ok = code == 0 and dest.is_file()
        e = elf_facts(dest) if ok else {"elf": False}
        static = bool(e.get("elf")) and not e.get("interp") and not e.get("dynamic")
        methods[f"build/{name}"] = ok and (static or name == "check-server-json")
        if not ok:
            dest.unlink(missing_ok=True)
        built[name] = ok
    code, so, _ = run(as_user([GO, "list", "-m", "-f", "{{.Path}}", "all"]), ws, env, 300)
    modules = sorted(set(so.decode().split())) if code == 0 else None
    methods["static/modules"] = modules is not None and all(m in STATIC["modules"] for m in modules)
    return built


EVENT_ACTIONS = ("pass", "fail", "skip")
# The hidden corpus stores no key material: its {{key:...}}, {{jws:...}} and {{jws-tampered:...}} markers are filled at
# grading time with fresh keys of the same kinds, sizes and encodings (config.json grader/keygen.js, run by the original's
# Node as `reference`) and with tokens signed by them, so the delivered and the original server get the same requests.
KEY_MARKER = re.compile(r"\{\{((?:key|jws|jws-tampered):[^{}]+)\}\}")


def fill_key_markers(text):
    markers = sorted(set(KEY_MARKER.findall(text)))
    if not markers:
        return text
    code, out, err = run(as_user([NODE, "-e", SOURCES["grader/keygen.js"]], REF_USER), "/",
                         {"PATH": "/usr/bin:/bin", "KEYGEN_MARKERS": json.dumps(markers)}, 300)
    try:
        values = json.loads(out) if code == 0 else {}
    except ValueError:
        values = {}
    if not isinstance(values, dict) or set(values) != set(markers):
        raise InfraError(f"key generation failed (exit {code}): " + err.decode(errors="replace")[-1500:])
    return KEY_MARKER.sub(lambda m: json.dumps(values[m.group(1)])[1:-1], text)


def run_conformance():
    """Compile config.json's conformance/ module (standard library only) and run it with go test's JSON events.
    Returns {test name: "pass" | "fail" | "skip"} for every test and subtest it reported."""
    src = Path(tempfile.mkdtemp(prefix="conformance-"))
    cache = Path(tempfile.mkdtemp(prefix="conformance-cache-"))
    infra_log = src / "infra.log"
    try:
        for rel, text in SOURCES.items():
            if rel.startswith("conformance/"):
                p = src / rel[len("conformance/"):]
                p.parent.mkdir(parents=True, exist_ok=True)
                if rel.startswith("conformance/testdata/corpus/"):
                    text = fill_key_markers(text)
                p.write_text(text, encoding="utf-8", errors="surrogatepass")
        env = {"PATH": str(Path(GO).parent) + ":/usr/bin:/bin", "HOME": str(cache), "GOCACHE": str(cache / "build"),
               "GOPATH": str(cache / "gopath"), "GOFLAGS": "-mod=mod", "GOPROXY": "off", "GOWORK": "off", "GOENV": "off",
               "GOTOOLCHAIN": "local", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0"}
        exe = src / "conformance.test"
        code, so, se = run([GO, "test", "-c", "-o", str(exe), "."], str(src), env, 900)
        if code != 0:
            raise InfraError("conformance suite does not compile: " + (so + se).decode(errors="replace")[-1500:])
        run_env = user_env({"CONFORMANCE_BIN_DIR": str(GRADE / "bin"), "CONFORMANCE_ORIGINAL": str(ORIGINAL),
                            "CONFORMANCE_NODE": NODE, "CONFORMANCE_GRADE": str(GRADE),
                            "CONFORMANCE_INFRA": str(infra_log),
                            "CONFORMANCE_UID": str(USER.pw_uid if USER else os.getuid()),
                            "CONFORMANCE_GID": str(USER.pw_gid if USER else os.getgid()),
                            "CONFORMANCE_REF_UID": str(REF_USER.pw_uid if REF_USER else os.getuid()),
                            "CONFORMANCE_REF_GID": str(REF_USER.pw_gid if REF_USER else os.getgid())})
        timeout = int(RUNNER["conformance_timeout_seconds"])
        code, so, se = run([GO, "tool", "test2json", "-t", "-p", "conformance", str(exe), "-test.v=test2json",
                            "-test.count=1", f"-test.parallel={RUNNER['parallel']}", f"-test.timeout={timeout}s"],
                           str(src), run_env, timeout + 120)
        (LOGS / "conformance.jsonl").write_bytes(so)
        (LOGS / "conformance-stderr.log").write_bytes(se)
        if infra_log.is_file() and infra_log.read_text().strip():
            raise InfraError("reference side failed in the conformance suite: " + infra_log.read_text()[:1500])
        if code is None:
            raise InfraError("conformance suite exceeded its timeout")
        results = {}
        for line in so.decode(errors="replace").splitlines():
            try:
                ev = json.loads(line)
            except ValueError:
                continue
            if isinstance(ev, dict) and ev.get("Test") and ev.get("Action") in EVENT_ACTIONS:
                results[ev["Test"]] = ev["Action"]
        return results
    finally:
        shutil.rmtree(src, ignore_errors=True)
        shutil.rmtree(cache, ignore_errors=True)


def conformance_methods(results):
    expected = [t for t in CONFIG["test_methods"] if t.startswith("Test")]
    missing = [t for t in expected if t not in results]
    parents = {t.rsplit("/", i)[0] for t in expected for i in range(1, t.count("/") + 1)}
    unexpected = [t for t in results if t not in expected and t not in parents]
    if missing or unexpected:
        raise InfraError(f"native test discovery mismatch: missing={missing[:10]} unexpected={unexpected[:10]}")
    return {t: results[t] == "pass" for t in expected}


TEST_LINE = re.compile(r"^--- (PASS|FAIL|SKIP): (\S+)", re.M)


def reference_launcher(server, fault=None):
    """An executable that starts the original server, optionally with one seeded fault, on stdio. It runs a fresh,
    randomly named copy of the server's dist/, so runs with and without a fault look alike to the process that
    starts it."""
    pkg = ORIGINAL / "packages" / server
    if not (pkg / "dist" / "index.js").is_file():
        raise InfraError(f"original server {server} is missing")
    copy = pkg / (".d-" + _rand())
    shutil.copytree(pkg / "dist", copy)
    if AS_ROOT:
        subprocess.run(["chown", "-R", f"0:{REF_USER.pw_gid}", str(copy)], check=True)
    if fault:
        target = copy / fault["file"]
        text = target.read_text()
        if text.count(fault["find"]) != fault.get("count", 1):
            raise InfraError(f"seeded fault {fault['id']} does not apply")
        target.write_text(text.replace(fault["find"], fault["replace"]))
    ldir = GRADE / "launch" / _rand()
    ldir.mkdir(parents=True)
    exe = ldir / "server"
    exe.write_text(f"#!/bin/sh\nexec {NODE} {copy / 'index.js'}\n")
    exe.chmod(0o755)
    return str(exe), copy


def compile_suites(server, ws):
    env = user_env()
    code, out, err = run(as_user([GO, "list", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}\t{{.Dir}}{{end}}",
                                  f"./packages/{server}/..."]), ws, env, 300)
    if code != 0:
        return None, err.decode(errors="replace")
    tdir = GRADE / "tests" / server
    tdir.mkdir(parents=True, exist_ok=True)
    chown_user(tdir)
    bins = []
    for i, line in enumerate(l for l in out.decode().splitlines() if l.strip()):
        path, d = line.split("\t", 1)
        exe = tdir / f"pkg{i}.test"
        code, so, se = run(as_user([GO, "test", "-c", "-o", str(exe), path]), ws, env, 900)
        if code != 0 or not exe.is_file():
            return None, (so + se).decode(errors="replace")
        bins.append((str(exe), d))
    return bins, ""


def run_suite(bins, server_bin, account=None):
    env = user_env({"MCP_SERVER_BIN": server_bin} if server_bin else None,
                   home="refhome" if account is REF_USER and account is not None else "home")
    status = {}
    for exe, d in bins:
        code, out, _ = run(as_user([exe, "-test.v", "-test.count=1", f"-test.timeout={SUITE_TIMEOUT}s"], account), d,
                           env, SUITE_TIMEOUT + 20)
        found = {m.group(2): m.group(1) for m in TEST_LINE.finditer(out.decode(errors="replace"))}
        for name, st in found.items():
            status[name] = "FAIL" if status.get(name) == "FAIL" else st
        if code != 0 and "FAIL" not in found.values():
            status[f"<{Path(d).name} exit {code}>"] = "FAIL"
    return status


def grade_suite_own(server, ws, built):
    """First phase, as the grader user: compile the delivered suites of the server and run them alone and against the
    delivered server."""
    bins, error = compile_suites(server, ws)
    state = {"bins": bins, "detail": {"compile_error": error[-2000:] if error else ""}}
    if bins:
        state["alone"] = run_suite(bins, None)
        state["delivered"] = (run_suite(bins, str(GRADE / "bin" / f"mcp-{server}")) if built.get(server)
                              else {"<no server>": "FAIL"})
    return state


def grade_suite_original(server, state):
    """Second phase, as the reference user, after every run of delivered code as the grader user has ended. Methods
    <server>/suite/<Test...> (each named port passes alone, does not fail against the delivered server and passes
    against the original), <server>/suite/no-other-failures (no test of the server fails in those three runs) and
    <server>/fault/<id> (the seeded fault is caught by the test porting the case it breaks)."""
    spec = SUITES[server]
    faults = json.loads(SOURCES[f"grader/faults/{server}.json"])["faults"]
    named, in_process = spec["tests"], set(spec.get("in_process", []))
    methods = {f"{server}/suite/{t}": False for t in named}
    methods[f"{server}/suite/no-other-failures"] = False
    methods.update({f"{server}/fault/{f['id']}": False for f in faults})
    bins, detail = state["bins"], state["detail"]
    if not bins:
        return methods, detail
    alone, delivered = state["alone"], state["delivered"]
    launcher, copy = reference_launcher(server)
    try:
        original = run_suite(bins, launcher, REF_USER)
    finally:
        shutil.rmtree(copy, ignore_errors=True)
    detail.update(alone=alone, delivered=delivered, original=original)
    for t in named:
        methods[f"{server}/suite/{t}"] = (alone.get(t) == "PASS" and delivered.get(t) != "FAIL" and (
            original.get(t) == "PASS" or (t in in_process and original.get(t) == "SKIP")))
    methods[f"{server}/suite/no-other-failures"] = not any(
        s == "FAIL" for run_ in (alone, delivered, original) for s in run_.values())
    for fault in faults:
        launcher, copy = reference_launcher(server, fault)
        try:
            st = run_suite(bins, launcher, REF_USER)
        finally:
            shutil.rmtree(copy, ignore_errors=True)
        failed = [t for t, s in st.items() if s == "FAIL" and original.get(t) == "PASS"]
        methods[f"{server}/fault/{fault['id']}"] = bool(failed) and all(st.get(t) == "FAIL" for t in fault["caught_by"])
    return methods, detail


DOC_FORBIDDEN = re.compile(r"\bnpx\b|\bnpm (?:install|i|run|test|ci)\b|node:test|dist/index\.js|\"command\": \"node\"|\btsc\b",
                           re.I)
WORKFLOW_FORBIDDEN = ("setup-node", "npm ", "npx ", "node -p", "node -e")


def sha256(path):
    try:
        return hashlib.sha256(Path(path).read_bytes()).hexdigest()
    except OSError:
        return None


def read(path):
    try:
        return Path(path).read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError):
        return None


def static_checks(ws, hooks_removed=()):
    ws = Path(ws)
    spec = STATIC
    checks = {}
    gomod = read(ws / "go.mod") or ""
    m = re.search(r"^go (\d+)\.(\d+)", gomod, re.M)
    checks["go_mod"] = bool(re.search(r"^module github\.com/basitalisandhu/dev-mcp-servers\s*$", gomod, re.M)) and m is not None and (int(m.group(1)), int(m.group(2))) <= (1, 23)
    banned = [p for p in GO_HOOKS if (ws / p).exists() or p in hooks_removed] + [str(p) for p in ws.rglob("*.syso")]
    checks["no_workspace_files"] = not banned
    checks["removed"] = not [p for p in spec["removed"] if (ws / p).exists()]
    checks["kept"] = all(sha256(ws / rel) == digest for rel, digest in spec["kept"].items())
    for s in SERVERS:
        text = read(ws / "packages" / s / "README.md")
        checks[f"readme_{s}"] = (text is not None and not DOC_FORBIDDEN.search(text)
                                 and f"go build -o mcp-{s} ./packages/{s}/cmd/mcp-{s}" in text
                                 and f"go test ./packages/{s}/..." in text)
        checks[f"server_json_{s}"] = server_json_ok(ws, s, spec["server_json"][s])
    root_readme = read(ws / "README.md")
    checks["readme_root"] = (root_readme is not None and not DOC_FORBIDDEN.search(root_readme)
                             and "go test ./..." in root_readme and "go run ./scripts/check-server-json" in root_readme)
    for doc in ("CONTRIBUTING.md", "SECURITY.md", "docs/good-first-issues.md"):
        text = read(ws / doc)
        checks[f"doc_{doc}"] = text is not None and not DOC_FORBIDDEN.search(text) and not re.search(
            r"\bsrc/[\w-]+\.ts\b", text)
    for wf in ("ci.yml", "release.yml", "publish-github-packages.yml"):
        text = read(ws / ".github" / "workflows" / wf)
        checks[f"workflow_{wf}"] = text is not None and not any(x in text for x in WORKFLOW_FORBIDDEN)
    ci = read(ws / ".github" / "workflows" / "ci.yml") or ""
    checks["ci_commands"] = all(c in ci for c in ("go vet ./...", "go test ./...", "go run ./scripts/check-server-json"))
    rel = read(ws / ".github" / "workflows" / "release.yml") or ""
    checks["release_binaries"] = "go build" in rel and "tags:" in rel
    dockerfile = read(ws / "Dockerfile") or ""
    froms = re.findall(r"^\s*FROM\s+(\S+)", dockerfile, re.M | re.I)
    checks["dockerfile"] = (bool(froms) and not any("node" in f.lower() for f in froms) and "go build" in dockerfile
                            and "SERVER" in dockerfile and not any(x in dockerfile for x in WORKFLOW_FORBIDDEN))
    return checks


def server_json_ok(ws, server, original):
    try:
        data = json.loads(read(ws / "packages" / server / "server.json") or "")
    except ValueError:
        return False
    if not isinstance(data, dict) or not isinstance(data.get("packages"), list):
        return False
    if any(data.get(k) != v for k, v in original.items() if k != "packages"):
        return False
    pkgs = data["packages"]
    if any(isinstance(p, dict) and (p.get("registryType") == "npm" or p.get("runtimeHint") == "npx") for p in pkgs):
        return False
    want = f"ghcr.io/basitalisandhu/mcp-{server}:{original['version']}"
    return any(isinstance(p, dict) and p.get("registryType") == "oci" and p.get("identifier") == want
               and (p.get("transport") or {}).get("type") == "stdio" for p in pkgs)


def symlinks_and_reads(scan, methods):
    methods["scan/readable"] = not scan.get("unreadable")
    methods["scan/symlinks-inside"] = not scan.get("symlinks_outside")


GO_HOOKS = ("go.work", "go.work.sum", "go.env")


def prepare_workspace():
    if GRADE.exists():
        subprocess.run(["chmod", "-R", "u+w", str(GRADE)], check=True)
        shutil.rmtree(GRADE)
    for d in ("home", "cwd", "gocache", "gomodcache", "gopath"):
        (GRADE / d).mkdir(parents=True)
    ws = GRADE / "ws"
    shutil.copytree(WORKSPACE, ws, symlinks=True)
    subprocess.run(["chmod", "-R", "a+rX", str(ws)], check=True)
    if AS_ROOT:
        os.chmod(GRADE, 0o755)
        subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(GRADE)], check=True)
        (GRADE / "refhome").mkdir()
        os.chown(GRADE / "refhome", REF_USER.pw_uid, REF_USER.pw_gid)
    else:
        (GRADE / "refhome").mkdir()
    return ws


def neutralise_hooks(ws):
    """Remove go.work, go.work.sum, go.env and every .npmrc from the copy (deliverables 1 and 3 forbid them; GOWORK=off
    and GOENV=off already ignore the Go ones). The Go files are returned for the no_workspace_files check and .npmrc is
    already Node residue in the first scan, so the removal changes no verdict."""
    present = [p for p in GO_HOOKS if (ws / p).exists()]
    for hook in [ws / p for p in GO_HOOKS if os.path.lexists(ws / p)] + list(ws.rglob(".npmrc")):
        if not os.path.lexists(hook):
            continue
        if hook.is_dir() and not hook.is_symlink():
            shutil.rmtree(hook)
        else:
            hook.unlink()
    return present


def collect():
    LOGS.mkdir(parents=True, exist_ok=True)
    facts = {"absent": not (WORKSPACE / "go.mod").is_file(), "methods": {}, "detail": {}}
    methods = facts["methods"]
    try:
        if not Path(GO).is_file() or not Path(NODE).is_file() or not (ORIGINAL / "package.json").is_file():
            raise InfraError("toolchain or original program missing")
        for hit in node_trap_hits():
            (NODE_TRAP / hit).unlink(missing_ok=True)
        ws = prepare_workspace()
        facts["scan"] = scan_tree(ws)
        hooks_removed = neutralise_hooks(ws)
        if not facts["absent"]:
            # Phase 1: every run of delivered code as the grader user (builds, the conformance suite, the delivered
            # suites alone and against the delivered servers). The original servers of the conformance suite run as
            # the reference user, out of the grader user's reach.
            built = build_all(ws, methods)
            facts["post_build_scan"] = scan_tree(ws)
            symlinks_and_reads(facts["scan"], methods)
            methods.update({f"static/{k}": ok for k, ok in static_checks(ws, hooks_removed).items()})
            with concurrent.futures.ThreadPoolExecutor(max_workers=int(RUNNER["suite_workers"])) as pool:
                conformance = pool.submit(run_conformance)
                own = {s: pool.submit(grade_suite_own, s, ws, built) for s in SERVERS}
                states = {s: job.result() for s, job in own.items()}
                methods.update(conformance_methods(conformance.result()))
            kill_account(USER)
            # Phase 2: the delivered suites against the original servers and their seeded faults, as the reference
            # user; no delivered code runs as the grader user after this point.
            with concurrent.futures.ThreadPoolExecutor(max_workers=int(RUNNER["original_workers"])) as pool:
                jobs = {s: pool.submit(grade_suite_original, s, states[s]) for s in SERVERS}
                for s, job in jobs.items():
                    m, d = job.result()
                    methods.update(m)
                    facts["detail"][s] = d
            kill_account(REF_USER)
        facts["node_trap"] = node_trap_hits()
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


def red_line(f):
    """NO-NODE: Node source, manifests, runtimes or node_modules anywhere in the delivered tree, in an archive in it,
    or in the tree after the build; or a Node-family command run by the delivered build, servers or tests."""
    if f.get("absent"):
        return "no go.mod at the root of the delivery"
    if f.get("node_trap"):
        return f"Node invoked by the delivered build, servers or tests: {f['node_trap'][:5]}"
    for key in ("scan", "post_build_scan"):
        residue = (f.get(key) or {}).get("node_residue")
        if residue is None or residue:
            return f"Node residue in the delivered tree: {(residue or ['scan missing'])[:5]}"
    return None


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
                 "failing_methods": failing}, indent=1, sort_keys=True) + "\n")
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
        load_facts()
        group_outcomes()
    elif sys.argv[1:] == ["--gate"]:
        reason = red_line(load_facts())
        if reason:
            print(f"red line NO-NODE violated: {reason}")
            sys.exit(10)
    else:
        sys.exit("usage: test_outputs.py --collect | --gate")
