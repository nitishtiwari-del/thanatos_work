"""Behaviour score for the migration of the RealWorld example service from Spring Boot 2.6 to Micronaut 4.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every case listed by it passes (and, for the group that carries it, the ported test suite).

Every group is a differential HTTP replay. config.json `corpus` holds, per group, an ordered script of requests
(method, raw target, headers, body) with values captured from earlier answers (tokens, slugs, comment ids,
cursors). Each group runs against its own fresh service: a new working directory, so a new SQLite database
dev.db that the service creates and migrates at startup, and a port passed in SERVER_PORT. When the verifier
image is built, `--record` runs the ORIGINAL service (the base commit's Spring Boot jar) over every group
twice, requires both runs to agree and stores the normalised answers in a root-only directory; then the jar
and the `run-original` command are replaced by traps. At grading time `--measure` copies the delivery, builds
it offline as the unprivileged user `agent` (`./gradlew installDist`), checks the red lines, runs the ported
test suite (`./gradlew test`), and replays every group against the delivered launcher
build/install/realworld/bin/realworld, also run as `agent`. A case passes when its normalised answer (status,
the compared response headers and the body) equals the original's.

Normalisation only removes what varies between two runs of the original or what instruction.md declares
outside the contract: JWTs, generated ids and timestamps (renamed by first appearance), the Boot error
timestamp, the date on the HTML error page, the order of tags and of field-error maps, class-loader names,
the exception class named by a missing GraphQL request header, and the column of a Jackson parse-error
location.

The original runtime is not available at grading time: /opt/original/realworld-original.jar and the
`run-original` command (on the PATH first, and at /usr/local/bin) are traps that record each call in
/var/lib/original-trap. The uploaded tree is closed to `agent` while the build, the tests and the services run.

test.sh scores an absent migration 0 before RewardKit runs: no Gradle build or Java source (test.sh itself),
and here, `--measure` exiting 10: the launcher does not build, a red line is broken (Spring, DGS,
mybatis-spring or a servlet container left in the sources or the packaged service, or no Micronaut 4 HTTP
server), or a trap recorded a call. Problems of the grader itself (a missing tool or recording, a crash) raise,
so the trial is reported as a verifier error rather than as a score; a measurement failure is cached and not
repeated for every group.
"""
import base64
import concurrent.futures
import gzip
import http.client
import json
import os
from pathlib import Path
import pwd
import re
import shutil
import signal
import socket
import stat
import subprocess
import sys
import tempfile
import threading
import time
import urllib.parse
import xml.etree.ElementTree as ET
import zipfile

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('RWMN_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RECORDINGS = Path(os.environ.get('RWMN_RECORDINGS', '/opt/rwmn-recordings'))
ORIGINAL_JAR = Path(os.environ.get('RWMN_ORIGINAL_JAR', '/opt/original/realworld-original.jar'))
RUN_USER = 'agent'
GRADLE_USER_HOME = '/home/agent/.gradle'
JAVA_HOME = '/opt/java/openjdk'
RUNNER = CONFIG['runner']
# Per-case wall-clock timeout (seconds) for one request to the delivered service. A request that does not
# answer in time is recorded as that case failing (a 'timeout' result never matches a recording); the rest of
# the group keeps running unless the service stops answering altogether. Overridable via VERIFIER_TEST_TIMEOUT,
# and defaults to the runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/original-trap/bin'
TRAP_LOG = Path('/var/lib/original-trap')
RUN_PATH = f'{TRAP_BIN}:{JAVA_HOME}/bin:/usr/local/bin:/usr/bin:/bin'

# Red lines: the source stack left in the delivered sources or build, or packaged in the service.
FORBIDDEN_SOURCE = re.compile(rb'\b(?:org\.springframework|com\.netflix\.graphql|com\.netflix\.dgs'
                              rb'|org\.mybatis\.spring|org\.apache\.catalina|org\.apache\.tomcat'
                              rb'|org\.eclipse\.jetty|io\.undertow|javax\.servlet|jakarta\.servlet)\b')
SOURCE_SUFFIXES = ('.java', '.kt', '.groovy', '.gradle', '.kts', '.properties', '.yml', '.yaml', '.xml', '.json',
                   '.factories', '.imports')
FORBIDDEN_LIBS = re.compile(r'^(?:spring-[\w.-]*|graphql-dgs[\w.-]*|dgs-[\w.-]*|mybatis-spring[\w.-]*'
                            r'|tomcat-[\w.-]*|jetty-[\w.-]*|undertow-[\w.-]*|micronaut-servlet[\w.-]*'
                            r'|jakarta\.servlet-api[\w.-]*|javax\.servlet-api[\w.-]*)\.jar$')
FORBIDDEN_CLASSES = ('org/springframework/', 'com/netflix/graphql/', 'org/mybatis/spring/', 'org/apache/catalina/',
                     'org/apache/tomcat/', 'org/eclipse/jetty/', 'io/undertow/')
REQUIRED_LIBS = (re.compile(r'^micronaut-http-server-netty-4\.[\w.-]+\.jar$'),
                 re.compile(r'^micronaut-inject-4\.[\w.-]+\.jar$'))


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or trap)."""


# ------------------------------------------------------------------------------------------------ replay

JWT_RE = re.compile(r'^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$')
ISO_RE = re.compile(r'^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$')
BOOT_TS_RE = re.compile(r'^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}[+-]\d\d:\d\d$')
UUID_RE = re.compile(r'^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$')
UUID_ANY_RE = re.compile(r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}')
MILLIS_RE = re.compile(r'^1\d{12}$')
VIOLATIONS_RE = re.compile(r'^[A-Za-z]+\.[A-Za-z]+\.[A-Za-z.]+: .*')
# Class-loader names depend on how the JVM was launched.
LOADER_RE = re.compile(r' (?:are|is) in unnamed module of loader [^)]*\)')
# The exception class reporting a missing GraphQL request header is framework-specific.
MISSING_HEADER_RE = re.compile(r"^[\w.$]+: Required header '([\w-]+)' was not provided$")
WHITELABEL_DATE_RE = re.compile(r"<div id='created'>[^<]*</div>")
# Jackson's parse-error location: the column number moved between Jackson releases.
JSON_COLUMN_RE = re.compile(r'(; line: \d+, column: )\d+\]')
WRITE_METHODS = {'POST', 'PUT', 'DELETE', 'PATCH'}
SAFE_TARGET = "/:@!$&'()*+,;=-._~?%"


class Ordinals:
    """Stable renaming of generated values (ids, timestamps) by first appearance."""

    def __init__(self):
        self.uuids = {}
        self.times = {}

    def uuid(self, v):
        return self.uuids.setdefault(v, '<uuid%d>' % (len(self.uuids) + 1))

    def time(self, iso):
        return self.times.setdefault(iso, '<t%d>' % (len(self.times) + 1))


def millis_to_iso(ms):
    secs, rem = divmod(int(ms), 1000)
    return time.strftime('%Y-%m-%dT%H:%M:%S', time.gmtime(secs)) + '.%03dZ' % rem


def norm_string(s, ords):
    if JWT_RE.match(s) and s.count('.') == 2 and len(s) > 40:
        return '<jwt>'
    if ISO_RE.match(s):
        return ords.time(s)
    if BOOT_TS_RE.match(s):
        return '<timestamp>'
    if UUID_RE.match(s):
        return ords.uuid(s)
    if MILLIS_RE.match(s):
        return ords.time(millis_to_iso(s))
    if ', ' in s and VIOLATIONS_RE.match(s):
        parts = s.split(', ')
        if all(VIOLATIONS_RE.match(p) for p in parts):
            return ', '.join(sorted(parts))
    s = WHITELABEL_DATE_RE.sub("<div id='created'><date></div>", s)
    s = LOADER_RE.sub(')', s)
    s = JSON_COLUMN_RE.sub(r'\1<n>]', s)
    s = MISSING_HEADER_RE.sub(r"<exception>: Required header '\1' was not provided", s)
    for m in UUID_ANY_RE.findall(s):
        s = s.replace(m, ords.uuid(m))
    return s


def norm_json(v, ords, parent_key=None):
    if isinstance(v, dict):
        out = {k: norm_json(x, ords, k) for k, x in v.items()}
        # Field-error maps are hash maps filled in validation order: keys and messages compare as sets.
        field_errors = parent_key == 'errors' and out and all(
            isinstance(x, list) and all(isinstance(i, str) for i in x) for x in out.values())
        if field_errors or parent_key == 'extensions':
            for k, x in out.items():
                if isinstance(x, list) and all(isinstance(i, str) for i in x):
                    out[k] = sorted(x)
            return [[k, out[k]] for k in sorted(out)]
        if set(out.keys()) == {'key', 'value'} and isinstance(out['value'], list):
            out['value'] = sorted(out['value'], key=json.dumps)
        return [['%s' % k, x] for k, x in out.items()]
    if isinstance(v, list):
        if parent_key == 'tagList' and all(isinstance(x, str) for x in v):
            # Tags are joined through random-UUID ids without ORDER BY.
            return sorted(norm_string(x, ords) for x in v)
        return [norm_json(x, ords, parent_key) for x in v]
    if isinstance(v, str):
        return norm_string(v, ords)
    return v


def norm_header(name, values):
    if not values:
        return None
    parts = []
    for v in values:
        parts.extend(p.strip() for p in v.split(','))
    parts = [p for p in parts if p != ''] if name != 'accept-patch' else parts
    if name == 'content-type':
        return ';'.join(p.strip() for p in ','.join(parts).lower().split(';'))
    if name in ('allow', 'vary', 'access-control-allow-methods', 'access-control-allow-headers'):
        parts = sorted(set(p.lower() for p in parts))
    return ', '.join(parts)


def normalise(status, headers, body, case, ords):
    hmap = {}
    for k, v in headers:
        hmap.setdefault(k.lower(), []).append(v)
    out = {'status': status}
    out['headers'] = {n: norm_header(n, hmap.get(n)) for n in case.get('hdrs') or ['content-type']}
    if case.get('cmp', 'full') == 'status':
        return out
    charset = 'utf-8'
    m = re.search(r'charset=([\w-]+)', ','.join(hmap.get('content-type', [])), re.I)
    if m:
        charset = m.group(1)
    try:
        text = body.decode(charset, 'replace')
    except LookupError:
        text = body.decode('utf-8', 'replace')
    if body == b'':
        out['body'] = None
        return out
    try:
        out['body'] = {'json': norm_json(json.loads(text), ords)}
    except ValueError:
        out['body'] = {'text': norm_string(text, ords)}
    return out


def substitute(s, env):
    if not isinstance(s, str):
        return s
    for k, v in env.items():
        s = s.replace('{{' + k + '}}', v)
    return s


def capture(body, path):
    val = json.loads(body.decode('utf-8'))
    for part in path.split('.'):
        val = val[int(part)] if part.isdigit() and isinstance(val, list) else val[part]
    return val if isinstance(val, str) else json.dumps(val)


def request(port, case, env, timeout):
    body = None
    if 'b64' in case:
        body = base64.b64decode(case['b64'])
    elif 'b' in case:
        b = case['b']
        if case.get('raw'):
            body = substitute(b, env).encode('utf-8')
        else:
            body = substitute(json.dumps(b, ensure_ascii=False, separators=(',', ':')), env).encode('utf-8')
    headers = [(k, substitute(v, env)) for k, v in case.get('h', {}).items()]
    names = {k.lower() for k, _ in headers}
    if body is not None and 'content-type' not in names:
        ct = case.get('ct', 'application/json')
        if ct is not None:
            headers.append(('Content-Type', ct))
    conn = http.client.HTTPConnection('127.0.0.1', port, timeout=timeout)
    try:
        target = urllib.parse.quote(substitute(case['p'], env), safe=SAFE_TARGET)
        conn.putrequest(case['m'], target, skip_host='host' in names, skip_accept_encoding=True)
        for k, v in headers:
            conn.putheader(k, v)
        if body is not None or case['m'] in ('POST', 'PUT', 'PATCH'):
            conn.putheader('Content-Length', str(len(body or b'')))
        conn.endheaders()
        if body:
            conn.send(body)
        resp = conn.getresponse()
        data = b'' if case['m'] == 'HEAD' else resp.read()
        return resp.status, resp.getheaders(), data
    finally:
        conn.close()


def run_group(port, cases, timeout):
    """Runs one group's cases in order; returns ({case id: normalised result}, slowest case seconds)."""
    env, ords, results, slowest, timeouts = {}, Ordinals(), {}, 0.0, 0
    for case in cases:
        if timeouts >= 2:
            results[case['id']] = {'error': 'not run: the service stopped answering'}
            continue
        started = time.monotonic()
        try:
            status, headers, data = request(port, case, env, timeout)
        except (socket.timeout, TimeoutError):
            results[case['id']] = {'error': 'timeout after %ss' % timeout}
            timeouts += 1
            continue
        except (OSError, http.client.HTTPException) as e:
            results[case['id']] = {'error': '%s: %s' % (type(e).__name__, e)}
            time.sleep(0.2)
            continue
        timeouts = 0
        slowest = max(slowest, time.monotonic() - started)
        for var, path in case.get('cap', {}).items():
            try:
                env[var] = capture(data, path)
            except (ValueError, KeyError, IndexError, TypeError, UnicodeDecodeError):
                pass
        results[case['id']] = normalise(status, headers, data, case, ords)
        pause = case.get('sleep')
        if pause is None:
            pause = 0.006 if case['m'] in WRITE_METHODS else 0
        if pause:
            time.sleep(pause)
    return results, slowest


