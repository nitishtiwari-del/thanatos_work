"""Behaviour score for the eva Rust -> JavaScript migration: black-box probes of the delivered Node program.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in config.json.
All groups share one measurement. A group passes only when every case in it passes, so the measurement stops
running a group's cases after its first failure.

Command cases run `node bin/eva.js ARGS` and compare stdout, stderr and the exit code byte for byte with the
recorded expectation. REPL cases pipe stdin into the program with HOME, XDG_DATA_HOME and XDG_CACHE_HOME pointing
at a fresh directory (or the values the case sets) after building the files the case lists, and compare the files
the case records afterwards. Terminal cases run the program on a pseudo-terminal (80x24 or the case's size), type
the recorded keys one at a time, may change the window size between keys, and compare the history file and the exit
code, and for display cases the whole output.

The delivered test/ suite runs with `node --test` on the delivered tree (original test names, a clean pass). Each
per-area test file of instruction section 7 item 2 has a group of its own: the file runs alone on the reference tree
in config.json, unchanged and with each seeded single fault of its area; every run gets a fresh copy as a user id of
its own, nothing writable is shared between runs and the runs happen in random order. Test files may import only the
stated modules. The lint and format scripts run on the delivery and on copies with one planted file each; workflows are read
as YAML. The error-position group imports the delivered src/index.js in one Node.js process (position_driver.mjs).

Every process the measurement starts must end before one shared deadline (BUDGET seconds after the measurement
starts): a case that cannot start or finish before it fails. A missing delivery (no package.json) scores 0 for every
group. Infrastructure problems (node missing, the reference tree failing to apply a fault) raise, so the trial is
reported as a verifier error, not a score.
"""
import concurrent.futures
import fcntl
import json
import os
from pathlib import Path
import pty
import pwd
import random
import re
import select
import shutil
import signal
import stat
import struct
import subprocess
import tempfile
import termios
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
SOURCES = CONFIG['source_files']
CASES = json.loads(SOURCES['cases.json'])
FAULTS = json.loads(SOURCES['mutants.json'])
POSITIONS = json.loads(SOURCES['positions.json'])
TEST_NAMES = json.loads(SOURCES['test_names.json'])
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
TIMEOUT = CONFIG['timeout_seconds']
SUITE_TIMEOUT = 120
POSITION_TIMEOUT = 60
CHECK_TIMEOUT = 120
# The whole measurement's deadline; the verifier's timeout_sec (7200) also covers the judge (judge_timeout 1800).
BUDGET = int(os.environ.get('EVA_VERIFIER_BUDGET', '4800'))
IGNORE = shutil.ignore_patterns('.git', 'node_modules', '._*')
# Delivered code runs as an unprivileged user, so it cannot read /tests or write the reward files.
SANDBOX_UID = 1000
SANDBOX = ['setpriv', f'--reuid={SANDBOX_UID}', f'--regid={SANDBOX_UID}', '--clear-groups'] if os.geteuid() == 0 else []
TAP_LINE = re.compile(r'^\s*(not ok|ok) \d+ - (.*?)(?: # (SKIP|TODO)\b.*)?$')
PASTE = re.compile(rb'\x1b\[\?2004([hl])')
# The names a program run without a usable HOME may create in the sandbox user's passwd home.
PASSWD_NAMES = ('.local', '.cache', 'history.txt', 'previous_ans.txt')
NPM_TEST = r'\bnpm\s+(?:test|tst|t|run(?:-script)?\s+test)\b'
NIX_RUST = re.compile(r'rust(?:c|fmt|up|platform|-overlay|-analyzer|-src|-bin|_)|buildrustpackage|cargo|naersk|clippy'
                      r'|\bbacon\b|\bfenix\b|\bcrane\b', re.I)
# The Rust library's public items (src/lib.rs, `pub mod error`, `pub mod lex`) as exports of src/index.js.
API = ('Token', 'operate', 'apply', 'CONSTANTS', 'FUNCTIONS', 'OPERATORS', 'AngleUnit', 'FunctionContext', 'CalcError',
       'MathError', 'evalExpr', 'Operator', 'Function', 'Relation')
CRATE_KEYWORDS = ('calculator', 'repl', 'math', 'cli', 'bc')
CRATE_CATEGORIES = ('command-line-interface', 'science', 'parser-implementations')

os.umask(0o022)
_lock = threading.Lock()
_outcomes: dict | None = None
_deadline = time.monotonic() + BUDGET
# Each run of a delivered test suite gets a user id of its own (section 7 item 2).
_uid_lock = threading.Lock()
_next_uid = 2000
BUILTINS = frozenset(('assert', 'assert/strict', 'buffer', 'child_process', 'crypto', 'events', 'fs', 'fs/promises', 'os',
                      'path', 'path/posix', 'process', 'readline', 'stream', 'string_decoder', 'test', 'timers',
                      'timers/promises', 'tty', 'url', 'util', 'worker_threads', 'zlib'))


def _left():
    return _deadline - time.monotonic()


def _program(tree):
    return ['node', str(tree / 'bin' / 'eva.js')]


def _text(data):
    return data.decode('utf-8', 'surrogateescape')


def _run(argv, cwd, env, stdin='', timeout=TIMEOUT, retry=True):
    """Runs one process as the sandbox user; returns (stdout, stderr, code), or None after its timeouts."""
    for _ in range(2 if retry else 1):
        limit = min(timeout, _left())
        if limit <= 0:
            return None
        result = _run_once(argv, cwd, env, stdin, limit)
        if result is not None:
            return result
    return None


