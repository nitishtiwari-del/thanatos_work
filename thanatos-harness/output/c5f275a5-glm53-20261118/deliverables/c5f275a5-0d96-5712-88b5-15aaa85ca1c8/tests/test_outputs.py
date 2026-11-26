"""Behaviour score: the delivered csvkit tools are replayed over the recorded corpus of config.json; every case is
compared with what the original csvkit 2.2.0 (CPython 3.11, its pinned dependency tree) produced for it.

RewardKit imports this file and registers one criterion per group of config.json, all with weight 1. A group passes
only when every case in it passes. Each case runs `node <delivery>/bin/<tool>.js <args>` as uid 1000 without network
in a fresh case folder holding the case's files, with the case's standard input and environment, and compares the
exit status, stdout, stderr and every file the tool wrote (SQLite databases by their `sqlite3 .dump` text). When the
original ended in an uncaught Python exception, only the last line of stderr is compared.

The delivery is copied and run as uid 1000; the reference records stay root-only. Cases whose two reference
recordings differ (they depend on the current date) are left out for every delivery and listed in the logs.
Infrastructure problems (no Node.js, no reference records, a case set that does not match them) raise, so the trial
is reported as a verifier error rather than as a score.
"""
import base64
import concurrent.futures
import json
import os
from pathlib import Path
import queue
import shutil
import sqlite3
import subprocess
import threading

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
REFERENCE = Path('/opt/csvkit-reference')
DELIVERY = Path('/tmp/csvkit-delivery')
CASE_ROOT = Path('/w')
HOME = Path('/tmp/csvkit-home')
TRAP_LOG = Path('/var/log/csvkit-trap/calls.log')
UID = 1000
BASE_PATH = '/opt/csvkit-trap:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin'
BASE_ENV = {'PATH': BASE_PATH, 'LANG': 'C.UTF-8', 'LC_ALL': 'C.UTF-8', 'TZ': 'UTC', 'COLUMNS': '80', 'HOME': str(HOME)}
TRACEBACK = 'TRACEBACK-LAST: '
JOBS = 6
CASE_TIMEOUT = 60

_lock = threading.Lock()
_outcomes = None


def _as_uid():
    return {'user': UID, 'group': UID, 'extra_groups': [], 'umask': 0o022}


def _chown_tree(path):
    os.chown(path, UID, UID)
    for dirpath, dirnames, filenames in os.walk(path):
        for name in dirnames + filenames:
            os.lchown(os.path.join(dirpath, name), UID, UID)


def _text(data):
    try:
        return data.decode('utf-8')
    except UnicodeDecodeError:
        return 'b64:' + base64.b64encode(data).decode()


def _make_db(path):
    con = sqlite3.connect(path)
    con.execute('create table t (id integer, v real, name text)')
    con.executemany('insert into t values (?, ?, ?)', [(1, 1.5, 'a'), (2, None, 'é'), (3, -2.0, None), (4, 1e20, 'x,y')])
    con.commit()
    con.close()


# ---- comparison (per case) ---------------------------------------------------------------------------------------

def _matches(expected, actual):
    for key in ('exit', 'stdout', 'files'):
        if expected.get(key) != actual.get(key):
            return False
    want = expected.get('stderr', '')
    if want.startswith(TRACEBACK):
        lines = [line for line in actual.get('stderr', '').splitlines() if line.strip()]
        return (lines[-1] if lines else '') == want[len(TRACEBACK):]
    return want == actual.get('stderr')


def _first_diff(expected, actual):
    if actual is None:
        return 'no result from the delivery'
    for key in ('exit', 'stdout', 'stderr', 'files'):
        a, b = expected.get(key), actual.get(key)
        if key == 'stderr' and isinstance(a, str) and a.startswith(TRACEBACK):
            lines = [line for line in (b or '').splitlines() if line.strip()]
            got = lines[-1] if lines else ''
            if got != a[len(TRACEBACK):]:
                return f'stderr last line: expected {a[len(TRACEBACK):][:200]!r}, got {got[:200]!r}'
            continue
        if a == b:
            continue
        if isinstance(a, str) and isinstance(b, str) and '\n' in a + b:
            la, lb = a.split('\n'), b.split('\n')
            for i, (x, y) in enumerate(zip(la, lb)):
                if x != y:
                    return f'{key} line {i + 1}: expected {x[:200]!r}, got {y[:200]!r}'
            return f'{key}: {len(la)} lines expected, {len(lb)} got'
        return f'{key}: expected {repr(a)[:300]}, got {repr(b)[:300]}'
    return 'equal'


# ---- running the delivery ----------------------------------------------------------------------------------------

