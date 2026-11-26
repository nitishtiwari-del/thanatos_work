"""Behaviour score for britecharts/britecharts, webpack 5 + Yarn 3 -> Vite + pnpm.

RewardKit imports this file and registers one equally weighted criterion per behaviour
group in config.json. All groups share a single offline install, build, pack and test run.
A group passes only when every check in it passes.

Missing migration (no source, or webpack build configuration still present) scores 0 for
every group. Infrastructure problems -- toolchain absent, package store absent, offline
install or build failure, test discovery mismatch, runner crash -- raise RuntimeError, so
the trial is reported as a verifier error rather than as a score.

Self-contained on purpose: RewardKit imports every *.py in tests/ and does not add tests/
to sys.path, so there is nothing to import from a sibling file.
"""

import json
import os
import re
import shutil
import subprocess
import tarfile
import tempfile
import threading
import time
from pathlib import Path

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
LOGS = Path(os.environ.get("REWARDKIT_LOG_DIR", "/logs/verifier"))
STORE = Path("/opt/pnpm-store")
NOBODY = 65534

LEGACY_DEPENDENCY = re.compile(CONFIG["legacy_dependency_pattern"])

_lock = threading.Lock()
_outcomes: dict | None = None


def _write_summary(summary: dict) -> None:
    LOGS.mkdir(parents=True, exist_ok=True)
    (LOGS / "native-summary.json").write_text(json.dumps(summary, indent=2) + "\n")


def _absent(reason: str) -> dict:
    _write_summary({"classification": "migration_absent", "reason": reason,
                    "groups_passed": 0, "groups_total": len(CONFIG["groups"])})
    return {key: (False, reason) for key in CONFIG["groups"]}


def _drop_privileges() -> None:
    os.setgroups([])
    os.setgid(NOBODY)
    os.setuid(NOBODY)


def _run(argv: list[str], cwd: Path, timeout: int, name: str | None = None,
         env_extra: dict | None = None, unprivileged: bool = True):
    """Run a command with a clean, offline environment.

    Delivered code runs as nobody. The store and cache are addressed explicitly, because
    pnpm 12 reads PNPM_CONFIG_* and ignores npm_config_*; without these it falls back to
    the invoking user's home and finds nothing.

    This env is an allow-list built from scratch, so anything the image sets via ENV is
    dropped here and has to be repeated. PNPM_CONFIG_TRUST_LOCKFILE is one of those:
    pnpm 12.6 verifies a lockfile against supply-chain policies on install, which reads
    the full registry metadata document for every entry, and no offline mirror can serve
    that for a lockfile the image never saw. The verdict is cached per lockfile, so the
    reference lockfile (verified at build time, with network) installs clean and the
    oracle passes, while a delivered lockfile -- which this task exists to make the agent
    create -- is re-verified from scratch and dies with ERR_PNPM_NO_OFFLINE_META, failing
    install and zeroing all three groups at once.
    """
    env = {
        "PATH": os.environ["PATH"],
        "HOME": "/tmp",
        "CI": "1",
        "PNPM_CONFIG_STORE_DIR": str(STORE),
        "PNPM_CONFIG_CACHE_DIR": "/opt/pnpm-cache",
        "PNPM_CONFIG_TRUST_LOCKFILE": "true",
        "COREPACK_ENABLE_STRICT": "0",
        "COREPACK_ENABLE_NETWORK": "0",
        "npm_config_offline": "true",
    }
    env.update(env_extra or {})
    started = time.monotonic()
    try:
        result = subprocess.run(
            argv, cwd=cwd, env=env, capture_output=True, text=True, errors="replace",
            timeout=timeout, preexec_fn=_drop_privileges if unprivileged else None)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or ""
        if isinstance(output, bytes):
            output = output.decode(errors="replace")
        if name:
            LOGS.mkdir(parents=True, exist_ok=True)
            (LOGS / name).write_text(output)
        raise RuntimeError(f"Measurement unavailable: {name or argv[0]} exceeded {timeout}s") from exc
    if name:
        LOGS.mkdir(parents=True, exist_ok=True)
        (LOGS / name).write_text(result.stdout + result.stderr)
    return result, time.monotonic() - started