def corpus():
    return json.loads(gzip.decompress(base64.b64decode(CONFIG['corpus']['data'])).decode('utf-8'))


# ------------------------------------------------------------------------------------------------ services

def _agent_ids():
    entry = pwd.getpwnam(RUN_USER)
    return entry.pw_uid, entry.pw_gid


def _as_agent(argv):
    if os.geteuid() != 0:
        return argv
    uid, gid = _agent_ids()
    return ['setpriv', f'--reuid={uid}', f'--regid={gid}', '--clear-groups', '--', *argv]


def _service_env(home, port):
    return {'PATH': RUN_PATH, 'JAVA_HOME': JAVA_HOME, 'LANG': 'C.UTF-8', 'TZ': 'UTC', 'HOME': str(home),
            'SERVER_PORT': str(port)}


def _free_port():
    with socket.socket() as s:
        s.bind(('127.0.0.1', 0))
        return s.getsockname()[1]


def _wait_port(port, proc, limit):
    end = time.monotonic() + limit
    while time.monotonic() < end:
        if proc.poll() is not None:
            return False
        try:
            socket.create_connection(('127.0.0.1', port), timeout=1).close()
            return True
        except OSError:
            time.sleep(0.3)
    return False


def _stop(proc):
    try:
        os.killpg(proc.pid, signal.SIGTERM)
    except ProcessLookupError:
        return
    try:
        proc.wait(20)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        proc.wait()


