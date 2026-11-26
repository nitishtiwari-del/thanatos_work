"""Behaviour score for a same-stack Rust VERSION migration: the verifier-owned cargo test suite.

RewardKit imports this file and registers one criterion per group in config.json. Groups marked
`"guard": true` are REGRESSION GUARDS: they test behaviour the starting code already had, so any
submission that merely compiles passes them and they would inflate every score. They are registered
at weight 0 and are instead enforced as a gate — a guard that regresses zeroes every scored group,
because a behaviour-preserving migration that breaks pre-existing behaviour has failed outright.
The remaining groups carry equal weight and are what the score measures.

All behaviour groups share one measurement: the submission is copied to a scratch tree, the hidden
test files from config.json replace the submission's own test tree (so a candidate cannot weaken the
tests it is graded on), and `cargo test` is run offline as the unprivileged `grader` account against
the prebuilt target dependency graph. A behaviour group passes only when every cargo test it names
reports `ok`. The `migration_contract` group is scored separately from a static read of the manifest
and sources (the target dependency is really used through its new API and the old major is gone).

Both the build and the suite run as `grader`, so build scripts, proc macros and the binary under test
cannot modify the grader, its virtualenvs or the hidden tests (all root-owned).

An absent migration (config.json `absent_when`) scores 0 for every group; so does a submission that
does not compile its tests. Verifier problems (crate registry or prebuilt target missing, cargo not
runnable, no parsable test output) raise, so the trial is reported as a verifier error rather than a
score.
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
RUNNER = CONFIG.get('runner_user', 'grader')
PREBUILT = Path(CONFIG.get('prebuilt_cargo_dir', '/opt/verifier-cargo'))
CONTRACT_GROUP = CONFIG.get('contract_group', 'migration_contract')
# A guard is declared either per group (`"guard": true`) or in the top-level `guard_groups` list.
GUARD_GROUPS = tuple(k for k, g in CONFIG['groups'].items()
                     if g.get('guard') is True or k in set(CONFIG.get('guard_groups', ())))
# Agent-planted cargo configuration (.cargo/config.toml: wrappers, target dirs, sources) is ignored
# when copying the submission; build.rs and proc macros still run, but only as the unprivileged runner.
# `Cargo.lock` is ignored for the same reason and one more: the repository git-ignores it, so it is a
# build artefact of whatever crate cache the agent happened to run against, not part of the delivery.
# Honouring it would make the grade depend on the agent image's registry agreeing, crate for crate,
# with the verifier's prebuilt one; both are resolved online at image build time, so a dependency
# published between the two builds fails the whole workspace offline with `failed to download`. The
# graded cargo commands therefore drop `--locked` and resolve against the verifier's own cache, and
# the judge diff in test.sh excludes `Cargo.lock` for the same reason.
IGNORED = ('.git', '.cargo', 'target', '__pycache__', '.pytest_cache', '._*', 'Cargo.lock')

_lock = threading.Lock()
_outcomes: dict | None = None
# A failed measurement is remembered too: without this every group re-runs the whole suite.
_failure: BaseException | None = None

# A cargo/libtest status line: `test <name> ... ok` / `FAILED` / `ignored`.
TEST_LINE = re.compile(r'^test\s+(\S+)\s+\.\.\.\s+(ok|FAILED|ignored)', re.MULTILINE)

# Configured test ids mirror the hidden file (`tests/tests.rs::test_simple`) so the scaffold can verify
# the file exists; the cargo/libtest name is everything after the leading `<file>.rs::` prefix.
_FILE_PREFIX = re.compile(r'^[^:]+\.rs::')


def _cargo_name(test_id: str) -> str:
    return _FILE_PREFIX.sub('', test_id)


def _as_runner(argv):
    return ['setpriv', f'--reuid={RUNNER}', f'--regid={RUNNER}', '--init-groups', '--', *argv]


def _kill_runner_processes():
    subprocess.run(['pkill', '-KILL', '-u', RUNNER], capture_output=True)


def _give_to_runner(*paths: Path):
    subprocess.run(['chown', '-R', f'{RUNNER}:{RUNNER}', *map(str, paths)], check=True)


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason, **extra):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0, **extra})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'present_glob' in rule:
            if any(p.is_file() for p in workspace.glob(rule['present_glob'])):
                return rule['reason']
            continue
        if 'glob' in rule:
            if not any(workspace.glob(rule['glob'])):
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


def _runner_env(scratch: Path) -> dict:
    env = {
        'PATH': '/usr/local/cargo/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin',
        'HOME': str(scratch / 'home'),
        'USER': RUNNER,
        'LANG': 'C.UTF-8',
        'LC_ALL': 'C.UTF-8',
        'RUSTUP_HOME': os.environ.get('RUSTUP_HOME', '/usr/local/rustup'),
        'CARGO_HOME': str(PREBUILT / 'home'),
        'CARGO_NET_OFFLINE': 'true',
        'CARGO_TARGET_DIR': str(PREBUILT / 'target'),
        'TMPDIR': str(scratch / 'tmp'),
    }
    env.update(CONFIG.get('test_env', {}))
    return env


def _run(argv, cwd, env, name, timeout):
    """Run a command as the runner, capture combined output, enforce a timeout."""
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env,
                                stdin=subprocess.DEVNULL)
        output, code, timed_out = result.stdout, result.returncode, False
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or ''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        code, timed_out = None, True
    finally:
        _kill_runner_processes()
    (LOGS / name).write_text(output)
    return code, output, timed_out, time.monotonic() - started


def _contract_outcome(build: Path) -> tuple[bool, dict]:
    """Static migration contract: the target dependency is used through its new API and the old major
    is gone. All checks are stated verbatim in instruction.md; none inspects a gold-internal name."""
    checks = {}
    for rule in CONFIG.get('contract_checks', []):
        kind = rule['kind']
        if kind == 'file_regex_present':
            paths = [p for p in build.glob(rule['glob']) if p.is_file()]
            ok = any(re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        elif kind == 'file_regex_absent':
            paths = [p for p in build.glob(rule['glob']) if p.is_file()]
            ok = all(not re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        else:
            raise RuntimeError(f'unknown contract check kind {kind!r}')
        checks[rule['id']] = ok
    return all(checks.values()), checks


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    registry = PREBUILT / 'home' / 'registry' / 'cache'
    if not registry.is_dir() or not any(registry.rglob('*.crate')) or not (PREBUILT / 'target').is_dir():
        raise RuntimeError(f'Measurement unavailable: prebuilt cargo home/target under {PREBUILT} is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        os.chmod(scratch, 0o755)
        build = scratch / 'build'
        shutil.copytree(workspace, build, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        for sub in ('home', 'tmp'):
            (scratch / sub).mkdir()

        # The migration contract is a static read of the *submission* (before test files are overlaid).
        contract_ok, contract_checks = _contract_outcome(build)

        # Replace the submission's own test tree(s) with the hidden, verifier-owned test files so a
        # candidate cannot weaken the behaviour tests it is graded on.
        for rel in CONFIG.get('replace_dirs', []):
            shutil.rmtree(build / rel, ignore_errors=True)
        for relative, source in CONFIG['source_files'].items():
            target = build / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        _give_to_runner(*(scratch / sub for sub in ('build', 'home', 'tmp')))
        env = _runner_env(scratch)

        build_argv = ['cargo', *CONFIG.get('cargo_test_build_args',
                                           ['test', '--no-run', '--offline', '--locked'])]
        rc, _out, timed_out, build_seconds = _run(_as_runner(build_argv), build, env, 'cargo-test-build.log',
                                                  CONFIG.get('build_timeout_seconds', 1800))
        if timed_out:
            return _all_failed('build_timeout', 'cargo test --no-run exceeded its time limit; see '
                               'cargo-test-build.log', build_seconds=build_seconds, contract=contract_checks)
        if rc:
            return {**{k: False for k in CONFIG['groups']},
                    CONTRACT_GROUP: bool(contract_ok)} if CONTRACT_GROUP in CONFIG['groups'] else \
                   _all_failed('build_failed', f'cargo test --no-run failed (exit {rc}); see '
                               'cargo-test-build.log', build_seconds=build_seconds, contract=contract_checks)

        run_argv = ['cargo', *CONFIG.get('cargo_test_run_args',
                                         ['test', '--offline', '--locked', '--no-fail-fast'])]
        rc, output, timed_out, test_seconds = _run(_as_runner(run_argv), build, env, 'cargo-test.log',
                                                   CONFIG.get('timeout_seconds', 2400))

    outcomes: dict[str, str] = {}
    for name, status in TEST_LINE.findall(output):
        prev = outcomes.get(name)
        # A name that appears in more than one binary passes only if every occurrence is ok.
        if prev == 'FAILED':
            continue
        outcomes[name] = status if prev is None else ('ok' if (prev == 'ok' and status == 'ok') else status)

    if not outcomes and not timed_out:
        raise RuntimeError(f'Measurement unavailable: cargo test produced no parsable results '
                           f'(exit {rc}); see cargo-test.log')

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        if key == CONTRACT_GROUP:
            groups[key] = bool(contract_ok)
            failed_by_group[key] = [cid for cid, ok in contract_checks.items() if not ok]
            continue
        failed = [t for t in group['tests'] if outcomes.get(_cargo_name(t)) != 'ok']
        groups[key] = not failed
        failed_by_group[key] = failed
    regressed = [g for g in GUARD_GROUPS if not groups.get(g, True)]
    if regressed:
        groups = {k: (k in GUARD_GROUPS and groups[k]) for k in groups}
    _write_summary({'classification': 'guard_regression' if regressed
                    else 'suite_timeout' if timed_out else 'cargo_test',
                    'guard_groups': list(GUARD_GROUPS), 'guards_regressed': regressed,
                    'tests_executed': len(outcomes),
                    'tests_passed': sum(1 for s in outcomes.values() if s == 'ok'),
                    'missing_tests': sorted({_cargo_name(t) for t in CONFIG['test_ids']
                                             if not t.endswith('::__contract__')} - set(outcomes)),
                    'contract_checks': contract_checks,
                    'cargo_exit_code': rc, 'build_seconds': build_seconds, 'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_groups': {k: v for k, v in failed_by_group.items() if v}})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _failure
    with _lock:
        if _failure is not None:
            raise _failure
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except BaseException as exc:
                _failure = exc
                raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key,
                      weight=0.0 if _key in GUARD_GROUPS else 1.0)
