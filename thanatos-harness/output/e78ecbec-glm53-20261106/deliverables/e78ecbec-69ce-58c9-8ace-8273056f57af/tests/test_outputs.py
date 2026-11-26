"""Behaviour score of a rewrite into one JavaScript package with a command, graded differentially against the original.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group passes
only when every case listed by it passes.

Every group is differential. config.json `corpus` holds the cases: the arguments of one run of the command and its
standard input (JSON request lines). When the verifier image is built, `--record` runs the ORIGINAL command (the
library at the task's base commit behind the reference front end, on its own runtime) over the corpus twice, requires
both runs to agree, stores exit status, the SHA-256 and size of stdout and the exact stderr in a root-only directory,
and then the original runtime and the reference command are removed. At grading time `--measure` copies the delivered
package, checks its command, and runs every case through it with Node.js (`node <bin file> ARGS...`) as the
unprivileged grader user in a fresh empty directory; a case passes when exit status, stdout and stderr are byte for
byte the original's. There is no normalisation: the original's output is deterministic for every recorded case. A
case that runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other cases keep running.

The original runtime (Java) is not installed at grading time. Its command names are traps installed by
tests/Dockerfile: /opt/java-trap/bin (`java`, `javac`, `jshell`, `mvn`, ...) comes first on the PATH of every case, and
the paths the task image had for Java and the reference command are traps too; each call is recorded in
/var/lib/java-trap. A Java launcher or JVM library carried inside the delivered tree is replaced by a trap in the
grader's copy, and the uploaded tree is closed to the grader user while the cases run.

test.sh scores an absent migration 0 before RewardKit runs: no package.json or no JavaScript source (test.sh itself),
and here, `--measure` exiting 10: package.json names no `commons-cli` bin file in the package, `node --check` rejects
that file, or a trap recorded a call. Java files left in the tree are not an absent migration. Problems of the grader
itself (a missing tool or recording, a case runner crash) raise, so the trial is reported as a verifier error rather
than as a score; a measurement that failed once is not repeated for the other groups.

`--evidence WORKSPACE BASE OUT` writes the judge's evidence: the delivery's whole change against the base commit
(committed and uncommitted), lockfiles, vendored, generated and binary files and files over 256 KiB listed rather than
diffed, deleted files named only, cut into parts under rewardkit's 1 MiB limit when larger.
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
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import threading

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('CLI_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RECORDINGS = Path(os.environ.get('CLI_RECORDINGS', '/opt/cli-recordings'))
REFERENCE_BIN = Path(os.environ.get('CLI_REFERENCE', '/opt/cli-reference/bin/commons-cli'))
NODE = '/usr/local/bin/node'
RUN_USER = 'grader'
RUNNER = CONFIG['runner']
# Per-case wall-clock timeout (seconds) for the delivered command at grading time. A single hanging case is recorded
# as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the groups that list
# it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and defaults to the corpus
# runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/java-trap/bin'
TRAP_LOG = Path('/var/lib/java-trap')
TRAP_NAMES = {'java', 'javac', 'jar', 'jshell', 'jrunscript', 'jdb', 'javap', 'jlink', 'jpackage', 'jcmd', 'keytool', 'mvn',
              'mvnw', 'gradle', 'gradlew', 'ant', 'kotlin', 'kotlinc', 'scala', 'groovy', 'jbang'}
JVM_MARKERS = (b'JNI_CreateJavaVM', b'JLI_Launch', b'libjvm.so')
CASE_ENV = {'PATH': TRAP_BIN + ':/usr/local/bin:/usr/bin:/bin', **RUNNER['environment']}
# The delivery runs from its sources alone: installed modules, package-manager configuration and git metadata in the
# tree are not used.
COPY_IGNORE = shutil.ignore_patterns('.git', 'node_modules', '.npmrc', '.yarnrc', '.yarnrc.yml', '.pnp.cjs',
                                     '.pnp.loader.mjs')


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['corpus']['data']))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


# ------------------------------------------------------------------------------------------------ running

def _limit(memory):
    def apply():
        if memory:
            resource.setrlimit(resource.RLIMIT_AS, (memory, memory))
        resource.setrlimit(resource.RLIMIT_FSIZE, (64 << 20, 64 << 20))
    return apply


def case_input(case):
    if 'stdin_b64' in case:
        return base64.b64decode(case['stdin_b64'])
    return case['stdin'].encode('utf-8', 'surrogatepass')


def run_case(command, case, memory_limit, timeout, deadline=None):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr]."""
    if deadline is not None:
        timeout = min(timeout, deadline - time.monotonic())
        if timeout <= 0:
            return ['timeout', '', 0, '']
    with tempfile.TemporaryDirectory(prefix='cli-case-') as scratch:
        try:
            proc = subprocess.run([*command, *case['args']], cwd=scratch, env=CASE_ENV, input=case_input(case),
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout,
                                  preexec_fn=_limit(memory_limit))
        except subprocess.TimeoutExpired:
            return ['timeout', '', 0, '']
    return [proc.returncode, hashlib.sha256(proc.stdout).hexdigest(), len(proc.stdout),
            proc.stderr.decode('utf-8', 'surrogateescape')]


