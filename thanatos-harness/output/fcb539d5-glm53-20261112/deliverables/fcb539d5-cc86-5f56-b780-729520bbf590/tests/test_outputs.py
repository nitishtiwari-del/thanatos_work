"""Behaviour score: verifier-owned checks run against the submitted JavaScript port of jHiccup.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in config.json.
- Reference groups replay command lines recorded from the original jHiccup (jHiccup.jar built at base_commit,
  HdrHistogram 2.1.12 shaded in) on JDK 8 with TZ=UTC and the en_US locale. Each case runs the delivered command
  (resolved through the "bin" map of the delivered package.json) with node, in a fresh directory holding the
  case's input files, and compares what the group grades: standard output, standard error (stack frame lines
  starting with a tab and "at " are not compared), exit status, the written log files, the text of an interval
  log, its compressed histogram payloads, or the decoded histogram contents.
- Live checks (the live meter, agent, wrapper, control and attach checks) run the delivered commands and check the
  stated properties (exit status, files written, log structure, decodable intervals, process lifetimes).
- The ported-test checks run the delivered ported test files on the delivery, and again with the package's stated
  export HiccupMeterConfiguration replaced by copies that do not report -h as a configuration error; the repository
  checks read the files and npm pack.

Delivered code only runs as an unprivileged user (uid 65534) in scratch directories; it gets the inputs of each
case, never the expected values. Every run has a time limit inside one overall budget, so a delivery that hangs
fails the affected groups. A delivery without package.json at the repository root scores 0 for every group
(absent migration). Infrastructure problems raise RuntimeError, so the trial is reported as a verifier error.
"""
import base64
import concurrent.futures
import json
import os
from pathlib import Path
import re
import shutil
import signal
import stat
import struct
import subprocess
import tarfile
import tempfile
import threading
import time
import zlib

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
NPM_CLI = Path('/usr/local/lib/node_modules/npm/bin/npm-cli.js')
NPM_CACHE = Path('/opt/npm-cache')
NOBODY = 65534
RUN_TIMEOUT = CONFIG['timeout_seconds']
SLOW_RUN_TIMEOUT = 120
SLOW_CASES = frozenset({
    'hlog_encoding.029', 'hlog_text.029', 'input_reading.n001', 'interval_log_text.n043', 'interval_log_text.n049',
    'interval_log_text.n139', 'interval_log_text.n141', 'interval_log_text.n150', 'interval_log_text.n157',
    'interval_log_text.n191', 'mixed_interval_merge.n005', 'mixed_interval_merge.n027', 'mixed_interval_merge.n063',
    'payload_encoding.n043', 'payload_encoding.n049',
})
BUDGET_SECONDS = 2700
WORKERS = 6
COMMANDS = ('jhiccup-meter', 'jhiccup-attach', 'jhiccup-idle', 'jhiccup-log-processor', 'jHiccup')
IGNORED = shutil.ignore_patterns('.git', 'node_modules', '.npmrc')
SHARED_DIRS = ('/tmp', '/var/tmp', '/dev/shm', '/dev/mqueue', '/run/lock')
PSEUDO_FS = ('/proc', '/sys', '/dev', '/run/thanatos-bridge')
FRAME = re.compile(r'^\t(?:at |\.\.\. \d+ more)')
DATA_READ = re.compile(r'^(#\[Data read from input file ".*" at )(.*)(\])$')
JAVA_DATE = re.compile(r'^(Sun|Mon|Tue|Wed|Thu|Fri|Sat) (Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) '
                       r'\d\d \d\d:\d\d:\d\d UTC \d{4}$')
FIXED_MTIME = 946684800

_lock = threading.Lock()
_outcomes: dict | None = None
_env_lock = threading.Lock()


# ---------------------------------------------------------------------------------------------- process helpers

def _node():
    return shutil.which('node')


def _root():
    return os.geteuid() == 0


def _nobody_dir(path):
    path.mkdir(parents=True, exist_ok=True)
    if _root():
        os.chown(path, NOBODY, NOBODY)
    return path


def _readable(path):
    for root, dirs, files in os.walk(path):
        os.chmod(root, 0o755)
        for name in files:
            p = os.path.join(root, name)
            if not os.path.islink(p):
                os.chmod(p, 0o755 if os.access(p, os.X_OK) else 0o644)


def _seal_shared_dirs(workspace):
    """Delivered code may write only into its own run directory: no shared directory survives a run."""
    if not _root():
        return
    for root, dirs, files in os.walk('/'):
        dirs[:] = [d for d in dirs if os.path.join(root, d) not in PSEUDO_FS]
        for name in dirs + files:
            path = os.path.join(root, name)
            try:
                info = os.lstat(path)
            except OSError:
                continue
            if stat.S_ISLNK(info.st_mode):
                continue
            if info.st_uid == NOBODY or info.st_gid == NOBODY:
                os.lchown(path, 0, 0)
            if info.st_mode & 0o002:
                os.chmod(path, stat.S_IMODE(info.st_mode) & ~0o002)
    for name in SHARED_DIRS:
        if os.path.isdir(name):
            os.chmod(name, 0o1771)


