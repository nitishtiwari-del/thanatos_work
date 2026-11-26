"""Behaviour score: the delivered Express service against a recording of the original NestJS-on-Fastify service.

Differential grading in two phases, both driven by config.json:

  record  (image build, `python3 test_outputs.py --record`): the ORIGINAL service in /opt/original is
          built and started group by group against a freshly seeded MariaDB database, sent the labelled
          probe matrix (HTTP requests plus SQL read-backs of the rows it wrote), and every answer is stored
          after normalise() in a root-only file. The original is then locked away (root-only, never
          started again), so the delivery cannot reach, call or proxy it at grade time.
  grade   (RewardKit imports this file): the delivery is installed offline, built and started the same
          way, as an unprivileged user, and must reproduce every recorded answer byte for byte after the
          same normalise(): status line, the headers each probe compares (in emission order; names
          compare case-insensitively), body bytes and database read-backs.

RewardKit registers one equally weighted criterion per behaviour group; a group passes only when every
probe in it matches. Each group restarts the service on a freshly seeded database, so one wrong write
cannot leak into another group. A delivery that does not install, build or start fails every group.
Infrastructure problems (MariaDB, toolchain, recording missing) raise, so the trial is reported as a
verifier error rather than as a score.
"""
import base64
import http.client
import json
import os
from pathlib import Path
import pwd
import re
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
DIFF = CONFIG['differential']
RUNNER = CONFIG['runner']
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
RECORDING = Path(DIFF['recording'])
PORT = int(DIFF['port'])
# Workspace files that can change how npm installs or runs the delivery are never copied (ignored at any
# depth), nor are installed dependencies and the top-level build and coverage output.
HOOK_IGNORE = shutil.ignore_patterns('.git', 'node_modules', '.npmrc', '.yarnrc', '.yarnrc.yml', 'sitecustomize.py')


def _ignore_factory(root: Path, hooks):
    def ignore(directory, names):
        skipped = set(hooks(directory, names)) if hooks else set()
        if Path(directory) == root:
            skipped |= {name for name in names if name in ('dist', 'coverage', 'logs')}
        return skipped
    return ignore

_lock = threading.Lock()
_outcomes = None
_outcomes_error = None


NORMALISE = [(re.compile(rule['pattern'].encode()), rule['replace'].encode()) for rule in DIFF['normalise']]
FOLDS = {name: [(re.compile(rule['pattern'].encode()), rule['replace'].encode()) for rule in rules]
         for name, rules in DIFF.get('folds', {}).items()}
JWT = re.compile(rb'eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*')
TIME_CLAIM = re.compile(rb'"(iat|exp|nbf)":(\d+)')


def _b64url(segment: bytes) -> bytes:
    return base64.urlsafe_b64decode(segment + b'=' * (-len(segment) % 4))


def _fold_jwt(match) -> bytes:
    """A token issued during the run: keep its header and claims verbatim, express iat/exp/nbf relative
    to iat (the issue time is the only value the original cannot reproduce), drop the signature."""
    header, payload, _ = match.group(0).split(b'.')
    try:
        header, payload = _b64url(header), _b64url(payload)
    except ValueError:
        return b'<undecodable jwt>'
    issued = re.search(rb'"iat":(\d+)', payload)
    base = int(issued.group(1)) if issued else 0
    payload = TIME_CLAIM.sub(lambda m: b'"%s":<iat%+d>' % (m.group(1), int(m.group(2)) - base), payload)
    return b'<jwt ' + header + b' ' + payload + b'>'


def normalise(data: bytes, folds=()) -> bytes:
    """Fold only run-to-run values: issued tokens, the Date header, the rate-limit window clock, generated
    ids and timestamps, the issue-time-derived expiry text and the process uptime (config.json lists the
    patterns). A probe may name extra folds for values that depend on the order of earlier probes."""
    data = JWT.sub(_fold_jwt, data)
    if data.startswith(b'HTTP '):
        head, sep, body = data.partition(b'\n\n')
        lines = head.split(b'\n')
        lines = lines[:1] + [line.split(b':', 1)[0].lower() + b':' + line.split(b':', 1)[1] for line in lines[1:]]
        data = b'\n'.join(lines) + sep + body
    for pattern, replacement in NORMALISE:
        data = pattern.sub(replacement, data)
    for name in folds:
        for pattern, replacement in FOLDS[name]:
            data = pattern.sub(replacement, data)
    return data


