"""Behaviour score: verifier-owned cargo test run against the submitted crate (rust profile).

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, its own test
directories are replaced by the hidden suite from config.json, and `cargo test` (from the pinned
toolchain that ships in the base image) runs each hidden integration-test file offline. A group maps
to one integration-test file (one cargo `--test` binary) and passes only when that binary builds and
every test in it passes.

An absent migration (config.json `absent_when`) scores 0 for every group. A submission whose crate or
a test binary cannot be built, or whose tests fail, scores 0 for the affected groups. Verifier problems
(toolchain missing, timeout, no parseable result) raise, so the trial is reported as a verifier error
rather than as a score.
"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
IGNORED = ('.git', '.venv', 'venv', '__pycache__', '.pytest_cache', 'node_modules', 'target', '._*')

_lock = threading.Lock()
_outcomes: dict | None = None
_fault: Exception | None = None


class _Timeout(RuntimeError):
    """A bounded command exceeded its budget. A RuntimeError, so one left unhandled is still a verifier fault."""


def _run(argv, cwd, name, timeout, env=None):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except FileNotFoundError as exc:
        raise RuntimeError(f'Measurement unavailable: {argv[0]} not found') from exc
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or ''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise _Timeout(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout or '')
    return result.returncode, result.stdout or '', time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob' in rule:
            if not any(workspace.glob(rule['glob'])):
                return rule['reason']
            continue
        target = workspace / rule['path']
        if not target.is_file():
            if rule.get('missing_is_absent', False):
                return rule['reason']
            continue
        if 'regex' in rule and re.search(rule['regex'], target.read_text(errors='replace'), re.MULTILINE):
            return rule['reason']
    return None


def _test_stem(path: str) -> str:
    """tests/test_env.rs -> test_env (the cargo `--test` binary name)."""
    return Path(path).stem


# libtest summary line, e.g. "test result: ok. 14 passed; 0 failed; 0 ignored; ..."
_RESULT = re.compile(r'test result:\s+(ok|FAILED)\.\s+(\d+)\s+passed;\s+(\d+)\s+failed', re.MULTILINE)


def _binary_passed(stdout: str, returncode: int) -> bool:
    matches = _RESULT.findall(stdout)
    if not matches:
        # No parseable result: a build/link failure or a crash -> the group fails (not an infra fault).
        return False
    # Every "test result" line in the binary must be ok with zero failures.
    return returncode == 0 and all(status == 'ok' and int(failed) == 0 for status, _passed, failed in matches)


def _run_each_test(tree: Path, stem: str, offline: list, env: dict, timeout: int) -> bool:
    """Re-measure one timed-out test binary a test at a time, each test under VERIFIER_TEST_TIMEOUT.

    A whole-binary budget cannot tell a single non-terminating test apart from a suite that is merely slow in
    aggregate, and exceeding it raises, which costs every group its measurement. Per test, a test that runs
    longer than the limit is failed on its own, and a slow-but-valid submission still passes.
    """
    try:
        _rc, listing, _secs = _run(['cargo', 'test', '--test', stem, *offline, '--', '--list'],
                                   tree, f'cargo-{stem}-list.log', timeout, env)
    except _Timeout:
        return False
    names = [line.split(':', 1)[0] for line in listing.splitlines() if line.endswith(': test')]
    if not names:
        return False
    for name in names:
        log = f'cargo-{stem}-{name.replace("::", "-")}.log'
        try:
            rc, out, _secs = _run(['cargo', 'test', '--test', stem, *offline, '--', '--exact', name],
                                  tree, log, timeout, env)
        except _Timeout:
            return False
        if not _binary_passed(out, rc):
            return False
    return True


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    timeout = CONFIG.get('timeout_seconds', 900)
    env = dict(os.environ)
    env.update(CONFIG.get('test_env', {}))
    env.setdefault('CARGO_NET_OFFLINE', 'true')
    env.setdefault('CARGO_HOME', CONFIG.get('cargo_home', '/opt/cargo'))
    env.setdefault('CARGO_TERM_COLOR', 'never')
    offline = ['--offline'] if CONFIG.get('offline', True) else []

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        tree = Path(scratch_name) / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        for relative in CONFIG.get('replace_dirs', ['tests']):
            shutil.rmtree(tree / relative, ignore_errors=True)
        # Cargo auto-loads both of these from the tree it builds, so a submission that ships them runs code in
        # the grader's own build (build.rs) or redirects its toolchain and target directory (.cargo config).
        # instruction.md forbids committing either, so the measurement drops them instead of honouring them.
        (tree / 'build.rs').unlink(missing_ok=True)
        (tree / '.cargo' / 'config.toml').unlink(missing_ok=True)
        (tree / '.cargo' / 'config').unlink(missing_ok=True)
        # Hidden tests and verifier-owned fixtures overwrite anything the submission shipped.
        for relative, source in CONFIG['source_files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        # Build the crate and all test binaries once; a crate that will not build fails every group.
        build_rc, build_out, _ = _run(['cargo', 'test', '--no-run', *offline],
                                      tree, 'cargo-build.log', timeout, env)
        if build_rc != 0:
            return _all_failed('build_failed', f'cargo test --no-run failed (exit {build_rc}); see cargo-build.log')

        stems = sorted({_test_stem(t) for g in CONFIG['groups'].values() for t in g['tests']})
        per_test = int(env.get('VERIFIER_TEST_TIMEOUT') or timeout)
        binary_pass: dict[str, bool] = {}
        for stem in stems:
            try:
                rc, out, _secs = _run(['cargo', 'test', '--test', stem, '--no-fail-fast', *offline],
                                      tree, f'cargo-{stem}.log', timeout, env)
                binary_pass[stem] = _binary_passed(out, rc)
            except _Timeout:
                binary_pass[stem] = _run_each_test(tree, stem, offline, env, per_test)

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [t for t in group['tests'] if not binary_pass.get(_test_stem(t), False)]
        groups[key] = not failed
        failed_by_group[key] = failed

    # Migration gate: a surviving source stack (gate group failing) voids the whole delivery.
    gate = CONFIG.get('gate_groups') or [k for k in groups if k == 'migration_contract']
    gate_failed = [k for k in gate if k in groups and not groups[k]]
    if gate_failed:
        groups = {k: False for k in groups}

    _write_summary({'classification': 'native_behavior',
                    'binaries': binary_pass,
                    'gate_failed': gate_failed,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    """One measurement per grade, shared by every group.

    A verifier fault is cached as well as a result: `_measure` costs up to the suite timeout, so re-running it
    for each of the groups registered below would multiply one infrastructure failure by that group count.
    The first fault is stored and re-raised unchanged, so the trial is still reported as a verifier error.
    """
    global _outcomes, _fault
    with _lock:
        if _outcomes is None and _fault is None:
            try:
                _outcomes = _measure(Path(workspace))
            except Exception as exc:
                _fault = exc
        if _fault is not None:
            raise _fault
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
