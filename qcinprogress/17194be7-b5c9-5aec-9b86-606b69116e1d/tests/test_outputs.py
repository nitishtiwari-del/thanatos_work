"""Behaviour score for a language rewrite into one Maven project whose command is `java -jar <jar>` (java-differential).

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group passes
only when every case listed by it passes.

Every group is differential. The corpus (config.json `source_files[corpus_file]`, gzip + base64 of JSON lines) holds
the cases: the arguments of one run of the command and its standard input (request lines, or raw bytes in
`stdin_b64`). When the verifier image is built, `--record` runs the ORIGINAL command (the library at the task's base
commit behind the reference front end) over the corpus twice, requires both runs to agree, stores exit status, the
SHA-256 and size of stdout and the exact stderr in a root-only directory, and then the original runtime and the
reference command are removed. At grading time `--measure` copies the delivered tree (without git metadata, build
output, Maven wrapper and `.mvn` start-up files), builds it offline with Maven as the unprivileged grader user, and runs
every case through `java -jar <jar>`, also as that user, in a fresh directory; a case passes when exit status, stdout
and stderr are byte-for-byte the original's. There is no normalisation: the original's output is deterministic for
every recorded case. A case that runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other cases keep
running.

The original runtime is not installed at grading time. Its command names are traps installed by tests/Dockerfile:
/opt/node-trap/bin comes first on the PATH of the delivered build and of every case, and the paths the task image had
(/opt/node/bin/node, /opt/reference/bin/<command>) are traps too; each call is recorded in /var/lib/node-trap. The
uploaded tree is closed to the grader user while the build and the cases run.

test.sh scores an absent migration 0 before RewardKit runs: no pom.xml or Java source (test.sh itself), and here,
`--measure` exiting 10: the jar does not build, or a trap recorded a call during the build or the cases. Files of the
original language left in the tree are not an absent migration. Problems of the grader itself (a missing tool or
recording, a case runner crash) raise, so the trial is reported as a verifier error rather than as a score; a
measurement that failed once is not repeated for the other groups.

`--evidence WORKSPACE BASE OUT` writes the judge's evidence: the agent's whole change against the base commit
(committed and uncommitted), deleted files and lockfiles, generated, vendored, binary and large files named rather than
diffed, cut into parts under rewardkit's 1 MiB file limit when larger.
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
CONFIG = json.loads(Path(os.environ.get('YUP_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RUNNER = CONFIG['runner']
RECORDINGS = Path(os.environ.get('YUP_RECORDINGS', RUNNER.get('recordings', '/opt/yup-recordings')))
REFERENCE_BIN = Path(os.environ.get('YUP_REFERENCE', RUNNER.get('reference', '/opt/yup-reference/bin/yup')))
JAVA = RUNNER.get('java', '/opt/java/openjdk/bin/java')
MAVEN = RUNNER.get('maven', '/usr/share/maven/bin/mvn')
GRADER_M2 = Path(RUNNER.get('grader_m2', '/opt/grader-m2'))
RUN_USER = 'grader'
# Per-case wall-clock timeout (seconds) for the delivered command at grading time. A single hanging case is
# recorded as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the
# groups that list it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and
# defaults to the corpus runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/node-trap/bin'
TRAP_LOG = Path('/var/lib/node-trap')
TOOL_PATH = f'{Path(JAVA).parent}:{Path(MAVEN).parent}:/usr/local/bin:/usr/bin:/bin'
CASE_ENV = {'PATH': f'{TRAP_BIN}:{TOOL_PATH}', **RUNNER['environment']}
# Start-up files a delivery could plant to change how Maven or the JVM runs: never copied into the graded tree.
IGNORED_HOOKS = ('.git', 'target', 'node_modules', '.mvn', 'mvnw', 'mvnw.cmd', '.npmrc', '.idea', '.vscode')


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['source_files'][CONFIG['corpus_file']]))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


# ------------------------------------------------------------------------------------------------ running

def _limit():
    resource.setrlimit(resource.RLIMIT_FSIZE, (64 << 20, 64 << 20))


def case_input(case):
    if 'stdin_b64' in case:
        return base64.b64decode(case['stdin_b64'])
    return case['stdin'].encode('utf-8', 'surrogatepass')


def run_case(argv, case, timeout, deadline=None):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr]."""
    if deadline is not None:
        timeout = min(timeout, deadline - time.monotonic())
        if timeout <= 0:
            return ['timeout', '', 0, '']
    with tempfile.TemporaryDirectory(prefix='yup-case-') as scratch:
        try:
            proc = subprocess.run([*argv, *case['args']], cwd=scratch, env=CASE_ENV, input=case_input(case),
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout, preexec_fn=_limit)
        except subprocess.TimeoutExpired:
            return ['timeout', '', 0, '']
    return [proc.returncode, hashlib.sha256(proc.stdout).hexdigest(), len(proc.stdout),
            proc.stderr.decode('utf-8', 'surrogateescape')]


