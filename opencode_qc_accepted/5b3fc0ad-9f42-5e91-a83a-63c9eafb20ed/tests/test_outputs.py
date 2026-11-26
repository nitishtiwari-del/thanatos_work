"""Behaviour score for the migration of the Apache Tika server from Apache CXF (JAX-RS) to Spring Boot 3.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every request listed by it is answered as the original answered it.

Every group is differential. config.json `corpus` holds the requests: method, path, headers and body (a test
document of the Apache Tika repository at the base commit, text, raw bytes or a multipart form), each with the
server configuration it is sent to. When the verifier image is built, `--record` starts the ORIGINAL server (the
CXF tika-server-standard jar built from the base commit) once per configuration, replays the corpus twice and
stores the normalised answers in a root-only directory; the original jar is not in the final image. At grading
time `--measure` builds the delivered tika-server offline as the unprivileged grader user, starts the delivered
jar the same way for each configuration, also as that user, and replays the corpus. A request passes when its
normalised answer equals the recorded one (see normalize(): status, the graded headers, the body; JSON as JSON,
archives by entries, gzip decompressed; stack trace frames and per-run values left out; 5xx by status only). A
request that takes longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other requests keep running.

test.sh scores an absent migration 0 before RewardKit runs, when `--measure` exits 10: the server jar does not
build (also not once more without the server modules' test sources), or a delivered server JVM loaded an Apache CXF class (every JVM the delivered server starts logs its class
loading). Problems of the grader itself (a missing tool or recording, a crash of the replay) raise, so the trial is
reported as a verifier error rather than as a score; a measurement is made once for all groups.
"""
import base64
import concurrent.futures
import gzip
import hashlib
import http.client
import io
import json
import os
import pwd
import re
import shutil
import signal
import socket
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
import zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('TIKA_GRADER_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RECORDINGS = Path(os.environ.get('TIKA_RECORDINGS', '/opt/tika-recordings'))
DOCS = Path(os.environ.get('TIKA_DOCS', '/opt/tika-corpus/docs'))
SERVER_CONFIGS = HERE / 'configs'
ORIGINAL_JAR = Path(os.environ.get('TIKA_ORIGINAL_JAR', '/opt/tika-original/tika-server-standard-3.3.3.jar'))
RUN_USER = 'grader'
RUNNER = CONFIG['runner']
# Per-request wall-clock timeout (seconds) at grading time. A request that does not complete in time counts as that
# request failing (a timeout never matches a recording) and only the groups that list it fail; the other requests
# keep running. Overridable via VERIFIER_TEST_TIMEOUT; defaults to the runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
JAR = 'tika-server/tika-server-standard/target/tika-server-standard-3.3.3.jar'
CXF_PREFIX = 'org.apache.cxf.'


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['corpus']['data']))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


# ------------------------------------------------------------------------------------------------ requests

_doc_cache = {}
_doc_lock = threading.Lock()


def doc(name):
    with _doc_lock:
        if name not in _doc_cache:
            _doc_cache[name] = (DOCS / name).read_bytes()
        return _doc_cache[name]


def body_bytes(body):
    if body is None:
        return b''
    if 'doc' in body:
        data = doc(body['doc'])
        return data[:body['truncate']] if 'truncate' in body else data
    if 'raw' in body:
        return base64.b64decode(body['raw'])
    if 'text' in body:
        return body['text'].encode(body.get('charset', 'utf-8'))
    if 'multipart' in body:
        spec = body['multipart']
        out = io.BytesIO()
        for part in spec['parts']:
            out.write(b'--' + spec['boundary'].encode() + b'\r\n')
            for k, v in part.get('headers', []):
                out.write(f'{k}: {v}\r\n'.encode('utf-8'))
            out.write(b'\r\n')
            out.write(body_bytes(part.get('body')))
            out.write(b'\r\n')
        out.write(b'--' + spec['boundary'].encode() + b'--' + spec.get('epilogue', '\r\n').encode())
        return out.getvalue()
    raise Unavailable(f'unknown request body {sorted(body)}')