def run_all(command, cases, jobs, memory_limit, timeout, deadline=None):
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        results = pool.map(lambda c: run_case(command, c, memory_limit, timeout, deadline), cases)
        return dict(zip((c['id'] for c in cases), results))


def record():
    """Image build: record the original twice and keep the results root-only."""
    if not REFERENCE_BIN.is_file():
        raise Unavailable(f'the reference command {REFERENCE_BIN} is missing')
    # The image build shares its host: the recording runs at the lowest priority.
    os.nice(19)
    cases = corpus()
    first, second = (run_all([str(REFERENCE_BIN)], cases, RUNNER['record_jobs'], 0, RUNNER['record_timeout_seconds'])
                     for _ in range(2))
    unstable = sorted(cid for cid in first if first[cid] != second[cid] or first[cid][0] == 'timeout')
    if unstable:
        raise Unavailable(f'the original is not deterministic on {len(unstable)} cases: {unstable[:10]}')
    RECORDINGS.mkdir(mode=0o700, parents=True, exist_ok=True)
    (RECORDINGS / 'recordings.json').write_text(json.dumps(first))
    for path in [RECORDINGS, *RECORDINGS.rglob('*')]:
        path.chmod(0o700 if path.is_dir() else 0o600)
    print(f'recorded {len(first)} cases')


def load_recordings():
    if not (RECORDINGS / 'recordings.json').is_file():
        raise Unavailable('the recordings of the original are missing')
    return json.loads((RECORDINGS / 'recordings.json').read_text())


def run_as_grader(argv, cwd, name, timeout, env=None):
    full_env = {'PATH': TRAP_BIN + ':/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8',
                'HOME': pwd.getpwnam(RUN_USER).pw_dir, **(env or {})}
    argv = ['runuser', '-u', RUN_USER, '--', 'env', '-i', *[f'{k}={v}' for k, v in full_env.items()], *argv]
    try:
        proc = subprocess.run(argv, cwd=cwd, capture_output=True, timeout=timeout)
        out, rc = (proc.stdout + proc.stderr).decode('utf-8', 'replace'), proc.returncode
    except subprocess.TimeoutExpired:
        out, rc = f'timed out after {timeout}s', 124
    (LOGS / name).write_text(out[-200000:])
    return rc, out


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


def carries_java(path):
    """A Java launcher, JVM library or ELF file that embeds a JVM, carried inside the delivered tree."""
    name = path.name
    if name in TRAP_NAMES or name.startswith('libjvm') or name.startswith('libjli'):
        return True
    try:
        with path.open('rb') as f:
            if f.read(4) != b'\x7fELF':
                return False
            data = f.read()
    except OSError:
        return False
    return any(marker in data for marker in JVM_MARKERS)


def neutralise_java(tree):
    """Replaces every carried Java runtime file in the grader's copy with the trap; returns the replaced paths."""
    replaced = []
    trap = Path(TRAP_BIN, 'java').read_bytes()
    for root, _dirs, files in os.walk(tree):
        for name in files:
            path = Path(root, name)
            if path.is_symlink() or not path.is_file() or not carries_java(path):
                continue
            path.unlink()
            path.write_bytes(trap)
            path.chmod(0o755)
            replaced.append(str(path.relative_to(tree)))
    return replaced


