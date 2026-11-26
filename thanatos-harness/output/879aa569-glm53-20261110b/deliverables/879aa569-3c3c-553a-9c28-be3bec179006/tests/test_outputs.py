"""Behaviour score for the migration of html2text (Rust) to a Java library and `html2text` command.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every case listed by it passes.

Every group is differential. config.json `corpus` holds the cases: the arguments of one `html2text` run and its
standard input (JSON request lines, or raw bytes for the cases on ill-formed input). When the verifier image is built,
`--record` runs the REFERENCE command (html2text at the task's base commit behind the reference front end) over the
corpus twice, requires both runs to agree, stores exit status, the SHA-256 and size of stdout and the exact stderr in a
root-only directory, and then the reference command is removed. At grading time `--measure` copies the delivered tree,
builds the copy offline with Maven (config.json `runner.build`) as the unprivileged grader user and runs every case
through the delivered command (`runner.command`), also as that user, in a fresh directory; a case passes when exit
status, stdout and stderr are byte-for-byte the reference's. There is no normalisation: the reference's output is
deterministic for every recorded case. A case that runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own;
the other cases keep running. When the whole run exceeds config.json `timeout_seconds`, the cases not started yet
count as timed out.

Neither the Rust toolchain nor the reference command exists at grading time. Traps installed by tests/Dockerfile stand
in for them: /opt/h2t-trap/bin (`cargo`, `rustc`, `rustup`, `rustdoc`) comes first on the PATH of the delivered build
and of every case, and the reference command's path in the task image, /opt/reference/bin/html2text, is a trap too;
ELF executables in the delivered tree are replaced by traps in the grader's copy. Each call is recorded in
/var/lib/h2t-trap. The uploaded tree is closed to the grader user while the build and the cases run.

test.sh scores an absent migration 0 before RewardKit runs: no pom.xml or no Java source (test.sh itself), and here,
`--measure` exiting 10: the build fails or leaves no executable command, or a trap recorded a call during the build or
the cases. Rust files left in the tree are not an absent migration. Problems of the grader itself (a missing tool or
recording, a case runner crash) raise, so the trial is reported as a verifier error rather than as a score; a
measurement that failed once is not repeated for the other groups.

`--evidence WORKSPACE BASE_COMMIT OUT` writes the judge's evidence before any delivered code runs: the delivery's whole
change against the base commit (committed and uncommitted), with lockfiles, generated files, binaries and files over
256 KiB listed rather than diffed, cut into parts under rewardkit's 1 MiB limit when larger. When the workspace has no
readable history holding the base commit, the change is taken against the pristine original in /opt/original.
"""
import base64
import concurrent.futures
import gzip
import hashlib
import json
import os
from pathlib import Path
import pwd
import re
import resource
import shlex
import shutil
import signal
import stat
import subprocess
import sys
import tempfile
import threading
import time

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('H2T_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RECORDINGS = Path(os.environ.get('H2T_RECORDINGS', '/opt/h2t-recordings'))
REFERENCE_BIN = Path(os.environ.get('H2T_REFERENCE', '/opt/reference/bin/html2text'))
ORIGINAL = Path(os.environ.get('H2T_ORIGINAL', '/opt/original'))
JAVA_HOME = '/opt/java/openjdk'
MAVEN_REPOSITORY = Path('/opt/m2')
GRADER_MAVEN_SETTINGS = Path('/opt/grader-maven/settings.xml')
RUN_USER = 'grader'
RUNNER = CONFIG['runner']
# Per-case wall-clock timeout (seconds) for the delivered command at grading time. A single hanging case is recorded
# as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the groups that list
# it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and defaults to the corpus
# runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/h2t-trap/bin'
TRAP_LOG = Path('/var/lib/h2t-trap')
# The delivered build and cases see the traps first, then the JDK the task image has (the same JAVA_HOME).
DELIVERY_PATH = f'{TRAP_BIN}:{JAVA_HOME}/bin:/usr/local/bin:/usr/bin:/bin'
CASE_ENV = {**RUNNER['environment'], 'PATH': DELIVERY_PATH, 'JAVA_HOME': JAVA_HOME}
# Files a case (or the recording) writes, its stdout and stderr among them, stop at 64 MiB. No address-space limit:
# the JVM reserves far more address space than it uses.
FILE_LIMIT = 64 << 20
# Build and tool directories of the delivered tree that the grader's copy leaves out: the delivery is built from its
# sources and pom.xml alone (Maven's .mvn configuration and extensions, IDE settings and git metadata are not used).
TOOL_DIRS = {'.git', '.mvn', '.m2', '.idea', '.vscode', '.settings', '.gradle', '.cargo', 'node_modules'}
TRAP_SCRIPT = ('#!/bin/sh\n: > "/var/lib/h2t-trap/$(id -u).$$.{name}"\n'
               'echo "{name}: native executables of the delivery are not run" >&2\nexit 127\n')


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['corpus']['data']))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


