"""Behaviour score: verifier-owned Go suite run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, the test
directories named in `replace_dirs` are deleted and refilled from the hidden suite shipped beside
this file, and `go test -json` runs once over `test_paths`. A group passes only when every test in
it passes; a test that never ran counts as a failure, so a tree that does not compile fails every
group.

An absent migration (config.json `absent_when`) scores 0 for every group. Verifier problems (the
suite directory missing, no JSON on stdout, a timeout) raise, so the trial is reported as a verifier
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
SUITE = HERE / CONFIG.get('suite_dir', 'suite')
IGNORED = ('.git', 'bin', 'tmp', 'obj', 'node_modules', '._*')
# Vendored and build output is not the repository's own source, so a repository-wide absent rule
# must not read it; without this a vendor/ copy would match the stack it vendored.
VENDORED = {'.git', 'vendor', 'bin', 'tmp', 'obj', 'node_modules', 'testdata'}

_lock = threading.Lock()
_outcomes: dict | None = None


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
    (LOGS / name).write_text(result.stdout + '\n--- stderr ---\n' + result.stderr)
    return result, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob_present' in rule:
            # Inverse of 'glob': a match means absent, so a vendored or backup copy counts too.
            for found in workspace.glob(rule['glob_present']):
                if not found.is_file() or VENDORED & set(found.relative_to(workspace).parts):
                    continue
                if 'regex' not in rule:
                    return rule['reason']
                if re.search(rule['regex'], found.read_text(errors='replace'), re.MULTILINE):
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
    """The module directive of the submitted go.mod, so package paths can be made relative."""
    gomod = tree / 'go.mod'
    if not gomod.is_file():
        return CONFIG['module_path']
    found = re.search(r'(?m)^module\s+(\S+)', gomod.read_text(errors='replace'))
    return found.group(1) if found else CONFIG['module_path']


def _identity(module: str, package: str, test: str) -> str:
    """`modules/auth/tests::TestName`, the form the groups in config.json are written in."""
    relative = package[len(module) + 1:] if package.startswith(module + '/') else package
    return f'{relative}::{test}'


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not SUITE.is_dir():
        raise RuntimeError(f'Measurement unavailable: hidden suite {SUITE} is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        tree = Path(scratch_name) / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        # A workspace module file would take the submitted packages out of the build graph.
        for stray in ('go.work', 'go.work.sum'):
            (tree / stray).unlink(missing_ok=True)
        for relative in CONFIG.get('replace_dirs', []):
            shutil.rmtree(tree / relative, ignore_errors=True)
        shutil.copytree(SUITE, tree, dirs_exist_ok=True)

        module = _module_path(tree)
        # HOME, GOPATH and GOMODCACHE are inherited on purpose: the warm module cache the grader
        # image built is the only proxy here, and relocating it would make every build fail.
        env = dict(os.environ)
        env.update(CONFIG.get('test_env', {}))
        env.update({'GOFLAGS': '-mod=mod', 'CGO_ENABLED': '1'})
        timeout = CONFIG.get('timeout_seconds', 900)
        argv = ['go', 'test', '-json', '-count=1', f'-timeout={timeout - 60}s',
                *CONFIG.get('test_args', []), *CONFIG['test_paths']]
        result, test_seconds = _command(argv, tree, 'go-test.log', timeout, env)

    outcomes: dict[str, str] = {}
    build_errors: list[str] = []
    for line in result.stdout.splitlines():
        line = line.strip()
        if not line.startswith('{'):
            continue
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        action, test = event.get('Action'), event.get('Test')
        if not test or action not in ('pass', 'fail', 'skip'):
            continue
        # Subtests are reported separately; their parent already carries their verdict.
        if '/' in test:
            continue
        outcomes[_identity(module, event.get('Package', ''), test)] = action
    if not outcomes and result.returncode == 0:
        raise RuntimeError('Measurement unavailable: go test reported no tests; see go-test.log')
    if result.returncode != 0 and not outcomes:
        build_errors = [line for line in result.stderr.splitlines() if line.strip()][:40]

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [test for test in group['tests'] if outcomes.get(test) != 'pass']
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior',
                    'tests_executed': len(outcomes),
                    'tests_passed': sum(o == 'pass' for o in outcomes.values()),
                    'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
                    'build_errors': build_errors, 'go_test_exit_code': result.returncode,
                    'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group, 'outcomes': outcomes})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes
    with _lock:
        if _outcomes is None:
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
