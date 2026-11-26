"""Behaviour score: verifier-owned Go test suite run against the submitted module.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, its own test
directories are replaced by the hidden suite from config.json, every other *_test.go file and any
go.work file are removed, and `go test -json` runs once, offline, against the prefilled module cache.
A group passes only when every test (or named subtest) in it passes.

An absent migration (config.json `absent_when`) scores 0 for every group. A submission that does not
build, or that needs a module the offline cache does not hold, fails the affected groups. Verifier
problems (toolchain or module cache missing, timeout) raise, so the trial is reported as a verifier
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
MODCACHE = Path(CONFIG.get('gomodcache', '/go/pkg/mod'))
IGNORED = ('.git', 'vendor', 'node_modules', '._*')

_lock = threading.Lock()
_outcomes: dict | None = None
_measure_error: Exception | None = None


def _command(argv, cwd, name, timeout, env=None):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout)
    (LOGS / (name + '.stderr')).write_text(result.stderr)
    return result.returncode, result.stdout, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def _matching_files(workspace: Path, pattern: str):
    """Files under the workspace matching ``pattern``, with the same skipped trees as test.sh."""
    skipped = {'.git', '.venv', 'venv', 'site-packages', 'node_modules', '__pycache__'}
    for path in workspace.glob(pattern):
        if path.is_file() and not skipped & set(path.relative_to(workspace).parts):
            yield path


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'files' in rule:
            if any(re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE)
                   for p in _matching_files(workspace, rule['files'])):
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


def _module_path(tree: Path) -> str:
    match = re.search(r'(?m)^module\s+(\S+)', (tree / 'go.mod').read_text(errors='replace'))
    return match.group(1) if match else ''


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    go = shutil.which('go')
    if go is None:
        raise RuntimeError('Measurement unavailable: the Go toolchain is absent')
    if not MODCACHE.is_dir() or not any(MODCACHE.iterdir()):
        raise RuntimeError(f'Measurement unavailable: module cache {MODCACHE} is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)
    if not (workspace / 'go.mod').is_file():
        return _all_failed('build_failed', 'go.mod is missing from the submission')

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        for relative in CONFIG.get('replace_dirs', []):
            shutil.rmtree(tree / relative, ignore_errors=True)
        # Only verifier-owned tests run: a planted test file could forge test2json output or exit early,
        # and a go.work file could redirect module resolution away from the delivered code.
        owned = set(CONFIG['source_files'])
        for planted in list(tree.rglob('*_test.go')):
            if planted.relative_to(tree).as_posix() not in owned:
                planted.unlink()
        for name in ('go.work', 'go.work.sum'):
            (tree / name).unlink(missing_ok=True)
        for relative, source in CONFIG['source_files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        env = {k: v for k, v in os.environ.items() if not k.startswith('GO')}
        env.update({'GOMODCACHE': str(MODCACHE), 'GOCACHE': str(scratch / 'gocache'),
                    'GOPATH': str(scratch / 'gopath'), 'GOFLAGS': '-mod=mod', 'GOPROXY': 'off',
                    'GOSUMDB': 'off', 'GOTOOLCHAIN': 'local', 'GOWORK': 'off'})
        env.update(CONFIG.get('test_env', {}))
        # Run as `go test -timeout <test_timeout_seconds>s`: a hanging test binary is failed well inside the
        # suite budget, and the tests that already finished keep their outcomes.
        argv = [go, 'test', '-json', '-count=1', '-timeout', f"{CONFIG.get('test_timeout_seconds', 600)}s",
                *CONFIG.get('go_test_args', []), *CONFIG.get('test_packages', ['./...'])]
        rc, stdout, test_seconds = _command(argv, tree, 'gotest.json', CONFIG.get('timeout_seconds', 900), env)
        module = _module_path(tree)

    outcomes: dict[str, list[str]] = {}
    build_errors: list[str] = []
    for line in stdout.splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        action = event.get('Action')
        if action == 'build-fail':
            build_errors.append(event.get('ImportPath', ''))
        test = event.get('Test')
        if not test or action not in ('pass', 'fail', 'skip'):
            continue
        package = event.get('Package', '')
        relative = package[len(module):].lstrip('/') if module and package.startswith(module) else package
        outcomes.setdefault(f'{relative or "."}::{test}', []).append(action)

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [test for test in group['tests']
                  if not outcomes.get(test) or any(o != 'pass' for o in outcomes[test])]
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior' if outcomes else 'build_failed',
                    'module': module, 'go_test_exit_code': rc,
                    'tests_executed': sum(map(len, outcomes.values())),
                    'tests_passed': sum(o == 'pass' for v in outcomes.values() for o in v),
                    'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
                    'build_errors': build_errors, 'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group, 'outcomes': outcomes})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    # The suite runs once per grade: a failed measurement is kept and re-raised for every later group.
    global _outcomes, _measure_error
    with _lock:
        if _measure_error is not None:
            raise _measure_error
        try:
            if _outcomes is None:
                _outcomes = _measure(Path(workspace))
        except Exception as exc:
            _measure_error = exc
            raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