def _run_once(argv, cwd, env, stdin, timeout, sandbox=None):
    proc = subprocess.Popen((SANDBOX if sandbox is None else sandbox) + argv, cwd=cwd, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = proc.communicate(stdin.encode('utf-8', 'surrogateescape'), timeout=timeout)
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        proc.communicate()
        return None
    return _text(out), _text(err), proc.returncode


def _scratch_dir(parent, prefix):
    path = Path(tempfile.mkdtemp(prefix=prefix, dir=parent))
    path.chmod(0o777)
    return path


def _base_env(home):
    return {'PATH': os.environ.get('PATH', '/usr/local/bin:/usr/bin:/bin'), 'HOME': str(home), 'LANG': 'C.UTF-8',
            'XDG_DATA_HOME': str(Path(home) / 'data'), 'XDG_CACHE_HOME': str(Path(home) / 'cache')}


def _case_env(case, home):
    """The base environment with the variables a case sets ('{home}' stands for its home) or removes (null)."""
    env = _base_env(home)
    for name, value in case.get('env', {}).items():
        if value is None:
            env.pop(name, None)
        else:
            env[name] = value.replace('{home}', str(home))
    return env


def _read(path):
    return _text(path.read_bytes()) if path.is_file() else None


def _own(root):
    """Gives a case's files to the sandbox user, as files in a home directory of its own."""
    if SANDBOX:
        subprocess.run(['chown', '-R', '-h', f'{SANDBOX_UID}:{SANDBOX_UID}', str(root)], check=True)


def _build(root, steps):
    """The files a case starts from, as [op, path, value] steps under root: dir, file, link, and mode (applied
    after the files are given to the sandbox user)."""
    for op, rel, *value in steps:
        path = root / rel
        if op == 'mode':
            continue
        path.parent.mkdir(parents=True, exist_ok=True)
        if op == 'dir':
            path.mkdir(exist_ok=True)
        elif op == 'file':
            path.write_bytes(value[0].encode('utf-8', 'surrogateescape'))
        elif op == 'link':
            path.symlink_to(value[0].replace('{home}', str(root)))
        else:
            raise RuntimeError(f'Measurement unavailable: unknown setup step {op!r}')
    _own(root)
    for op, rel, *value in steps:
        if op == 'mode':
            (root / rel).chmod(int(value[0], 8))


def _tree(root, names=None):
    """Every directory, file and link under root (under the given top-level names only, when given). A file maps
    to its content (previous_ans.txt only to its presence: its content is section 5 item 3's), history.txt also to
    its permission bits; a link to its target ('{home}' for root)."""
    out = {}
    if not root.is_dir():
        return out
    stack = [root / name for name in os.listdir(root) if names is None or name in names]
    while stack:
        path = stack.pop()
        rel = path.relative_to(root).as_posix()
        info = path.lstat()
        if stat.S_ISLNK(info.st_mode):
            out[rel] = ['link', os.readlink(path).replace(str(root), '{home}')]
        elif stat.S_ISDIR(info.st_mode):
            out[rel] = ['dir']
            stack.extend(path / name for name in os.listdir(path))
        elif stat.S_ISREG(info.st_mode) and path.name == 'previous_ans.txt':
            out[rel] = ['file']
        elif stat.S_ISREG(info.st_mode):
            out[rel] = ['file', _text(path.read_bytes())]
            if path.name == 'history.txt':
                out[rel].append(f'{info.st_mode & 0o777:o}')
        else:
            out[rel] = ['other']
    return out


def _passwd_home():
    if not SANDBOX:
        raise RuntimeError('Measurement unavailable: cases without a usable HOME need the sandbox user')
    return Path(pwd.getpwuid(SANDBOX_UID).pw_dir)


def _clear(root, names):
    for name in names:
        path = root / name
        if path.is_symlink() or path.is_file():
            path.unlink()
        elif path.is_dir():
            shutil.rmtree(path)


class _Terminal:
    """The program on a pseudo-terminal (80x24 unless the case sets its size); keys are written one at a time."""

    def __init__(self, argv, cwd, env, size=(24, 80)):
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', size[0], size[1], 0, 0))

        def take_terminal():
            os.setsid()
            fcntl.ioctl(0, termios.TIOCSCTTY, 0)

        self.proc = subprocess.Popen(SANDBOX + argv, cwd=cwd, env=env, stdin=slave, stdout=slave, stderr=slave,
                                     preexec_fn=take_terminal, close_fds=True)
        os.close(slave)
        self.master = master
        self.out = bytearray()
        self.closed = False

    def pump(self, wait):
        if self.closed:
            return
        ready, _, _ = select.select([self.master], [], [], max(wait, 0))
        if not ready:
            return
        try:
            chunk = os.read(self.master, 65536)
        except OSError:
            chunk = b''
        if chunk:
            self.out.extend(chunk)
        else:
            self.closed = True

    def settle(self, idle, maximum):
        """Waits until the program has written nothing for `idle` seconds (at most `maximum`)."""
        start = last = time.monotonic()
        size = len(self.out)
        while not self.closed:
            now = time.monotonic()
            if now - last >= idle or now - start >= maximum:
                return
            self.pump(min(idle - (now - last), maximum - (now - start)))
            if len(self.out) != size:
                size, last = len(self.out), time.monotonic()

    def wait_prompt(self, since, maximum):
        start = time.monotonic()
        while not self.closed and b'> ' not in self.out[since:] and time.monotonic() - start < maximum:
            self.pump(0.05)
        self.settle(0.08, 1.0)

    def send(self, data):
        try:
            os.write(self.master, data)
        except OSError:
            self.closed = True

    def resize(self, rows, cols):
        """Changes the window size; the kernel sends SIGWINCH to the program."""
        fcntl.ioctl(self.master, termios.TIOCSWINSZ, struct.pack('HHHH', rows, cols, 0, 0))

    def finish(self, maximum):
        start = time.monotonic()
        while self.proc.poll() is None and time.monotonic() - start < maximum:
            self.pump(0.05)
        code = self.proc.poll()
        if code is None:
            os.killpg(self.proc.pid, signal.SIGKILL)
            self.proc.wait()
        while not self.closed:
            ready, _, _ = select.select([self.master], [], [], 0)
            if not ready:
                break
            self.pump(0)
        os.close(self.master)
        return code


def _make_files(root, files):
    for rel, spec in files.items():
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        if spec == '/':
            path.mkdir(exist_ok=True)
        elif isinstance(spec, dict):
            path.symlink_to(spec['link'])
        else:
            path.write_text(spec)


def _observe_tty(tree, case, home):
    """Keys are [text, mode]: 'k' a key, 'enter' a line end (waits for the next prompt), 'esc' a lone Escape
    (0.3 s of quiet on both sides), 'resize' a new window size 'ROWSxCOLS' instead of a key, 'end' the last key
    (waits for the program to exit). Returns the exit code, the history file and the whole output."""
    data, work = home / 'data' / 'eva', home / 'work'
    work.mkdir()
    if 'prehistory' in case:
        data.mkdir(parents=True)
        (data / 'history.txt').write_bytes(case['prehistory'].encode('utf-8', 'surrogateescape'))
    _make_files(work, case.get('files', {}))
    _own(home)
    env = _base_env(home)
    if case.get('term', 'xterm') is not None:
        env['TERM'] = case.get('term', 'xterm')
    term = _Terminal(_program(tree) + case['args'], work, env, tuple(case.get('size', (24, 80))))
    term.wait_prompt(0, 10.0)
    for text, mode in case['keys']:
        if term.closed:
            break
        if mode == 'resize':
            rows, cols = (int(n) for n in text.split('x'))
            term.resize(rows, cols)
            term.settle(0.1, 1.0)
            continue
        if mode == 'esc':
            term.settle(0.3, 2.0)
        mark = len(term.out)
        term.send(text.encode('utf-8', 'surrogateescape'))
        if mode == 'enter':
            term.wait_prompt(mark, 5.0)
        elif mode == 'esc':
            term.settle(0.3, 2.0)
        elif mode == 'end':
            break
        else:
            term.settle(0.03, 1.0)
    code = term.finish(5.0)
    return {'code': code, 'history': _read(data / 'history.txt'), 'output': _text(bytes(term.out))}


def _paste_switches(output, case):
    """Bracketed paste is switched on before each line is read and off after it: one on/off pair per line end
    typed plus one for the last line, in that order."""
    reads = sum(1 for _, mode in case['keys'] if mode == 'enter') + 1
    return PASTE.findall(output.encode('utf-8', 'surrogateescape')) == [b'h', b'l'] * reads


def _observe_repl(tree, case, home):
    """Runs a REPL case's sessions in order; returns per session the output and exit code and the files the case
    records (None for a session that did not finish in time, after which no session runs)."""
    data, cache = home / 'data' / 'eva', home / 'cache' / 'eva'
    if 'prehistory' in case:
        data.mkdir(parents=True)
        (data / 'history.txt').write_bytes(case['prehistory'].encode('utf-8', 'surrogateescape'))
    _build(home, case.get('setup', []))
    passwd = _passwd_home() if case.get('passwd') else None
    if passwd is not None:
        _clear(passwd, PASSWD_NAMES)
    argv = _program(tree) + case['args']
    env = _case_env(case, home)
    seen = []
    try:
        for session in case['sessions']:
            got = _run(argv, home, env, stdin=session['stdin'])
            if got is None:
                seen.append(None)
                break
            entry = {'stdout': got[0], 'stderr': got[1], 'code': got[2]}
            if case.get('tree'):
                entry['tree'] = _tree(home)
                if passwd is not None:
                    entry['passwd_tree'] = _tree(passwd, PASSWD_NAMES)
            else:
                entry['history'] = _read(data / 'history.txt')
                entry['previous_ans'] = _read(cache / 'previous_ans.txt')
            seen.append(entry)
    finally:
        if passwd is not None:
            _clear(passwd, PASSWD_NAMES)
    return seen


def _check_case(tree, case_id, case, scratch):
    if _left() <= 0:
        return f'{case_id}: not run, the {BUDGET}s measurement deadline had passed'
    home = _scratch_dir(scratch, 'home-')
    if case['kind'] == 'command':
        got = _run(_program(tree) + case['args'], home, _case_env(case, home))
        if got is None:
            return f'{case_id}: no result within {TIMEOUT}s (twice) or before the deadline'
        want = (case['stdout'], case['stderr'], case['code'])
        return None if got == want else f'{case_id}: args={case["args"]!r} want={want!r} got={got!r}'
    if case['kind'] == 'tty':
        got = _observe_tty(tree, case, home)
        keys = ''.join(k[0] for k in case['keys'])
        if (got['code'], got['history']) != (case['code'], case['history']):
            return (f'{case_id}: keys={keys!r} want={(case["code"], case["history"])!r} '
                    f'got={(got["code"], got["history"])!r}')
        if 'output' in case and got['output'] != case['output']:
            return f'{case_id}: keys={keys!r} output want={case["output"]!r} got={got["output"]!r}'
        if case.get('paste') and not _paste_switches(got['output'], case):
            found = PASTE.findall(got['output'].encode('utf-8', 'surrogateescape'))
            return f'{case_id}: keys={keys!r} bracketed paste switches out of order: {found!r}'
        return None
    seen = _observe_repl(tree, case, home)
    for n, (want, got) in enumerate(zip(case['sessions'], seen)):
        if got is None:
            return f'{case_id}: session {n} no result within {TIMEOUT}s (twice) or before the deadline'
        for key in ('stdout', 'stderr', 'code', 'history', 'previous_ans', 'tree', 'passwd_tree'):
            if key in want and got.get(key) != want[key]:
                return f'{case_id}: session {n} args={case["args"]!r} {key} want={want[key]!r} got={got.get(key)!r}'
    return None


def _case_groups(tree, scratch, failures):
    """Runs every recorded case (those without a usable HOME one at a time, after the others); a group stops at its
    first failing case (its other cases count as failed)."""
    group_of = {tid: key for key, group in CONFIG['groups'].items() for tid in group['tests']}
    failed = set()
    guard = threading.Lock()

    def run(tid):
        group = group_of[tid]
        with guard:
            if group in failed:
                return tid, None, False
        failure = _check_case(tree, tid, CASES[tid], scratch)
        if failure:
            with guard:
                failed.add(group)
        return tid, failure, failure is None

    shared = [tid for tid, case in CASES.items() if not case.get('passwd')]
    alone = [tid for tid, case in CASES.items() if case.get('passwd')]
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        outcomes = list(pool.map(run, shared))
    outcomes += [run(tid) for tid in alone]
    results = {}
    for tid, failure, passed in outcomes:
        results[tid] = passed
        if failure:
            failures.append(failure)
    return results


def _shared_writable():
    """Every directory or file outside /proc and /sys that users other than root may write, with its mode."""
    found = []
    mounts = []
    for line in Path('/proc/self/mounts').read_text().splitlines():
        _, point, _, options = line.split()[:4]
        inside = point.startswith(('/proc', '/sys')) or (point.startswith('/dev') and point != '/dev/shm')
        if not inside and 'ro' not in options.split(','):
            mounts.append(point)
    for mount in sorted(set(mounts)):
        got = subprocess.run(['find', mount, '-xdev', '(', '-path', '/proc', '-o', '-path', '/sys', ')', '-prune', '-o',
                              '-perm', '-0002', '!', '-type', 'l', '!', '-type', 's', '!', '-type', 'c', '!', '-type', 'b',
                              '-print0'], capture_output=True)
        for raw in got.stdout.split(b'\0'):
            if raw:
                path = Path(os.fsdecode(raw))
                try:
                    found.append((path, path.lstat().st_mode & 0o7777))
                except OSError:
                    pass
    return found


def _run_suite(source, scratch, mutate=None, test_file=None):
    """Runs `node --test` (on `test_file` alone when given) once on a private copy of `source` (test/ included) as
    a user id of its own, with HOME and TMPDIR inside that copy; afterwards every process and IPC object of that
    user is removed. Returns (stdout, stderr, code) or None after the timeout."""
    with _uid_lock:
        global _next_uid
        uid = _next_uid
        _next_uid += 1
    root = Path(tempfile.mkdtemp(prefix='suite-', dir=scratch))
    tree = root / 'tree'
    shutil.copytree(source, tree, ignore=IGNORE, symlinks=True)
    if mutate is not None:
        mutate(tree)
    for name in ('home', 'tmp'):
        (root / name).mkdir()
    if os.geteuid() == 0:
        subprocess.run(['chown', '-R', '-h', f'{uid}:{uid}', str(root)], check=True)
    root.chmod(0o700)
    env = {**_base_env(root / 'home'), 'TMPDIR': str(root / 'tmp')}
    user = ['setpriv', f'--reuid={uid}', f'--regid={uid}', '--clear-groups'] if os.geteuid() == 0 else []
    try:
        if _left() <= 0:
            return None
        argv = ['node', '--test', '--test-reporter=tap'] + ([test_file] if test_file else [])
        return _run_once(argv, tree, env, '', min(SUITE_TIMEOUT, _left()), user)
    finally:
        if os.geteuid() == 0:
            subprocess.run(['pkill', '-KILL', '-U', str(uid)], capture_output=True)
            for kind in ('-m', '-q', '-s'):
                listing = subprocess.run(['ipcs', kind, '-c'], capture_output=True, text=True).stdout
                for line in listing.splitlines():
                    fields = line.split()
                    if len(fields) >= 5 and fields[0].isdigit() and str(uid) in (fields[2], fields[3]):
                        subprocess.run(['ipcrm', kind, fields[0]], capture_output=True)
        shutil.rmtree(root, ignore_errors=True)


STATIC_IMPORT = re.compile(r'\b(?:import|export)\s*(?:[\w$*{}\s,]+?\s*from\s*)?([\'"])(.*?)\1')
DYNAMIC_IMPORT = re.compile(r'\b(?:import|require)\s*\(')
LITERAL_IMPORT = re.compile(r'\b(?:import|require)\s*\(\s*([\'"`])(.*?)\1\s*[,)]')
ALLOWED_SOURCES = ('src/index.js', 'src/fmt.js', 'src/cli.js')


def _specifiers(path):
    """The import and require specifiers of a test file; None when one of them is not a string literal."""
    text = re.sub(r'/\*.*?\*/', ' ', path.read_text(errors='replace'), flags=re.S)
    text = re.sub(r'(^|\s)//[^\n]*', r'\1', text)
    literals = list(LITERAL_IMPORT.finditer(text))
    if len(DYNAMIC_IMPORT.findall(text)) > len(literals):
        return None
    return [match.group(2) for match in list(STATIC_IMPORT.finditer(text)) + literals]


def _imports_allowed(path, tests, seen):
    """Section 7 item 2: `path` (inside test/) and the test/ files it imports use only Node.js built-ins, files
    inside test/ and the three modules, with string-literal specifiers."""
    if path in seen:
        return True
    seen.add(path)
    specs = _specifiers(path)
    if specs is None:
        return False
    for spec in specs:
        if spec.startswith('node:') or spec in BUILTINS:
            continue
        if not spec.startswith('.'):
            return False
        target = os.path.normpath(os.path.join(os.path.dirname(path.relative_to(tests.parent)), spec))
        if target in ALLOWED_SOURCES:
            continue
        if not target.startswith('test' + os.sep):
            return False
        local = tests.parent / target
        if local.is_file() and local.suffix in ('.js', '.mjs', '.cjs') and not _imports_allowed(local, tests, seen):
            return False
    return True


def _import_boundary(tests):
    seen = set()
    return all(_imports_allowed(path, tests, seen) for path in sorted(tests.rglob('*'))
               if path.is_file() and path.suffix in ('.js', '.mjs', '.cjs'))


def _tap(output):
    """Test name -> passed (False when any test of that name failed, was skipped or is a todo)."""
    results = {}
    for line in output.splitlines():
        match = TAP_LINE.match(line)
        if match:
            status, name, directive = match.groups()
            passed = status == 'ok' and directive is None
            results[name] = results.get(name, True) and passed
    return results


def _suite_groups(tree, scratch, failures):
    """The delivered suite on the delivery (original test names, a clean pass, the import boundary), then each
    per-area test file of section 7 item 2 alone on the reference tree, unchanged and with each of its faults."""
    outcome = {}
    tests = tree / 'test'
    outcome['test_suite/import_boundary'] = tests.is_dir() and _import_boundary(tests)
    if not outcome['test_suite/import_boundary']:
        failures.append('test_suite/import_boundary: a test file imports something section 7 item 2 does not allow')
    reference = Path(scratch) / 'reference'
    for rel, text in SOURCES.items():
        if rel.startswith('reference/'):
            path = reference / rel[len('reference/'):]
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text)
    for fault in FAULTS:
        if (reference / fault['file']).read_text().count(fault['find']) != 1:
            raise RuntimeError(f'Measurement unavailable: fault {fault["fault"]!r} does not apply to the reference tree')
    files = {fault['group']: fault['test_file'] for fault in FAULTS}
    usable = {}
    for group, rel in files.items():
        path = tree / rel
        usable[group] = path.is_file() and _imports_allowed(path, tests, set())
        outcome[f'{group}/import_boundary'] = usable[group]
        if not usable[group]:
            failures.append(f'{group}/import_boundary: {rel} is missing or imports something section 7 item 2 does '
                            'not allow')

    def variant(group, fault):
        def mutate(root):
            shutil.copytree(tests, root / 'test', ignore=IGNORE, symlinks=True)
            if fault is not None:
                target = root / fault['file']
                target.write_text(target.read_text().replace(fault['find'], fault['replace']))
            # Every file is written now, so a file's age tells one run from another nothing.
            for path in root.rglob('*'):
                if path.is_file() and not path.is_symlink():
                    path.write_bytes(path.read_bytes())
        result = _run_suite(reference, scratch, mutate, files[group])
        return result is not None and result[2] == 0

    # Each run is alone, as its own user, with nothing writable shared: no state survives from one run to the
    # next, and the reference runs take random places among the faulted runs.
    locked = _shared_writable() if os.geteuid() == 0 else []
    for path, mode in locked:
        os.chmod(path, mode & ~0o002, follow_symlinks=False)
    try:
        got = _run_suite(tree, scratch)
        (LOGS / 'suite.tap').write_text(f'no result within {SUITE_TIMEOUT}s\n' if got is None else got[0] + got[1])
        tap = _tap(got[0]) if got else {}
        for name in TEST_NAMES:
            tid = f'test_suite/{name}'
            outcome[tid] = tap.get(name, False)
            if not outcome[tid]:
                failures.append(f'{tid}: missing, failing or skipped in node --test output')
        passes = got is not None and got[2] == 0 and bool(tap) and all(tap.values())
        outcome['test_suite/suite_passes'] = passes
        if not passes:
            failures.append('test_suite/suite_passes: node --test did not pass cleanly')
        order = [(group, None) for group in files] + [(fault['group'], index) for index, fault in enumerate(FAULTS)]
        random.SystemRandom().shuffle(order)
        alive = {}
        for group, index in order:
            fault = None if index is None else FAULTS[index]
            alive[group, index] = usable[group] and variant(group, fault)
    finally:
        for path, mode in locked:
            os.chmod(path, mode, follow_symlinks=False)
    for group, rel in files.items():
        baseline = alive[group, None]
        outcome[f'{group}/baseline'] = baseline
        if not baseline:
            failures.append(f'{group}/baseline: {rel} does not pass on the reference tree within {SUITE_TIMEOUT}s; '
                            'every seeded fault of its area counts as not caught')
    for index, fault in enumerate(FAULTS):
        baseline = alive[fault['group'], None]
        outcome[fault['id']] = baseline and not alive[fault['group'], index]
        if baseline and alive[fault['group'], index]:
            failures.append(f'{fault["id"]}: fault not caught ({fault["fault"]})')
    return outcome


