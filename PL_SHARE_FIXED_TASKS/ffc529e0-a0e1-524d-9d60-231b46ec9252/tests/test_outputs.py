"""Behaviour score for a JavaScript library rewritten as a Java Maven module with a command of its own.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every case listed by it passes.

Every group is differential. config.json `source_files["corpus.jsonl.gz.b64"]` holds the cases (gzip, then base64):
the arguments of one run of the command and its standard input (JSON request lines, or raw bytes for the cases on
malformed UTF-8). When the verifier image is built, `--record` runs the ORIGINAL command (the library at the task's
base commit behind the reference front end) over the corpus twice, requires both runs to agree, stores exit status,
the SHA-256 and size of stdout and the exact stderr in a root-only directory, and then Node.js and the reference
command are removed. At grading time `--measure` builds the delivered module offline as the unprivileged grader user
(config.json `runner.build`, Maven against the image's offline repository) and runs every case through the delivered
jar (`runner.java` + `runner.jar`), also as that user, in a fresh directory; a case passes when exit status, stdout
and stderr are byte-for-byte the original's. There is no normalisation: the original's output is deterministic for
every recorded case. A case that runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other cases
keep running. The build has `build_timeout_seconds` and the whole replay `timeout_seconds` (config.json); cases not
started when the replay budget is nearly spent fail as timed out.

Node.js is not installed at grading time. Node command names are traps installed by tests/Dockerfile:
/opt/node-trap/bin (`node`, `nodejs`, `npm`, `npx`, ...) comes first on the PATH of the delivered build and of
every case, and the paths the task image had (/opt/node/bin/node, /opt/reference/bin/<command>) are traps too;
each call is recorded in /var/lib/node-trap. The uploaded tree is closed to the grader user while the build and the
cases run.

test.sh scores an absent migration 0 before RewardKit runs: no pom.xml or Java source (test.sh itself), and here,
`--measure` exiting 10: the jar does not build, or a trap recorded a call during the build or the cases. JavaScript
files left in the tree are not an absent migration. Problems of the grader itself (a missing tool or recording, a
case runner crash) raise, so the trial is reported as a verifier error rather than as a score; a measurement that
failed once is not repeated for the other groups.

`--judge-evidence WORKSPACE BASE OUT` writes the judge's view of the delivery (test.sh runs it before any delivered
code): the whole change against the base commit, committed and uncommitted, with lockfiles, generated files,
binaries and files over 256 KiB listed rather than diffed, cut into parts under rewardkit's 1 MiB limit.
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
import threading
import time

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('GRADER_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RUNNER = CONFIG['runner']
RECORDINGS = Path(os.environ.get('GRADER_RECORDINGS', '/opt/recordings'))
REFERENCE_BIN = Path(os.environ.get('GRADER_REFERENCE', '/opt/recording/reference/bin/' + RUNNER['command']))
JAVA_HOME = '/opt/java/openjdk'
MAVEN = '/opt/maven/bin/mvn'
MAVEN_REPOSITORY = Path('/opt/m2/repository')
RUN_USER = 'grader'
# Per-case wall-clock timeout (seconds) for the delivered command at grading time. A single hanging case is
# recorded as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the
# groups that list it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and
# defaults to the corpus runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
# Phase budgets (config.json top level): the delivery's build, and the whole case replay. Cases the replay has not
# started when its budget is nearly spent count as timed out, so a slow delivery fails groups instead of the grade.
BUILD_TIMEOUT = int(CONFIG.get('build_timeout_seconds', RUNNER.get('build_timeout_seconds', 900)))
REPLAY_TIMEOUT = int(CONFIG['timeout_seconds'])
REPLAY_MARGIN = 120
# Never used from the delivered tree: build output, Maven wrapper and extension configuration (.mvn, which can add
# JVM options and build extensions), npm configuration and git metadata.
BUILD_IGNORE = ('.git', 'target', '.mvn', 'node_modules', '.npmrc', *RUNNER.get('build_ignore', ()))
TRAP_BIN = '/opt/node-trap/bin'
TRAP_LOG = Path('/var/lib/node-trap')
CASE_ENV = {'PATH': f'{TRAP_BIN}:{JAVA_HOME}/bin:/usr/local/bin:/usr/bin:/bin', 'JAVA_HOME': JAVA_HOME,
            **RUNNER['environment']}
BUILD_ENV = {'PATH': f'{TRAP_BIN}:{JAVA_HOME}/bin:/opt/maven/bin:/usr/local/bin:/usr/bin:/bin', 'JAVA_HOME': JAVA_HOME,
             'MAVEN_HOME': '/opt/maven', 'LANG': 'C.UTF-8', 'TZ': 'UTC'}


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['source_files']['corpus.jsonl.gz.b64']))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


# ------------------------------------------------------------------------------------------------ running

def _limit():
    # No address-space limit: the JVM reserves far more virtual memory than it uses; runner.java bounds its heap.
    resource.setrlimit(resource.RLIMIT_FSIZE, (64 << 20, 64 << 20))


def case_input(case):
    if 'stdin_b64' in case:
        return base64.b64decode(case['stdin_b64'])
    return case['stdin'].encode('utf-8', 'surrogatepass')


def run_case(command, case, timeout, deadline=None):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr]."""
    if deadline is not None:
        timeout = min(timeout, deadline - time.monotonic())
        if timeout <= 0:
            return ['timeout', '', 0, '']
    with tempfile.TemporaryDirectory(prefix='diff-case-') as scratch:
        try:
            proc = subprocess.run([*command, *case['args']], cwd=scratch, env=CASE_ENV, input=case_input(case),
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout, preexec_fn=_limit)
        except subprocess.TimeoutExpired:
            return ['timeout', '', 0, '']
    return [proc.returncode, hashlib.sha256(proc.stdout).hexdigest(), len(proc.stdout),
            proc.stderr.decode('utf-8', 'surrogateescape')]