def check_corpus(cases):
    ids = [case['id'] for case in cases]
    if len(set(ids)) != len(ids):
        raise Unavailable('the corpus repeats case ids')
    if not CONFIG['groups'] or any(not group['tests'] for group in CONFIG['groups'].values()):
        raise Unavailable('config.json has an empty group or no group')
    missing = {cid for group in CONFIG['groups'].values() for cid in group['tests']} - set(ids)
    if missing:
        raise Unavailable(f'groups list {len(missing)} cases the corpus does not hold: {sorted(missing)[:10]}')


# ------------------------------------------------------------------------------------------------ running

def _limit_self():
    """Limits every process started from here inherits: files up to FILE_LIMIT, no core dumps."""
    resource.setrlimit(resource.RLIMIT_FSIZE, (FILE_LIMIT, FILE_LIMIT))
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))


def case_input(case):
    if 'stdin_b64' in case:
        return base64.b64decode(case['stdin_b64'])
    return case['stdin'].encode('utf-8', 'surrogatepass')


def _exited(pid, timeout):
    """Waits up to `timeout` seconds for the process to exit, without reaping it."""
    deadline = time.monotonic() + timeout
    pause = 0.001
    while os.waitid(os.P_PID, pid, os.WEXITED | os.WNOHANG | os.WNOWAIT) is None:
        if time.monotonic() >= deadline:
            return False
        time.sleep(pause)
        pause = min(pause * 2, 0.02)
    return True


def _kill_group(pgid):
    try:
        os.killpg(pgid, signal.SIGKILL)
    except OSError:
        pass


def run_case(command, case, timeout):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr].

    `command` is [PATH], run with argv[0] `runner.argv0`, or a whole argument vector the case's arguments follow.
    Standard input, output and error are files outside the case's directory, so nothing the case leaves running can
    hold the grader up; the case's process group is killed once its first process exits or times out."""
    with tempfile.TemporaryDirectory(prefix='h2t-case-') as scratch:
        work, io = Path(scratch, 'work'), Path(scratch, 'io')
        work.mkdir()
        io.mkdir()
        (io / 'stdin').write_bytes(case_input(case))
        if len(command) == 1:
            argv, executable = [RUNNER['argv0'], *case['args']], command[0]
        else:
            argv, executable = [*command, *case['args']], None
        with open(io / 'stdin', 'rb') as stdin, open(io / 'stdout', 'wb') as stdout, \
                open(io / 'stderr', 'wb') as stderr:
            proc = subprocess.Popen(argv, executable=executable, cwd=work, env={**CASE_ENV, 'HOME': str(work)},
                                    stdin=stdin, stdout=stdout, stderr=stderr, start_new_session=True)
        finished = _exited(proc.pid, timeout)
        _kill_group(proc.pid)  # not reaped yet, so the process group id cannot have been reused
        status = proc.wait()
        if not finished:
            return ['timeout', '', 0, '']
        out = (io / 'stdout').read_bytes()
        err = (io / 'stderr').read_bytes()
    return [status, hashlib.sha256(out).hexdigest(), len(out), err.decode('utf-8', 'surrogateescape')]