def command_file(tree):
    """The file the package's `commons-cli` bin entry names, inside the tree; None when there is none."""
    try:
        package = json.loads((tree / 'package.json').read_text(encoding='utf-8'))
    except (OSError, ValueError):
        return None
    if not isinstance(package, dict):
        return None
    name = RUNNER['argv0']
    binary = package.get('bin')
    if isinstance(binary, str) and package.get('name') == name:
        target = binary
    elif isinstance(binary, dict) and isinstance(binary.get(name), str):
        target = binary[name]
    else:
        return None
    path = (tree / target).resolve()
    root = tree.resolve()
    if root not in path.parents or not path.is_file():
        return None
    return path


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
    if not Path(NODE).is_file():
        raise Unavailable(f'Node.js ({NODE}) is missing')
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'java').is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the Java traps are missing')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()

    scratch = Path(tempfile.mkdtemp(prefix='cli-grade-'))
    saved = []
    try:
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=COPY_IGNORE)
        replaced = neutralise_java(tree)
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        command = command_file(tree)
        if command is None:
            return absent('no_command', replaced_java_files=replaced[:20])
        rc, _ = run_as_grader([NODE, '--check', str(command)], tree, 'build.log', RUNNER['build_timeout_seconds'])
        if trap_hits():
            return absent('java_called', trap_hits=trap_hits()[:20], replaced_java_files=replaced[:20])
        if rc != 0:
            return absent('build_failed', check_exit=rc)
        # The cases run as the grader user through this file's --run mode, which reads the case list.
        listing = scratch / 'cases.json'
        listing.write_text(json.dumps(cases))
        results_path = scratch / 'results.json'
        subprocess.run(['chown', f'{RUN_USER}:{RUN_USER}', str(listing)], check=True)
        rc, out = run_as_grader(['python3', '-I', str(HERE / 'test_outputs.py'), '--run', NODE, str(command), str(listing),
                                 str(results_path)], scratch, 'cases.log', CONFIG['timeout_seconds'],
                                env={'VERIFIER_TEST_TIMEOUT': str(VERIFIER_TEST_TIMEOUT)})
        if rc != 0 or not results_path.is_file():
            raise Unavailable(f'the case runner failed (exit {rc}); see cases.log')
        got = json.loads(results_path.read_text())
        if trap_hits():
            return absent('java_called', trap_hits=trap_hits()[:20], replaced_java_files=replaced[:20])
    finally:
        restore_delivery(saved)
        shutil.rmtree(scratch, ignore_errors=True)

    failed = compare(expected, got, cases)
    passed = {key: not ids for key, ids in failed.items()}
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()),
               'groups_total': len(passed), 'cases_total': len(cases),
               'cases_failed': sum(map(len, failed.values())),
               'cases_timed_out': sorted(cid for cid, r in got.items() if r[0] == 'timeout')[:25],
               'replaced_java_files': replaced[:20],
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


def run_cases(node, command, listing, out):
    """Grader-user side of --measure: run every case through the delivered command."""
    cases = json.loads(Path(listing).read_text())
    deadline = time.monotonic() + CONFIG['timeout_seconds'] - 120
    Path(out).write_text(json.dumps(run_all([node, command], cases, RUNNER['jobs'], RUNNER['memory_limit_bytes'],
                                            VERIFIER_TEST_TIMEOUT, deadline)))


def compare_command(node, command):
    """Development aid: run a command over the corpus against the recordings and list the differences."""
    expected = load_recordings()
    cases = corpus()
    got = run_all([node, command], cases, RUNNER['record_jobs'], RUNNER['memory_limit_bytes'],
                  RUNNER['case_timeout_seconds'])
    failed = compare(expected, got, cases)
    for group, ids in failed.items():
        for cid in ids:
            print(json.dumps({'group': group, 'id': cid, 'expected': expected[cid], 'got': got[cid]}))
    print(json.dumps({'groups_failed': sorted(k for k, v in failed.items() if v),
                      'cases_failed': sum(map(len, failed.values())), 'cases': len(cases)}))


# ------------------------------------------------------------------------------------------------ judge evidence

PART_LIMIT = 1024 * 1024
FILE_LIMIT = 256 * 1024
EMPTY_TREE = '4b825dc642cb6eb9a060e54bf8d69288fbee4904'
LOCKFILES = {'go.sum', 'go.work.sum', 'package-lock.json', 'npm-shrinkwrap.json', 'yarn.lock', 'pnpm-lock.yaml',
             'bun.lockb', 'bun.lock', 'Cargo.lock', 'Gemfile.lock', 'poetry.lock', 'uv.lock', 'Pipfile.lock', 'composer.lock'}
VENDORED = re.compile(r'(^|/)(vendor|node_modules|third_party)/')
GENERATED_NAME = re.compile(r'\.min\.(js|css)$|\.map$|\.pb\.go$|_generated\.\w+$|(^|/)zz_generated[^/]*$')
GENERATED_HEADER = re.compile(rb'^(//|#|/\*|\*) *(Code generated .* DO NOT EDIT\.|@generated\b.*)$', re.M)