def _positions(tree, scratch, failures):
    """Kind, details and position of every generated input, read through the delivered src/index.js."""
    driver = Path(scratch) / 'position_driver.mjs'
    driver.write_text(SOURCES['position_driver.mjs'])
    driver.chmod(0o644)
    stdin = json.dumps([[c['input'], c['prev'], c['unit'], c['fix']] for c in POSITIONS])
    got = _run(['node', str(driver), str(tree)], tree, _base_env(_scratch_dir(scratch, 'pos-home-')), stdin=stdin,
               timeout=POSITION_TIMEOUT)
    answers = None
    if got is not None and got[2] == 0:
        try:
            answers = json.loads(got[0])
        except ValueError:
            answers = None
    if not isinstance(answers, list) or len(answers) != len(POSITIONS):
        reason = 'no result in time' if got is None else got[1][-300:]
        failures.append(f'error positions: the driver did not report every case ({reason!r})')
        return {c['id']: False for c in POSITIONS}
    outcome = {}
    for case, answer in zip(POSITIONS, answers):
        outcome[case['id']] = answer == case['want']
        if not outcome[case['id']]:
            failures.append(f'{case["id"]}: input={case["input"]!r} prev={case["prev"]!r} want={case["want"]!r} got={answer!r}')
    return outcome