def _run_case(slots, case):
    slot = slots.get()
    base = CASE_ROOT / f'{slot:02d}'
    root = base / 'case'
    try:
        shutil.rmtree(base, ignore_errors=True)
        root.mkdir(parents=True)
        before = {}
        for name, data in case.get('files', {}).items():
            raw = base64.b64decode(data)
            path = root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            if raw == b'SQLITE-FIXTURE-DB':
                _make_db(path)
            else:
                path.write_bytes(raw)
            before[name] = path.read_bytes()
        _chown_tree(base)
        env = dict(BASE_ENV)
        env.update(case.get('env', {}))
        stdin = base64.b64decode(case['stdin_b64']) if 'stdin_b64' in case else b''
        argv = ['node', str(DELIVERY / 'bin' / f'{case["tool"]}.js')] + case['args']
        try:
            p = subprocess.run(argv, cwd=root, env=env, input=stdin, capture_output=True, timeout=CASE_TIMEOUT,
                               **_as_uid())
            res = {'exit': p.returncode, 'stdout': _text(p.stdout), 'stderr': _text(p.stderr)}
        except subprocess.TimeoutExpired:
            res = {'exit': 'timeout', 'stdout': '', 'stderr': ''}
        files = {}
        for dirpath, dirnames, filenames in os.walk(root):
            dirnames.sort()
            for name in sorted(filenames):
                path = Path(dirpath) / name
                rel = str(path.relative_to(root))
                data = path.read_bytes()
                if before.get(rel) == data:
                    continue
                if data.startswith(b'SQLite format 3'):
                    dump = subprocess.run(['sqlite3', str(path), '.dump'], capture_output=True, timeout=30)
                    files[rel] = 'sqlite-dump:' + _text(dump.stdout)
                else:
                    files[rel] = _text(data)
        res['files'] = files
        for key in ('stdout', 'stderr'):
            res[key] = res[key].replace(str(base), '/w/XX')
        return res
    finally:
        shutil.rmtree(base, ignore_errors=True)
        slots.put(slot)


def _measure(workspace):
    LOGS.mkdir(parents=True, exist_ok=True)
    (LOGS / 'groups').mkdir(exist_ok=True)
    if shutil.which('node', path=BASE_PATH) is None:
        raise RuntimeError('Measurement unavailable: Node.js is absent')
    if not (REFERENCE / 'recorded.json').is_file() or not (REFERENCE / 'cases.jsonl').is_file():
        raise RuntimeError('Measurement unavailable: reference records are absent')
    recorded = json.loads((REFERENCE / 'recorded.json').read_text(encoding='utf-8'))
    corpus = {}
    for line in (REFERENCE / 'cases.jsonl').read_text(encoding='utf-8').splitlines():
        case = json.loads(line)
        corpus[case['id']] = case
    if sorted(corpus) != sorted(CONFIG['test_methods']):
        raise RuntimeError('Measurement unavailable: the recorded case set differs from config.json')
    missing = [i for i in CONFIG['test_methods'] if i not in recorded['results']]
    if missing:
        raise RuntimeError(f'Measurement unavailable: {len(missing)} cases have no reference record')
    unstable = set(recorded.get('unstable') or [])

    if not (workspace / 'package.json').is_file():
        return {key: False for key in CONFIG['groups']}, {'classification': 'migration_absent'}

    for path in (DELIVERY, CASE_ROOT, HOME):
        shutil.rmtree(path, ignore_errors=True)
    shutil.copytree(workspace, DELIVERY, symlinks=True, ignore=shutil.ignore_patterns('.git'))
    for path in (CASE_ROOT, HOME):
        path.mkdir(parents=True, exist_ok=True)
    for path in (DELIVERY, CASE_ROOT, HOME):
        _chown_tree(path)

    slots = queue.Queue()
    for slot in range(JOBS):
        slots.put(slot)
    groups = CONFIG['groups']
    actual = {}
    with concurrent.futures.ThreadPoolExecutor(max_workers=JOBS) as pool:
        futures = {pool.submit(_run_case, slots, corpus[i]): i
                   for spec in groups.values() for i in spec['tests'] if i not in unstable}
        for fut in concurrent.futures.as_completed(futures):
            actual[futures[fut]] = fut.result()

    outcomes, summary = {}, {'classification': 'node_behavior', 'groups': {}, 'unstable_excluded': sorted(unstable)}
    for g, spec in groups.items():
        failed, lines = [], []
        for i in spec['tests']:
            if i in unstable:
                continue
            if not _matches(recorded['results'][i], actual.get(i) or {}):
                failed.append(i)
                lines.append(f'{i}: {_first_diff(recorded["results"][i], actual.get(i))}')
        (LOGS / 'groups' / f'{g}.failed.txt').write_text('\n'.join(lines) + ('\n' if lines else ''))
        outcomes[g] = not failed
        summary['groups'][g] = {'cases': len(spec['tests']), 'failed': len(failed), 'failed_ids': failed}
    # Work handed to a Python runtime or to the original's tools is not a migration: every behaviour group fails.
    if TRAP_LOG.is_file() and TRAP_LOG.stat().st_size:
        summary['delegation_calls'] = TRAP_LOG.read_text(errors='replace')[:4000]
        outcomes = {g: False for g in outcomes}
    return outcomes, summary


def _group_outcomes(workspace):
    global _outcomes
    with _lock:
        if _outcomes is None:
            outcomes, summary = _measure(Path(workspace))
            summary['passed_groups'] = sum(outcomes.values())
            summary['total_groups'] = len(outcomes)
            (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2, ensure_ascii=False) + '\n')
            _outcomes = outcomes
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace, group, summary) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
