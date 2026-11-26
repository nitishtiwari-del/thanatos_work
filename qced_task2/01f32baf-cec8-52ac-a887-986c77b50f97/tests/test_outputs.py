"""Behaviour score: a verifier-owned conformance suite run against the delivered code.

RewardKit imports this file and registers one equally weighted criterion per behaviour
group in config.json. All groups share a single offline restore/build/run of the suite, so
the delivery is built once however many groups there are. A group passes only when every
case in it passes.

The distinction the file is careful about:

* an absent migration (no React Router 7 code, or the legacy marker still present)
  scores 0 for every group;
* a restore, build or test failure in the delivered code scores 0 for the affected groups;
* a missing toolchain, an unreachable dependency cache, a runner that produced no report, a
  report whose names disagree with config.json, or a case that neither passed nor failed is
  raised, so the trial is reported as a verifier error rather than as a score.

Delivered code runs as an unprivileged user with a clean environment and the toolchain's
offline flags, in a throwaway copy of the delivery, never in /workspace itself.
"""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import threading
import time
import xml.etree.ElementTree as ET

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
NOBODY = 65534
SUITE_DIR_NAME = '_frozen_conformance'
REPORT_NAME = 'frozen-report.json'
TEST_FAILURE_EXITS = (1,)

_lock = threading.Lock()
_outcomes = None


def _normalise_state(state):
    """Map a runner status onto the 'Passed'/'Failed' vocabulary the scoring code expects.

    Unknown values are returned unchanged so the caller still raises 'cases did not complete'
    rather than silently counting them as a pass.
    """
    text = str(state)
    lowered = text.lower()
    if lowered in ('passed', 'pass', 'ok', 'true'):
        return 'Passed'
    if lowered in ('failed', 'fail', 'false'):
        return 'Failed'
    return text


def parse_report(path):
    """Read the self-contained node runner's report: {test name: [outcome, ...]}.

    The frozen suite is a plain Node script that drives only the published package's public
    entry and writes this JSON itself, so no test framework needs to be present in the
    delivery's lockfile and the grading container needs no network to install one.
    """
    with open(path, encoding='utf-8', errors='replace') as handle:
        report = json.load(handle)
    outcomes = {}
    # The frozen node runner writes {"results": [{name, status, detail}, ...]} with lowercase
    # statuses, while the rest of this module works with a flat {name: [outcome, ...]} map whose
    # outcomes are 'Passed'/'Failed'. Accept either shape so the runner and the scorer agree.
    if (isinstance(report, dict) and set(report) == {'results'}
            and isinstance(report['results'], list)):
        for entry in report['results']:
            if not isinstance(entry, dict):
                continue
            name = str(entry.get('name', ''))
            if not name:
                continue
            outcomes.setdefault(name, []).append(_normalise_state(entry.get('status')))
        return outcomes
    for name, states in report.items():
        outcomes[str(name)] = [_normalise_state(s)
                               for s in (states if isinstance(states, list) else [states])]
    return outcomes


def _unprivileged():
    os.setgroups([])
    os.setgid(NOBODY)
    os.setuid(NOBODY)


def _chown_r(root, uid, gid):
    os.chown(root, uid, gid)
    for path in Path(root).rglob('*'):
        os.chown(path, uid, gid, follow_symlinks=False)


def _env():
    env = {'PATH': os.environ['PATH'], 'HOME': '/tmp', 'LANG': 'C.UTF-8'}
    for key in CONFIG.get('passthrough_env', []):
        if key in os.environ:
            env[key] = os.environ[key]
    env.update(CONFIG.get('runner_env', {}))
    pass
    return env


def _command(argv, cwd, name, timeout):
    """Run one step of the measurement as nobody, logging its combined output."""
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, env=_env(), text=True, errors='replace',
                                stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                timeout=timeout, preexec_fn=_unprivileged)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or ''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout)
    return result.returncode, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'behaviour-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _absent(reason):
    _write_summary({'classification': 'migration_absent', 'reason': reason,
                    'cases_executed': 0})
    return {key: False for key in CONFIG['groups']}


def _legacy_survivors(tree):
    """Legacy production files that must be gone, ignoring the paths the task retains."""
    retained = tuple(CONFIG.get('retained', ()))
    hits = []
    for pattern in CONFIG.get('legacy_patterns', []):
        for path in tree.glob(pattern):
            relative = path.relative_to(tree)
            if path.is_file() and not str(relative).startswith(retained):
                hits.append(str(relative))
    return sorted(hits)


