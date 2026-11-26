"""Behaviour score for the confy Rust to JavaScript migration.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one measurement:

1. each group's hidden node:test file (config.json `hidden_runs`) runs in its own node process against a copy
   of the delivered repository, importing the package by name (confy, confy/basic-toml, confy/yaml, confy/ron),
   so a crash or hang while checking one group costs that group only; the completeness checks read the
   delivered workflow files with the event loader of the reference implementation's YAML module;
2. the delivery's own test/ suite runs against the delivery, then against reference trees (the delivered
   repository with src/ and package.json replaced by the reference implementation): unchanged, and, when that
   passes, with each of the stated seeded faults. A fault is caught only when the run finishes and its JUnit
   report shows a test failing on an assertion or error; a crashed or exited test file, a timeout or a cancelled
   test does not count.

A group passes only when every test in it passes. A missing delivery scores 0 for every group.
Infrastructure problems (no node or npm, a seeded fault that does not apply to the reference) raise
RuntimeError, so the trial is a verifier error rather than a score. A run that crashes, exhausts its heap cap or
exceeds its stated time limit (config.json timeout_seconds per group run and per suite run; node cuts each test
and test file at the same limit) fails every test it did not report as passed. Worst case: 20 group runs of
75 s plus 18 suite runs of 60 s, 2,580 s, plus the judge's 1,800 s stays under the verifier's 5,400 s.
"""
from contextlib import suppress
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile
import threading
import xml.etree.ElementTree as ET

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
HIDDEN_DIR = '.thanatos-verifier'
# The completeness workflow checks import the reference implementation's YAML event loader from here.
YAML_LOADER = 'src/formats/yaml-read.js'
IGNORE = shutil.ignore_patterns('.git', 'node_modules', HIDDEN_DIR)
LIMIT = CONFIG['timeout_seconds']
GRACE = 15
SUITE = 'test/**/*.test.js'

_lock = threading.Lock()
_outcomes: dict | None = None


def _env(home: Path) -> dict:
    env = {k: v for k, v in os.environ.items() if not k.startswith(('XDG_', 'NODE_', 'npm_'))}
    env['HOME'] = str(home)
    return env


def _state(case: ET.Element) -> str:
    """'fail' for a failure or error, 'skip' for a skipped or todo test (neutral), else 'pass'."""
    if case.find('failure') is not None or case.find('error') is not None:
        return 'fail'
    return 'skip' if case.find('skipped') is not None else 'pass'


def _merge(states: list[str]) -> str:
    return 'fail' if 'fail' in states else 'pass' if 'pass' in states else 'skip'


def _junit(report: Path) -> tuple[dict, dict]:
    """({test name: 'pass' | 'fail' | 'skip'}, {suite name: passed}); a test with subtests or a describe block is a
    suite, which passes when none of its tests failed and at least one passed."""
    tests: dict[str, bool] = {}
    suites: dict[str, bool] = {}
    if not report.is_file() or not report.stat().st_size:
        return tests, suites
    try:
        root = ET.parse(report).getroot()
    except ET.ParseError:
        return tests, suites
    for case in root.iter('testcase'):
        key = case.attrib.get('name', '')
        tests[key] = _merge([tests[key], _state(case)]) if key in tests else _state(case)
    for suite in root.iter('testsuite'):
        states = [_state(c) for c in suite.iter('testcase')]
        ok = suite.attrib.get('failures', '0') == '0' and _merge(states) == 'pass' if states else False
        key = suite.attrib.get('name', '')
        suites[key] = suites.get(key, True) and ok
    return tests, suites


def _caught(report: Path) -> bool:
    """True when a test (not a whole test file) failed on an assertion or error."""
    try:
        root = ET.parse(report).getroot()
    except (OSError, ET.ParseError):
        return False
    for case in root.iter('testcase'):
        failure = case.find('failure')
        name = case.attrib.get('name', '')
        file_level = name.startswith('test/') and name.endswith('.test.js')
        if failure is not None and failure.attrib.get('type') == 'testCodeFailure' and not file_level:
            return True
    return False


def _node_test(cwd: Path, files: list[str], home: Path, name: str, run_limit: int) -> tuple[dict, dict, int | None]:
    """Runs node --test in its own process group; returns (tests, suites, exit code or None when cut)."""
    report = LOGS / f'{name}.xml'
    report.unlink(missing_ok=True)
    # Bounded by --test-timeout and the process-group kill below; Node 22 then still reports every finished test.
    argv = ['node', '--max-old-space-size=2048', '--test', '--test-concurrency=1',
            f'--test-timeout={LIMIT * 1000}', '--test-reporter=spec', '--test-reporter-destination=stdout',
            '--test-reporter=junit', f'--test-reporter-destination={report}', *files]
    with (LOGS / f'{name}.log').open('w') as log:
        proc = subprocess.Popen(argv, cwd=cwd, env=_env(home), stdin=subprocess.DEVNULL, stdout=log,
                                stderr=subprocess.STDOUT, start_new_session=True)
        try:
            code = proc.wait(timeout=run_limit)
        except subprocess.TimeoutExpired:
            code = None
        # Whatever the run left behind (or the whole run, when it was cut) must not outlive it.
        with suppress(ProcessLookupError):
            os.killpg(proc.pid, signal.SIGKILL)
        proc.wait()
    tests, suites = _junit(report)
    return tests, suites, code


def _fresh_home(scratch: Path, label: str) -> Path:
    home = scratch / f'home-{label}'
    home.mkdir()
    home.chmod(0o755)
    return home


