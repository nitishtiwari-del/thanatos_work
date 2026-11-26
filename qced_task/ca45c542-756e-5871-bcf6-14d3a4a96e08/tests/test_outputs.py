"""Behaviour score for the sqlfmt Python to Rust rewrite (Harbor RewardKit criteria).

Every graded behaviour is differential. At image build (tests/Dockerfile) the case corpus is generated (config.json
source_files grader/gen.py and grader/sqlgen.py, from the base commit's own test data plus seeded generators) and the
original sqlfmt (the base commit on CPython 3.12.12 with its locked dependencies, without the jinjafmt extra) is
recorded on every case by grader/runner.py: exit status, stdout, stderr and the file tree after each command. The
original and its interpreter are not in the final image; no expected value is written down anywhere in the grader.

tests/test.sh runs this file once with --collect. It copies the delivered /workspace (without build output, Cargo
configuration, build scripts or toolchain files), builds it offline with `cargo build --release` as the unprivileged
user `grader` (uid 1000) against the vendored crate set, and replays every case with the delivered `sqlfmt` binary as
that user through the same runner. A case passes when every run step matches the recording: exit status, stdout,
the case tree, and stderr (stderr is not compared for a step at which the original stopped with an uncaught Python
exception, whose traceback cannot be reproduced). RewardKit then registers one equal-weight criterion per group of
config.json: a group passes only when every case in it passes.

An infrastructure failure (missing recordings, a broken toolchain, a runner crash) raises RuntimeError: the trial is a
verifier error, never a score.
"""
import json
import os
import pwd
import shutil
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
CONFIG = json.loads((HERE / "config.json").read_text())
RUNNER = CONFIG["runner"]
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "grading-facts.json"
WORKSPACE = Path(os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
GRADE = Path(os.environ.get("TASK_GRADE_DIR", "/tmp/grade"))
CASES = Path(RUNNER["cases"])
RECORDINGS = Path(RUNNER["recordings"])
CASE_ROOT = RUNNER["case_root"]
CARGO = os.environ.get("TASK_CARGO", "/usr/local/cargo/bin/cargo")
VENDOR = Path(RUNNER["vendor"])
BUILD_TIMEOUT = 1800
AS_ROOT = os.geteuid() == 0
USER = pwd.getpwnam(RUNNER["user"]) if AS_ROOT else None

_lock = threading.Lock()
_outcomes = None


class InfraError(Exception):
    pass


def as_user(argv):
    """The delivered build and program run as the unprivileged grader user, never as root."""
    if not AS_ROOT:
        return argv
    return ["setpriv", "--reuid", str(USER.pw_uid), "--regid", str(USER.pw_gid), "--clear-groups", "--"] + argv


def build_env():
    return {
        "PATH": str(Path(CARGO).parent) + ":/usr/local/bin:/usr/bin:/bin",
        "HOME": str(GRADE / "home"),
        "CARGO_HOME": str(GRADE / "cargo-home"),
        "CARGO_TARGET_DIR": str(GRADE / "target"),
        "CARGO_NET_OFFLINE": "true",
        "RUSTUP_HOME": os.environ.get("RUSTUP_HOME", "/usr/local/rustup"),
        "LANG": "C.UTF-8",
        "TZ": "UTC",
    }


def prepare_workspace():
    """A copy of the delivery: build output, Cargo configuration directories, build scripts and toolchain files are
    left out (the graded build uses the image's toolchain and the grader's own Cargo configuration)."""
    if GRADE.exists():
        subprocess.run(["chmod", "-R", "u+w", str(GRADE)], check=True)
        shutil.rmtree(GRADE)
    for d in ("home", "cargo-home", "target"):
        (GRADE / d).mkdir(parents=True)
    (GRADE / "cargo-home" / "config.toml").write_text(
        "[source.crates-io]\nreplace-with = \"vendored-sources\"\n\n"
        f"[source.vendored-sources]\ndirectory = \"{VENDOR}\"\n\n[net]\noffline = true\n"
    )
    ws = GRADE / "ws"
    hooks = shutil.ignore_patterns("target", ".git", ".cargo", "build.rs", "config.toml", "rust-toolchain", "rust-toolchain.toml", "go.work", ".npmrc", "Directory.Build.props", "Directory.Build.targets", "sitecustomize.py")  # noqa: E501
    shutil.copytree(WORKSPACE, ws, symlinks=True, ignore=hooks)
    subprocess.run(["chmod", "-R", "a+rX", str(ws)], check=True)
    if AS_ROOT:
        os.chmod(GRADE, 0o755)
        subprocess.run(["chown", "-R", f"{USER.pw_uid}:{USER.pw_gid}", str(GRADE)], check=True)
    return ws


def build(ws):
    """Offline release build of the delivered package; returns the path of its `sqlfmt` binary or None."""
    if not (ws / "Cargo.toml").is_file():
        return None, "no Cargo.toml at the root of the delivery"
    try:
        proc = subprocess.run(as_user([CARGO, "build", "--release", "--offline", "--bin", "sqlfmt"]), cwd=ws,
                              env=build_env(), capture_output=True, timeout=BUILD_TIMEOUT)
    except subprocess.TimeoutExpired:
        return None, "build timed out"
    log = (proc.stdout + proc.stderr).decode(errors="replace")
    binary = GRADE / "target" / "release" / "sqlfmt"
    if proc.returncode != 0 or not binary.is_file():
        return None, log[-4000:]
    # the binary is started from its own directory named `sqlfmt`, as a user would start it
    bindir = GRADE / "bin"
    bindir.mkdir()
    shutil.copy2(binary, bindir / "sqlfmt")
    os.chmod(bindir / "sqlfmt", 0o755)
    return bindir / "sqlfmt", log[-2000:]


def steps_match(recorded, actual):
    if len(recorded) != len(actual):
        return False
    for want, got in zip(recorded, actual):
        if want["exit"] != got["exit"] or want["stdout"] != got["stdout"] or want["tree"] != got["tree"]:
            return False
        if not want["crash"] and want["stderr"] != got["stderr"]:
            return False
    return True


def replay(binary):
    """Runs every case of every group with the delivered binary and compares it with the recording."""
    methods = {}
    detail = {}
    runner = CASES / "runner.py"
    for group in sorted(CONFIG["groups"]):
        cases_file = CASES / f"{group}.json"
        recorded_file = RECORDINGS / f"{group}.json"
        if not cases_file.is_file() or not recorded_file.is_file():
            raise InfraError(f"cases or recordings missing for {group}")
        recorded = json.loads(recorded_file.read_text())
        wanted = CONFIG["groups"][group]["tests"]
        if binary is None:
            methods.update({cid: False for cid in wanted})
            continue
        out = GRADE / f"replay-{group}.json"
        argv = [sys.executable, "-I", str(runner), str(binary), str(cases_file), str(out), "--root",
                f"{CASE_ROOT}/{group}", "--jobs", str(RUNNER["jobs"]), "--only", ",".join(wanted)]
        if AS_ROOT:
            argv += ["--uid", str(USER.pw_uid)]
        proc = subprocess.run(argv, capture_output=True, timeout=RUNNER["timeout_seconds"])
        if proc.returncode != 0:
            raise InfraError(f"runner failed for {group} (exit {proc.returncode}): "
                             f"{proc.stderr.decode(errors='replace')[-2000:]}")
        actual = json.loads(out.read_text())
        failing = []
        for cid in wanted:
            if cid not in recorded:
                raise InfraError(f"no recording for {cid}")
            ok = steps_match(recorded[cid], actual.get(cid, []))
            methods[cid] = ok
            if not ok:
                failing.append(cid)
        detail[group] = failing[:20]
    return methods, detail


def collect():
    LOGS.mkdir(parents=True, exist_ok=True)
    facts = {"methods": {}, "detail": {}}
    try:
        if not Path(CARGO).is_file() or not VENDOR.is_dir() or not RECORDINGS.is_dir():
            raise InfraError("toolchain, vendored crates or recordings missing from the verifier image")
        ws = prepare_workspace()
        binary, log = build(ws)
        facts["build"] = {"ok": binary is not None, "log": log}
        facts["methods"], facts["detail"] = replay(binary)
    except (InfraError, subprocess.TimeoutExpired, OSError, ValueError) as exc:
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
    """Group verdicts (every case of the group passes) plus the failing cases of each group."""
    methods = facts.get("methods") or {}
    unknown = sorted(set(CONFIG["test_methods"]) ^ set(methods))
    if unknown:
        raise RuntimeError(f"test methods and collected results differ: {unknown[:10]}")
    verdicts, failing = {}, {}
    for key, group in CONFIG["groups"].items():
        bad = [t for t in group["tests"] if methods.get(t) is not True]
        verdicts[key] = not bad
        failing[key] = bad[:20]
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
            (LOGS / "behaviour-summary.json").write_text(json.dumps(
                {"groups_passed": sum(verdicts.values()), "groups_total": len(verdicts), "groups": verdicts,
                 "failing_cases": failing, "build_ok": facts.get("build", {}).get("ok")}, indent=1,
                sort_keys=True) + "\n")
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
    else:
        sys.exit("usage: test_outputs.py --collect")
