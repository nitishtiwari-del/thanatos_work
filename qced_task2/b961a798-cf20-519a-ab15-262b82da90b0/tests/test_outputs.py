"""Behaviour score for the Spring Boot to Quarkus migration of microservice-api-spring-boot.

RewardKit imports this file and registers one equally weighted criterion per group in config.json. The delivered
repository is built once offline; every request sequence of config.json `cases` (one per behaviour area) then starts
its own fresh application process (fresh in-memory database), sends its cases over raw sockets to port 8098 and
compares the normalised answers with the answers the original Spring Boot application gives to the same requests. The test-suite groups run the
delivered suite with `mvn -o test` once unchanged and once per seeded fault. Every group writes its failing case ids
to /logs/verifier/native-summary.json.

A delivery that does not build or start fails the affected groups. A missing toolchain or offline repository raises
RuntimeError, so the trial is a verifier error rather than a score.
"""
import json
import os
import re
import shutil
import signal
import socket
import subprocess
import tempfile
import threading
import time
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
M2 = Path('/opt/m2/repository/io/quarkus/platform/quarkus-bom/3.15.1')
PORT = 8098
START_TIMEOUT = 60
REQUEST_TIMEOUT = 5
SKIP_DIRS = {'.git', 'target', 'node_modules'}
TIMESTAMP = re.compile(r'^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}\+00:00$')
HTML_DATE = re.compile(r"<div id='created'>([A-Z][a-z]{2} [A-Z][a-z]{2} \d{2} \d{2}:\d{2}:\d{2} [A-Z]{2,5} \d{4})</div>")
SECURITY_HEADERS = ('cache-control', 'pragma', 'expires', 'x-content-type-options', 'x-frame-options',
                    'x-xss-protection', 'strict-transport-security')
SET_HEADERS = {'access-control-allow-methods', 'access-control-allow-headers', 'access-control-expose-headers'}

_lock = threading.Lock()
_outcomes = None


# ---------------------------------------------------------------- HTTP over raw sockets

def _request(case, saved):
    path = case['path'].replace('{id}', str(saved.get('id', '{id}')))
    lines = [f"{case['method']} {path} HTTP/1.1"]
    if not any(name.lower() == 'host' for name, _ in case.get('headers', [])):
        lines.append('Host: localhost:8098')
    for name, value in case.get('headers', []):
        lines.append(f'{name}: {value}')
    body = case.get('body', '').encode()
    if body or case['method'] in ('POST', 'PUT', 'PATCH'):
        lines.append(f'Content-Length: {len(body)}')
    lines.append('Connection: close')
    raw = ('\r\n'.join(lines) + '\r\n\r\n').encode('latin-1') + body
    if 'raw' in case:
        # A request written byte for byte (latin-1 text), for request lines and framing the structured form cannot express.
        raw = case['raw'].replace('{id}', str(saved.get('id', '{id}'))).encode('latin-1')
    chunks = []
    try:
        with socket.create_connection(('127.0.0.1', PORT), timeout=REQUEST_TIMEOUT) as sock:
            sock.settimeout(REQUEST_TIMEOUT)
            sock.sendall(raw)
            deadline = time.monotonic() + REQUEST_TIMEOUT
            while time.monotonic() < deadline:
                data = sock.recv(65536)
                if not data:
                    break
                chunks.append(data)
    except OSError as exc:
        if not chunks:
            return {'error': f'connection: {exc.__class__.__name__}'}
    return _parse(b''.join(chunks), case['method'])


def _parse(data, method):
    head, sep, rest = data.partition(b'\r\n\r\n')
    if not sep:
        return {'error': 'incomplete response'}
    lines = head.decode('latin-1').split('\r\n')
    parts = lines[0].split(' ')
    if len(parts) < 2 or not parts[1].isdigit():
        return {'error': 'bad status line'}
    headers = []
    for line in lines[1:]:
        name, _, value = line.partition(':')
        headers.append((name.strip().lower(), value.strip()))
    names = {n for n, _ in headers}
    if method == 'HEAD':
        body = b''
    elif 'chunked' in ','.join(v.lower() for n, v in headers if n == 'transfer-encoding'):
        body = _dechunk(rest)
    elif 'content-length' in names:
        length = int(next(v for n, v in headers if n == 'content-length'))
        body = rest[:length]
    else:
        body = rest
    return {'status': int(parts[1]), 'headers': headers, 'body': body.decode('utf-8', 'replace')}