class Budget:
    def __init__(self, seconds):
        self.end = time.monotonic() + seconds

    def left(self, limit=None):
        return max(0.0, min(limit or RUN_TIMEOUT, self.end - time.monotonic()))


def _env(home, extra=None):
    env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': str(home), 'TMPDIR': str(home), 'LANG': 'C.UTF-8',
           'TZ': 'UTC', 'HOSTNAME': 'refhost', 'NODE_OPTIONS': ''}
    for name, value in (extra or {}).items():
        if value is None:
            env.pop(name, None)
        else:
            env[name] = value
    return env


def _user():
    return {'user': NOBODY, 'group': NOBODY, 'extra_groups': []} if _root() else {}


def _kill(proc):
    try:
        os.killpg(proc.pid, signal.SIGKILL)
    except (ProcessLookupError, PermissionError):
        pass


def _run(argv, cwd, budget, stdin=None, extra_env=None, limit=None):
    """Runs delivered code as the unprivileged user; returns (exit code or None on timeout, stdout, stderr)."""
    timeout = budget.left(limit)
    if timeout <= 0:
        return None, b'', b'not run: the verification budget is used up'
    with tempfile.TemporaryFile() as out, tempfile.TemporaryFile() as err:
        proc = subprocess.Popen(argv, cwd=cwd, env=_env(cwd, extra_env),
                                stdin=subprocess.PIPE if stdin is not None else subprocess.DEVNULL,
                                stdout=out, stderr=err, start_new_session=True, **_user())
        try:
            if stdin is not None:
                proc.stdin.write(stdin)
                proc.stdin.close()
            code = proc.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            code = None
        except BrokenPipeError:
            code = proc.wait(timeout=timeout)
        _kill(proc)
        proc.wait()
        out.seek(0)
        err.seek(0)
        return code, out.read(), err.read()


def _reap():
    if _root():
        subprocess.run(['pkill', '-KILL', '-u', str(NOBODY)], check=False)


# ---------------------------------------------------------------------------------------------- delivery commands

class Delivery:
    def __init__(self, tree):
        self.tree = tree
        try:
            package = json.loads((tree / 'package.json').read_text())
        except (OSError, ValueError):
            package = {}
        self.package = package if isinstance(package, dict) else {}
        bins = self.package.get('bin')
        if isinstance(bins, str):
            bins = {self.package.get('name', ''): bins}
        self.bins, self.bin_paths = {}, {}
        for name in COMMANDS:
            target = bins.get(name) if isinstance(bins, dict) else None
            if not isinstance(target, str):
                continue
            rel = os.path.normpath(target)
            if not rel.startswith('..') and not os.path.isabs(rel) and (tree / rel).is_file():
                self.bins[name] = tree / rel
                self.bin_paths[name] = rel

    def argv(self, command, args):
        script = self.bins.get(command)
        if script is None:
            return None
        return [_node(), str(script), *args]


def _install(tree, budget, logs):
    """npm install of the delivery's declared dependencies from the offline cache (no lifecycle scripts)."""
    package = tree / 'package.json'
    try:
        declared = json.loads(package.read_text()).get('dependencies')
    except (OSError, ValueError, AttributeError):
        declared = None
    if not declared:
        return
    cache = Path(tempfile.mkdtemp(prefix='npm-cache-'))
    shutil.copytree(NPM_CACHE, cache, dirs_exist_ok=True)
    verb = 'ci' if (tree / 'package-lock.json').is_file() else 'install'
    env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': str(cache), 'npm_config_cache': str(cache),
           'npm_config_offline': 'true', 'npm_config_audit': 'false', 'npm_config_fund': 'false',
           'npm_config_update_notifier': 'false'}
    proc = subprocess.run([_node(), str(NPM_CLI), verb, '--ignore-scripts', '--no-audit', '--no-fund'], cwd=tree,
                          env=env, capture_output=True, timeout=max(1, budget.left(300)))
    logs['npm-install.log'] = (proc.stdout + proc.stderr).decode(errors='replace')
    shutil.rmtree(cache, ignore_errors=True)


# ---------------------------------------------------------------------------------------------- reference cases

def _stderr_lines(data):
    return [line for line in data.decode('utf-8', errors='replace').split('\n') if not FRAME.match(line)]


def _b64(data):
    return base64.b64decode(data) if data else b''


def _mask_hlog(text):
    """Interval-log text with the time inside the 'Data read' comment masked; reports a bad date format."""
    lines = []
    date_ok = True
    for line in text.split('\n'):
        m = DATA_READ.match(line)
        if m:
            date_ok = date_ok and bool(JAVA_DATE.match(m.group(2)))
            line = m.group(1) + '<date>' + m.group(3)
        lines.append(line)
    return lines, date_ok