def view(data: bytes, probe: dict) -> bytes:
    """The part of an answer a probe compares: everything, the status line plus the listed headers (`view`),
    or everything but the listed headers (`exclude`); listed header names are lower case."""
    if not data.startswith(b'HTTP '):
        return data
    head, _, body = data.partition(b'\n\n')
    if probe.get('ignore_body'):
        body = b'<body not compared>'
    keep, drop = probe.get('view'), probe.get('exclude')
    if keep is not None or drop is not None:
        lines = head.split(b'\n')
        names = [line.split(b':', 1)[0].decode() for line in lines[1:]]
        head = b'\n'.join(lines[:1] + [line for line, name in zip(lines[1:], names)
                                        if (keep is None or name in keep) and (drop is None or name not in drop)])
    return head + b'\n\n' + body


def _run(command, cwd, log_name, timeout, env, user=None):
    with open(LOGS / log_name, 'ab') as log:
        try:
            return subprocess.run(['bash', '-c', command], cwd=cwd, stdout=log, stderr=subprocess.STDOUT,
                                  timeout=timeout, env=env, user=user).returncode
        except subprocess.TimeoutExpired:
            return 124


def _database_up():
    if subprocess.run(DIFF['db_check'], shell=True, capture_output=True).returncode:
        subprocess.Popen(['bash', '-c', DIFF['db_start']], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                         start_new_session=True)
        deadline = time.monotonic() + 90
        while subprocess.run(DIFF['db_check'], shell=True, capture_output=True).returncode:
            if time.monotonic() > deadline:
                raise RuntimeError('Measurement unavailable: MariaDB did not start')
            time.sleep(0.5)
    result = subprocess.run(['mariadb', '-e', DIFF['db_bootstrap_sql']], capture_output=True)
    if result.returncode:
        raise RuntimeError(f'Measurement unavailable: MariaDB bootstrap failed: {result.stderr[-400:]!r}')


def _reset_database():
    database = DIFF['database']
    steps = [(['mariadb', '-e', f'DROP DATABASE IF EXISTS `{database}`; CREATE DATABASE `{database}`'], None),
             (['mariadb', database], DIFF['seed_sql'].encode())]
    for command, stdin in steps:
        result = subprocess.run(command, input=stdin, capture_output=True)
        if result.returncode:
            raise RuntimeError(f'Measurement unavailable: database reset failed: {result.stderr[-400:]!r}')


def _app_env():
    env = {key: value for key, value in os.environ.items() if not key.startswith(('ANTHROPIC', 'OPENAI', 'REWARDKIT'))}
    env.update(RUNNER['env'])
    env.update(DIFF['app_env'])
    return env


class Service:
    def __init__(self, tree: Path, side: str, env: dict, user=None):
        self.tree, self.side, self.env, self.user, self.process = tree, side, env, user, None

    def start(self) -> bool:
        _reset_database()
        log = open(LOGS / f'app-{self.side}.log', 'ab')
        self.process = subprocess.Popen(['bash', '-c', DIFF['start_cmd']], cwd=self.tree, stdout=log,
                                        stderr=subprocess.STDOUT, start_new_session=True, env=self.env,
                                        user=self.user)
        deadline = time.monotonic() + float(DIFF['ready_timeout'])
        while time.monotonic() < deadline:
            if self.process.poll() is not None:
                return False
            try:
                with socket.create_connection(('127.0.0.1', PORT), timeout=1):
                    time.sleep(float(DIFF['settle_seconds']))
                    return True
            except OSError:
                time.sleep(0.25)
        return False

    def stop(self):
        if self.process and self.process.poll() is None:
            os.killpg(self.process.pid, signal.SIGTERM)
            try:
                self.process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                os.killpg(self.process.pid, signal.SIGKILL)
                self.process.wait()
        if self.user is not None:
            subprocess.run(['pkill', '-KILL', '-u', self.user], capture_output=True)
        self.process = None
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            try:
                with socket.create_connection(('127.0.0.1', PORT), timeout=0.5):
                    time.sleep(0.2)
            except OSError:
                return