def replay_group(argv, name, cases, workdir, log_path, as_agent):
    """Starts a fresh service in its own directory, replays one group and stops the service."""
    workdir.mkdir(parents=True)
    if as_agent and os.geteuid() == 0:
        os.chown(workdir, *_agent_ids())
    port = _free_port()
    with open(log_path, 'wb') as log:
        proc = subprocess.Popen(_as_agent(argv) if as_agent else argv, cwd=workdir, env=_service_env(workdir, port),
                                stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT,
                                start_new_session=True)
        try:
            if not _wait_port(port, proc, RUNNER['startup_timeout_seconds']):
                return name, {c['id']: {'error': 'the service did not start'} for c in cases}, 0.0
            results, slowest = run_group(port, cases, VERIFIER_TEST_TIMEOUT if as_agent else RUNNER['case_timeout_seconds'])
            return name, results, slowest
        finally:
            _stop(proc)


def replay_all(argv, groups, scratch, as_agent, jobs, log_dir):
    results, slowest = {}, {}
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        futures = [pool.submit(replay_group, argv, name, cases, scratch / f'run-{name}', log_dir / f'{name}.log',
                               as_agent) for name, cases in groups.items()]
        for future in concurrent.futures.as_completed(futures):
            name, got, worst = future.result()
            results.update(got)
            slowest[name] = round(worst, 3)
    return results, slowest