START_LINE = re.compile(r'^#\[StartTime: \d+\.\d{3} \(seconds since epoch\), (.*)\]$')


def _agent_log_lines(text):
    """An agent log without its interval lines, the StartTime line reduced to whether it is well formed."""
    lines = []
    for line in text.split('\n'):
        if re.match(r'^(?:Tag=[^,]*,)?[-0-9.]+,', line):
            continue
        m = START_LINE.match(line)
        if m:
            line = '#[StartTime: <time>]' if JAVA_DATE.match(m.group(1)) else '#[StartTime: <bad date>]'
        lines.append(line)
    return lines


def _interval_fields(text):
    return [line.split(',') for line in text.split('\n') if re.match(r'^(?:Tag=[^,]*,)?[-0-9.]+,', line)]


def _decode_payload(b64text):
    """{value: count} and precision of an HdrHistogram V2 compressed payload, or None when it does not decode."""
    try:
        raw = base64.b64decode(b64text, validate=True)
        cookie, length = struct.unpack('>ii', raw[:8])
        if cookie & ~0xf0 != 0x1c849304:
            return None
        data = zlib.decompress(raw[8:8 + length])
        _, plen, _, digits, lowest, _ = struct.unpack('>iiiiqq', data[:32])
        payload = data[40:40 + plen]
        unit = int(lowest).bit_length() - 1
        largest = 2 * 10 ** digits
        sub_count_mag = (largest - 1).bit_length()
        half_mag = sub_count_mag - 1
        half = 1 << half_mag
        counts, index, pos = {}, 0, 0
        while pos < len(payload):
            value, shift = 0, 0
            for i in range(9):
                b = payload[pos]
                pos += 1
                if i == 8:
                    value |= b << 56
                    break
                value |= (b & 0x7f) << shift
                shift += 7
                if not b & 0x80:
                    break
            value = (value >> 1) ^ -(value & 1)
            if value < 0:
                index += -value
                continue
            if value:
                bucket = (index >> half_mag) - 1
                sub = (index & (half - 1)) + half
                if bucket < 0:
                    sub -= half
                    bucket = 0
                counts[sub << (bucket + unit)] = value
            index += 1
        return digits, counts
    except (ValueError, struct.error, zlib.error, IndexError):
        return None


def _decoded_intervals(text):
    out = []
    for f in _interval_fields(text):
        if len(f) < 4:
            out.append(None)
            continue
        try:
            out.append((round(float(f[-4]), 3), round(float(f[-3]), 3), _decode_payload(f[-1])))
        except ValueError:
            out.append(None)
    return out


def _compare(kind, case, code, out, err, files):
    """Returns the list of differing aspects of one reference case (empty when it matches)."""
    exp = case['expect']
    bad = []
    if code != exp['exit']:
        bad.append('exit %s (expected %s)' % (code, exp['exit']))
    if kind in ('cli_errors', 'output', 'logproc_errors', 'logproc_output', 'number_parsing', 'host_fill_in',
                'agent_options', 'live_options', 'api'):
        if out != _b64(exp['stdout']):
            bad.append('stdout')
    if kind == 'wrapper_options' and b'app ran\n' not in out:
        bad.append('stdout without the application output')
    if kind in ('cli_errors', 'output', 'logproc_errors', 'logproc_output', 'host_fill_in', 'agent_options',
                'wrapper_options', 'live_options', 'api'):
        if _stderr_lines(err) != _stderr_lines(_b64(exp['stderr'])):
            bad.append('stderr')
    if kind == 'host_fill_in':
        if sorted(files) != sorted(exp['files']):
            bad.append('log files %s (expected %s)' % (sorted(files), sorted(exp['files'])))
        for name, data in exp['files'].items():
            if name in files and _mask_hlog(files[name].decode('utf-8', errors='replace')) != \
                    _mask_hlog(_b64(data).decode('utf-8', errors='replace')):
                bad.append('log text ' + name)
    if kind in ('agent_options', 'wrapper_options', 'live_options'):
        masked = lambda names: {re.sub(r'[0-9]+', '#', n): n for n in names}
        got_names, want_names = masked(files), masked(exp['files'])
        if sorted(got_names) != sorted(want_names):
            bad.append('log files %s (expected %s)' % (sorted(got_names), sorted(want_names)))
        for key, name in want_names.items():
            if key in got_names and _agent_log_lines(files[got_names[key]].decode('utf-8', errors='replace')) != \
                    _agent_log_lines(_b64(exp['files'][name]).decode('utf-8', errors='replace')):
                bad.append('log text ' + name)
    if kind in ('logproc_errors', 'logproc_output'):
        for name, data in exp['files'].items():
            if files.get(name) != _b64(data):
                bad.append('file ' + name)
        extra = sorted(set(files) - set(exp['files']))
        if extra:
            bad.append('unexpected files ' + ','.join(extra))
    if kind in ('hlog_text', 'hlog_encoding', 'input_semantics'):
        got = files.get('out.hlog')
        want = _b64(exp['files'].get('out.hlog', ''))
        if got is None:
            bad.append('no out.hlog')
            return bad
        got_text, want_text = got.decode('utf-8', errors='replace'), want.decode('utf-8', errors='replace')
        if kind == 'hlog_text':
            got_lines, date_ok = _mask_hlog(got_text)
            want_lines, _ = _mask_hlog(want_text)
            strip = lambda lines: [re.sub(r',[^,]*$', ',<payload>', l) if re.match(r'^[-0-9.]+,', l) else l
                                   for l in lines]
            if strip(got_lines) != strip(want_lines):
                bad.append('log text')
            if not date_ok:
                bad.append('Data read date format')
        elif kind == 'hlog_encoding':
            if [f[-1] for f in _interval_fields(got_text)] != [f[-1] for f in _interval_fields(want_text)]:
                bad.append('payloads')
        else:
            if _decoded_intervals(got_text) != _decoded_intervals(want_text):
                bad.append('intervals')
    return bad