def _probe_body(probe):
    if 'body_b64' in probe:
        return base64.b64decode(probe['body_b64'])
    body = probe.get('body')
    return None if body is None else body.encode()


def _substitute(value: str, captured: dict) -> str:
    return re.sub(r'\$\{(\w+)\}', lambda m: captured.get(m.group(1), ''), value)


def send(probe, captured=None) -> bytes:
    """One probe -> canonical bytes. HTTP: status line, headers in emission order, blank line, body.
    SQL read-back (cmd): exit status, stdout and stderr of the query against the service's database.
    `repeat` sends the same request that many times and keeps the last answer; `capture` remembers a
    response header (for example a protocol session id) for `${name}` in later probes of the group."""
    captured = {} if captured is None else captured
    body = _probe_body(probe)
    if 'cmd' in probe:
        result = subprocess.run(['bash', '-c', probe['cmd']], input=body or b'', capture_output=True,
                                timeout=float(probe.get('timeout', 60)))
        return (f'exit {result.returncode}\n'.encode() + b'--stdout--\n' + result.stdout
                + b'\n--stderr--\n' + result.stderr)
    answer = b''
    for _ in range(int(probe.get('repeat', 1))):
        connection = http.client.HTTPConnection('127.0.0.1', PORT, timeout=float(probe.get('timeout', 30)))
        try:
            connection.putrequest(probe['method'], _substitute(probe['path'], captured), skip_host=True,
                                  skip_accept_encoding=True)
            headers = [[name, _substitute(value, captured)] for name, value in probe.get('headers', [])]
            if not any(name.lower() == 'host' for name, _ in headers):
                headers.insert(0, ['Host', 'localhost'])
            if body is not None and not any(name.lower() == 'content-length' for name, _ in headers):
                headers.append(['Content-Length', str(len(body))])
            for name, value in headers:
                connection.putheader(name, value)
            try:
                connection.endheaders(body)
            except (BrokenPipeError, ConnectionResetError):
                # The service may answer and stop reading before a large body is fully sent (an early
                # rejection); its answer is still waiting on the socket.
                pass
            response = connection.getresponse()
            payload = response.read()
            for key, header in probe.get('capture', {}).items():
                value = response.getheader(header)
                if value is not None:
                    captured[key] = value
            lines = [f'HTTP {response.status} {response.reason}'.encode()]
            lines += [f'{name}: {value}'.encode('latin-1', 'replace') for name, value in response.getheaders()]
            answer = b'\n'.join(lines) + b'\n\n' + payload
        except (OSError, http.client.HTTPException) as exc:
            answer = f'transport error {type(exc).__name__}'.encode()
        finally:
            connection.close()
    return answer


def answer(probe, captured) -> bytes:
    return view(normalise(send(probe, captured), probe.get('folds', ())), probe)


def _probes():
    probes = {probe['id']: probe for probe in DIFF['probes']}
    order = [name for group in CONFIG['groups'].values() for name in group['tests']]
    if len(probes) != len(DIFF['probes']) or len(set(order)) != len(order) or \
            sorted(order) != sorted(CONFIG['test_methods']) or set(order) != set(probes):
        raise RuntimeError('Measurement unavailable: probe matrix does not match config test_methods')
    return probes