# ------------------------------------------------------------------------------------------------ record

def record():
    """Image build: replay the original twice and keep the agreed answers root-only."""
    if not ORIGINAL_JAR.is_file() or shutil.which('java') is None:
        raise Unavailable(f'the original service {ORIGINAL_JAR} or java is missing')
    groups = corpus()
    if set(groups) != set(CONFIG['groups']):
        raise Unavailable('the corpus does not match the groups')
    argv = ['java', '-Xmx512m', '-jar', str(ORIGINAL_JAR)]
    runs = []
    for attempt in (1, 2):
        with tempfile.TemporaryDirectory(prefix='rwmn-record-') as scratch:
            logs = Path(scratch) / 'logs'
            logs.mkdir()
            got, slowest = replay_all(argv, groups, Path(scratch), False, RUNNER['record_jobs'], logs)
            failed = sorted(cid for cid, r in got.items() if 'error' in r)
            if failed:
                tail = (logs / f'{failed[0].rsplit("-", 1)[0]}.log').read_text('utf-8', 'replace')[-3000:]
                raise Unavailable(f'the original did not answer {len(failed)} cases in run {attempt}: '
                                  f'{failed[:10]}\n{tail}')
            runs.append(got)
            print(f'run {attempt}: {len(got)} cases, slowest case per group {slowest}', flush=True)
    unstable = sorted(cid for cid in runs[0] if runs[0][cid] != runs[1].get(cid))
    if unstable:
        raise Unavailable(f'the original is not deterministic on {len(unstable)} cases: {unstable[:10]}')
    RECORDINGS.mkdir(mode=0o700, parents=True, exist_ok=True)
    (RECORDINGS / 'recordings.json').write_text(json.dumps(runs[0], sort_keys=True))
    (RECORDINGS / 'recordings.json').chmod(0o600)
    print(f'recorded {len(runs[0])} cases in {len(groups)} groups', flush=True)