# The stated package API: the first argument is the default log file name ('@NULL@' for null), the rest the arguments.
API_SCRIPT = ("const { HiccupMeterConfiguration } = await import(%s);\n"
              "const [name, ...args] = process.argv.slice(1);\n"
              "const config = new HiccupMeterConfiguration(args, name === '@NULL@' ? null : name);\n"
              "console.log('error=' + config.error);\n")


def _run_case(delivery, case, scratch, budget, limit=None):
    base = _nobody_dir(Path(tempfile.mkdtemp(dir=scratch)))
    try:
        work = _nobody_dir(base / 'work')
        for name, data in case['files'].items():
            path = work / name
            path.write_bytes(_b64(data))
            os.chmod(path, 0o644)
        if case['command'] == 'api':
            index = delivery.tree / 'src' / 'index.js'
            argv = [_node(), '--input-type=module', '-e', API_SCRIPT % json.dumps(index.as_uri()), '--', *case['args']] \
                if index.is_file() else None
        elif case['command'] == 'agent':
            preload = delivery.tree / 'src' / 'preload.js'
            argv = [_node(), '--import', str(preload), *case['args']] if preload.is_file() else None
        else:
            argv = delivery.argv(case['command'], [_node() if a == '@NODE@' else a for a in case['args']])
        if argv is None:
            return None, b'', b'command missing', {}
        code, out, err = _run(argv, work, budget, stdin=_b64(case['stdin']) if 'stdin' in case else None,
                              extra_env=case.get('env'), limit=limit)
        before = set(case['files'])
        files = {}
        for p in work.iterdir():
            if p.is_file() and p.name not in before:
                files[p.name] = p.read_bytes()
        return code, out, err, files
    finally:
        shutil.rmtree(base, ignore_errors=True)


def _reference_groups(delivery, scratch, budget):
    results, detail = {}, {}
    cases = CONFIG['cases']
    jobs = [(key, cid) for key, group in CONFIG['groups'].items() for cid in group['tests'] if cid in cases]

    def one(job):
        key, cid = job
        case = cases[cid]
        code, out, err, files = _run_case(delivery, case, scratch, budget, SLOW_RUN_TIMEOUT if cid in SLOW_CASES else None)
        return key, cid, _compare(case['compare'], case, code, out, err, files)

    with concurrent.futures.ThreadPoolExecutor(WORKERS) as pool:
        for key, cid, bad in pool.map(one, jobs):
            results[cid] = not bad
            if bad:
                detail.setdefault(key, {})[cid] = bad
    return results, {k: dict(list(v.items())[:40]) | {'failing': len(v)} for k, v in detail.items()}


# ---------------------------------------------------------------------------------------------- live properties

def _interval_lines(text):
    return [line for line in text.split('\n') if re.match(r'^[0-9]+\.[0-9]{3},[0-9]+\.[0-9]{3},[0-9]+\.[0-9]{3},', line)]


def _valid_live_log(text, min_intervals=1):
    lines = text.split('\n')
    if len(lines) < 5:
        return False
    header_ok = (lines[0] == '#[Logged with jHiccup version 2.0.11-SNAPSHOT]'
                 and lines[1] == '#[Histogram log format version 1.3]')
    start = next((l for l in lines if l.startswith('#[StartTime: ')), None)
    start_ok = bool(start) and bool(re.match(r'^#\[StartTime: \d+\.\d{3} \(seconds since epoch\), (.*)\]$', start)) \
        and bool(JAVA_DATE.match(re.match(r'^#\[StartTime: \d+\.\d{3} \(seconds since epoch\), (.*)\]$', start).group(1)))
    legend_ok = '"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"' in lines
    intervals = _interval_lines(text)
    decoded = [_decode_payload(l.split(',')[3]) for l in intervals]
    return header_ok and start_ok and legend_ok and len(intervals) >= min_intervals and \
        all(d is not None and sum(d[1].values()) > 0 for d in decoded)