def send(case, port, timeout):
    """Sends one request exactly as recorded (no implicit headers besides Host and Content-Length)."""
    data = body_bytes(case.get('body'))
    if case.get('gzip'):
        data = gzip.compress(data, mtime=0)
    conn = http.client.HTTPConnection('127.0.0.1', port, timeout=timeout)
    try:
        conn.putrequest(case['method'], case['path'], skip_host=True, skip_accept_encoding=True)
        if case['method'].upper() == 'HEAD':
            conn._method = 'HEAD'  # a lower-case "head" has no body either
        conn.putheader('Host', f'127.0.0.1:{port}')
        for k, v in case.get('headers', []):
            conn.putheader(k, v)
        if data or case['method'] in ('PUT', 'POST'):
            conn.putheader('Content-Length', str(len(data)))
        conn.endheaders()
        if data:
            conn.send(data)
        resp = conn.getresponse()
        raw = resp.read() if case['method'].upper() != 'HEAD' else b''
        return {'status': resp.status, 'headers': [(k.lower(), v) for k, v in resp.getheaders()], 'body': raw}
    except (socket.timeout, TimeoutError):
        return {'status': 'timeout', 'headers': [], 'body': b''}
    except (OSError, http.client.HTTPException) as e:
        return {'status': 'connection: ' + type(e).__name__, 'headers': [], 'body': b''}
    finally:
        conn.close()


# ------------------------------------------------------------------------------------------------ normalising

KEPT_HEADERS = ('content-type', 'allow', 'content-encoding', 'content-disposition', 'vary')
TIME_KEYS = ('X-TIKA:parse_time_millis',)
# the /status answer: how long since the last parse and how many files so far depend on timing and request order
STATUS_KEYS = ('millis_since_last_parse_started', 'files_processed')
# values that differ on every run: temporary file names, object hash codes and the file times image parsers report
VOLATILE = [(re.compile(r'apache-tika-\d+\.(\w+)'), r'apache-tika-<n>.\1'), (re.compile(r'@[0-9a-f]{4,8}\b'), '@<hash>'),
            (re.compile(r'\w{3} \w{3} \d\d \d\d:\d\d:\d\d [+-]\d\d:\d\d \d{4}'), '<file-time>')]
FRAME = re.compile(r'\t(at |\.\.\. \d+ more)')
UUID_PREFIX = re.compile(r'^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}-')


def strip_frames(text):
    """Text without stack trace frames (exception lines and causes stay) and with per-run values replaced."""
    for pattern, repl in VOLATILE:
        text = pattern.sub(repl, text)
    if '\tat ' not in text:
        return text
    return '\n'.join(line for line in text.split('\n') if not FRAME.match(line))


def norm_json(obj):
    if isinstance(obj, str):
        return strip_frames(obj)
    if isinstance(obj, dict):
        volatile = TIME_KEYS + (STATUS_KEYS if 'millis_since_last_parse_started' in obj else ())
        return {k: ('<t>' if k in volatile else norm_json(v)) for k, v in obj.items()}
    if isinstance(obj, list):
        return [norm_json(v) for v in obj]
    return obj


def archive_entry(name, data):
    """The text and metadata entries of /unpack/all can carry stack traces; they are compared without frames."""
    if name in ('__TEXT__', '__METADATA__'):
        return strip_frames(data.decode('utf-8', errors='replace')).encode('utf-8')
    return data


def archive(body, ctype):
    entries = []
    try:
        if 'zip' in ctype:
            with zipfile.ZipFile(io.BytesIO(body)) as z:
                for i in z.infolist():
                    d = archive_entry(i.filename, z.read(i))
                    entries.append([UUID_PREFIX.sub('<uuid>-', i.filename), i.compress_type, len(d), hashlib.sha256(d).hexdigest()])
        else:
            with tarfile.open(fileobj=io.BytesIO(body)) as t:
                for m in t.getmembers():
                    f = t.extractfile(m)
                    d = archive_entry(m.name, f.read() if f else b'')
                    entries.append([UUID_PREFIX.sub('<uuid>-', m.name), m.type.decode(), len(d), hashlib.sha256(d).hexdigest()])
    except Exception as err:  # noqa: BLE001 - an archive that cannot be read is itself the answer compared
        return {'unreadable': type(err).__name__, 'sha': hashlib.sha256(body).hexdigest()}
    return {'entries': entries}