def run_all(command, cases, jobs, timeout, budget=None):
    """Runs the cases; once `budget` seconds have passed, the cases not started yet count as timed out."""
    _limit_self()
    deadline = None if budget is None else time.monotonic() + budget

    def one(case):
        if deadline is not None and time.monotonic() > deadline:
            return ['timeout', '', 0, '']
        return run_case(command, case, timeout)

    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        results = pool.map(one, cases)
        return dict(zip((c['id'] for c in cases), results))


def record():
    """Image build: record the reference command twice and keep the results root-only."""
    if not REFERENCE_BIN.is_file():
        raise Unavailable(f'the reference command {REFERENCE_BIN} is missing')
    # The image build shares its host: the recording runs at the lowest priority.
    os.nice(19)
    cases = corpus()
    check_corpus(cases)
    first, second = (run_all([str(REFERENCE_BIN)], cases, RUNNER['record_jobs'], RUNNER['record_timeout_seconds'])
                     for _ in range(2))
    unstable = sorted(cid for cid in first if first[cid] != second[cid] or first[cid][0] == 'timeout')
    if unstable:
        raise Unavailable(f'the reference is not deterministic on {len(unstable)} cases: {unstable[:10]}')
    RECORDINGS.mkdir(mode=0o700, parents=True, exist_ok=True)
    (RECORDINGS / 'recordings.json').write_text(json.dumps(first))
    for path in [RECORDINGS, *RECORDINGS.rglob('*')]:
        path.chmod(0o700 if path.is_dir() else 0o600)
    print(f'recorded {len(first)} cases')


def load_recordings():
    if not (RECORDINGS / 'recordings.json').is_file():
        raise Unavailable('the recordings of the reference are missing')
    return json.loads((RECORDINGS / 'recordings.json').read_text())


def kill_grader_processes():
    """Kills every process of the grader user (what a build or a case left running)."""
    uid = pwd.getpwnam(RUN_USER).pw_uid
    for _ in range(3):
        for entry in os.listdir('/proc'):
            if entry.isdigit():
                try:
                    if os.stat(f'/proc/{entry}').st_uid == uid:
                        os.kill(int(entry), signal.SIGKILL)
                except OSError:
                    pass


def run_as_grader(argv, cwd, name, timeout, env=None):
    """Runs argv as the grader user in a clean environment; LOGS/name keeps the end of its output."""
    full_env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8',
                'HOME': pwd.getpwnam(RUN_USER).pw_dir, **(env or {})}
    argv = ['runuser', '-u', RUN_USER, '--', 'env', '-i', *[f'{k}={v}' for k, v in full_env.items()], *argv]
    with tempfile.TemporaryFile() as log:
        proc = subprocess.Popen(argv, cwd=cwd, stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT)
        try:
            rc = proc.wait(timeout=timeout)
            note = ''
        except subprocess.TimeoutExpired:
            kill_grader_processes()
            proc.kill()
            proc.wait()
            rc, note = 124, f'\ntimed out after {timeout}s\n'
        size = log.seek(0, os.SEEK_END)
        log.seek(max(0, size - 200000))
        out = log.read().decode('utf-8', 'replace') + note
    (LOGS / name).write_text(out)
    return rc, out


def trap_hits():
    try:
        return sorted(os.listdir(TRAP_LOG))
    except OSError:
        return []


def clear_trap_hits():
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()


def ignore_tool_dirs(directory, names):
    """copytree filter: tool directories anywhere, and the build output (target/) of every Maven module."""
    ignored = {name for name in names if name in TOOL_DIRS}
    if 'target' in names and 'pom.xml' in names:
        ignored.add('target')
    return ignored


def trap_native_executables(tree):
    """Replaces every ELF file of the grader's copy with a trap: the delivery is Java, run by the JDK."""
    replaced = []
    for root, _dirs, files in os.walk(tree):
        for name in files:
            path = Path(root, name)
            if path.is_symlink() or not path.is_file():
                continue
            with open(path, 'rb') as handle:
                if handle.read(4) != b'\x7fELF':
                    continue
            relative = str(path.relative_to(tree))
            path.unlink()
            path.write_text(TRAP_SCRIPT.format(name='elf-' + re.sub(r'[^A-Za-z0-9._-]', '_', relative)[-80:]))
            path.chmod(0o755)
            replaced.append(relative)
    return sorted(replaced)