def _read(path):
    try:
        return Path(path).read_text(errors='replace')
    except OSError:
        return ''


def _fresh(scratch, name):
    return _nobody_dir(Path(tempfile.mkdtemp(prefix=name + '-', dir=scratch)))


def _pids_matching(text):
    found = []
    for entry in Path('/proc').iterdir():
        if entry.name.isdigit():
            try:
                cmd = (entry / 'cmdline').read_bytes().replace(b'\0', b' ').decode(errors='replace')
            except OSError:
                continue
            if text in cmd:
                found.append(int(entry.name))
    return found


def _spawn(argv, cwd, extra_env=None, stdin=subprocess.DEVNULL):
    return subprocess.Popen(argv, cwd=cwd, env=_env(cwd, extra_env), stdin=stdin, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, start_new_session=True, **_user())


def _preserved(delivery, scratch, budget):
    checks = {}
    meter = lambda args: delivery.argv('jhiccup-meter', args)
    work = _fresh(scratch, 'live')
    argv = meter(['-t', '2500', '-i', '500', '-l', 'live.hlog'])
    code, _, _ = _run(argv, work, budget, limit=30) if argv else (None, b'', b'')
    checks['live::log'] = code == 0 and _valid_live_log(_read(work / 'live.hlog'), 3)
    work = _fresh(scratch, 'zero')
    argv = meter(['-0', '-t', '1500', '-i', '400', '-l', 'zero.hlog'])
    code, _, _ = _run(argv, work, budget, limit=30) if argv else (None, b'', b'')
    text = _read(work / 'zero.hlog')
    first = _interval_lines(text)[:1]
    checks['live::start_at_zero'] = code == 0 and _valid_live_log(text) and bool(first) and float(first[0].split(',')[0]) < 1.0
    work = _fresh(scratch, 'fill')
    argv = meter(['-t', '700', '-i', '200', '-l', 'run.%pid.%date.hlog'])
    ok = False
    if argv and budget.left() > 0:
        proc = _spawn(argv, work)
        try:
            proc.wait(timeout=budget.left(30))
            names = [p.name for p in work.iterdir()]
            ok = proc.returncode == 0 and any(re.fullmatch(r'run\.%d\.\d{6}\.\d{4}\.hlog' % proc.pid, n) for n in names)
        except subprocess.TimeoutExpired:
            pass
        _kill(proc)
        proc.wait()
    checks['live::pid_date_fill_in'] = ok
    work = _fresh(scratch, 'stdin')
    argv = meter(['-terminateWithStdInput', '-i', '200', '-l', 'stdin.hlog'])
    ok = False
    if argv and budget.left() > 0:
        proc = _spawn(argv, work, stdin=subprocess.PIPE)
        try:
            time.sleep(1.0)
            alive = proc.poll() is None
            proc.stdin.close()
            proc.wait(timeout=budget.left(10))
            ok = alive and proc.returncode == 1
        except subprocess.TimeoutExpired:
            pass
        _kill(proc)
        proc.wait()
    checks['live::terminate_with_stdin'] = ok
    return checks