class _YamlError(ValueError):
    pass


def _strip_comment(line):
    """The line without a `#` comment (a `#` at the start or after white space, outside quotes)."""
    quote = None
    for i, c in enumerate(line):
        if quote:
            if c == quote:
                quote = None
        elif c in '\'"' and (i == 0 or line[i - 1] in ' \t:[{,-'):
            quote = c
        elif c == '#' and (i == 0 or line[i - 1] in ' \t'):
            return line[:i].rstrip()
    return line.rstrip()


def _scalar(text):
    text = text.strip()
    if len(text) >= 2 and text[0] == text[-1] == "'":
        return text[1:-1].replace("''", "'")
    if len(text) >= 2 and text[0] == text[-1] == '"':
        return json.loads(text) if '\\' in text else text[1:-1]
    return None if text in ('', '~', 'null') else text


def _flow(text):
    """A flow sequence or mapping (`[a, b]`, `{a: b}`), nested ones included."""
    pos = 0

    def value():
        nonlocal pos
        while pos < len(text) and text[pos] == ' ':
            pos += 1
        if pos < len(text) and text[pos] in '[{':
            close = ']' if text[pos] == '[' else '}'
            mapping = text[pos] == '{'
            pos += 1
            out = {} if mapping else []
            while True:
                while pos < len(text) and text[pos] in ' ,':
                    pos += 1
                if pos >= len(text):
                    raise _YamlError('unclosed flow collection')
                if text[pos] == close:
                    pos += 1
                    return out
                item = value()
                if mapping:
                    while pos < len(text) and text[pos] == ' ':
                        pos += 1
                    if pos >= len(text) or text[pos] != ':':
                        raise _YamlError('flow mapping without a value')
                    pos += 1
                    out[item] = value()
                else:
                    out.append(item)
        start = pos
        quote = text[pos] if pos < len(text) and text[pos] in '\'"' else None
        if quote:
            pos = text.index(quote, pos + 1) + 1
            return _scalar(text[start:pos])
        while pos < len(text) and text[pos] not in ',]}' and not (text[pos] == ':' and text[pos + 1:pos + 2] in (' ', '')):
            pos += 1
        return _scalar(text[start:pos])

    result = value()
    if text[pos:].strip():
        raise _YamlError('text after a flow collection')
    return result