def build_argv():
    """runner.build; Maven gets the grader's settings (offline, local repository /opt/m2)."""
    argv = list(RUNNER['build'])
    if Path(argv[0]).name == 'mvn':
        argv[1:1] = ['-s', str(GRADER_MAVEN_SETTINGS)]
    return argv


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
    """An absent migration: test.sh writes reward 0 without the judge."""
    summary = {'classification': 'absent_migration', 'reason': reason, **details}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    return None, reason


def compare(expected, got, cases):
    """The failed cases of each group."""
    failed = {case['id'] for case in cases if got.get(case['id']) != expected[case['id']]}
    return {key: [cid for cid in group['tests'] if cid in failed] for key, group in CONFIG['groups'].items()}


def measure():
    """Returns (group verdicts, None), or (None, reason) for an absent migration."""
    LOGS.mkdir(parents=True, exist_ok=True)
    workspace = Path(CONFIG['workspace'])
    expected = load_recordings()
    if not Path(JAVA_HOME, 'bin/java').is_file() or shutil.which('mvn', path='/usr/bin:/usr/share/maven/bin') is None:
        raise Unavailable('the JDK or Maven is missing')
    if not GRADER_MAVEN_SETTINGS.is_file() or not MAVEN_REPOSITORY.is_dir():
        raise Unavailable("the grader's offline Maven settings or repository are missing")
    cases = corpus()
    check_corpus(cases)
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'cargo').is_file() or not REFERENCE_BIN.is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the traps are missing')
    if not workspace.is_dir():
        raise Unavailable(f'the delivered tree {workspace} is missing')
    clear_trap_hits()

    scratch = Path(tempfile.mkdtemp(prefix='h2t-grade-'))
    saved = []
    try:
        tree, home = scratch / 'tree', scratch / 'home'
        shutil.copytree(workspace, tree, symlinks=True, ignore=ignore_tool_dirs)
        native = trap_native_executables(tree)
        home.mkdir()
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, _ = run_as_grader(build_argv(), tree, 'build.log', RUNNER['build_timeout_seconds'],
                              env={'PATH': DELIVERY_PATH, 'JAVA_HOME': JAVA_HOME, 'HOME': str(home)})
        kill_grader_processes()
        command = tree / RUNNER['command']
        if trap_hits():
            return absent('trap_called', stage='build', trap_hits=trap_hits()[:20], native_replaced=native[:20])
        if rc != 0:
            return absent('build_failed', build_exit=rc)
        if not command.is_file() or not os.stat(command).st_mode & 0o111:
            return absent('command_missing', command=RUNNER['command'],
                          mode=oct(os.stat(command).st_mode) if command.exists() else None)
        # The cases run as the grader user through this file's --run mode, which reads the case list.
        listing = scratch / 'cases.json'
        listing.write_text(json.dumps(cases))
        results_path = scratch / 'results.json'
        subprocess.run(['chown', f'{RUN_USER}:{RUN_USER}', str(listing)], check=True)
        started = time.monotonic()
        # The runner stops starting cases at timeout_seconds; this outer limit only catches the runner itself hanging.
        rc, _ = run_as_grader(['python3', '-I', str(HERE / 'test_outputs.py'), '--run', str(command), str(listing),
                               str(results_path)], scratch, 'cases.log',
                              CONFIG['timeout_seconds'] + RUNNER['case_timeout_seconds'] + 120,
                              env={'VERIFIER_TEST_TIMEOUT': str(VERIFIER_TEST_TIMEOUT)})
        elapsed = time.monotonic() - started
        kill_grader_processes()
        if rc != 0 or not results_path.is_file():
            raise Unavailable(f'the case runner failed (exit {rc}); see cases.log')
        got = json.loads(results_path.read_text())
        if trap_hits():
            return absent('trap_called', stage='cases', trap_hits=trap_hits()[:20], native_replaced=native[:20])
    finally:
        restore_delivery(saved)
        shutil.rmtree(scratch, ignore_errors=True)

    if set(got) != set(expected):
        raise Unavailable('the case runner did not answer every case')
    failed = compare(expected, got, cases)
    passed = {key: not ids for key, ids in failed.items()}
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()),
               'groups_total': len(passed), 'cases_total': len(cases),
               'cases_failed': len({cid for ids in failed.values() for cid in ids}),
               'cases_seconds': round(elapsed, 1), 'native_replaced': native[:20],
               'cases_timed_out': sorted(cid for cid, r in got.items() if r[0] == 'timeout')[:25],
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