def _dechunk(rest):
    out = b''
    while rest:
        size_line, _, rest = rest.partition(b'\r\n')
        try:
            size = int(size_line.split(b';')[0].strip() or b'0', 16)
        except ValueError:
            break
        if size == 0:
            break
        out += rest[:size]
        rest = rest[size + 2:]
    return out


# ---------------------------------------------------------------- normalisation

def _values(resp, name):
    return [v for n, v in resp['headers'] if n == name]


def _media(value):
    if value is None:
        return None
    parts = [p.strip() for p in value.split(';') if p.strip()]
    out = [parts[0].lower()] if parts else ['']
    for param in parts[1:]:
        key, _, val = param.partition('=')
        out.append(f'{key.strip().lower()}={val.strip().strip(chr(34)).lower()}')
    return ';'.join(out)


def _token_set(values):
    if not values:
        return None
    return sorted({t.strip().lower() for v in values for t in v.split(',') if t.strip()})


def _walk(node, saved):
    if isinstance(node, list) and all(isinstance(p, tuple) and len(p) == 2 for p in node) and node:
        out = []
        for key, value in node:
            if key == 'timestamp' and isinstance(value, str):
                value = '<timestamp>' if TIMESTAMP.match(value) else f'<bad-timestamp {value}>'
            elif key == 'id' and isinstance(value, int) and value == saved.get('id'):
                value = '<id>'
            else:
                value = _walk(value, saved)
            out.append([key, value])
        return {'__pairs__': out}
    if isinstance(node, list):
        return [_walk(v, saved) for v in node]
    return node


def _json_body(text, saved):
    try:
        parsed = json.loads(text, object_pairs_hook=lambda pairs: [tuple(p) for p in pairs])
    except ValueError:
        return None
    if isinstance(parsed, int) and not isinstance(parsed, bool) and parsed == saved.get('id'):
        return '<id>'
    return _walk(parsed, saved)


def _unordered(node):
    if isinstance(node, dict) and '__pairs__' in node:
        return {k: _unordered(v) for k, v in node['__pairs__']}
    if isinstance(node, list):
        return [_unordered(v) for v in node]
    return node


def _body(text, saved, ordered=True):
    parsed = _json_body(text, saved) if text.strip() else None
    if parsed is not None:
        return parsed if ordered else _unordered(parsed)
    match = HTML_DATE.search(text)
    if match:
        text = text.replace(match.group(1), '<date>')
    return text


def observe(resp, compare, saved):
    """Reduces a response to the fields one case compares."""
    if 'error' in resp:
        return {'error': resp['error']}
    out = {}
    for key in compare:
        if key == 'status':
            out[key] = resp['status']
        elif key == 'allow':
            out[key] = _token_set(_values(resp, 'allow'))
        elif key == 'content_type':
            values = _values(resp, 'content-type')
            out[key] = _media(values[0]) if values else None
        elif key == 'body':
            out[key] = _body(resp['body'], saved, ordered=True)
        elif key == 'json':
            out[key] = _body(resp['body'], saved, ordered=False)
        elif key == 'location':
            out[key] = _values(resp, 'location') or None
        elif key == 'www_authenticate':
            values = _values(resp, 'www-authenticate')
            out[key] = [re.sub(r'^\S+', lambda m: m.group(0).lower(), v) for v in values] or None
        elif key == 'security_headers':
            out[key] = {name: ', '.join(_values(resp, name)) for name in SECURITY_HEADERS if _values(resp, name)}
        elif key == 'cors':
            cors = {}
            for name in sorted({n for n, _ in resp['headers'] if n.startswith('access-control-')}):
                vals = _values(resp, name)
                cors[name] = _token_set(vals) if name in SET_HEADERS else ', '.join(vals)
            cors['vary'] = _token_set(_values(resp, 'vary'))
            out[key] = cors
        else:
            raise RuntimeError(f'unknown comparison {key}')
    return out