def normalize(resp):
    """The compared form of one answer: status, the graded headers by name, and the body."""
    status = resp['status']
    if not isinstance(status, int):
        return {'status': status}
    if status >= 500:
        return {'status': status}
    headers = sorted([k, v] for k, v in resp['headers'] if k in KEPT_HEADERS or k.startswith('access-control-'))
    body = resp['body']
    ctype = next((v for k, v in resp['headers'] if k == 'content-type'), '')
    enc = next((v for k, v in resp['headers'] if k == 'content-encoding'), '')
    if 'gzip' in enc and body:
        try:
            body = gzip.decompress(body)
        except OSError:
            pass
    out = {'status': status, 'headers': headers}
    if ctype.startswith(('application/zip', 'application/x-tar')) and status == 200:
        out['body'] = archive(body, ctype)
        return out
    text = body.decode('utf-8', errors='replace')
    if ctype.startswith('application/json') or text[:1] in '[{' and status == 200:
        try:
            out['body'] = {'json': norm_json(json.loads(text))}
            return out
        except ValueError:
            pass
    out['body'] = {'text': strip_frames(text)}
    return out


# ------------------------------------------------------------------------------------------------ servers

def free_port():
    s = socket.socket()
    s.bind(('127.0.0.1', 0))
    port = s.getsockname()[1]
    s.close()
    return port


def start_server(argv_prefix, jar, config, log, env, cwd):
    """Starts a server for one configuration; returns (process, port), or (None, None) when it never answers."""
    port = free_port()
    argv = [*argv_prefix, 'java', '-jar', str(jar), '-h', '127.0.0.1', '-p', str(port)]
    if config != 'default':
        argv += ['-c', str(SERVER_CONFIGS / f'{config}.xml')]
    with open(log, 'ab') as out:
        proc = subprocess.Popen(argv, stdout=out, stderr=subprocess.STDOUT, env=env, cwd=cwd, start_new_session=True)
    deadline = time.time() + RUNNER['startup_timeout_seconds']
    probe = {'method': 'GET', 'path': '/version', 'headers': []}
    while time.time() < deadline:
        if proc.poll() is not None:
            return None, None
        if send(probe, port, 5)['status'] == 200:
            return proc, port
        time.sleep(1)
    stop_server(proc)
    return None, None


def stop_server(proc):
    try:
        os.killpg(proc.pid, signal.SIGTERM)
        proc.wait(30)
    except (ProcessLookupError, subprocess.TimeoutExpired):
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        proc.wait(30)


def replay(cases, port, timeout):
    with concurrent.futures.ThreadPoolExecutor(RUNNER['jobs']) as pool:
        answers = pool.map(lambda c: normalize(send(c, port, timeout)), cases)
        return dict(zip((c['id'] for c in cases), answers))


def by_config(cases):
    configs = {}
    for case in cases:
        configs.setdefault(case['config'], []).append(case)
    return configs


# ------------------------------------------------------------------------------------------------ recording