def record():
    """Image build: build the original service, run it through the whole matrix and store its normalised
    answers."""
    LOGS.mkdir(parents=True, exist_ok=True)
    probes = _probes()
    _database_up()
    recorded = {}
    with tempfile.TemporaryDirectory(prefix='original-') as scratch:
        tree = Path(scratch) / 'tree'
        shutil.copytree(ORIGINAL, tree, symlinks=True, ignore=_ignore_factory(ORIGINAL, None))
        if _run(RUNNER['build_cmd'], tree, 'build-original.log', RUNNER['build_timeout_seconds'], _app_env()):
            log = (LOGS / 'build-original.log').read_text(errors='replace')[-3000:]
            raise RuntimeError(f'the original service did not build:\n{log}')
        service = Service(tree, 'original', _app_env())
        for key, group in CONFIG['groups'].items():
            if not service.start():
                log = (LOGS / 'app-original.log').read_text(errors='replace')[-3000:]
                raise RuntimeError(f'the original service did not start for group {key}:\n{log}')
            try:
                captured = {}
                for name in group['tests']:
                    recorded[name] = base64.b64encode(answer(probes[name], captured)).decode()
            finally:
                service.stop()
    RECORDING.parent.mkdir(parents=True, exist_ok=True)
    RECORDING.write_text(json.dumps(recorded, indent=1, sort_keys=True) + '\n')
    os.chmod(RECORDING, 0o600)
    print(f'recorded {len(recorded)} probe answers into {RECORDING}')


def _summary(data):
    (LOGS / 'native-summary.json').write_text(json.dumps(data, indent=2) + '\n')


def _all_failed(reason, classification):
    _summary({'classification': classification, 'reason': reason, 'native_methods_executed': 0})
    return {key: False for key in CONFIG['groups']}


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    for tool in RUNNER['require_tools']:
        if shutil.which(tool) is None:
            raise RuntimeError(f'Measurement unavailable: {tool} is absent')
    for path in RUNNER['require_paths']:
        if not Path(path).exists():
            raise RuntimeError(f'Measurement unavailable: {path} is absent')
    if not RECORDING.is_file():
        raise RuntimeError('Measurement unavailable: the recording of the original service is missing')
    expected = {name: base64.b64decode(value) for name, value in json.loads(RECORDING.read_text()).items()}
    probes = _probes()
    if set(expected) != set(probes):
        raise RuntimeError('Measurement unavailable: the recording does not cover the probe matrix')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('Empty submission: the delivered workspace is empty', 'migration_absent')

    user = RUNNER['user']
    account = pwd.getpwnam(user)
    _database_up()
    scratch = Path(tempfile.mkdtemp(prefix='delivery-'))
    try:
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=_ignore_factory(workspace, HOOK_IGNORE))
        for path in [scratch, *scratch.rglob('*')]:
            os.lchown(path, account.pw_uid, account.pw_gid)
        env = _app_env()
        env['HOME'] = str(scratch)
        if _run(RUNNER['build_cmd'], tree, 'build.log', RUNNER['build_timeout_seconds'], env, user):
            return _all_failed('The delivery does not install or build offline; see build.log', 'build_failed')

        service = Service(tree, 'delivery', env, user)
        results, transcript = {}, []
        for key, group in CONFIG['groups'].items():
            started = service.start()
            try:
                captured = {}
                for name in group['tests']:
                    actual = answer(probes[name], captured) if started else b'service did not start'
                    results[name] = actual == expected[name]
                    if not results[name]:
                        transcript.append(f'### {key} {name}\n--- original\n{expected[name].decode("latin-1")[:3000]}\n'
                                          f'+++ delivery\n{actual.decode("latin-1")[:3000]}\n')
            finally:
                service.stop()
        (LOGS / 'native.log').write_text('\n'.join(transcript) or 'all probes equal\n')
        groups = {key: all(results[name] for name in group['tests']) for key, group in CONFIG['groups'].items()}
        _summary({'classification': 'differential_behavior', 'native_methods_executed': len(results),
                  'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                  'failed_methods': {key: [name for name in group['tests'] if not results[name]]
                                     for key, group in CONFIG['groups'].items()}})
        return groups
    finally:
        subprocess.run(['pkill', '-KILL', '-u', user], capture_output=True)
        shutil.rmtree(scratch, ignore_errors=True)


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _outcomes_error
    with _lock:
        if _outcomes_error is not None:
            raise _outcomes_error
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except BaseException as exc:
                _outcomes_error = exc
                raise
        return _outcomes


if __name__ == '__main__':
    if sys.argv[1:] == ['--record']:
        record()
    else:
        sys.exit('usage: test_outputs.py --record')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes(workspace)[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