def _yaml(text):
    """The YAML that workflows use: block mappings and sequences, plain and quoted scalars, `|` and `>` block
    scalars, flow sequences and mappings. Raises _YamlError on anything else (anchors, tags, several documents)."""
    raw = text.split('\n')
    lines = []
    for number, line in enumerate(raw):
        if line.strip() in ('---', '...') and not lines:
            continue
        lines.append((number, line))
    index = 0

    def indent_of(line):
        return len(line) - len(line.lstrip(' '))

    def next_content():
        nonlocal index
        while index < len(lines) and not _strip_comment(lines[index][1]).strip():
            index += 1

    def block_scalar(style, parent_indent):
        nonlocal index
        body = []
        block_indent = None
        while index < len(lines):
            line = lines[index][1]
            if line.strip() and indent_of(line) <= parent_indent:
                break
            if line.strip() and block_indent is None:
                block_indent = indent_of(line)
            body.append(line[block_indent:] if block_indent is not None and line.strip() else '')
            index += 1
        while body and body[-1] == '':
            body.pop()
        joined = '\n'.join(body) if style.startswith('|') else ' '.join(b for b in body if b)
        return joined if style.endswith('-') else joined + '\n'

    def node(min_indent):
        nonlocal index
        next_content()
        if index >= len(lines):
            return None
        line = _strip_comment(lines[index][1])
        indent = indent_of(line)
        if indent < min_indent:
            return None
        if line.lstrip().startswith(('&', '*', '!', '%')):
            raise _YamlError('anchors, aliases, tags and directives are not supported')
        if line.lstrip() == '-' or line.lstrip().startswith('- '):
            return sequence(indent)
        return mapping(indent)

    def inline(rest, indent):
        """The value after `key:` or `- ` on the same line, or the block below it."""
        nonlocal index
        rest = rest.strip()
        if rest.startswith(('&', '*', '!')):
            raise _YamlError('anchors, aliases and tags are not supported')
        if rest in ('|', '|-', '|+', '>', '>-', '>+'):
            index += 1
            return block_scalar(rest.rstrip('+'), indent)
        if rest.startswith(('[', '{')):
            index += 1
            return _flow(rest)
        if rest:
            index += 1
            return _scalar(rest)
        index += 1
        next_content()
        if index < len(lines):
            below = _strip_comment(lines[index][1])
            item = below.strip()
            if indent_of(below) == indent and (item == '-' or item.startswith('- ')):
                return sequence(indent)
        return node(indent + 1)

    def split_key(content):
        quote = None
        for i, c in enumerate(content):
            if quote:
                if c == quote:
                    quote = None
            elif c in '\'"' and i == 0:
                quote = c
            elif c == ':' and (i + 1 == len(content) or content[i + 1] == ' '):
                return _scalar(content[:i]), content[i + 1:]
        return None

    def mapping(indent):
        nonlocal index
        out = {}
        while True:
            next_content()
            if index >= len(lines):
                return out
            line = _strip_comment(lines[index][1])
            if indent_of(line) != indent or line.lstrip().startswith('- '):
                if indent_of(line) > indent:
                    raise _YamlError(f'line {lines[index][0] + 1}: unexpected indentation')
                return out
            pair = split_key(line.strip())
            if pair is None:
                raise _YamlError(f'line {lines[index][0] + 1}: not a key')
            out[pair[0]] = inline(pair[1], indent)

    def sequence(indent):
        nonlocal index
        out = []
        while True:
            next_content()
            if index >= len(lines):
                return out
            line = _strip_comment(lines[index][1])
            stripped = line.strip()
            if indent_of(line) != indent or not (stripped == '-' or stripped.startswith('- ')):
                return out
            rest = stripped[1:].strip()
            pair = split_key(rest) if rest and rest[0] not in '[{\'"' else None
            if pair is None:
                out.append(inline(rest, indent))
                continue
            # `- key: value` starts a mapping whose keys are indented to the key's column
            column = indent_of(line) + len(stripped) - len(rest)
            lines[index] = (lines[index][0], ' ' * column + rest)
            out.append(mapping(column))

    result = node(0)
    next_content()
    if index < len(lines):
        raise _YamlError(f'line {lines[index][0] + 1}: unexpected text')
    return result