def run_cases(command, listing, out):
    """Grader-user side of --measure: run every case through the delivered command."""
    cases = json.loads(Path(listing).read_text())
    Path(out).write_text(json.dumps(run_all([command], cases, RUNNER['jobs'], VERIFIER_TEST_TIMEOUT,
                                            CONFIG['timeout_seconds'])))


def compare_command(spec):
    """Development aid: run a command over the corpus against the recordings and list the differences.

    `spec` is the path of an executable (run with argv[0] `runner.argv0`) or a command line such as
    'java -jar target/html2text.jar'."""
    command = [spec] if os.path.isfile(spec) else shlex.split(spec)
    expected = load_recordings()
    cases = corpus()
    got = run_all(command, cases, RUNNER['record_jobs'], RUNNER['case_timeout_seconds'])
    failed = compare(expected, got, cases)
    for group, ids in failed.items():
        for cid in ids:
            print(json.dumps({'group': group, 'id': cid, 'expected': expected[cid], 'got': got[cid]}))
    print(json.dumps({'groups_failed': sorted(k for k, v in failed.items() if v),
                      'cases_failed': len({cid for ids in failed.values() for cid in ids}), 'cases': len(cases)}))


# ------------------------------------------------------------------------------------------------ judge evidence

EVIDENCE_PART_LIMIT = 1024 * 1024
EVIDENCE_FILE_LIMIT = 256 * 1024
EMPTY_TREE = '4b825dc642cb6eb9a060e54bf8d69288fbee4904'
LOCKFILES = {'go.sum', 'go.work.sum', 'package-lock.json', 'npm-shrinkwrap.json', 'yarn.lock', 'pnpm-lock.yaml',
             'bun.lockb', 'bun.lock', 'Cargo.lock', 'Gemfile.lock', 'poetry.lock', 'uv.lock', 'Pipfile.lock',
             'composer.lock', 'gradle.lockfile'}
VENDORED = re.compile(r'(^|/)(vendor|node_modules|third_party)/')
GENERATED_NAME = re.compile(r'\.min\.(js|css)$|\.map$|\.pb\.go$|_generated\.\w+$|(^|/)zz_generated[^/]*$')
GENERATED_HEADER = re.compile(rb'^// Code generated .* DO NOT EDIT\.$', re.M)