# ---------------------------------------------------------------- application lifecycle

def _command(argv, cwd, log, timeout, env=None):
    with open(log, 'w') as handle:
        try:
            proc = subprocess.run(argv, cwd=cwd, stdout=handle, stderr=subprocess.STDOUT, timeout=timeout,
                                  env=env, start_new_session=True)
            return proc.returncode
        except subprocess.TimeoutExpired:
            handle.write(f'\n[verifier] timed out after {timeout}s\n')
            return None


def _port_open():
    try:
        with socket.create_connection(('127.0.0.1', PORT), timeout=1):
            return True
    except OSError:
        return False


def _wait_port_free():
    deadline = time.monotonic() + 30
    while _port_open() and time.monotonic() < deadline:
        time.sleep(0.5)
    if _port_open():
        raise RuntimeError('Measurement unavailable: port 8098 stays busy between application runs')


def run_cases(start_argv, cwd, cases, log):
    """Starts a fresh application process, sends the cases in order and returns their observations."""
    _wait_port_free()
    with open(log, 'w') as handle:
        proc = subprocess.Popen(start_argv, cwd=cwd, stdout=handle, stderr=subprocess.STDOUT,
                                start_new_session=True)
    try:
        deadline = time.monotonic() + START_TIMEOUT
        while time.monotonic() < deadline and proc.poll() is None and not _port_open():
            time.sleep(0.5)
        if not _port_open():
            return {case['id']: {'error': 'application did not start on port 8098'} for case in cases}
        saved = {}
        observed = {}
        for case in cases:
            resp = _request(case, saved)
            if case.get('save') == 'id' and 'error' not in resp:
                try:
                    saved.setdefault('id', int(resp['body'].strip()))
                except ValueError:
                    pass
            observed[case['id']] = observe(resp, case['compare'], saved)
        return observed
    finally:
        try:
            os.killpg(proc.pid, signal.SIGTERM)
            proc.wait(timeout=15)
        except (ProcessLookupError, subprocess.TimeoutExpired):
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            proc.wait()


# ---------------------------------------------------------------- repository checks

def _text_files(tree):
    for path in sorted(tree.rglob('*')):
        rel = path.relative_to(tree)
        if any(part in SKIP_DIRS for part in rel.parts) or not path.is_file():
            continue
        try:
            yield rel, path.read_text('utf-8')
        except (UnicodeDecodeError, OSError):
            continue


def _static_checks(tree, built):
    spec = CONFIG['static']
    results = {}
    hits = []
    for rel, text in _text_files(tree):
        for allowed in spec['allowed_texts']:
            text = text.replace(allowed, '')
        hits += [f'{rel}: {token}' for token in spec['forbidden_tokens'] if token in text]
    results['static:no_source_stack_text'] = (not hits, hits[:20])
    gone = [p for p in spec['removed_files'] if (tree / p).exists()]
    results['static:source_stack_files_removed'] = (not gone, gone)
    lib = tree / 'target/quarkus-app/lib'
    jars = sorted(p.name for p in lib.rglob('*.jar')) if lib.is_dir() else []
    spring = [j for j in jars if 'springframework' in j or j.startswith('spring-')]
    core = 'io.quarkus.quarkus-core-3.15.1.jar' in jars
    results['static:quarkus_build'] = (built and core and not spring,
                                       {'built': built, 'quarkus_core_3_15_1': core, 'spring_libraries': spring})
    return results


# ---------------------------------------------------------------- absent migration: Spring really runs

def _carries_spring(jar):
    """Whether a jar holds Spring Framework or Spring Boot classes."""
    try:
        with zipfile.ZipFile(jar) as archive:
            return any(name.startswith(('org/springframework/', 'BOOT-INF/')) for name in archive.namelist())
    except (zipfile.BadZipFile, OSError):
        return False