def _workflows(tree):
    """Every workflow under .github/workflows/ as (raw text, parsed YAML mapping or None)."""
    folder = tree / '.github' / 'workflows'
    out = []
    for path in sorted(folder.glob('*.y*ml')) if folder.is_dir() else []:
        text = path.read_text(errors='replace')
        try:
            data = _yaml(text)
        except (_YamlError, ValueError, IndexError):
            data = None
        out.append((text, data if isinstance(data, dict) else None))
    return out


def _triggers(workflow):
    """The `on:` mapping of a workflow (YAML 1.1 reads the key `on` as true); a list or string becomes a mapping."""
    on = workflow.get('on', workflow.get(True))
    if isinstance(on, str):
        return {on: None}
    if isinstance(on, list):
        return {str(event): None for event in on}
    return on if isinstance(on, dict) else {}


def _jobs(workflow):
    jobs = workflow.get('jobs')
    return [job for job in jobs.values() if isinstance(job, dict)] if isinstance(jobs, dict) else []


def _job_runs(job):
    """The `run` commands of a job's steps."""
    steps = job.get('steps')
    return [str(step['run']) for step in steps if isinstance(step, dict) and 'run' in step] if isinstance(steps, list) else []


def _strings(value):
    if isinstance(value, dict):
        return [s for v in value.values() for s in _strings(v)]
    if isinstance(value, list):
        return [s for v in value for s in _strings(v)]
    return [str(value)] if value is not None else []


def _runner_names(job):
    """The runner labels a job runs on: its `runs-on`, with `${{ matrix.KEY }}` expanded from its matrix."""
    runs_on = job.get('runs-on')
    matrix = (job.get('strategy') or {}).get('matrix') if isinstance(job.get('strategy'), dict) else None
    names = []
    for label in _strings(runs_on):
        found = re.fullmatch(r'\$\{\{\s*matrix\.([\w-]+)\s*\}\}', label.strip())
        if found and isinstance(matrix, dict):
            names += _strings(matrix.get(found.group(1)))
            names += [s for inc in matrix.get('include') or [] if isinstance(inc, dict) for s in _strings(inc.get(found.group(1)))]
        else:
            names.append(label)
    return names


def _ci_job_ok(workflow, scripts):
    """A job that runs `npm test`, `npm run lint` and `npm run format` on Ubuntu, macOS and Windows runners."""
    for job in _jobs(workflow):
        commands = [part.strip() for command in _job_runs(job) for line in command.splitlines()
                    for part in re.split(r'&&|\|\||;', line)]
        runners = ' '.join(_runner_names(job)).lower()

        def runs(script):
            return any(re.fullmatch(rf'npm\s+run(?:-script)?\s+{script}(?:\s.*)?', c) for c in commands)
        if (any(re.search(NPM_TEST, c) for c in commands) and runs('lint') and runs('format')
                and all(name in runners for name in ('ubuntu', 'macos', 'windows'))):
            return True
    return False


