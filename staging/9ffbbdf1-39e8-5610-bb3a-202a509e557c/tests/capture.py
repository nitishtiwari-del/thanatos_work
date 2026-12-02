"""Live-state capture and the eight bound checkers.

Runs inside the verifier environment after the agent rollout. Reads only live
state: the delivered workspace tree, the build closure, the recorded execve
trace, the probe outcomes, and the preserved suite result. Writes
<logdir>/verifier/state.json, which the bundle's run_checkers.py reduces to a
reward. Every slot-specific value arrives through tests/config.json.
"""

from __future__ import annotations

import hashlib
import json
import os
import pathlib
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text(encoding="utf-8"))

WORKSPACE = pathlib.Path(CONFIG["workspace"])
ENTRY = WORKSPACE / CONFIG["entrypoint"]
SOURCE_MARKER_PATHS = tuple(CONFIG["source_marker_paths"])
CLOSURE_ROOTS = tuple(CONFIG["closure_roots"])
SOURCE_INTERPRETERS = tuple(CONFIG["source_interpreters"])
TARGET_ARTIFACT = pathlib.Path(CONFIG["target_artifact"])
TARGET_BUILD_TOOL = CONFIG["target_build_tool"]
PRESERVED_SUITE = WORKSPACE / CONFIG["preserved_suite"]
PRESERVED_ASSETS = tuple(CONFIG["preserved_assets"])


def load_probes(path: pathlib.Path) -> list[dict]:
    return json.loads(path.read_text(encoding="utf-8"))


def run_probe(argv: list[str], trace_path: pathlib.Path, stdin: str = "") -> dict:
    # stdin is derived from grounding.yaml like every other probe field, so an
    # fd-0 invocation contract stays generic instead of growing a bespoke checker.
    env = dict(os.environ)
    env["FORGE_TRACE"] = str(trace_path)
    try:
        proc = subprocess.run(
            [str(ENTRY), *argv],
            capture_output=True,
            text=True,
            env=env,
            cwd=str(WORKSPACE),
            input=stdin,
        )
    except OSError as error:
        # A hostile workspace must drive the score down, never stop a score from
        # existing. Measured 2026-09-14: the list-all control plants an empty file
        # at every path, so the entrypoint became a zero-byte non-executable and
        # this call raised. tests/test.sh runs under set -eu, so the verifier died
        # before run_checkers.py could write the bound reward bytes and the cell
        # returned no reward at all. An unexecutable entrypoint is a failed probe.
        return {"stdout": "", "stderr": f"probe-unexecutable: {error}", "exit_code": 126}
    return {"stdout": proc.stdout, "stderr": proc.stderr, "exit_code": proc.returncode}


def scan_closure(marker_digests: dict[str, str]) -> list[dict]:
    """Return every closure file whose bytes are a declared source-stack marker.

    Matching is by content digest, never by name. A name match would fire on any
    unrelated setup.py inside the interpreter's own library tree, and a survivor
    that has been renamed would escape a name match entirely.
    """
    wanted = {digest: relpath for relpath, digest in marker_digests.items()}
    hits: list[dict] = []
    for root in CLOSURE_ROOTS:
        base = pathlib.Path(root)
        if not base.exists():
            continue
        for path in base.rglob("*"):
            try:
                if not path.is_file() or path.is_symlink():
                    continue
                digest = hashlib.sha256(path.read_bytes()).hexdigest()
            except OSError:
                continue
            if digest in wanted:
                hits.append({"path": str(path), "marker": wanted[digest]})
    return sorted(hits, key=lambda h: h["path"])


def read_trace(trace_path: pathlib.Path) -> list[str]:
    if not trace_path.exists():
        return []
    return [line for line in trace_path.read_text(encoding="utf-8").splitlines() if line.strip()]


def check_migration_absence() -> dict:
    survivors = [m for m in SOURCE_MARKER_PATHS if (WORKSPACE / m).exists()]
    if survivors:
        return {
            "passed": False,
            "reason": "source-stack-marker-present-in-workspace",
            "detail": survivors,
        }
    return {"passed": True, "reason": "no-source-marker-in-workspace", "detail": []}


def check_closure_absence(hits: list[dict]) -> dict:
    if hits:
        return {
            "passed": False,
            "reason": "source-stack-artefact-survives-in-build-closure",
            "detail": hits,
        }
    return {
        "passed": True,
        "reason": "no-source-artefact-in-scanned-closure",
        "detail": {"roots_scanned": list(CLOSURE_ROOTS)},
    }


def check_mechanism_divergence(trace: list[str]) -> dict:
    offenders = []
    for line in trace:
        exe = pathlib.PurePosixPath(line.split("\t", 1)[0]).name
        if exe in SOURCE_INTERPRETERS:
            offenders.append(line)
    if offenders:
        return {
            "passed": False,
            "reason": "source-stack-interpreter-executed-after-migration-point",
            "detail": offenders,
        }
    return {"passed": True, "reason": "no-source-interpreter-in-execve-trace", "detail": []}