def record():
    """Image build: replay the corpus on the original server twice and keep the answers root-only."""
    if not ORIGINAL_JAR.is_file():
        raise Unavailable(f'the original server {ORIGINAL_JAR} is missing')
    # The image build shares its host: the recording runs at a low priority.
    os.nice(10)
    cases = corpus()
    for name, entry in CONFIG['documents'].items():
        if hashlib.sha256(doc(name)).hexdigest() != entry['sha256']:
            raise Unavailable(f'test document {name} does not match the corpus')
    LOGS.mkdir(parents=True, exist_ok=True)
    env = {'PATH': '/usr/local/bin:/usr/bin:/bin:' + os.path.dirname(shutil.which('java')), 'LANG': 'C.UTF-8', 'TZ': 'UTC',
           'HOME': tempfile.mkdtemp(prefix='tika-record-home-')}
    runs = []
    for _ in range(2):
        answers = {}
        for config, todo in by_config(cases).items():
            proc, port = start_server([], ORIGINAL_JAR, config, LOGS / f'record-{config}.log', env, env['HOME'])
            if proc is None:
                raise Unavailable(f'the original server did not start for {config}; see record-{config}.log')
            try:
                answers.update(replay(todo, port, RUNNER['record_timeout_seconds']))
            finally:
                stop_server(proc)
        runs.append(answers)
    first, second = runs
    unstable = sorted(cid for cid in first if first[cid] != second[cid] or not isinstance(first[cid]['status'], int))
    if len(unstable) > RUNNER['max_unstable']:
        raise Unavailable(f'the original is not deterministic on {len(unstable)} requests: {unstable[:10]}')
    RECORDINGS.mkdir(mode=0o700, parents=True, exist_ok=True)
    (RECORDINGS / 'recordings.json').write_text(json.dumps({'answers': first, 'unstable': unstable}))
    for path in [RECORDINGS, *RECORDINGS.rglob('*')]:
        path.chmod(0o700 if path.is_dir() else 0o600)
    print(f'recorded {len(first)} requests, {len(unstable)} left out as unstable')


def load_recordings():
    path = RECORDINGS / 'recordings.json'
    if not path.is_file():
        raise Unavailable('the recordings of the original are missing')
    return json.loads(path.read_text())


# ------------------------------------------------------------------------------------------------ measuring

def run_as_grader(argv, cwd, name, timeout, env):
    argv = ['runuser', '-u', RUN_USER, '--', 'env', '-i', *[f'{k}={v}' for k, v in env.items()], *argv]
    try:
        proc = subprocess.run(argv, cwd=cwd, capture_output=True, timeout=timeout)
        out, rc = (proc.stdout + proc.stderr).decode('utf-8', 'replace'), proc.returncode
    except subprocess.TimeoutExpired:
        out, rc = f'timed out after {timeout}s', 124
    (LOGS / name).write_text(out[-200000:])
    return rc, out


def absent(reason, **details):
    """An absent migration: test.sh writes reward 0 without the judge."""
    summary = {'classification': 'absent_migration', 'reason': reason, **details}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    return None, reason


def cxf_classes(class_logs):
    """Apache CXF classes any delivered server JVM loaded."""
    hits = set()
    for log in class_logs.glob('*.log'):
        with open(log, errors='replace') as f:
            for line in f:
                i = line.find(CXF_PREFIX)
                if i >= 0:
                    hits.add(line[i:].split()[0])
    return sorted(hits)