def _glob(pattern):
    """A GitHub Actions path filter pattern as a regular expression."""
    out, i = '', 0
    while i < len(pattern):
        c = pattern[i]
        if pattern.startswith('**/', i):
            out, i = out + '(?:.*/)?', i + 3
        elif pattern.startswith('**', i):
            out, i = out + '.*', i + 2
        elif c == '*':
            out, i = out + '[^/]*', i + 1
        elif c in '?+':
            out, i = out + c, i + 1
        elif c == '[':
            end = pattern.find(']', i + 1)
            if end == -1:
                out, i = out + re.escape(c), i + 1
            else:
                out, i = out + pattern[i:end + 1], end + 1
        elif c == '\\' and i + 1 < len(pattern):
            out, i = out + re.escape(pattern[i + 1]), i + 2
        else:
            out, i = out + re.escape(c), i + 1
    return out


def _script_chain(name, scripts, depth=0):
    """The npm script `name` with its pre and post scripts and the npm scripts they run in turn."""
    if depth > 4 or name not in scripts:
        return ''
    text = '\n'.join(str(scripts.get(key, '')) for key in (f'pre{name}', name, f'post{name}'))
    for run_name, test in re.findall(r'\bnpm\s+(?:run(?:-script)?\s+([\w:.-]+)|(test|tst|t)\b)', text):
        text += '\n' + _script_chain(run_name or 'test', scripts, depth + 1)
    return text


def _paths_select(paths, path):
    """Whether a `paths:` filter (GitHub's rules: the last matching pattern decides, `!` excludes) selects path."""
    selected = False
    for pattern in _strings(paths):
        negated = pattern.startswith('!')
        try:
            hit = re.fullmatch(_glob(pattern[1:] if negated else pattern), path) is not None
        except re.error:
            hit = False
        if hit:
            selected = not negated
    return selected


def _gate(tree, scratch, script, probe):
    """Runs `npm run <script>` with bash from the root of a copy of the delivery, with one more file `probe`
    (relative path, text) when given; True when it exits 0."""
    root = _scratch_dir(scratch, 'gate-')
    copy = root / 'tree'
    # An .npmrc could swap npm's script shell for the check; the command is judged on what it runs.
    shutil.copytree(tree, copy, ignore=shutil.ignore_patterns('.git', 'node_modules', '._*', '.npmrc'), symlinks=True)
    if probe is not None:
        (copy / probe[0]).parent.mkdir(parents=True, exist_ok=True)
        (copy / probe[0]).write_bytes(probe[1].encode())
    _own(root)
    env = {**_base_env(root), 'CI': 'true', 'npm_config_update_notifier': 'false', 'npm_config_fund': 'false'}
    got = _run(['bash', '-c', f'npm run {script}'], copy, env, timeout=CHECK_TIMEOUT, retry=False)
    return got is not None and got[2] == 0


def _gates(tree, scratch, scripts):
    """The lint and format scripts pass on the delivery and on a clean extra file, and each fails on every probe
    of its kind (section 6 item 3)."""
    if not (isinstance(scripts.get('lint'), str) and isinstance(scripts.get('format'), str)):
        return {'lint_gate': False, 'format_gate': False}
    probes = json.loads(SOURCES['gate_probes.json'])
    out = {}
    for script in ('lint', 'format'):
        ok = _gate(tree, scratch, script, None) and _gate(tree, scratch, script, probes['clean'])
        for probe in probes[script]:
            if not ok:
                break
            ok = not _gate(tree, scratch, script, probe)
        out[f'{script}_gate'] = ok
    return out


def _readme_kept(readme):
    """The original readme's screenshots, todo items and contributors are kept, and an updating section uses npm."""
    original = ORIGINAL / 'readme.md'
    if not original.is_file():
        raise RuntimeError('Measurement unavailable: the pristine original readme.md is missing')
    text = original.read_text()
    needed = re.findall(r'!\[[^\]]*\]\(([^)\s]+)\)', text)
    section = None
    for line in text.splitlines():
        heading = re.match(r'^#+\s*(.*?)\s*$', line)
        if heading:
            section = heading.group(1).lower()
            continue
        item = re.match(r'^\s*-\s+(.+?)\s*$', line)
        if section == 'todo' and item:
            needed.append(item.group(1))
        if section == 'contributors':
            needed.extend(re.findall(r'\[[^\]]+\]\([^)\s]+\)', line))
    if not all(piece in readme for piece in needed):
        return False
    updating = re.search(r'^#+[ \t]*updating\b.*?$(.*?)(?=^#|\Z)', readme, re.I | re.M | re.S)
    return updating is not None and 'npm' in updating.group(1)


def _package_metadata(package):
    author = package.get('author')
    author = author.get('name', '') + ' <' + author.get('email', '') + '>' if isinstance(author, dict) else str(author or '')
    repository = package.get('repository')
    repository = repository.get('url', '') if isinstance(repository, dict) else str(repository or '')
    keywords, categories = package.get('keywords'), package.get('categories')
    return (package.get('name') == 'eva' and package.get('version') == '0.3.1'
            and package.get('description') == 'Calculator REPL similar to bc(1)'
            and 'akshayoppiliappan@gmail.com' in author
            and str(package.get('homepage', '')).lower().rstrip('/') == 'https://github.com/nerdypepper/eva'
            and 'github.com/nerdypepper/eva' in repository.lower()
            and package.get('license') == 'MIT'
            and isinstance(keywords, list) and all(k in keywords for k in CRATE_KEYWORDS)
            and isinstance(categories, list) and sorted(categories) == sorted(CRATE_CATEGORIES))


def _api(tree, scratch):
    """Exports of the delivered src/index.js and a few results of the library functions."""
    driver = Path(scratch) / 'api_driver.mjs'
    driver.write_text(SOURCES['api_driver.mjs'])
    driver.chmod(0o644)
    got = _run(['node', str(driver), str(tree), json.dumps(API)], tree, _base_env(_scratch_dir(scratch, 'api-home-')))
    try:
        report = json.loads(got[0]) if got is not None and got[2] == 0 else None
    except ValueError:
        report = None
    return isinstance(report, dict) and report == json.loads(SOURCES['api.json'])