def run_all(command, cases, jobs, timeout, deadline=None):
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        results = pool.map(lambda c: run_case(command, c, timeout, deadline), cases)
        return dict(zip((c['id'] for c in cases), results))


def delivered_command(jar):
    return [*RUNNER['java'], str(jar)]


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
    full_env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8', 'HOME': pwd.getpwnam(RUN_USER).pw_dir,
                **(env or {})}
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
    if not (Path(JAVA_HOME, 'bin/java').is_file() and Path(MAVEN).is_file() and MAVEN_REPOSITORY.is_dir()):
        raise Unavailable('the JDK, Maven or the offline Maven repository is missing')
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'node').is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the Node.js traps are missing')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()

    scratch = Path(tempfile.mkdtemp(prefix='diff-grade-'))
    saved = []
    try:
        tree = scratch / 'tree'
        # The delivery is built from its sources alone (BUILD_IGNORE is left out of the copy).
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*BUILD_IGNORE))
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, _ = run_as_grader(RUNNER['build'], tree, 'build.log', BUILD_TIMEOUT, env=BUILD_ENV)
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
        rc, out = run_as_grader(['python3', '-I', str(HERE / 'test_outputs.py'), '--run', str(jar), str(listing),
                                 str(results_path)], scratch, 'cases.log', REPLAY_TIMEOUT,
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
               'failed_per_group': {key: len(ids) for key, ids in failed.items() if ids},
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids}}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


def run_cases(jar, listing, out):
    """Grader-user side of --measure: run every case through the delivered jar."""
    deadline = time.monotonic() + REPLAY_TIMEOUT - REPLAY_MARGIN
    cases = json.loads(Path(listing).read_text())
    Path(out).write_text(json.dumps(run_all(delivered_command(jar), cases, RUNNER['jobs'], VERIFIER_TEST_TIMEOUT,
                                            deadline)))


def compare_jar(jar):
    """Development aid: run a built jar over the corpus against the recordings and list the differences."""
    expected = load_recordings()
    cases = corpus()
    got = run_all(delivered_command(jar), cases, RUNNER['record_jobs'], RUNNER['case_timeout_seconds'])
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
             'bun.lockb', 'bun.lock', 'Cargo.lock', 'Gemfile.lock', 'poetry.lock', 'uv.lock', 'Pipfile.lock',
             'composer.lock'}
VENDORED = re.compile(r'(^|/)(vendor|node_modules|third_party)/')
GENERATED_NAME = re.compile(r'\.min\.(js|css)$|\.map$|\.pb\.go$|_generated\.\w+$|(^|/)zz_generated[^/]*$')
GENERATED_HEADER = re.compile(rb'^// Code generated .* DO NOT EDIT\.$', re.M)


def judge_evidence(workspace, base, out):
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
            deleted.append(shown(path))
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


# ------------------------------------------------------------------------------------------------ RewardKit

_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('GRADER_VERDICT', '/tmp/grader-verdict/verdict.json'))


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
    elif len(sys.argv) == 5 and sys.argv[1] == '--judge-evidence':
        judge_evidence(*sys.argv[2:])
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run JAR CASES OUT | --compare JAR '
                 '| --judge-evidence WORKSPACE BASE OUT')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