def evidence(workspace, base, out):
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
    if os.geteuid() == 0:
        for p in tmp.rglob('*'):
            os.chown(p, 1000, 1000)
        os.chown(tmp, 1000, 1000)
        prefix = ['setpriv', '--reuid', '1000', '--regid', '1000', '--clear-groups', '--']
    opts = ['-c', 'safe.directory=*', '-c', 'core.fsmonitor=false', '-c', 'core.hooksPath=/dev/null', '-c',
            'core.quotePath=false']

    def git(*args, check=True, data=b''):
        p = subprocess.run(prefix + ['git', *opts, *args], cwd=ws, env=env, input=data, stdout=subprocess.PIPE,
                           stderr=subprocess.PIPE, timeout=900)
        if check and p.returncode:
            raise RuntimeError(f"git {args[0]} failed: {p.stderr.decode(errors='replace')[:2000]}")
        return p

    note = ''
    probe = git('rev-parse', '--absolute-git-dir', check=False)
    if probe.returncode == 0:
        gitdir = Path(probe.stdout.decode().strip())
        env['GIT_ALTERNATE_OBJECT_DIRECTORIES'] = str(gitdir / 'objects')
        head = git('rev-parse', '--verify', '--quiet', 'HEAD^{commit}', check=False).stdout.decode().strip()
        if git('rev-parse', '--verify', '--quiet', f'{base}^{{commit}}', check=False).returncode == 0:
            start = base
        else:
            roots = git('rev-list', '--max-parents=0', 'HEAD', check=False).stdout.decode().split() if head else []
            start = roots[-1] if roots else EMPTY_TREE
            note = f'# base commit {base} is not in the workspace history; diffing against {start}\n'
        git('read-tree', head or '--empty')
    else:
        git('init', '-q', '--bare', str(tmp / 'git'))
        env.update(GIT_DIR=str(tmp / 'git'), GIT_WORK_TREE=str(ws))
        start = EMPTY_TREE
        note = '# workspace has no readable git repository; every file is shown as added\n'
    git('add', '-A', '--ignore-errors', '--', '.', check=False)

    raw = git('diff', '--cached', '--no-renames', '--raw', '-z', '--abbrev=40', start).stdout.split(b'\0')
    binary = set()
    for rec in git('diff', '--cached', '--no-renames', '--numstat', '-z', start).stdout.split(b'\0'):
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
        elif max(sizes.get(old_sha, 0), sizes.get(new_sha, 0)) > FILE_LIMIT:
            reason = f'over {FILE_LIMIT // 1024} KiB'
        elif GENERATED_HEADER.search(git('cat-file', 'blob', new_sha).stdout[:16384]):
            reason = 'generated'
        if reason:
            listed.append(f'{_shown(path)} ({reason}, {sizes.get(new_sha, 0)} bytes)')
            continue
        d = git('diff', '--cached', '--no-color', '--no-ext-diff', '--no-textconv', '--irreversible-delete',
                '--unified=2', '--no-renames', start, '--', f':(literal){path}').stdout
        if d:
            diffs.append(d.decode(errors='replace'))

    header = [f'# Changes in /workspace against {start}: committed, staged, unstaged and untracked work.\n', note]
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
        if len(cur) + len(data) <= PART_LIMIT:
            cur += data
            continue
        if cur:
            parts.append(cur)
            cur = b''
        if len(data) <= PART_LIMIT:
            cur = data
            continue
        for line in data.splitlines(keepends=True):
            while len(line) > PART_LIMIT:
                cut = PART_LIMIT
                while cut and (line[cut] & 0xC0) == 0x80:
                    cut -= 1
                if cur:
                    parts.append(cur)
                    cur = b''
                parts.append(line[:cut])
                line = line[cut:]
            if cur and len(cur) + len(line) > PART_LIMIT:
                parts.append(cur)
                cur = b''
            cur += line
    if cur or not parts:
        parts.append(cur)
    return parts


# ------------------------------------------------------------------------------------------------ rewardkit

_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('CLI_VERDICT', '/tmp/cli-verdict/verdict.json'))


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
    elif len(sys.argv) == 6 and sys.argv[1] == '--run':
        run_cases(*sys.argv[2:])
    elif len(sys.argv) == 4 and sys.argv[1] == '--compare':
        compare_command(*sys.argv[2:])
    elif len(sys.argv) == 5 and sys.argv[1] == '--evidence':
        evidence(*sys.argv[2:])
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run NODE COMMAND CASES OUT | --compare NODE COMMAND'
                 ' | --evidence WORKSPACE BASE OUT')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