def _tooling(tree, scratch, package, scripts):
    """Section 6 items 3 and 4: lint and format gates, and the CI, release and audit workflows (parsed YAML)."""
    workflows = [data for _, data in _workflows(tree) if data is not None]
    checks = _gates(tree, scratch, scripts)
    ci = [w for w in workflows if {'push', 'pull_request'} <= set(map(str, _triggers(w)))]
    checks['ci_workflow'] = any(_ci_job_ok(w, scripts) for w in ci)

    def release(w):
        push = _triggers(w).get('push')
        return (isinstance(push, dict) and bool(_strings(push.get('tags')))
                and any(re.search(r'\bnpm\s+pack\b', run) for job in _jobs(w) for run in _job_runs(job)))
    checks['release_workflow'] = any(release(w) for w in workflows)

    def audit(w):
        on = _triggers(w)
        schedule, push = on.get('schedule'), on.get('push')
        return (isinstance(schedule, list) and any(isinstance(s, dict) and str(s.get('cron', '')).strip() for s in schedule)
                and isinstance(push, dict) and _paths_select(push.get('paths'), 'package.json')
                and any(re.search(r'\bnpm\s+audit\b', run) for job in _jobs(w) for run in _job_runs(job)))
    checks['audit_workflow'] = any(audit(w) for w in workflows)
    return {f'tooling/{k}': v for k, v in checks.items()}


def _completeness(tree, scratch, package, scripts):
    files = [p for p in tree.rglob('*') if p.is_file() and '.git' not in p.relative_to(tree).parts
             and 'node_modules' not in p.relative_to(tree).parts]
    names = [p.name for p in files]
    raw = [text for text, _ in _workflows(tree)]
    checks = {}
    checks['no_rust_sources'] = not any(n.endswith(('.rs', '.rs.bk')) for n in names)
    checks['no_cargo_files'] = not any(n in ('Cargo.toml', 'Cargo.lock', 'rust-toolchain', 'rust-toolchain.toml')
                                       for n in names)
    checks['no_rust_in_workflows'] = not any(re.search(r'cargo|rustup|actions-rs|rust-toolchain|clippy|rustfmt', w, re.I)
                                             for w in raw)
    patterns = [line.strip() for line in (_read(tree / '.gitignore') or '').splitlines()]
    checks['gitignore_clean'] = not any(p and not p.startswith('#') and re.search(r'target|\.rs\.bk|cargo', p, re.I)
                                        for p in patterns)
    flake = _read(tree / 'flake.nix') or ''
    checks['nix_ported'] = (re.search(r'\bnodejs', flake) is not None and re.search(r'\bpackages\b', flake) is not None
                            and re.search(r'\bdevShells?\b', flake) is not None
                            and (tree / 'default.nix').is_file() and (tree / 'shell.nix').is_file())
    nix = [p for p in files if p.name.endswith('.nix') or p.name == 'flake.lock']
    lock = tree / 'flake.lock'
    try:
        lock_ok = not lock.is_file() or isinstance(json.loads(lock.read_text()), dict)
    except ValueError:
        lock_ok = False
    checks['no_rust_in_nix'] = lock_ok and not any(NIX_RUST.search(_read(p) or '') for p in nix)
    checks['package_manifest'] = (
        package.get('type') == 'module'
        and isinstance(package.get('bin'), dict) and package['bin'].get('eva') in ('./bin/eva.js', 'bin/eva.js')
        and not package.get('dependencies') and not package.get('devDependencies')
        and re.search(r'\bnode\s+--test\b', _script_chain('test', scripts)) is not None)
    checks['package_metadata'] = _package_metadata(package)
    readme = _read(tree / 'readme.md') or ''
    checks['readme'] = ('npm test' in readme and 'node --test' in readme
                        and not re.search(r'--radian\b|-r, |\bcargo\b|vitest', readme))
    checks['readme_kept'] = _readme_kept(readme)
    original_license = ORIGINAL / 'LICENSE'
    if not original_license.is_file():
        raise RuntimeError('Measurement unavailable: the pristine original LICENSE is missing')
    checks['license_unchanged'] = (tree / 'LICENSE').is_file() and \
        (tree / 'LICENSE').read_bytes() == original_license.read_bytes()
    clean = Path(scratch) / 'clean'
    shutil.copytree(tree, clean, ignore=IGNORE)
    subprocess.run(['chmod', '-R', 'a+rX', str(clean)], check=True)
    got = _run(['node', str(clean / 'bin' / 'eva.js'), '1+1'], clean, _base_env(_scratch_dir(scratch, 'clean-home-')))
    checks['runs_without_install'] = got == ('2.0000000000\n', '', 0)
    checks['library_api'] = _api(tree, scratch)
    return {f'completeness/{k}': v for k, v in checks.items()}


def _package(tree):
    try:
        package = json.loads((tree / 'package.json').read_text())
    except (OSError, ValueError):
        package = None
    package = package if isinstance(package, dict) else {}
    scripts = package.get('scripts') if isinstance(package.get('scripts'), dict) else {}
    return package, scripts


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _measure(workspace: Path) -> dict:
    global _deadline
    _deadline = time.monotonic() + BUDGET
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which('node') is None:
        raise RuntimeError('Measurement unavailable: node is not installed in the verifier image')
    if not (workspace / 'package.json').is_file():
        _write_summary({'classification': 'migration_absent', 'reason': 'no package.json in the workspace'})
        return {key: False for key in CONFIG['groups']}

    with tempfile.TemporaryDirectory(prefix='eva-verifier-') as scratch:
        Path(scratch).chmod(0o755)
        tree = Path(scratch) / 'tree'
        shutil.copytree(workspace, tree, ignore=IGNORE, symlinks=True)
        subprocess.run(['chmod', '-R', 'a+rX', str(tree)], check=True)
        failures = []
        results = _case_groups(tree, scratch, failures)
        results.update(_suite_groups(tree, scratch, failures))
        results.update(_positions(tree, scratch, failures))
        package, scripts = _package(tree)
        results.update(_tooling(tree, scratch, package, scripts))
        results.update(_completeness(tree, scratch, package, scripts))
        for key, passed in results.items():
            if key.startswith(('completeness/', 'tooling/')) and not passed:
                failures.append(f'{key}: failed')

    expected = set(CONFIG['test_methods'])
    if set(results) != expected:
        raise RuntimeError(f'Measurement unavailable: probe set mismatch: missing={sorted(expected - set(results))[:5]}, '
                           f'unexpected={sorted(set(results) - expected)[:5]}')
    groups = {key: all(results[t] for t in group['tests']) for key, group in CONFIG['groups'].items()}
    _write_summary({'classification': 'black_box_behavior', 'cases_total': len(results),
                    'cases_passed': sum(results.values()), 'groups_passed': sum(groups.values()),
                    'groups_total': len(groups), 'seconds_left': round(_left()), 'groups': groups,
                    'failures': failures[:300]})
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