def run_all(argv, cases, jobs, timeout, deadline=None):
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        results = pool.map(lambda c: run_case(argv, c, timeout, deadline), cases)
        return dict(zip((c['id'] for c in cases), results))


def record():
    """Image build: record the original twice and keep the results root-only."""
    if not REFERENCE_BIN.is_file():
        raise Unavailable(f'the reference command {REFERENCE_BIN} is missing')
    # The image build shares its host: the recording runs at the lowest priority.
    os.nice(19)
    cases = corpus()
    first, second = (run_all([str(REFERENCE_BIN)], cases, RUNNER['record_jobs'], RUNNER['record_timeout_seconds'])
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
    full_env = {'PATH': TOOL_PATH, 'LANG': 'C.UTF-8', 'JAVA_HOME': str(Path(JAVA).parent.parent),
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
    if not Path(JAVA).is_file() or not Path(MAVEN).is_file() or not (GRADER_M2 / 'settings.xml').is_file():
        raise Unavailable('the JDK, Maven or the offline Maven settings are missing')
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'node').is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the Node.js traps are missing')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()

    scratch = Path(tempfile.mkdtemp(prefix='yup-grade-'))
    saved = []
    try:
        tree = scratch / 'tree'
        # The delivery is built from its sources alone: git metadata, build output, the Maven wrapper and .mvn
        # start-up files (extensions.xml, maven.config, jvm.config) in the tree are not used.
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED_HOOKS))
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, _ = run_as_grader([MAVEN, '-s', str(GRADER_M2 / 'settings.xml'), '-o', '-q', '-B', '-DskipTests',
                               'package'], tree, 'build.log', RUNNER['build_timeout_seconds'],
                              env={'PATH': f'{TRAP_BIN}:{TOOL_PATH}'})
        jar = tree / RUNNER['jar']
        if trap_hits():
            return absent('node_called', trap_hits=trap_hits()[:20])
        if rc != 0 or not jar.is_file():
            return absent('build_failed', build_exit=rc)
        # The cases run as the grader user through this file's --run mode, which reads the case list.
        listing = scratch / 'cases.json'
        listing.write_text(json.dumps(cases))
        results_path = scratch / 'results.json'
        subprocess.run(['chown', f'{RUN_USER}:{RUN_USER}', str(listing)], check=True)
        rc, _ = run_as_grader(['python3', '-I', str(HERE / 'test_outputs.py'), '--run', str(jar), str(listing),
                               str(results_path)], scratch, 'cases.log', CONFIG['timeout_seconds'],
                              env={'VERIFIER_TEST_TIMEOUT': str(VERIFIER_TEST_TIMEOUT)})
        if rc != 0 or not results_path.is_file():
            raise Unavailable(f'the case runner failed (exit {rc}); see cases.log')
        got = json.loads(results_path.read_text())
        if trap_hits():
            return absent('node_called', trap_hits=trap_hits()[:20])
    finally:
        restore_delivery(saved)
        shutil.rmtree(scratch, ignore_errors=True)

    failed = compare(expected, got, cases)
    passed = {key: not ids for key, ids in failed.items()}
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()),
               'groups_total': len(passed), 'cases_total': len(cases),
               'cases_failed': sum(map(len, failed.values())),
               'cases_timed_out': sorted(cid for cid, r in got.items() if r[0] == 'timeout')[:25],
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


def run_cases(jar, listing, out):
    """Grader-user side of --measure: run every case through the delivered command."""
    cases = json.loads(Path(listing).read_text())
    deadline = time.monotonic() + CONFIG['timeout_seconds'] - 120
    Path(out).write_text(json.dumps(run_all([JAVA, '-jar', jar], cases, RUNNER['jobs'], VERIFIER_TEST_TIMEOUT, deadline)))


def compare_jar(jar):
    """Development aid: run a jar over the corpus against the recordings and list the differences."""
    expected = load_recordings()
    cases = corpus()
    got = run_all([JAVA, '-jar', jar], cases, RUNNER['record_jobs'], RUNNER['case_timeout_seconds'])
    failed = compare(expected, got, cases)
    for group, ids in failed.items():
        for cid in ids:
            print(json.dumps({'group': group, 'id': cid, 'expected': expected[cid], 'got': got[cid]}))
    print(json.dumps({'groups_failed': sorted(k for k, v in failed.items() if v),
                      'cases_failed': sum(map(len, failed.values())), 'cases': len(cases)}))


