"""Behaviour score: verifier-owned Rust test suite run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, its own test
directories (`replace_dirs`) are replaced and every planted integration test file is dropped in
favour of the hidden suite from config.json, its crate dependencies are resolved offline from the
prefilled Cargo cache, and `cargo test` runs once. Test ids are `<integration test target>::<test
function>` for the integration tests under `tests/`. A group passes only when every test in it
passes.

An absent migration (config.json `absent_when`) scores 0 for every group. A submission whose crate
dependencies cannot be resolved offline, or whose code does not compile, fails the affected groups
(`build_error_policy = "raise"` in config.json turns a compile failure into an ungraded trial
instead). Verifier problems (cargo toolchain or cache missing, cargo usage error, timeout, no test
events, or outcomes that reference unknown test ids) raise, so the trial is reported as a verifier
error rather than as a score.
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
CARGO_HOME = Path(CONFIG.get('cargo_home', '/usr/local/cargo'))
CARGO = CONFIG.get('cargo', 'cargo')
IGNORED = ('.git', '._*', '.DS_Store')
# Toolchain hooks a submission could plant to redirect what cargo builds, runs, or links against.
HOOKS_TO_REMOVE = (
    '.cargo/config.toml', '.cargo/config', '.cargo/credentials.toml', '.cargo/credentials',
    'rust-toolchain.toml', 'rust-toolchain',
)

_RUNNING_RE = re.compile(r'^\s*Running\s+(?:unittests\s+)?(?P<path>\S+)\s*\((?P<binary>[^)]+)\)\s*$')
_TEST_RE = re.compile(r'^test\s+(?P<name>[A-Za-z0-9_:]+)(?:\s+-\s+should\s+panic)?\s+\.\.\.\s+'
                      r'(?P<result>ok|FAILED|ignored)\s*$')
_SUMMARY_RE = re.compile(r'^test result:\s+(ok|FAILED)\.\s+'
                         r'(?P<passed>\d+)\s+passed;\s+(?P<failed>\d+)\s+failed;\s+'
                         r'(?P<ignored>\d+)\s+ignored')

_lock = threading.Lock()
_outcomes: dict | None = None
_cached_exc: Exception | None = None


def _command(argv, cwd, name, timeout, env=None):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout)
    return result.returncode, result.stdout, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason, **extra):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0, **extra})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob' in rule:
            found = any(workspace.glob(rule['glob']))
            if found == rule.get('present_is_absent', False):
                return rule['reason']
            continue
        target = workspace / rule['path']
        if not target.is_file():
            if rule.get('missing_is_absent', False):
                return rule['reason']
            continue
        if re.search(rule['regex'], target.read_text(errors='replace'), re.MULTILINE):
            return rule['reason']
    return None


def _cargo_env(scratch: Path) -> dict:
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(('CARGO_', 'RUSTC_', 'RUSTUP_'))}
    env.update({
        'CARGO_HOME': str(CARGO_HOME),
        'RUSTUP_HOME': os.environ.get('RUSTUP_HOME', '/usr/local/rustup'),
        'CARGO_TARGET_DIR': str(scratch / 'target'),
        'CARGO_NET_OFFLINE': 'true',
        'CARGO_TERM_COLOR': 'never',
    })
    env.update(CONFIG.get('test_env', {}))
    return env


def _target_binary_name(binary: str) -> str:
    """Strip the trailing `-<hash>` from a cargo binary path (``target/debug/deps/defu-abc123``)."""
    name = Path(binary).name
    name = re.sub(r'\.exe$', '', name)
    return re.sub(r'-[0-9a-f]{8,}$', '', name)


def _target_name_from_running(path: str, binary: str) -> str:
    """Derive the integration test target name from the `Running` log line."""
    stem = Path(path).stem
    if stem and stem != path:
        return stem
    return _target_binary_name(binary)


def _parse_cargo_test_output(stdout: str) -> tuple[dict[str, list[str]], list[str], dict[str, dict]]:
    outcomes: dict[str, list[str]] = {}
    stray: list[str] = []
    summaries: dict[str, dict] = {}
    current: str | None = None
    for raw in stdout.splitlines():
        line = raw.rstrip('\r')
        running = _RUNNING_RE.match(line)
        if running:
            current = _target_name_from_running(running.group('path'), running.group('binary'))
            continue
        test = _TEST_RE.match(line)
        if test:
            if current is None:
                stray.append(line)
                continue
            name = test.group('name')
            result = test.group('result')
            composite = f'{current}::{name}'
            mapped = 'passed' if result == 'ok' else 'skipped' if result == 'ignored' else 'failed'
            outcomes.setdefault(composite, []).append(mapped)
            continue
        summary = _SUMMARY_RE.match(line)
        if summary and current is not None:
            summaries[current] = {
                'passed': int(summary.group('passed')),
                'failed': int(summary.group('failed')),
                'ignored': int(summary.group('ignored')),
            }
    return outcomes, stray, summaries


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which(CARGO) is None:
        raise RuntimeError(f'Measurement unavailable: cargo {CARGO!r} is not on PATH')
    if not CARGO_HOME.is_dir():
        raise RuntimeError(f'Measurement unavailable: cargo home {CARGO_HOME} is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        for relative in CONFIG.get('replace_dirs', []):
            shutil.rmtree(tree / relative, ignore_errors=True)
        for hook in HOOKS_TO_REMOVE:
            planted = tree / hook
            if hook in CONFIG['source_files']:
                continue
            if planted.is_file():
                planted.unlink()
            elif planted.is_dir():
                shutil.rmtree(planted, ignore_errors=True)
        # Any pre-built target/ directory in the submission could leak compiled test artifacts.
        shutil.rmtree(tree / 'target', ignore_errors=True)
        for relative, source in CONFIG['source_files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        env = _cargo_env(scratch)
        rc, version, _ = _command([CARGO, '--version'], tree, 'cargo-version.log', 120, env)
        if rc:
            raise RuntimeError('Measurement unavailable: `cargo --version` failed; see cargo-version.log')
        rc, _, install_seconds = _command(
            [CARGO, 'fetch', '--locked', '--offline'], tree, 'install.log',
            CONFIG.get('install_timeout_seconds', 600), env,
        )
        if rc:
            return _all_failed(
                'install_failed',
                'Crate dependencies cannot be resolved offline; see install.log',
                install_seconds=install_seconds,
            )

        timeout = CONFIG.get('timeout_seconds', 900)
        test_targets = CONFIG.get('test_targets', [])
        target_args: list[str] = []
        for name in test_targets:
            target_args.extend(['--test', name])
        argv = [
            CARGO, 'test', '--offline', '--locked', '--no-fail-fast',
            *target_args,
            *CONFIG.get('cargo_test_args', []),
            '--', '--test-threads=1',
            *CONFIG.get('cargo_test_runner_args', []),
        ]
        rc, stdout, test_seconds = _command(argv, tree, 'cargo-test.log', timeout, env)

    outcomes, stray, summaries = _parse_cargo_test_output(stdout)
    build_failed = bool(re.search(r'(?m)^error(?:\[E\d+\])?:', stdout)) and not outcomes
    known_ids = set(CONFIG['test_ids'])
    unknown = sorted(set(outcomes) - known_ids)
    if build_failed and CONFIG.get('build_error_policy', 'fail') == 'raise':
        raise RuntimeError('Measurement unavailable: cargo could not compile the submission; '
                           'see cargo-test.log')
    if build_failed:
        return _all_failed('build_failed',
                           'Cargo could not compile the submission; see cargo-test.log',
                           cargo_exit_code=rc, test_seconds=test_seconds)
    if not outcomes:
        raise RuntimeError(f'Measurement unavailable: cargo test produced no test events '
                           f'(exit {rc}); see cargo-test.log')
    if unknown:
        return _all_failed('report_mismatch',
                           'Cargo test reported ids outside the pinned hidden suite',
                           unexpected_ids=unknown[:20], cargo_exit_code=rc)

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [t for t in group['tests']
                  if not outcomes.get(t) or any(o != 'passed' for o in outcomes[t])]
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({
        'classification': 'native_behavior',
        'cargo_version': version.strip(),
        'tests_executed': sum(map(len, outcomes.values())),
        'tests_passed': sum(o == 'passed' for v in outcomes.values() for o in v),
        'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
        'summaries': summaries,
        'non_matching_lines': stray[-50:],
        'cargo_exit_code': rc,
        'install_seconds': install_seconds,
        'test_seconds': test_seconds,
        'groups_passed': sum(groups.values()),
        'groups_total': len(groups),
        'failed_tests': failed_by_group,
        'outcomes': outcomes,
    })
    return groups


def _group_outcomes(workspace: Path) -> dict:
    """Run the suite once; cache the outcome or the measurement error so later groups never re-run it."""
    global _outcomes, _cached_exc
    with _lock:
        if _cached_exc is not None:
            raise _cached_exc
        if _outcomes is not None:
            return _outcomes
        try:
            _outcomes = _measure(Path(workspace))
        except Exception as exc:
            _cached_exc = exc
            raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