def _trap_carried_jars(tree):
    """Replaces every Spring-carrying jar shipped inside the delivered tree with a stub that cannot run, so that a
    delivery cannot hand its work to the old application by running a carried jar by path. Returns the replaced paths."""
    replaced = []
    for path in sorted(tree.rglob('*.jar')):
        rel = path.relative_to(tree)
        if any(part in SKIP_DIRS for part in rel.parts) or not path.is_file():
            continue
        if _carries_spring(path):
            path.write_text('trap: the Spring application is not available to the delivery\n')
            replaced.append(str(rel))
    return replaced


def _spring_on_runtime(tree):
    """Spring libraries on the runtime classpath of the built Quarkus application (not a mention in a manifest)."""
    app = tree / 'target/quarkus-app'
    return sorted(str(p.relative_to(tree)) for p in app.rglob('*.jar') if _carries_spring(p)) if app.is_dir() else []


# ---------------------------------------------------------------- test-suite group

def _surefire(tree):
    cases = {}
    for report in sorted((tree / 'target/surefire-reports').glob('TEST-*.xml')):
        try:
            root = ET.parse(report).getroot()
        except ET.ParseError:
            continue
        for case in root.iter('testcase'):
            name = f"{case.get('classname')}.{case.get('name')}"
            bad = any(case.find(tag) is not None for tag in ('failure', 'error', 'skipped'))
            cases[name] = not bad
    return cases


def _suite(tree):
    """Runs the delivered suite once unchanged and once per seeded fault.

    A fault counts as caught when its run exits non-zero and at least one test that passed in the unchanged run fails.
    """
    suite = CONFIG['suite']
    fault_dir = tree / suite['fault_source_dir']
    fault_dir.mkdir(parents=True, exist_ok=True)
    for name, source in CONFIG['source_files'].items():
        (fault_dir / name).write_text(source)
    env = {k: v for k, v in os.environ.items() if k != suite['fault_variable']}
    results = {}
    runs = {}
    rc = _command(['mvn', '-o', '-B', '-ntp', 'test'], tree, LOGS / 'suite-clean.log', suite['run_timeout'], env)
    reported = _surefire(tree)
    runs['clean'] = {'exit': rc, 'tests': reported}
    for test_id, name in suite['ported_tests'].items():
        results[test_id] = (reported.get(name) is True, 'passed' if reported.get(name) else
                            ('failed' if name in reported else 'not run'))
    results['suite:clean_run_passes'] = (rc == 0 and bool(reported) and all(reported.values()),
                                         {'exit': rc, 'failed': [n for n, ok in reported.items() if not ok]})
    passed_clean = {n for n, ok in reported.items() if ok}
    for fault in suite['faults']:
        shutil.rmtree(tree / 'target/surefire-reports', ignore_errors=True)
        fenv = dict(env, **{suite['fault_variable']: fault['name']})
        rc = _command(['mvn', '-o', '-B', '-ntp', 'test'], tree, LOGS / f"suite-fault-{fault['name']}.log",
                      suite['run_timeout'], fenv)
        newly_failed = sorted(n for n, ok in _surefire(tree).items() if not ok and n in passed_clean)
        runs[f"fault-{fault['name']}"] = {'exit': rc, 'newly_failed': newly_failed}
        results[fault['id']] = (rc is not None and rc != 0 and bool(newly_failed),
                                {'exit': rc, 'newly_failed': newly_failed[:10]})
    return results, runs


# ---------------------------------------------------------------- measurement

def _absent(reason):
    (LOGS / 'native-summary.json').write_text(json.dumps({'classification': 'migration_absent', 'reason': reason},
                                                         indent=2) + '\n')
    return {key: False for key in CONFIG['groups']}