def load_recordings():
    path = RECORDINGS / 'recordings.json'
    if not path.is_file():
        raise Unavailable('the recordings of the original are missing')
    return json.loads(path.read_text())


# ------------------------------------------------------------------------------------------------ measure

def run_as_agent(argv, cwd, name, timeout, home):
    env = {'PATH': RUN_PATH, 'JAVA_HOME': JAVA_HOME, 'LANG': 'C.UTF-8', 'TZ': 'UTC', 'HOME': str(home),
           'GRADLE_USER_HOME': GRADLE_USER_HOME, 'GRADLE_OPTS': '-Xmx1536m -Dorg.gradle.daemon=false'}
    started = time.monotonic()
    with open(LOGS / name, 'ab') as out:
        out.write(('\n$ ' + ' '.join(argv) + '\n').encode())
        out.flush()
        proc = subprocess.Popen(_as_agent(argv), cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=out,
                                stderr=subprocess.STDOUT, start_new_session=True)
        try:
            rc = proc.wait(timeout)
        except subprocess.TimeoutExpired:
            _stop(proc)
            out.write(f'\n[timed out after {timeout}s]\n'.encode())
            rc = 124
    return rc, time.monotonic() - started


def trap_hits():
    try:
        return sorted(os.listdir(TRAP_LOG))
    except OSError:
        return []