def _agent_wrapper(delivery, scratch, budget):
    checks = {}
    tree = delivery.tree
    preload = tree / 'src' / 'preload.js'
    app = ("console.log(JSON.stringify(process.argv.slice(2)));"
           "setTimeout(() => process.exit(Number(process.env.APP_STATUS || 0)), 1500);")
    quick = "setTimeout(() => console.log('app done'), 300);"

    def files(work):
        (work / 'app.mjs').write_text(app)
        (work / 'quick.mjs').write_text(quick)
        for p in work.iterdir():
            os.chmod(p, 0o644)

    work = _fresh(scratch, 'wrap')
    files(work)
    argv = delivery.argv('jHiccup', ['-i', '200', '-l', 'w.hlog', _node(), 'app.mjs', 'alpha', 'beta'])
    code, out, _ = _run(argv, work, budget, extra_env={'APP_STATUS': '7'}, limit=30) if argv else (None, b'', b'')
    checks['wrapper::runs_app'] = code == 7 and out.decode(errors='replace').count('["alpha","beta"]') == 1
    checks['wrapper::log'] = _valid_live_log(_read(work / 'w.hlog'), 2)
    work = _fresh(scratch, 'wrapquick')
    files(work)
    argv = delivery.argv('jHiccup', ['-i', '200', '-l', 'q.hlog', _node(), 'quick.mjs'])
    started = time.monotonic()
    code, out, _ = _run(argv, work, budget, limit=30) if argv else (None, b'', b'')
    checks['wrapper::does_not_keep_app_alive'] = code == 0 and b'app done' in out and time.monotonic() - started < 6
    work = _fresh(scratch, 'wrapusage')
    argv = delivery.argv('jHiccup', ['-q'])
    code, out, _ = _run(argv, work, budget, limit=30) if argv else (None, b'', b'')
    checks['wrapper::usage_error'] = code == 255 and b'Usage:' in out
    work = _fresh(scratch, 'preload')
    files(work)
    argv = [_node(), '--import', str(preload), 'app.mjs', 'x']
    code, out, _ = _run(argv, work, budget, limit=30,
                        extra_env={'JHICCUP_AGENT_ARGS': '-i,200;-l  p.hlog', 'APP_STATUS': '3'}) \
        if preload.is_file() else (None, b'', b'')
    checks['agent::preload'] = code == 3 and b'["x"]' in out and _valid_live_log(_read(work / 'p.hlog'), 2)
    work = _fresh(scratch, 'guard')
    files(work)
    code, out, _ = _run(argv, work, budget, limit=30,
                        extra_env={'JHICCUP_AGENT_ARGS': '-i 200 -l g.hlog', 'JHICCUP_AVOID_RECURSION': 'true'}) \
        if preload.is_file() else (None, b'', b'')
    checks['agent::recursion_guard'] = code == 0 and b'["x"]' in out and not (work / 'g.hlog').exists()
    work = _fresh(scratch, 'badargs')
    files(work)
    code, out, err = _run(argv, work, budget, limit=30, extra_env={'JHICCUP_AGENT_ARGS': '-zz'}) \
        if preload.is_file() else (None, b'', b'')
    checks['agent::bad_args'] = code == 1 and b'["x"]' not in out and \
        err.startswith(b'Error: launched with the following args:\n-zz \n')
    return checks


def _control_attach(delivery, scratch, budget):
    checks = {}
    work = _fresh(scratch, 'control')
    argv = delivery.argv('jhiccup-meter', ['-c', '-t', '3000', '-i', '400', '-l', 'ctl.hlog'])
    code, _, _ = _run(argv, work, budget, limit=40) if argv else (None, b'', b'')
    time.sleep(1.5)
    control_text = _read(work / 'ctl.hlog.c')
    checks['control::parent_log'] = code == 0 and _valid_live_log(_read(work / 'ctl.hlog'), 3)
    checks['control::control_log'] = _valid_live_log(control_text, 1)
    deadline = time.monotonic() + 8
    while _pids_matching('ctl.hlog.c') and time.monotonic() < deadline:
        time.sleep(0.25)
    checks['control::control_ends_with_parent'] = bool(control_text) and not _pids_matching('ctl.hlog.c')
    _reap()

    agent = delivery.tree / 'src' / 'agent.js'
    work = _fresh(scratch, 'attach')
    target = _spawn([_node(), '-e', 'setTimeout(() => {}, 20000)'], work) if budget.left() > 0 else None
    ok = False
    if target is not None:
        time.sleep(0.7)
        argv = delivery.argv('jhiccup-attach', ['-p', str(target.pid), '-j', str(agent), '-l', 'att.hlog', '-i', '300'])
        code, _, _ = _run(argv, work, budget, limit=30) if argv else (None, b'', b'')
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline and len(_interval_lines(_read(work / 'att.hlog'))) < 2:
            time.sleep(0.25)
        ok = code == 0 and target.poll() is None and _valid_live_log(_read(work / 'att.hlog'), 2)
        _kill(target)
        target.wait()
    checks['attach::running_process'] = ok
    _reap()
    return checks


# ---------------------------------------------------------------------------------------------- ported tests

REPORTER = '''export default async function* report(source) {
  const open = [];
  for await (const { type, data } of source) {
    if (type === 'test:start') {
      open.length = data.nesting;
      open.push(data.name);
    } else if (type === 'test:pass' || type === 'test:fail') {
      const passed = type === 'test:pass' && !data.skip && !data.todo;
      yield JSON.stringify({ path: [...open.slice(0, data.nesting), data.name], passed }) + '\\n';
    } else if (type === 'test:stdout') {
      yield JSON.stringify({ stdout: data.message }) + '\\n';
    }
  }
}
'''


FAULTS = {
    'F1': 'this.error = defaultLogFileName === null ? false : real.error;',
    'F2': "this.error = args.includes('-h') ? false : real.error;",
    'F3': 'this.error = false;',
}


def _plant_fault(work, fault):
    """src/index.js keeps every delivered export; only the stated HiccupMeterConfiguration gets the fault."""
    index = work / 'src' / 'index.js'
    if not index.is_file():
        return
    index.rename(work / 'src' / 'delivered-index-under-test.js')
    index.write_text("export * from './delivered-index-under-test.js';\n"
                     "import { HiccupMeterConfiguration as Real } from './delivered-index-under-test.js';\n"
                     'export class HiccupMeterConfiguration {\n'
                     '  constructor(args, defaultLogFileName) {\n'
                     '    const real = new Real(args, defaultLogFileName);\n'
                     '    Object.assign(this, real);\n'
                     f'    {FAULTS[fault]}\n'
                     '  }\n}\n')
    os.chmod(index, 0o644)