def write_evidence(workspace, base, out):
    tmp = Path(tempfile.mkdtemp(prefix='judge-evidence-'))
    try:
        blocks = _evidence_blocks(Path(workspace), base, tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    out = Path(out)
    if out.is_dir():
        shutil.rmtree(out)
    elif out.exists():
        out.unlink()
    parts = _pack(blocks)
    if len(parts) == 1:
        out.write_bytes(parts[0])
    else:
        out.mkdir()
        for i, part in enumerate(parts, 1):
            (out / f'part-{i:03d}.diff').write_bytes(part)
    print(f'judge evidence: {sum(map(len, parts))} bytes in {len(parts)} part(s)')


def _evidence_blocks(ws, base, tmp):
    (tmp / 'home').mkdir()
    (tmp / 'objects').mkdir()
    env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': str(tmp / 'home'), 'LC_ALL': 'C.UTF-8',
           'GIT_CONFIG_NOSYSTEM': '1', 'GIT_CONFIG_GLOBAL': '/dev/null', 'GIT_TERMINAL_PROMPT': '0',
           'GIT_INDEX_FILE': str(tmp / 'index'), 'GIT_OBJECT_DIRECTORY': str(tmp / 'objects')}
    prefix = []
    # git reads the delivered tree as uid 1000, never as root.
    if os.geteuid() == 0:
        for p in tmp.rglob('*'):
            os.chown(p, 1000, 1000)
        os.chown(tmp, 1000, 1000)
        prefix = ['setpriv', '--reuid', '1000', '--regid', '1000', '--clear-groups', '--']
    opts = ['-c', 'safe.directory=*', '-c', 'core.fsmonitor=false', '-c', 'core.hooksPath=/dev/null',
            '-c', 'core.quotePath=false']

    def git(*args, check=True, data=b'', cwd=ws, extra=None):
        p = subprocess.run(prefix + ['git', *opts, *args], cwd=cwd, env={**env, **(extra or {})}, input=data,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=900)
        if check and p.returncode:
            raise RuntimeError(f"git {args[0]} failed: {p.stderr.decode(errors='replace')[:2000]}")
        return p

    def original_tree():
        """The tree of the pristine original at the base commit (/opt/original), or None."""
        if not ORIGINAL.is_dir():
            return None
        if not (tmp / 'git').exists():
            git('init', '-q', '--bare', str(tmp / 'git'))
        extra = {'GIT_DIR': str(tmp / 'git'), 'GIT_WORK_TREE': str(ORIGINAL),
                 'GIT_INDEX_FILE': str(tmp / 'index-original')}
        git('add', '-A', '--ignore-errors', '--', '.', check=False, cwd=ORIGINAL, extra=extra)
        return git('write-tree', cwd=ORIGINAL, extra=extra).stdout.decode().strip() or None

    note = ''
    probe = git('rev-parse', '--absolute-git-dir', check=False)
    if probe.returncode == 0:
        gitdir = Path(probe.stdout.decode().strip())
        env['GIT_ALTERNATE_OBJECT_DIRECTORIES'] = str(gitdir / 'objects')
        head = git('rev-parse', '--verify', '--quiet', 'HEAD^{commit}', check=False).stdout.decode().strip()
        if git('rev-parse', '--verify', '--quiet', f'{base}^{{commit}}', check=False).returncode == 0:
            start, label = base, base
        else:
            start = original_tree()
            if start:
                label = f'the original at {base} ({ORIGINAL})'
                note = f'# base commit {base} is not in the workspace history; diffing against {ORIGINAL}\n'
            else:
                roots = git('rev-list', '--max-parents=0', 'HEAD', check=False).stdout.decode().split() if head else []
                start = label = roots[-1] if roots else EMPTY_TREE
                note = f'# base commit {base} is not in the workspace history; diffing against {start}\n'
        git('read-tree', head or '--empty')
    else:
        git('init', '-q', '--bare', str(tmp / 'git'))
        start = original_tree()
        if start:
            label = f'the original at {base} ({ORIGINAL})'
            note = f'# workspace has no readable git repository; diffing against {ORIGINAL}\n'
        else:
            start = label = EMPTY_TREE
            note = '# workspace has no readable git repository; every file is shown as added\n'
        env.update(GIT_DIR=str(tmp / 'git'), GIT_WORK_TREE=str(ws))
    git('add', '-A', '--ignore-errors', '--', '.', check=False)

    raw = git('diff', '--cached', '--no-renames', '--raw', '-z', '--abbrev=40', start).stdout.split(b'\0')
    binary = set()
    num = git('diff', '--cached', '--no-renames', '--numstat', '-z', start).stdout.split(b'\0')
    for rec in num:
        if rec.startswith(b'-\t-\t'):
            binary.add(os.fsdecode(rec[4:]))
    entries = []
    for i in range(0, len(raw) - 1, 2):
        meta, path = raw[i].decode(), os.fsdecode(raw[i + 1])
        if not meta.startswith(':'):
            continue
        old_mode, new_mode, old_sha, new_sha, status = meta[1:].split()
        entries.append((status, path, old_mode, new_mode, old_sha, new_sha))
    shas = sorted({s for e in entries for s in e[4:6] if s.strip('0')})
    sizes = {}
    if shas:
        check = git('cat-file', '--batch-check=%(objectname) %(objectsize)', check=False,
                    data='\n'.join(shas).encode() + b'\n')
        for line in check.stdout.decode().splitlines():
            sha, _, size = line.partition(' ')
            if size.isdigit():
                sizes[sha] = int(size)

    deleted, listed, diffs = [], [], []
    for status, path, old_mode, new_mode, old_sha, new_sha in entries:
        name = path.rsplit('/', 1)[-1]
        if status == 'D':
            deleted.append(_shown(path))
            continue
        reason = None
        if '160000' in (old_mode, new_mode):
            reason = 'submodule'
        elif name in LOCKFILES or name.endswith('.lock'):
            reason = 'lockfile'
        elif VENDORED.search(path):
            reason = 'vendored'
        elif GENERATED_NAME.search(path):
            reason = 'generated'
        elif path in binary:
            reason = 'binary'
        elif max(sizes.get(old_sha, 0), sizes.get(new_sha, 0)) > EVIDENCE_FILE_LIMIT:
            reason = f'over {EVIDENCE_FILE_LIMIT // 1024} KiB'
        elif GENERATED_HEADER.search(git('cat-file', 'blob', new_sha).stdout[:16384]):
            reason = 'generated'
        if reason:
            listed.append(f'{_shown(path)} ({reason}, {sizes.get(new_sha, 0)} bytes)')
            continue
        d = git('diff', '--cached', '--no-color', '--no-ext-diff', '--no-textconv', '--irreversible-delete',
                '--unified=2', '--no-renames', start, '--', f':(literal){path}').stdout
        if d:
            diffs.append(d.decode(errors='replace'))

    header = [f'# Changes in /workspace against {label}: committed, staged, unstaged and untracked work.\n', note]
    if deleted:
        header.append(f'# Deleted files ({len(deleted)}), named only:\n')
        header += [f'#   {p}\n' for p in deleted]
    if listed:
        header.append(f'# Changed files listed but not diffed ({len(listed)}):\n')
        header += [f'#   {p}\n' for p in listed]
    if not diffs:
        header.append('# No text changes to show.\n')
    return [''.join(header)] + diffs


