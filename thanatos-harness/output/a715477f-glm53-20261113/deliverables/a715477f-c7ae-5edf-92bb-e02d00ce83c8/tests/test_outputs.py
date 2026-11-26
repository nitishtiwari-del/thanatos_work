"""Behaviour score: verifier-owned pytest suite run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, its own test
directories are replaced by the hidden suite from config.json, its declared dependencies are
installed offline from the wheelhouse, and pytest runs once. A group passes only when every test
in it passes.

An absent migration (config.json `absent_when`) scores 0 for every group. A submission whose
dependencies cannot be installed from the wheelhouse, or whose code breaks test collection, fails
the affected groups. Verifier problems (wheelhouse missing, pytest internal or usage error,
timeout, no report) raise, so the trial is reported as a verifier error rather than as a score.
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
WHEELHOUSE = Path(CONFIG.get('wheelhouse', '/opt/wheelhouse'))
IGNORED = ('.git', '.venv', 'venv', '__pycache__', '.pytest_cache', '.tox', 'node_modules', '._*')
# config.json is the single source of truth: test.sh's pre-judge gate reads the same key, so the
# behaviour half and the reward gate can never drift apart. The tuple is the fallback for a config
# that omits the key.
LEGACY_PATTERNS = tuple(CONFIG.get('legacy_patterns') or (
    'social_django/**', 'social_django/migrations/**', 'social_django/management/**',
    'social_django/templates/**', 'manage.py', 'tests/settings.py', 'tests/urls.py'))

# Loaded with -p inside the scratch run; records one outcome per test node id.
REPORT_PLUGIN = '''
import json, os

_results = {}
_errors = {}


def _store(nodeid, outcome):
    previous = _results.get(nodeid)
    if previous in (None, "passed"):
        _results[nodeid] = outcome


def pytest_collectreport(report):
    if report.failed:
        _errors[report.nodeid] = str(report.longrepr)[-2000:]


def pytest_runtest_logreport(report):
    if report.when == "call" or report.outcome != "passed":
        _store(report.nodeid, report.outcome)


def pytest_sessionfinish(session, exitstatus):
    with open(os.environ["VERIFIER_REPORT"], "w") as handle:
        json.dump({"results": _results, "collection_errors": _errors,
                   "exitstatus": int(exitstatus)}, handle)
'''

_lock = threading.Lock()
_outcomes: dict | None = None
_measure_error: BaseException | None = None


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
    return result.returncode, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob' in rule:
            matched = any(workspace.glob(rule['glob']))
            if matched if rule.get('present_is_absent', False) else not matched:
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


def _base_id(nodeid: str) -> str:
    return nodeid.split('[', 1)[0]


_DJANGO_IMPORT = re.compile(r'(?m)^\s*(?:from|import)\s+(?:django|social_django)\b')


def _legacy_leftovers(tree: Path) -> list[str]:
    """Django-era modules that must be gone from the whole delivery.

    Both scans run over the entire workspace rather than the paths the migration touched: a
    delivery that keeps the pre-migration package alive anywhere in the tree has not removed
    Django, even when the surviving copy sits where nothing imports it.
    """
    def matches(relative: str, pattern: str) -> bool:
        return (relative == pattern or relative.startswith(pattern + '/')
                or relative.endswith('/' + pattern) or ('/' + pattern + '/') in relative)

    leftovers = []
    owned = set(CONFIG['files'])
    patterns = [pattern[:-3] if pattern.endswith('/**') else pattern
                for pattern in LEGACY_PATTERNS]
    for directory, subdirectories, names in os.walk(tree, followlinks=False):
        subdirectories[:] = [name for name in subdirectories
                             if name not in ('.git', '__pycache__')
                             and not (Path(directory) / name).is_symlink()]
        entries = [(name, False) for name in sorted(names)]
        entries += [(name, True) for name in sorted(subdirectories)]
        for name, is_directory in entries:
            path = Path(directory) / name
            relative = path.relative_to(tree).as_posix()
            if relative in owned:
                continue
            for pattern in patterns:
                if matches(relative, pattern):
                    leftovers.append(f'{relative}: {pattern}')
                    break
            else:
                if not is_directory and name.endswith('.py') \
                        and _DJANGO_IMPORT.search(path.read_text(errors='replace')):
                    leftovers.append(f'{relative}: imports Django')
    return sorted(leftovers)


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not WHEELHOUSE.is_dir() or not any(WHEELHOUSE.iterdir()):
        raise RuntimeError(f'Measurement unavailable: wheelhouse {WHEELHOUSE} is absent')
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
        # Hooks pytest or the interpreter auto-load could rewrite outcomes; only verifier-owned copies run.
        for hook in ('conftest.py', 'sitecustomize.py', 'usercustomize.py', 'pytest.ini'):
            for planted in tree.rglob(hook):
                if planted.relative_to(tree).as_posix() not in CONFIG['files']:
                    planted.unlink()
        for relative, source in CONFIG['files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        leftovers = _legacy_leftovers(tree)
        if leftovers:
            return _all_failed('migration_absent',
                               'Django-era modules survive in the delivery: '
                               + ', '.join(leftovers[:10]))

        venv = scratch / 'venv'
        rc, _ = _command([CONFIG.get('python_bin', 'python3'), '-m', 'venv', str(venv)], tree, 'venv.log', 120)
        if rc:
            raise RuntimeError('Measurement unavailable: cannot create a virtual environment; see venv.log')
        python = str(venv / 'bin/python')
        offline = ['--no-index', '--find-links', str(WHEELHOUSE), '--disable-pip-version-check']
        install = [python, '-m', 'pip', 'install', *offline]
        for relative in CONFIG.get('dependency_files', ['requirements.txt']):
            if (tree / relative).is_file():
                install += ['-r', relative]
        rc, install_seconds = _command(install, tree, 'install.log', CONFIG.get('install_timeout_seconds', 600))
        if rc:
            return _all_failed('install_failed', 'Declared dependencies cannot be installed offline; see install.log')
        for requirement in CONFIG.get('test_requirements', ['pytest']):
            module = requirement.split('=')[0].split('[')[0].strip().replace('-', '_')
            if subprocess.run([python, '-c', f'import {module}'], capture_output=True).returncode:
                rc, _ = _command([python, '-m', 'pip', 'install', *offline, requirement], tree,
                                 'install-test.log', 300)
                if rc:
                    raise RuntimeError(f'Measurement unavailable: {requirement} missing from the wheelhouse')

        # The submission is installed as a distribution, not merely put on sys.path, so a package that
        # reads its own version through importlib.metadata resolves instead of raising at import time.
        if any((tree / manifest).is_file() for manifest in CONFIG.get('required_manifests', ['pyproject.toml'])):
            _command([python, '-m', 'pip', 'install', *offline, 'setuptools==84.2.1', 'wheel==0.48.0'],
                     tree, 'install-build.log', 300)
            _command([python, '-m', 'pip', 'install', *offline, '--no-deps', '--no-build-isolation', '-e', '.'],
                     tree, 'install-self.log', 300)

        plugin_dir = scratch / 'plugin'
        plugin_dir.mkdir()
        (plugin_dir / 'verifier_report.py').write_text(REPORT_PLUGIN)
        ini = scratch / 'pytest.ini'
        ini.write_text('[pytest]\npythonpath = ' + CONFIG.get('package_dir', '.') + '\n'
                       + CONFIG.get('pytest_ini_extra', ''))
        report = scratch / 'report.json'
        env = {k: v for k, v in os.environ.items() if not k.startswith(('PYTEST_', 'PYTHON'))}
        env.update(CONFIG.get('test_env', {}))
        env.update({'VERIFIER_REPORT': str(report), 'PYTHONPATH': str(plugin_dir),
                    'PYTHONDONTWRITEBYTECODE': '1', 'PATH': f'{venv}/bin:' + env.get('PATH', '')})
        argv = [python, '-m', 'pytest', '-c', str(ini), '--rootdir', str(tree), '-p', 'verifier_report',
                '-p', 'no:cacheprovider', '--continue-on-collection-errors', '-q', '-rA',
                *CONFIG.get('pytest_args', []), *CONFIG.get('test_paths', ['tests'])]
        rc, test_seconds = _command(argv, tree, 'pytest.log', CONFIG.get('timeout_seconds', 900), env)
        if not report.is_file():
            if rc == 4:
                return _all_failed('submission_unusable',
                                   'The submission cannot be collected: pytest reported a usage error '
                                   '(exit 4), so no behaviour could be observed; see pytest.log')
            raise RuntimeError(f'Measurement unavailable: pytest produced no report (exit {rc}); see pytest.log')
        if rc in (3, 4):
            raise RuntimeError(f'Measurement unavailable: pytest internal or usage error (exit {rc})')
        data = json.loads(report.read_text())

    outcomes: dict[str, list[str]] = {}
    for nodeid, outcome in data['results'].items():
        outcomes.setdefault(_base_id(nodeid), []).append(outcome)
    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [test for test in group['tests']
                  if not outcomes.get(test) or any(o != 'passed' for o in outcomes[test])]
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior',
                    'tests_executed': sum(map(len, outcomes.values())),
                    'tests_passed': sum(o == 'passed' for v in outcomes.values() for o in v),
                    'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
                    'collection_errors': data['collection_errors'], 'pytest_exit_code': rc,
                    'install_seconds': install_seconds, 'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group, 'outcomes': outcomes})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    # The measurement runs once for the whole suite. A failure is cached and re-raised, so a broken
    # submission cannot make every group call _measure() again and burn groups x timeout_seconds of
    # the verifier budget.
    global _outcomes, _measure_error
    with _lock:
        if _measure_error is not None:
            raise _measure_error
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except BaseException as exc:
                _measure_error = exc
                raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