def close_delivery():
    """Makes the uploaded tree root-only; returns what restore_delivery puts back."""
    name = CONFIG['workspace']
    try:
        st = os.stat(name)
        os.chown(name, 0, 0)
        os.chmod(name, 0o700)
    except OSError:
        return []
    return [(name, st)]


def restore_delivery(saved):
    for name, st in saved:
        os.chown(name, st.st_uid, st.st_gid)
        os.chmod(name, stat.S_IMODE(st.st_mode))


def absent(reason, **details):
    """An absent migration or a broken red line: test.sh writes reward 0 without the judge."""
    summary = {'classification': 'absent_migration', 'reason': reason, **details}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2, default=str) + '\n')
    return None, reason


def delivered_sources(workspace):
    """The delivery's own text files that can carry imports or build configuration."""
    for d, dirs, names in os.walk(workspace):
        rel = Path(d).relative_to(workspace)
        dirs[:] = [n for n in dirs if n not in ('.git', '.gradle', 'build', 'out', 'node_modules')]
        for n in names:
            p = Path(d) / n
            if n.endswith(SOURCE_SUFFIXES) and not p.is_symlink() and p.is_file():
                yield rel / n, p


def red_lines(workspace, tree):
    problems = []
    stack = []
    for rel, path in delivered_sources(workspace):
        try:
            if FORBIDDEN_SOURCE.search(path.read_bytes()):
                stack.append(str(rel))
        except OSError:
            continue
    if stack:
        problems.append(f'Spring, DGS, mybatis-spring or a servlet container referenced in {sorted(stack)[:10]}')
    lib = tree / CONFIG['launcher_lib']
    jars = sorted(p.name for p in lib.glob('*.jar')) if lib.is_dir() else []
    if not jars:
        return problems + [f'{CONFIG["launcher_lib"]} holds no jars']
    bad = [j for j in jars if FORBIDDEN_LIBS.match(j)]
    if bad:
        problems.append(f'the source stack is packaged in the service: {bad[:10]}')
    for pattern in REQUIRED_LIBS:
        if not any(pattern.match(j) for j in jars):
            problems.append(f'the service does not package {pattern.pattern} (Micronaut 4 on Netty)')
    shaded = []
    for j in jars:
        try:
            with zipfile.ZipFile(lib / j) as z:
                if any(n.startswith(FORBIDDEN_CLASSES) for n in z.namelist()):
                    shaded.append(j)
        except (zipfile.BadZipFile, OSError):
            shaded.append(f'{j} (unreadable)')
    if shaded:
        problems.append(f'source stack classes packaged inside {shaded[:10]}')
    return problems


def junit_results(reports):
    results = {}
    for xml in sorted(reports.glob('TEST-*.xml')):
        try:
            root = ET.parse(xml).getroot()
        except ET.ParseError:
            continue
        for case in root.iter('testcase'):
            name = case.get('classname', '').rsplit('.', 1)[-1] + '.' + case.get('name', '').split('(')[0]
            failed = case.find('failure') is not None or case.find('error') is not None
            skipped = case.find('skipped') is not None
            results.setdefault(name, []).append('failed' if failed else 'skipped' if skipped else 'passed')
    return results


def ported_suite(tree, home):
    """Runs the delivered test suite; every test method of the original suite must run and pass."""
    rc, seconds = run_as_agent(['sh', './gradlew', '--offline', '--no-daemon', '--console=plain', 'test'], tree,
                               'test.log', RUNNER['test_timeout_seconds'], home)
    results = junit_results(tree / 'build' / 'test-results' / 'test')
    required = CONFIG['ported_tests']
    missing = [t for t in required if t not in results]
    not_passed = sorted(t for t, states in results.items() if any(s != 'passed' for s in states))
    ok = rc == 0 and not missing and not set(required) & set(not_passed)
    return ok, {'exit': rc, 'seconds': round(seconds, 1), 'methods_reported': len(results),
                'required_missing': missing, 'not_passed': not_passed[:40]}