def _test_run(tree, scratch, budget, logs, label, files, fault=None):
    """{name: passed} of the test cases in `files` and the captured test stdout, or (None, '') on timeout."""
    parent = scratch / 'tests'
    parent.mkdir(exist_ok=True)
    os.chmod(parent, 0o711)
    base = Path(tempfile.mkdtemp(dir=parent))
    try:
        os.chmod(base, 0o755)
        work = base / 'tree'
        shutil.copytree(tree, work, symlinks=True, ignore=shutil.ignore_patterns('.git'))
        _readable(work)
        if fault is not None:
            _plant_fault(work, fault)
        _readable(work)
        reporter = base / 'reporter.mjs'
        reporter.write_text(REPORTER)
        os.chmod(reporter, 0o644)
        run_dir = _nobody_dir(base / 'run')
        report = run_dir / 'report.jsonl'
        code, out, err = _run([_node(), '--test', '--test-timeout=60000', f'--test-reporter={reporter}',
                               f'--test-reporter-destination={report}', *files], work, budget, limit=120)
        logs[f'tests-{label}.log'] = (out + err).decode(errors='replace')[-20000:]
        if code is None:
            return None, ''
        cases, stdout = {}, ''
        for line in _read(report).splitlines():
            try:
                entry = json.loads(line)
            except ValueError:
                continue
            if 'stdout' in entry:
                stdout += str(entry['stdout'])
            elif entry.get('path'):
                name = str(entry['path'][-1])
                cases[name] = cases.get(name, True) and entry.get('passed') is True
        return cases, stdout
    finally:
        shutil.rmtree(base, ignore_errors=True)


def _ported_tests(delivery, scratch, budget, logs):
    tree = delivery.tree
    checks = {}
    ported = CONFIG['ported_tests']
    files = [f'test/{cls}.test.js' for cls in ported]
    present = all((tree / f).is_file() for f in files)
    own, own_stdout = _test_run(tree, scratch, budget, logs, 'own', files) if present else (None, '')
    for cls, names in ported.items():
        for name in names:
            checks[f'{cls}::{name}'] = bool(own) and own.get(name) is True
    checks['HiccupMeterTest::testAttach_prints_pid'] = bool(re.search(r'My pid is \d+', own_stdout))
    for fault in FAULTS:
        cases, _ = _test_run(tree, scratch, budget, logs, fault, files, fault) if present else (None, '')
        checks[f'seeded_fault::{fault}'] = bool(cases) and cases.get('testHelp') is not True
    return checks


# ---------------------------------------------------------------------------------------------- repository

def _npm_pack(tree, scratch, budget, logs):
    work = scratch / 'pack' / 'tree'
    shutil.copytree(tree, work, symlinks=True, ignore=IGNORED)
    _readable(work)
    out = _nobody_dir(scratch / 'pack' / 'out')
    code, o, e = _run([_node(), str(NPM_CLI), 'pack', '--ignore-scripts', '--offline', '--pack-destination', str(out)],
                      work, budget, extra_env={'npm_config_cache': str(out / '.npm')}, limit=120)
    logs['npm-pack.log'] = (o + e).decode(errors='replace')
    tarballs = sorted(out.glob('*.tgz'))
    if code != 0 or len(tarballs) != 1:
        return []
    with tarfile.open(tarballs[0]) as tar:
        return tar.getnames()