def _measure(workspace):
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which('mvn') is None or shutil.which('java') is None:
        raise RuntimeError('Measurement unavailable: JDK or Maven is absent')
    if not M2.is_dir():
        raise RuntimeError('Measurement unavailable: the offline Quarkus 3.15.1 repository is absent')
    if not (workspace / 'pom.xml').is_file():
        return _absent('no pom.xml in the delivered repository')

    with tempfile.TemporaryDirectory(prefix='quarkus-verifier-') as scratch:
        tree = Path(scratch) / 'tree'
        shutil.copytree(workspace, tree, symlinks=True,
                        ignore=shutil.ignore_patterns('target', '.git', 'node_modules'))
        subprocess.run(['chmod', '-R', 'a+rwX', str(tree)], check=False)
        trapped = _trap_carried_jars(tree)
        build_rc = _command(['mvn', '-o', '-B', '-ntp', 'package', '-DskipTests'], tree, LOGS / 'build.log', 900)
        jar = tree / 'target/quarkus-app/quarkus-run.jar'
        built = build_rc == 0 and jar.is_file()
        runtime_spring = _spring_on_runtime(tree) if built else []
        if runtime_spring:
            return _absent(f'the built application runs Spring: {runtime_spring[:5]}')
        start = ['java', '-jar', str(jar)]

        case_results = {}
        details = {}
        for segment, cases in CONFIG['cases'].items():
            if built:
                observed = run_cases(start, tree, cases, LOGS / f'app-{segment}.log')
            else:
                observed = {c['id']: {'error': 'build failed'} for c in cases}
            for case in cases:
                # A setup case (the user creation a segment needs for its {id}) is sent but not graded here: the
                # creation answer itself is graded once, by pre:create_user in preserved_behaviour.
                if case.get('setup'):
                    continue
                ok = observed[case['id']] == case['expect']
                case_results[case['id']] = (ok, None if ok else {'expected': case['expect'],
                                                                 'observed': observed[case['id']]})
        case_results.update(_static_checks(tree, built))
        if built:
            suite_results, details['suite_runs'] = _suite(tree)
        else:
            suite_results = {t: (False, 'build failed') for g in CONFIG['groups'].values()
                             for t in g['tests'] if t.startswith('suite:')}
        case_results.update(suite_results)

    expected = set(CONFIG['test_methods'])
    if set(case_results) != expected:
        raise RuntimeError(f'Measurement unavailable: case set mismatch: missing={sorted(expected - set(case_results))}'
                           f' unexpected={sorted(set(case_results) - expected)}')
    groups = {}
    failed = {}
    for key, group in CONFIG['groups'].items():
        failed[key] = [t for t in group['tests'] if not case_results[t][0]]
        groups[key] = not failed[key]
    mismatches = {t: info for t, (ok, info) in case_results.items() if not ok}
    (LOGS / 'native-summary.json').write_text(json.dumps({
        'classification': 'native_behavior', 'build_exit_code': build_rc, 'built': built,
        'groups_passed': sum(groups.values()), 'groups_total': len(groups),
        'cases_total': len(case_results), 'cases_passed': sum(ok for ok, _ in case_results.values()),
        'failed_cases': failed}, indent=2) + '\n')
    (LOGS / 'mismatches.json').write_text(json.dumps({'mismatches': mismatches, **details}, indent=2) + '\n')
    return groups


def _group_outcomes(workspace):
    """The group outcomes, measured once. test.sh scores behaviour first and then, only when a group passed, runs the
    blended reward with the judge; BEHAVIOUR_OUTCOMES_CACHE (a verifier-private temp file test.sh names) carries the
    first run's outcomes into the second, so the delivery is measured exactly once and both runs see the same result."""
    global _outcomes
    with _lock:
        if _outcomes is None:
            cache = os.environ.get('BEHAVIOUR_OUTCOMES_CACHE')
            if cache and Path(cache).is_file():
                cached = json.loads(Path(cache).read_text())
                if not isinstance(cached, dict) or set(cached) != set(CONFIG['groups']) \
                        or not all(isinstance(v, bool) for v in cached.values()):
                    raise RuntimeError(f'Measurement unavailable: behaviour cache {cache} does not match config.json')
                _outcomes = cached
            else:
                _outcomes = _measure(Path(workspace))
                if cache:
                    Path(cache).write_text(json.dumps(_outcomes))
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