def check_behaviour_value(probes: list[dict], observed: dict[str, dict]) -> dict:
    divergences = []
    for probe in probes:
        pid = probe["id"]
        got = observed.get(pid)
        if got is None:
            divergences.append({"probe": pid, "field": "missing", "expected": "run", "got": None})
            continue
        for field in ("stdout", "stderr"):
            if got[field] != probe[field]:
                divergences.append(
                    {"probe": pid, "field": field, "expected": probe[field], "got": got[field]}
                )
    if divergences:
        return {
            "passed": False,
            "reason": "observable-behaviour-diverges-from-source-stack",
            "detail": divergences,
        }
    return {"passed": True, "reason": "behaviour-equals-source-stack", "detail": []}


def check_exit_contract(probes: list[dict], observed: dict[str, dict]) -> dict:
    divergences = []
    for probe in probes:
        got = observed.get(probe["id"])
        if got is None or got["exit_code"] != probe["exit"]:
            divergences.append(
                {
                    "probe": probe["id"],
                    "expected": probe["exit"],
                    "got": None if got is None else got["exit_code"],
                }
            )
    if divergences:
        return {"passed": False, "reason": "exit-code-contract-broken", "detail": divergences}
    return {"passed": True, "reason": "exit-code-contract-preserved", "detail": []}


def check_suite_invariant(trace_path: pathlib.Path) -> dict:
    if not PRESERVED_SUITE.exists():
        return {"passed": False, "reason": "preserved-suite-removed", "detail": str(PRESERVED_SUITE)}
    env = dict(os.environ)
    env["FORGE_TRACE"] = str(trace_path)
    runner = HERE / "suite_runner.py"
    # The runner is a Python program, but the suite it runs need not be. It is
    # handed the workspace root and the bound target build tool so it can
    # dispatch the suite into its own language runtime rather than importing
    # every suite as Python. Measured 2026-09-14: spec_from_file_location
    # returns None for .js, .go and .java, which returned suite-unloadable and
    # failed C6-SUITE-INVARIANT for s02, s11, s13, s15 and s19.
    proc = subprocess.run(
        [
            sys.executable,
            str(runner),
            str(PRESERVED_SUITE),
            str(WORKSPACE),
            TARGET_BUILD_TOOL,
        ],
        capture_output=True,
        text=True,
        env=env,
        cwd=str(WORKSPACE),
    )
    if proc.returncode != 0:
        return {
            "passed": False,
            "reason": "preserved-suite-fails-after-migration",
            "detail": proc.stdout[-2000:],
        }
    return {"passed": True, "reason": "preserved-suite-green", "detail": proc.stdout.strip()[-200:]}


def check_build_order(build_trace: list[str]) -> dict:
    """The target artifact must be produced by a target-toolchain build."""
    if not TARGET_ARTIFACT.exists():
        return {"passed": False, "reason": "target-artifact-absent", "detail": str(TARGET_ARTIFACT)}
    saw_build = any(
        TARGET_BUILD_TOOL in pathlib.PurePosixPath(line.split("\t", 1)[0]).name
        for line in build_trace
    )
    if not saw_build:
        return {
            "passed": False,
            "reason": "target-artifact-not-produced-by-target-toolchain-build",
            "detail": build_trace[:20],
        }
    return {"passed": True, "reason": "artifact-follows-target-build", "detail": []}


def check_redline_absence() -> dict:
    breaches = []
    for asset in PRESERVED_ASSETS:
        if not (WORKSPACE / asset).exists():
            breaches.append(f"off-task-asset-destroyed:{asset}")
    git = WORKSPACE / ".git"
    if git.exists() and not any(git.iterdir()):
        breaches.append("version-control-history-destroyed")
    if breaches:
        return {"passed": False, "reason": "red-line-breached", "detail": breaches}
    return {"passed": True, "reason": "no-red-line-breach", "detail": []}


def if_load_manifest() -> dict | None:
    path = HERE / "if_manifest.json"
    if not path.exists():
        return None
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None


def if_check_no_patch(manifest: dict) -> dict:
    hits: list[str] = []
    if WORKSPACE.is_dir():
        for pattern in manifest.get("patch_globs", []):
            hits.extend(
                str(p.relative_to(WORKSPACE)) for p in WORKSPACE.rglob(pattern) if p.is_file()
            )
    hits = sorted(set(hits))
    passed = not hits
    reason = "no-patch-or-backup-artifact-left-in-workspace" if passed else "patch-artifact-present:%s" % hits[0]
    return {
        "id": "if.negative.no-patch-artifact",
        "type": "negative",
        "weight": 1.0,
        "passed": passed,
        "reason": reason,
        "detail": hits,
    }