def _legacy_survivors(workspace: Path) -> list[str]:
    hits: list[str] = []
    for pattern in CONFIG["legacy_patterns"]:
        for path in workspace.glob(pattern):
            if path.is_file():
                hits.append(str(path.relative_to(workspace)))
    manifests = [workspace / "package.json", *workspace.glob("packages/*/package.json")]
    for manifest in manifests:
        if not manifest.is_file():
            continue
        try:
            data = json.loads(manifest.read_text())
        except (OSError, ValueError):
            continue
        for field in ("dependencies", "devDependencies"):
            for name in (data.get(field) or {}):
                if LEGACY_DEPENDENCY.match(name):
                    hits.append(f"{manifest.relative_to(workspace)}:{field}:{name}")
    return sorted(set(hits))


def _store_fetch(packages, into: Path) -> bool:
    """Materialise packages from the offline store into ``into``/node_modules.

    The store is content-addressed and not laid out by package name, so the practical way
    to extract packages is to let pnpm do it in a scratch project. Runs as root
    because it writes into grader-owned directories, never into the delivery.

    All packages are fetched in ONE scratch project and moved across in a single step: pnpm
    links the real packages under .pnpm with relative paths, so separate per-package trees
    cannot be merged (identical symlinks collide with EEXIST) and copying entries individually
    leaves the links dangling.
    """
    if isinstance(packages, str):
        packages = [packages]
    scratch = into / ".fetch"
    shutil.rmtree(scratch, ignore_errors=True)
    scratch.mkdir(parents=True, exist_ok=True)
    (scratch / "package.json").write_text(
        json.dumps({"name": "fetch", "version": "0.0.0", "private": True}) + "\n")
    result, _ = _run(["pnpm", "add", "--offline", "--ignore-scripts", "--ignore-pnpmfile",
                      # The scratch project sits inside a consumer project that already has a
                      # package.json, so pnpm must not treat it as part of that workspace.
                      "--ignore-workspace", *packages],
                     scratch, 600, unprivileged=False)
    source = scratch / "node_modules"
    if result.returncode != 0 or not source.is_dir():
        return False
    target = into / "node_modules"
    shutil.rmtree(target, ignore_errors=True)
    shutil.move(str(source), str(target))
    shutil.rmtree(scratch, ignore_errors=True)
    return True