def _remove(path: Path) -> None:
    if path.is_symlink() or path.is_file():
        path.unlink()
    elif path.is_dir():
        shutil.rmtree(path)


def _summary(data: dict) -> None:
    (LOGS / 'native-summary.json').write_text(json.dumps(data, indent=2) + '\n')


def _seeded(text: str, mutant: dict | None, rel: str) -> str:
    if not mutant or rel != mutant['file']:
        return text
    if text.count(mutant['find']) != 1:
        raise RuntimeError(f"Measurement unavailable: seeded fault {mutant['id']} does not apply")
    return text.replace(mutant['find'], mutant['replace'])


def _ported(workspace: Path, scratch: Path) -> dict:
    out = {t: False for t in CONFIG['groups']['ported_tests']['tests']}
    for mutant in CONFIG['mutants']:
        _seeded(CONFIG['reference_files'][mutant['file']], mutant, mutant['file'])
    if not (workspace / 'test').is_dir():
        return out

    def run(tree: Path, label: str) -> tuple[dict, dict, int | None]:
        result = _node_test(tree, [SUITE], _fresh_home(scratch, label), f'ported-{label}', LIMIT)
        shutil.rmtree(tree)
        return result

    def reference_tree(label: str, mutant: dict | None) -> Path:
        # The delivered repository with only src/ and package.json replaced by the reference implementation.
        tree = scratch / f'ref-{label}'
        shutil.copytree(workspace, tree, ignore=IGNORE, symlinks=True)
        _remove(tree / 'src')
        _remove(tree / 'package.json')
        for rel, text in CONFIG['reference_files'].items():
            target = tree / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(_seeded(text, mutant, rel))
        return tree

    names = CONFIG['ported_test_names']
    own_tree = scratch / 'own'
    shutil.copytree(workspace, own_tree, ignore=IGNORE, symlinks=True)
    own, own_suites, code = run(own_tree, 'own')
    # Skipped and todo tests are neutral; every other test must pass and every stated name must be a passing
    # test or suite.
    out['ported_tests/own_suite_names_pass'] = (
        code == 0 and 'pass' in own.values() and 'fail' not in own.values()
        and all(own.get(n) == 'pass' or own_suites.get(n) is True for n in names))
    detail = {'own': {'exit_code': code, 'tests': own, 'suites': own_suites}}

    base, _, code = run(reference_tree('baseline', None), 'baseline')
    baseline_ok = code == 0 and 'pass' in base.values() and 'fail' not in base.values()
    out['ported_tests/reference_baseline_passes'] = baseline_ok
    detail['reference'] = {'exit_code': code, 'tests': base}
    if baseline_ok:
        # A seeded fault counts as caught only by a suite that passes on the unchanged reference.
        for mutant in CONFIG['mutants']:
            res, _, code = run(reference_tree(mutant['id'], mutant), mutant['id'])
            caught = code is not None and _caught(LOGS / f"ported-{mutant['id']}.xml")
            out[f"ported_tests/catches_{mutant['id']}"] = caught
            detail[mutant['id']] = {'exit_code': code, 'caught': caught, 'tests': res}
    (LOGS / 'ported-detail.json').write_text(json.dumps(detail, indent=1) + '\n')
    return out


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which('node') is None or shutil.which('npm') is None:
        raise RuntimeError('Measurement unavailable: the Node.js toolchain is absent')
    if not (workspace / 'package.json').is_file() or not any((workspace / 'src').rglob('*.js')):
        _summary({'classification': 'migration_absent', 'reason': 'no package.json or no JavaScript under src/'})
        return {key: False for key in CONFIG['groups']}

    passed, runs = {}, {}
    with tempfile.TemporaryDirectory(prefix='confy-verifier-') as tmp:
        scratch = Path(tmp)
        scratch.chmod(0o755)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, ignore=IGNORE, symlinks=True)
        hidden = tree / HIDDEN_DIR
        hidden.mkdir()
        for rel, text in CONFIG['source_files'].items():
            (hidden / rel).write_text(text)
        # Outside the delivered tree (`tree/.thanatos-verifier/../../reference`), so no delivered tool sees it.
        reference = scratch / 'reference'
        for rel, text in CONFIG['reference_files'].items():
            if rel.startswith('src/'):
                (reference / rel).parent.mkdir(parents=True, exist_ok=True)
                (reference / rel).write_text(text + ('\nexport { Loader }\n' if rel == YAML_LOADER else ''))
        (reference / 'package.json').write_text('{"type": "module"}\n')
        # Agent-written files may be mode 0600; the path checks run a child process as an unprivileged uid.
        subprocess.run(['chmod', '-R', 'a+rX', str(scratch)], check=True)

        for group, file in CONFIG['hidden_runs'].items():
            tests, _, code = _node_test(tree, [f'{HIDDEN_DIR}/{file}'], _fresh_home(scratch, group),
                                        f'hidden-{group}', LIMIT + GRACE)
            for test_id in CONFIG['groups'][group]['tests']:
                passed[test_id] = tests.get(test_id) == 'pass'
            runs[group] = {'exit_code': code, 'cut': code is None, 'reported': len(tests)}
        passed.update(_ported(Path(workspace), scratch))

    groups, failed = {}, {}
    for key, group in CONFIG['groups'].items():
        bad = [t for t in group['tests'] if not passed.get(t)]
        groups[key] = not bad
        failed[key] = bad[:20]
    _summary({'classification': 'native_behavior', 'hidden_runs': runs,
              'tests_total': len(passed), 'tests_passed': sum(passed.values()),
              'groups_passed': sum(groups.values()), 'groups_total': len(groups),
              'failed_tests': failed})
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