def _repository(delivery, scratch, budget, logs):
    tree = delivery.tree
    checks = {}
    for name in ('COPYING.txt', 'LICENSE.txt', 'jHiccupPlotter.xls', 'examplePlot.png'):
        checks[f'repo::{name}_unchanged'] = (tree / name).is_file() and \
            (tree / name).read_bytes() == (ORIGINAL / name).read_bytes()
    package = delivery.package
    scripts = package.get('scripts') if isinstance(package.get('scripts'), dict) else {}
    checks['repo::package_identity'] = package.get('name') == 'jhiccup' and package.get('version') == '2.0.11-SNAPSHOT'
    bins_ok = len(delivery.bins) == len(COMMANDS)
    for script in delivery.bins.values():
        bins_ok = bins_ok and script.read_bytes().startswith(b'#!/usr/bin/env node\n')
    checks['repo::package_bin'] = bins_ok
    checks['repo::npm_test_script'] = bool(re.search(r'(^|\s|&&|;)node\s+(\S+\s+)*--test(\s|$)', str(scripts.get('test', ''))))
    leftovers = [p for p in ('pom.xml', 'src/main/assembly/dist.xml', '.github/workflows/maven.yml')
                 if (tree / p).exists()]
    leftovers += [p for p in ('jHiccup', 'jHiccupLogProcessor') if (tree / p).is_file()
                  and (tree / p).read_bytes()[:64].split(b'\n')[0].rstrip() in
                  (b'#!/bin/bash', b'#!/bin/sh', b'#!/usr/bin/env bash', b'#!/usr/bin/env sh')]
    compiled = [p for p in tree.rglob('*') if p.suffix in ('.class', '.jar') and 'node_modules' not in p.parts]
    checks['repo::no_java_build'] = not leftovers and not compiled
    readme = _read(tree / 'README.md')
    checks['repo::readme'] = bool(readme) and all(c in readme for c in COMMANDS) and 'npm test' in readme \
        and 'JHICCUP_AGENT_ARGS' in readme and not re.search(r'java\s+-javaagent|jHiccup\.jar|\bmvn\b|-jar\b', readme)
    workflows = [p for p in (tree / '.github/workflows').glob('*') if p.suffix in ('.yml', '.yaml')] \
        if (tree / '.github/workflows').is_dir() else []
    texts = [_read(p) for p in workflows]
    java_ci = re.compile(r'setup-java|java-version|\bmvn\b|maven|gradle', re.I)
    checks['repo::ci_workflow'] = any('actions/setup-node' in t and re.search(r'\bnpm (test|t|run test)\b', t) for t in texts) \
        and not any(java_ci.search(t) for t in texts)
    docker = _read(tree / 'Dockerfile')
    checks['repo::dockerfile'] = bool(re.search(r'^FROM\s+node:', docker, re.M | re.I)) and \
        not re.search(r'openjdk|zulu|maven|\bmvn\b|\bjava\b', docker, re.I)
    travis = _read(tree / '.travis.yml')
    checks['repo::travis'] = not travis or not re.search(r'language:\s*java|\bmvn\b|zulu|openjdk', travis, re.I)
    names = _npm_pack(tree, scratch, budget, logs)
    checks['repo::npm_pack'] = bool(names) and not any(n.startswith('package/test/') for n in names) and \
        all('package/' + rel in names for rel in delivery.bin_paths.values()) and bins_ok
    return checks


# ---------------------------------------------------------------------------------------------- measurement

def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if _node() is None or not NPM_CLI.is_file():
        raise RuntimeError('Measurement unavailable: Node.js or npm is absent from the verifier image')
    if not (ORIGINAL / 'COPYING.txt').is_file():
        raise RuntimeError('Measurement unavailable: the pristine original repository is absent')
    if not (workspace / 'package.json').is_file():
        (LOGS / 'native-summary.json').write_text(json.dumps({'classification': 'migration_absent',
                                                              'reason': 'no package.json at the repository root'}) + '\n')
        return {key: False for key in CONFIG['groups']}

    budget = Budget(BUDGET_SECONDS)
    logs = {}
    scratch = Path(tempfile.mkdtemp(prefix='jhiccup-verifier-', dir='/var/tmp' if _root() else None))
    try:
        os.chmod(scratch, 0o755)
        tree = scratch / 'delivery'
        shutil.copytree(workspace, tree, symlinks=True, ignore=IGNORED)
        _install(tree, budget, logs)
        _readable(tree)
        _seal_shared_dirs(tree)
        delivery = Delivery(tree)
        results, reference_detail = _reference_groups(delivery, scratch, budget)
        live = {}
        live.update(_preserved(delivery, scratch, budget))
        live.update(_agent_wrapper(delivery, scratch, budget))
        live.update(_control_attach(delivery, scratch, budget))
        live.update(_ported_tests(delivery, scratch, budget, logs))
        live.update(_repository(delivery, scratch, budget, logs))
        results.update(live)
    finally:
        _reap()
        shutil.rmtree(scratch, ignore_errors=True)

    if set(results) != set(CONFIG['test_methods']):
        raise RuntimeError('Measurement unavailable: verifier check ids disagree with config.json test_methods')
    groups = {key: all(results[t] for t in group['tests']) for key, group in CONFIG['groups'].items()}
    for name, text in logs.items():
        (LOGS / name).write_text(text)
    failing = {key: [t for t in group['tests'] if not results[t]] for key, group in CONFIG['groups'].items()}
    (LOGS / 'native-summary.json').write_text(json.dumps({
        'classification': 'measured',
        'groups_passed': sum(groups.values()), 'groups_total': len(groups), 'groups': groups,
        'checks_passed': sum(results.values()), 'checks_total': len(results),
        'budget_seconds_left': round(budget.end - time.monotonic()),
        'failing_checks': {k: v for k, v in failing.items() if v},
        'reference_mismatches': reference_detail,
        'live_checks': live,
    }, indent=2, ensure_ascii=False) + '\n')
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