def _shown(path):
    return os.fsencode(path).decode(errors='replace')


def _pack(blocks):
    parts, cur = [], b''
    for block in blocks:
        data = block.encode()
        if len(cur) + len(data) <= EVIDENCE_PART_LIMIT:
            cur += data
            continue
        if cur:
            parts.append(cur)
            cur = b''
        if len(data) <= EVIDENCE_PART_LIMIT:
            cur = data
            continue
        for line in data.splitlines(keepends=True):
            while len(line) > EVIDENCE_PART_LIMIT:
                cut = EVIDENCE_PART_LIMIT
                while cut and (line[cut] & 0xC0) == 0x80:
                    cut -= 1
                if cur:
                    parts.append(cur)
                    cur = b''
                parts.append(line[:cut])
                line = line[cut:]
            if cur and len(cur) + len(line) > EVIDENCE_PART_LIMIT:
                parts.append(cur)
                cur = b''
            cur += line
    if cur or not parts:
        parts.append(cur)
    return parts


# ------------------------------------------------------------------------------------------------ RewardKit

_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('H2T_VERDICT', '/tmp/h2t-verdict/verdict.json'))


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
    args = sys.argv[1:]
    if args == ['--record']:
        record()
    elif args == ['--measure']:
        verdict, reason = measure()
        if verdict is None:
            print(f'absent migration ({reason}): see native-summary.json', flush=True)
            sys.exit(10)
        VERDICT.parent.mkdir(parents=True, exist_ok=True)
        VERDICT.write_text(json.dumps(verdict) + '\n')
        print(json.dumps({'groups_passed': sum(verdict.values()), 'groups_total': len(verdict)}), flush=True)
    elif len(args) == 4 and args[0] == '--run':
        run_cases(*args[1:])
    elif len(args) == 2 and args[0] == '--compare':
        compare_command(args[1])
    elif len(args) == 4 and args[0] == '--evidence':
        write_evidence(*args[1:])
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run COMMAND CASES OUT | --compare COMMAND'
                 ' | --evidence WORKSPACE BASE_COMMIT OUT')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