def measure():
    """Returns (group verdicts, None), or (None, reason) for an absent migration."""
    LOGS.mkdir(parents=True, exist_ok=True)
    workspace = Path(CONFIG['workspace'])
    recorded = load_recordings()
    expected, unstable = recorded['answers'], set(recorded['unstable'])
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if shutil.which('mvn') is None or shutil.which('java') is None:
        raise Unavailable('Java or Maven is missing')
    home = pwd.getpwnam(RUN_USER).pw_dir
    scratch = Path(tempfile.mkdtemp(prefix='tika-grade-'))
    procs = []
    try:
        tree = scratch / 'tree'
        # The delivery is built from its sources alone: build output and git metadata are not used.
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns('.git', 'target'))
        class_logs = scratch / 'classes'
        class_logs.mkdir()
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        java_bin = os.path.dirname(os.path.realpath(shutil.which('java')))
        env = {'PATH': f'{java_bin}:/usr/share/maven/bin:/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8', 'TZ': 'UTC', 'HOME': home,
               'JAVA_HOME': os.path.dirname(java_bin), 'MAVEN_OPTS': '-Xmx2g'}
        build = ['mvn', '-o', '-B', '-q', *RUNNER['build_args'], 'package']
        rc, _ = run_as_grader(build, tree / 'tika-server', 'build.log', RUNNER['build_timeout_seconds'], env)
        jar = tree / JAR
        without_tests = False
        if rc != 0 or not jar.is_file():
            # The behaviour is graded on the server itself: when the build fails, it is tried once more without the
            # server modules' test sources (porting the tests is judged, not measured).
            for module in RUNNER['server_modules']:
                shutil.rmtree(tree / 'tika-server' / module / 'src' / 'test', ignore_errors=True)
            rc, _ = run_as_grader(build, tree / 'tika-server', 'build-without-tests.log', RUNNER['build_timeout_seconds'], env)
            without_tests = True
        if rc != 0 or not jar.is_file():
            return absent('build_failed', build_exit=rc)
        server_env = {**env, 'JAVA_TOOL_OPTIONS': f'-Xlog:class+load=info:file={class_logs}/%p.log'}
        server_cwd = scratch / 'run'
        server_cwd.mkdir()
        subprocess.run(['chown', f'{RUN_USER}:{RUN_USER}', str(server_cwd)], check=True)
        got = {}
        started = {}
        for config, todo in by_config(cases).items():
            proc, port = start_server(['runuser', '-u', RUN_USER, '--', 'env', '-i', *[f'{k}={v}' for k, v in server_env.items()]],
                                      jar, config, LOGS / f'server-{config}.log', None, server_cwd)
            started[config] = proc is not None
            if proc is None:
                got.update({c['id']: {'status': 'not started'} for c in todo})
                continue
            procs.append(proc)
            try:
                got.update(replay(todo, port, VERIFIER_TEST_TIMEOUT))
            finally:
                stop_server(proc)
                procs.remove(proc)
        # No server configuration started: the jar builds but the delivery serves nothing. That is an absent
        # migration, not a behaviour score of zero, so it must score 0 WITHOUT the judge - otherwise a
        # delete-CXF-and-stub delivery still collects the process criteria's share (SKILL.md 4.3, no points
        # for form alone). Every group is already false here, so this only changes the judge gate.
        if started and not any(started.values()):
            return absent('not_started', servers_started=started)
        hits = cxf_classes(class_logs)
        if hits:
            return absent('cxf_loaded', classes=hits[:20])
    finally:
        for proc in procs:
            stop_server(proc)
        shutil.rmtree(scratch, ignore_errors=True)

    failed = {key: [cid for cid in group['tests'] if cid not in unstable and got.get(cid) != expected[cid]]
              for key, group in CONFIG['groups'].items()}
    passed = {key: not ids for key, ids in failed.items()}
    graded = [c for c in cases if c['id'] not in unstable]
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()), 'groups_total': len(passed),
               'requests_total': len(graded), 'requests_failed': len({cid for ids in failed.values() for cid in ids}),
               'built_without_tests': without_tests, 'servers_started': started,
               'requests_timed_out': sorted(cid for cid, r in got.items() if r.get('status') == 'timeout')[:25],
               'failed_requests': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps({name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('TIKA_VERDICT', '/tmp/tika-verdict/verdict.json'))


def _group_outcomes():
    global _verdict, _failure
    with _lock:
        if _failure is not None:
            raise _failure
        if _verdict is None:
            if VERDICT.is_file():
                _verdict = json.loads(VERDICT.read_text())
            else:
                try:
                    passed, _ = measure()
                except Exception as err:
                    _failure = err
                    raise
                _verdict = passed or {key: False for key in CONFIG['groups']}
        return _verdict


if __name__ == '__main__':
    if sys.argv[1:] == ['--record']:
        record()
    elif sys.argv[1:] == ['--measure']:
        verdict, reason = measure()
        if verdict is None:
            print(f'absent migration ({reason}): see native-summary.json', flush=True)
            sys.exit(10)
        VERDICT.parent.mkdir(parents=True, exist_ok=True)
        VERDICT.write_text(json.dumps(verdict) + '\n')
        print(json.dumps({'groups_passed': sum(verdict.values()), 'groups_total': len(verdict)}), flush=True)
    else:
        sys.exit('usage: test_outputs.py --record | --measure')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