# ------------------------------------------------------------------------------------------------ judge evidence

PART_LIMIT = 1024 * 1024 - 4096
FILE_LIMIT = 256 * 1024
EMPTY_TREE = '4b825dc642cb6eb9a060e54bf8d69288fbee4904'
LOCKFILES = {'go.sum', 'go.work.sum', 'package-lock.json', 'npm-shrinkwrap.json', 'yarn.lock', 'pnpm-lock.yaml',
             'bun.lockb', 'bun.lock', 'Cargo.lock', 'Gemfile.lock', 'poetry.lock', 'uv.lock', 'Pipfile.lock',
             'composer.lock'}
VENDORED = re.compile(r'(^|/)(vendor|node_modules|third_party|target)/')
GENERATED_NAME = re.compile(r'\.min\.(js|css)$|\.map$|_generated\.\w+$|(^|/)zz_generated[^/]*$')
GENERATED_HEADER = re.compile(rb'^// Code generated .* DO NOT EDIT\.$', re.M)


def evidence(workspace, base, out):
    tmp = Path(tempfile.mkdtemp(prefix='judge-evidence-'))
    try:
        blocks = evidence_blocks(Path(workspace), base, tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    out = Path(out)
    if out.is_dir():
        shutil.rmtree(out)
    elif out.exists():
        out.unlink()
    parts = pack(blocks)
    if len(parts) == 1:
        out.write_bytes(parts[0])
    else:
        out.mkdir()
        for i, part in enumerate(parts, 1):
            (out / f'part-{i:03d}.diff').write_bytes(part)
    print(f'judge evidence: {sum(map(len, parts))} bytes in {len(parts)} part(s)')


def evidence_blocks(ws, base, tmp):
    (tmp / 'home').mkdir()
    (tmp / 'objects').mkdir()
    env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': str(tmp / 'home'), 'LC_ALL': 'C.UTF-8',
           'GIT_CONFIG_NOSYSTEM': '1', 'GIT_CONFIG_GLOBAL': '/dev/null', 'GIT_TERMINAL_PROMPT': '0',
           'GIT_INDEX_FILE': str(tmp / 'index'), 'GIT_OBJECT_DIRECTORY': str(tmp / 'objects')}
    prefix = []
    if os.geteuid() == 0:
        # git runs unprivileged: hooks and filters configured in the delivered repository never run as root
        for p in tmp.rglob('*'):
            os.chown(p, 1000, 1000)
        os.chown(tmp, 1000, 1000)
        prefix = ['setpriv', '--reuid', '1000', '--regid', '1000', '--clear-groups', '--']
    opts = ['-c', 'safe.directory=*', '-c', 'core.fsmonitor=false', '-c', 'core.hooksPath=/dev/null',
            '-c', 'core.quotePath=false']

    def git(*args, check=True, data=b''):
        p = subprocess.run(prefix + ['git', *opts, *args], cwd=ws, env=env, input=data,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=900)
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
            deleted.append(shown(path))
            continue
        reason = None
        if '160000' in (old_mode, new_mode):
            reason = 'submodule'
        elif name in LOCKFILES or name.endswith('.lock'):
            reason = 'lockfile'
        elif VENDORED.search(path):
            reason = 'vendored or build output'
        elif GENERATED_NAME.search(path):
            reason = 'generated'
        elif path in binary:
            reason = 'binary'
        elif max(sizes.get(old_sha, 0), sizes.get(new_sha, 0)) > FILE_LIMIT:
            reason = f'over {FILE_LIMIT // 1024} KiB'
        elif GENERATED_HEADER.search(git('cat-file', 'blob', new_sha).stdout[:16384]):
            reason = 'generated'
        if reason:
            listed.append(f'{shown(path)} ({reason}, {sizes.get(new_sha, 0)} bytes)')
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


def shown(path):
    return os.fsencode(path).decode(errors='replace')


def pack(blocks):
    """Joins the blocks into parts of at most PART_LIMIT bytes, splitting a larger block at line boundaries."""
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
VERDICT = Path(os.environ.get('YUP_VERDICT', '/tmp/yup-verdict/verdict.json'))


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
    elif len(sys.argv) == 5 and sys.argv[1] == '--run':
        run_cases(*sys.argv[2:])
    elif len(sys.argv) == 3 and sys.argv[1] == '--compare':
        compare_jar(sys.argv[2])
    elif len(sys.argv) == 5 and sys.argv[1] == '--evidence':
        evidence(*sys.argv[2:])
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run JAR CASES OUT | --compare JAR'
                 ' | --evidence WORKSPACE BASE OUT')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