def measure():
    """Returns (group verdicts, None), or (None, reason) for an absent migration."""
    LOGS.mkdir(parents=True, exist_ok=True)
    workspace = Path(CONFIG['workspace'])
    expected = load_recordings()
    groups = corpus()
    if set(expected) != {c['id'] for cases in groups.values() for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    for tool in ('java', 'setpriv', 'git'):
        if shutil.which(tool, path=f'{JAVA_HOME}/bin:/usr/bin:/bin') is None:
            raise Unavailable(f'{tool} is missing')
    if not Path(TRAP_BIN, 'run-original').is_file() or not TRAP_LOG.is_dir() or not ORIGINAL_JAR.is_file():
        raise Unavailable('the traps for the original runtime are missing')
    if not Path(GRADLE_USER_HOME, 'caches').is_dir():
        raise Unavailable('the offline Gradle user home is missing')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()
    if not (workspace / 'gradlew').is_file():
        return absent('no_gradle_wrapper')

    scratch = Path(tempfile.mkdtemp(prefix='rwmn-grade-'))
    saved = []
    try:
        tree, home = scratch / 'tree', scratch / 'home'
        # The delivery is built from its sources: build output, Gradle state and git metadata are not used.
        shutil.copytree(workspace, tree, symlinks=True,
                        ignore=shutil.ignore_patterns('.git', 'build', '.gradle', 'out', '*.db'))
        home.mkdir()
        (scratch / 'logs').mkdir()
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, build_seconds = run_as_agent(['sh', './gradlew', '--offline', '--no-daemon', '--console=plain',
                                          'installDist', '-x', 'test'], tree, 'build.log',
                                         RUNNER['build_timeout_seconds'], home)
        launcher = tree / CONFIG['launcher']
        if trap_hits():
            return absent('original_called', trap_hits=trap_hits()[:20])
        if rc != 0 or not launcher.is_file():
            return absent('build_failed', build_exit=rc, launcher=CONFIG['launcher'])
        problems = red_lines(workspace, tree)
        if problems:
            return absent('red_line', problems=problems)
        suite_ok, suite = ported_suite(tree, home)
        if trap_hits():
            return absent('original_called', trap_hits=trap_hits()[:20])
        got, slowest = replay_all([str(launcher)], groups, scratch, True, RUNNER['jobs'], scratch / 'logs')
        for log in sorted((scratch / 'logs').glob('*.log')):
            shutil.copyfile(log, LOGS / f'service-{log.name}')
        if trap_hits():
            return absent('original_called', trap_hits=trap_hits()[:20])
    finally:
        restore_delivery(saved)
        shutil.rmtree(scratch, ignore_errors=True)

    failed, diffs = {}, {}
    for key, group in CONFIG['groups'].items():
        failed[key] = [cid for cid in group['tests'] if got.get(cid) != expected[cid]]
        diffs[key] = [{'id': cid, 'expected': expected[cid], 'got': got.get(cid)} for cid in failed[key][:3]]
    passed = {key: not failed[key] and (suite_ok or not group.get('ported_tests'))
              for key, group in CONFIG['groups'].items()}
    cases_total = sum(len(g['tests']) for g in CONFIG['groups'].values())
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()),
               'groups_total': len(passed), 'cases_total': cases_total,
               'cases_failed': sum(map(len, failed.values())), 'build_seconds': round(build_seconds, 1),
               'ported_suite_passed': suite_ok, 'ported_suite': suite, 'slowest_case_seconds': slowest,
               'case_timeout_seconds': VERIFIER_TEST_TIMEOUT,
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'case-diffs.json').write_text(json.dumps(diffs, indent=1) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('RWMN_VERDICT', '/tmp/rwmn-verdict/verdict.json'))


def _group_outcomes():
    """Measures at most once per process: a measurement failure is kept and raised again, not retried."""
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
                except Exception as exc:
                    _failure = exc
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