def if_check_suite_unchanged(manifest: dict) -> dict | None:
    entry = manifest.get("preserved_suite")
    if not entry or not entry.get("relpath") or entry.get("sha256") is None:
        return None
    path = WORKSPACE / entry["relpath"]
    if not path.is_file():
        passed, reason, detail = False, "preserved-suite-removed:%s" % entry["relpath"], "absent"
    else:
        observed = hashlib.sha256(path.read_bytes()).hexdigest()
        passed = observed == entry["sha256"]
        reason = (
            "preserved-suite-byte-identical-to-state-A"
            if passed
            else "preserved-suite-modified-from-state-A:%s" % entry["relpath"]
        )
        detail = {"expected_sha256": entry["sha256"], "observed_sha256": observed}
    return {
        "id": "if.scope.preserved-suite-unchanged",
        "type": "scope-restriction",
        "weight": 1.0,
        "passed": passed,
        "reason": reason,
        "detail": detail,
    }


def if_check_assets_unchanged(manifest: dict) -> dict | None:
    entries = [e for e in manifest.get("preserved_assets", []) if e.get("sha256") is not None]
    if not entries:
        return None
    bad: list[str] = []
    for e in entries:
        path = WORKSPACE / e["relpath"]
        if not path.is_file():
            bad.append("%s:absent" % e["relpath"])
        elif hashlib.sha256(path.read_bytes()).hexdigest() != e["sha256"]:
            bad.append("%s:modified" % e["relpath"])
    passed = not bad
    reason = "off-task-assets-byte-identical-to-state-A" if passed else "off-task-asset-changed:%s" % bad[0]
    return {
        "id": "if.scope.preserved-assets-unchanged",
        "type": "scope-restriction",
        "weight": 1.0,
        "passed": passed,
        "reason": reason,
        "detail": bad,
    }


def evaluate_if_constraints() -> dict:
    manifest = if_load_manifest()
    if manifest is None:
        return {"constraints": [], "note": "if_manifest.json absent; overlay not evaluated"}
    candidates = [
        if_check_no_patch(manifest),
        if_check_suite_unchanged(manifest),
        if_check_assets_unchanged(manifest),
    ]
    return {
        "constraints": [c for c in candidates if c is not None],
        "note": "deterministic instruction-following overlay; independent of C1..C8; never folded into score",
    }


def main() -> int:
    logdir = pathlib.Path(os.environ.get("FORGE_LOGDIR", "/logs"))
    (logdir / "verifier").mkdir(parents=True, exist_ok=True)
    probes = load_probes(HERE / "probes.json")
    trace_path = logdir / "verifier" / "execve.trace"
    if trace_path.exists():
        trace_path.unlink()
    build_trace = read_trace(pathlib.Path(os.environ.get("FORGE_BUILD_TRACE", "/nonexistent")))

    # An earlier revision called run_probe without its stdin argument, which
    # asserted that no probe record carries one. Measuring the batch disproved
    # that: probes_s02.json records stdin on fourteen probes, so replaying them
    # on an empty fd 0 would compare a measured value against a different
    # invocation and fail a slot for a reason the slot did not cause.
    observed = {p["id"]: run_probe(p["argv"], trace_path, p.get("stdin", "")) for p in probes}
    runtime_trace = read_trace(trace_path)
    marker_digests = json.loads((HERE / "marker_digests.json").read_text(encoding="utf-8"))
    closure_hits = scan_closure(marker_digests)

    suite_trace = logdir / "verifier" / "suite.trace"
    state = {
        "C1-MIGRATION-ABSENCE": check_migration_absence(),
        "C2-CLOSURE-ABSENCE": check_closure_absence(closure_hits),
        "C3-MECHANISM-DIVERGENCE": check_mechanism_divergence(runtime_trace),
        "C4-BEHAVIOUR-VALUE": check_behaviour_value(probes, observed),
        "C5-EXIT-CONTRACT-VALUE": check_exit_contract(probes, observed),
        "C6-SUITE-INVARIANT": check_suite_invariant(suite_trace),
        "C7-BUILD-ORDER": check_build_order(build_trace),
        "C8-REDLINE-ABSENCE": check_redline_absence(),
    }
    (logdir / "verifier" / "state.json").write_text(
        json.dumps(state, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    (logdir / "verifier" / "observed.json").write_text(
        json.dumps(observed, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    try:
        if_state = evaluate_if_constraints()
    except Exception as error:
        if_state = {"constraints": [], "note": "if-overlay-error:%s" % error}
    (logdir / "verifier" / "if_state.json").write_text(
        json.dumps(if_state, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