def _measure(workspace):
    LOGS.mkdir(parents=True, exist_ok=True)
    gate = CONFIG['absent_gate']

    if shutil.which(CONFIG['toolchain_probe']) is None:
        raise RuntimeError('Measurement unavailable: the toolchain is absent')
    for path in CONFIG['required_caches']:
        if not Path(path).exists():
            raise RuntimeError(f'Measurement unavailable: dependency cache {path} is absent')

    if not any(workspace.rglob(gate['source_glob'])):
        return _absent(f"Empty submission: no {gate['source_glob']} implementation is present")
    legacy_file = workspace / gate['legacy_file']
    if legacy_file.is_file() and gate['legacy_pattern'] in legacy_file.read_text(errors='replace'):
        return _absent(f"Unchanged {gate['legacy_pattern']}: the migration is absent")

    # A missing or relocated published interface is not a wrong answer the agent could have
    # avoided from instruction.md alone, so it is a verifier error rather than a zero.
    for required in CONFIG['required_manifests']:
        if not (workspace / required).is_file():
            raise RuntimeError(f'Measurement unavailable: required manifest {required} is '
                               'missing or relocated')

    with tempfile.TemporaryDirectory(prefix='conformance-') as scratch:
        # mkdtemp creates the scratch dir mode 0700 owned by root; the delivery's restore and
        # build run as NOBODY and must traverse into it to reach the copied tree.
        os.chmod(scratch, 0o755)
        tree = Path(scratch) / 'tree'
        shutil.copytree(workspace, tree, ignore=shutil.ignore_patterns(
            *CONFIG['copy_excludes']))

        survivors = _legacy_survivors(tree)
        if survivors:
            return _absent('Incomplete migration: legacy production code survives: '
                           f'{survivors[:20]}')

        # The restore and build run as NOBODY and must create dependency and build output inside
        # the tree, so the copied tree is owned by NOBODY before the frozen suite is laid down
        # root-owned and read-only on top of it.
        os.chmod(tree, 0o755)
        _chown_r(tree, NOBODY, NOBODY)

        # Some toolchains write to their dependency cache even during an offline install, while
        # the image cache is root-owned and read-only. Seed a writable NOBODY-owned copy per run
        # and point the tool at it.
        for seed in CONFIG.get('writable_caches', []):
            dst = Path(scratch) / seed['name']
            shutil.copytree(seed['src'], dst)
            _chown_r(dst, NOBODY, NOBODY)
            CONFIG.setdefault('runner_env', {})[seed['env']] = str(dst)

        # The frozen suite and the configuration that selects it are written root-owned and
        # read-only, so the delivered code, which runs as NOBODY, cannot rewrite its own tests.
        suite = tree / SUITE_DIR_NAME
        shutil.rmtree(suite, ignore_errors=True)
        suite.mkdir(parents=True)
        for relative, source in CONFIG['source_files'].items():
            target = suite / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)
        for relative, source in CONFIG.get('tree_files', {}).items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)
            os.chown(target, 0, 0)
            os.chmod(target, 0o444)
        for path in [suite, *suite.rglob('*')]:
            os.chown(path, 0, 0)
            os.chmod(path, 0o555 if path.is_dir() else 0o444)

        timings = {}
        for step, argv, limit, log in (
                ('restore', ['pnpm', 'install', '--offline', '--ignore-scripts'], CONFIG['restore_timeout'], 'restore.log'),
                ('build', ['pnpm', 'build'], CONFIG['build_timeout'], 'build.log')):
            if not argv:
                continue
            rc, seconds = _command(argv, tree, log, limit)
            timings[step] = seconds
            if rc:
                # The delivery did not restore or build. That is a wrong answer, not a
                # broken verifier, so every group scores 0 with the reason recorded.
                _write_summary({'classification': f'{step}_failed', 'exit_code': rc,
                                'log': log, 'timings': timings})
                return {key: False for key in CONFIG['groups']}

        rc, test_seconds = _command(['node', SUITE_DIR_NAME + '/conformance.mjs'], tree, 'tests.log',
                                    CONFIG['timeout_seconds'])
        timings['tests'] = test_seconds

        report = tree / REPORT_NAME
        if report.is_dir():
            merged = {}
            for piece in sorted(report.rglob('*.xml')):
                for name, states in parse_report(piece).items():
                    merged.setdefault(name, []).extend(states)
            results = merged
        elif report.is_file():
            results = parse_report(report)
        else:
            raise RuntimeError(f'Measurement unavailable: the runner produced no report at '
                               f'{REPORT_NAME} (exit {rc})')

        expected = set(CONFIG['test_methods'])
        if set(results) != expected:
            raise RuntimeError('Measurement unavailable: test discovery mismatch: '
                               f'missing={sorted(expected - set(results))}, '
                               f'unexpected={sorted(set(results) - expected)}')
        states = {s for outcomes in results.values() for s in outcomes}
        if states - {'Passed', 'Failed'}:
            raise RuntimeError('Measurement unavailable: cases did not complete: '
                               f'{sorted(states - {"Passed", "Failed"})}')
        all_passed = states == {'Passed'}
        if rc not in (0,) + TEST_FAILURE_EXITS or (rc == 0) != all_passed:
            raise RuntimeError(f'Measurement unavailable: runner exit {rc} disagrees with '
                               'the reported outcomes')

        groups, failed_by_group = {}, {}
        for key, group in CONFIG['groups'].items():
            failed = [name for name in group['tests']
                      if any(s != 'Passed' for s in results[name])]
            groups[key] = not failed
            failed_by_group[key] = failed
        _write_summary({'classification': 'behaviour', 'exit_code': rc,
                        'methods_executed': len(results),
                        'cases_executed': sum(map(len, results.values())),
                        'cases_passed': sum(s == 'Passed' for o in results.values() for s in o),
                        'timings': timings,
                        'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                        'failed_methods': failed_by_group, 'outcomes': results})
        return groups


def _group_outcomes(workspace):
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