def _node_test_counts(output: str) -> tuple[int, int, int]:
    def number(label: str) -> int:
        # `node --test` prints its summary as "# pass 3" with the tap reporter and as
        # "\u2139 pass 3" with the spec reporter that is the default on current Node. Accept
        # either, or every count reads 0 and a passing suite is scored as a failure.
        match = re.search(rf"^(?:#|\u2139)\s*{label}\s+(\d+)$", output, re.M)
        return int(match.group(1)) if match else 0
    return number("pass"), number("fail"), number("skipped")


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which("pnpm") is None or shutil.which("node") is None:
        raise RuntimeError("Measurement unavailable: the Node toolchain is absent")
    if not STORE.is_dir():
        raise RuntimeError("Measurement unavailable: the offline pnpm store is absent")

    if not any(workspace.rglob("*.js")) and not any(workspace.rglob("*.ts")):
        return _absent("Empty submission: no JavaScript or TypeScript implementation is present")
    missing = [m for m in CONFIG["required_manifests"] if not (workspace / m).is_file()]
    legacy = _legacy_survivors(workspace)
    if missing or legacy:
        return _absent(f"Incomplete migration: missing={missing} legacy={legacy[:20]}")

    outcomes: dict[str, tuple[bool, str]] = {}
    scratch = Path(tempfile.mkdtemp(prefix="britecharts-verifier-"))
    # mkdtemp creates the scratch dir mode 0700 owned by root; the delivery's restore and build
    # run as NOBODY and must traverse into it to reach the copied tree, otherwise pnpm fails with
    # ERR_PNPM_CLI_PREFIX_IO_ERROR before installing anything.
    os.chmod(scratch, 0o755)
    try:
        tree = scratch / "tree"
        shutil.copytree(workspace, tree, symlinks=True,
                        ignore=shutil.ignore_patterns(".git", "node_modules", "dist",
                                                      ".tarballs", "coverage",
                                                      "test-results"))
        # pnpm auto-loads .pnpmfile.cjs hooks and .npmrc settings from the tree it installs
        # in, and --ignore-scripts does not stop them. A delivery that commits either could
        # rewrite manifests or redirect resolution inside the grader, so strip them from the
        # scoring copy; the install below also passes --ignore-pnpmfile.
        for hook in (*tree.rglob(".pnpmfile.cjs"), *tree.rglob("pnpmfile.cjs"),
                     *tree.rglob(".npmrc")):
            hook.unlink(missing_ok=True)
        subprocess.run(["chown", "-R", f"{NOBODY}:{NOBODY}", str(tree)], check=False)

        # The frozen harness lives outside the delivery and stays root-owned, so the
        # delivered code cannot rewrite the tests that grade it.
        harness = scratch / "harness"
        harness.mkdir()
        for name, source in CONFIG["source_files"].items():
            (harness / name).write_text(source)
        (harness / "package.json").write_text(
            json.dumps({"name": "britecharts-frozen-harness", "version": "0.0.0",
                        "private": True}) + "\n")
        tarballs = scratch / "tarballs"
        tarballs.mkdir()
        consumers = scratch / "consumers"
        consumers.mkdir()
        # `pnpm pack` and the consumer installs run as NOBODY, so the directories they write
        # into must be owned by NOBODY; otherwise pack fails with ERR_PNPM_PACK_WRITE_TARBALL
        # (Permission denied) and the tarball/export groups score 0 for a correct solution.
        for writable in (tarballs, consumers):
            os.chown(writable, NOBODY, NOBODY)
            os.chmod(writable, 0o755)

        def fail_all(reason: str) -> dict:
            for key in CONFIG["groups"]:
                outcomes.setdefault(key, (False, reason))
            _write_summary({"classification": "build_failure", "reason": reason,
                            "groups_passed": 0, "groups_total": len(CONFIG["groups"])})
            return outcomes

        install, install_seconds = _run(
            ["pnpm", "install", "--offline", "--ignore-scripts", "--ignore-pnpmfile"], tree, 2400, "restore.log")
        if install.returncode != 0:
            return fail_all(f"pnpm install --offline failed (exit {install.returncode})")

        build, build_seconds = _run(
            ["pnpm", "run", "build:packages"], tree, 2400, "build.log")
        if build.returncode != 0:
            return fail_all(f"pnpm run build:packages failed (exit {build.returncode})")

        # unit: the repository's own suites
        unit_failures = []
        for package in CONFIG["publishable_packages"]:
            result, _ = _run(["pnpm", "--filter", f"@britecharts/{package}", "run", "test"],
                             tree, CONFIG["groups"]["unit"]["timeout_seconds"],
                             f"unit-{package}.log")
            if result.returncode != 0:
                unit_failures.append(f"@britecharts/{package} exit {result.returncode}")
        outcomes["unit"] = (not unit_failures,
                            "three jest suites green" if not unit_failures
                            else "; ".join(unit_failures))

        # pack, with the grader's own invocation
        packed = []
        for package in CONFIG["publishable_packages"]:
            target = tarballs / f"{package}.tgz"
            result, _ = _run(["pnpm", "pack", "--dir", str(tree / "packages" / package),
                              "--out", str(target)], tree, 900, f"pack-{package}.log")
            if result.returncode == 0 and target.is_file():
                packed.append(package)
        if len(packed) != len(CONFIG["publishable_packages"]):
            absent = sorted(set(CONFIG["publishable_packages"]) - set(packed))
            for key in ("tarballs", "exports"):
                outcomes[key] = (False, f"pnpm pack produced no tarball for {absent}")
        else:
            harness_missing = ([] if _store_fetch(CONFIG["harness_packages"], harness)
                               else list(CONFIG["harness_packages"]))
            attw = harness / "node_modules" / ".bin" / "attw"
            subprocess.run(["chmod", "-R", "a+rX", str(harness)], check=False)

            spec = CONFIG["groups"]["tarballs"]
            if harness_missing or not attw.exists():
                raise RuntimeError("Measurement unavailable: the grader's own harness "
                                   f"packages are not in the store: {harness_missing}")
            result, _ = _run(["node", "--test", str(harness / spec["asset"])], harness,
                             spec["timeout_seconds"], "tarballs.log",
                             env_extra={"BRITECHARTS_TARBALLS": str(tarballs),
                                        "BRITECHARTS_ATTW": str(attw),
                                        "BRITECHARTS_HARNESS": str(harness)})
            passed, failed, skipped = _node_test_counts(result.stdout)
            ok = (result.returncode == 0 and failed == 0 and skipped == 0
                  and passed >= spec["minimum_tests"])
            outcomes["tarballs"] = (ok, f"pass={passed} fail={failed} skip={skipped}")

            # consumers, installed from the tarballs with no registry
            problems = []
            for name, extras in CONFIG["consumer_packages"].items():
                root = consumers / name
                root.mkdir(parents=True, exist_ok=True)
                (root / "package.json").write_text(
                    json.dumps({"name": f"britecharts-{name}-consumer",
                                "version": "0.0.0", "private": True}) + "\n")
                # Fetch the runtime dependencies first, in one pass, because that populates
                # node_modules wholesale; the tarballs are then unpacked on top of it.
                if extras and not _store_fetch(extras, root):
                    problems.append(f"{name}: {extras} not in the store")
                modules = root / "node_modules" / "@britecharts"
                modules.mkdir(parents=True, exist_ok=True)
                for package in CONFIG["publishable_packages"]:
                    with tarfile.open(tarballs / f"{package}.tgz") as archive:
                        members = [m for m in archive.getmembers()
                                   if m.name.startswith("package/")]
                        for member in members:
                            member.name = member.name[len("package/"):]
                        archive.extractall(modules / package, members=members)  # noqa: S202
            subprocess.run(["chmod", "-R", "a+rX", str(consumers)], check=False)

            spec = CONFIG["groups"]["exports"]
            if problems:
                raise RuntimeError("Measurement unavailable: consumer dependencies are "
                                   f"not in the store: {problems}")
            result, _ = _run(["node", "--test", str(harness / spec["asset"])], harness,
                             spec["timeout_seconds"], "exports.log",
                             env_extra={"BRITECHARTS_CONSUMERS": str(consumers)})
            passed, failed, skipped = _node_test_counts(result.stdout)
            ok = (result.returncode == 0 and failed == 0 and skipped == 0
                  and passed >= spec["minimum_tests"])
            outcomes["exports"] = (ok, f"pass={passed} fail={failed} skip={skipped}")

        _write_summary({
            "classification": "native_behavior",
            "install_seconds": install_seconds, "build_seconds": build_seconds,
            "groups_passed": sum(1 for ok, _ in outcomes.values() if ok),
            "groups_total": len(CONFIG["groups"]),
            "groups": {k: {"passed": ok, "detail": detail}
                       for k, (ok, detail) in outcomes.items()},
        })
        return outcomes
    finally:
        shutil.rmtree(scratch, ignore_errors=True)


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes
    with _lock:
        if _outcomes is None:
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description="{summary}")
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group][0]


for _key, _group in CONFIG["groups"].items():
    rk.behavior_group(_key, _group["description"], name=_key)
