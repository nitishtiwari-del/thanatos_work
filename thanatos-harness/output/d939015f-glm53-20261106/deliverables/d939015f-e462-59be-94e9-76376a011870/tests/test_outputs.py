"""Behaviour score for a rewrite of a library and its command into one Java Maven project (java-differential profile).

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group passes
only when every case listed by it passes. Several groups may list the same case.

Every group is differential. config.json `corpus` holds the cases: the arguments of one run of the command and its
standard input (bytes, base64). When the verifier image is built, `--record` runs the ORIGINAL command (the library at
the task's base commit behind the reference front end) over the corpus twice, requires both runs to agree, stores exit
status, the SHA-256 and size of stdout and the exact stderr in a root-only directory, and then Node.js and the
reference command are removed. At grading time `--measure` copies the delivered tree (without .git, build output,
node_modules and the Maven wrapper and .mvn configuration), builds it offline as the unprivileged grader user
(`mvn -B -o -q -DskipTests package` with the grader's own offline repository) and runs every case through the delivered
jar (`java -jar <runner.jar>`), also as that user, each in a fresh directory, with the environment the instruction
states (runner.environment) and nothing else; a case passes when exit status, stdout and stderr are byte-for-byte the
original's. There is no normalisation: the original's output is deterministic for every recorded case. A case that
runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other cases keep running. Cases still unstarted
when the measurement's time budget (config.json timeout_seconds, build included) runs out fail the same way.

Node.js is not installed at grading time. Node command names are traps installed by tests/Dockerfile:
/opt/node-trap/bin (`node`, `nodejs`, `npm`, `npx`, ...) comes first on the PATH of the delivered build and of
every case, and the paths the task image had (/opt/node/bin/node, /opt/reference/bin/<command>) are traps too; each
call is recorded in /var/lib/node-trap. The uploaded tree is closed to the grader user while the build and the cases
run.

test.sh scores an absent migration 0 before RewardKit runs: no pom.xml or Java source (test.sh itself), and here,
`--measure` exiting 10: the jar does not build, or a trap recorded a call during the build or the cases. JavaScript
files left in the tree are not an absent migration. Problems of the grader itself (a missing tool or recording, a
case runner crash) raise, so the trial is reported as a verifier error rather than as a score; a measurement that
failed once is not repeated for the other groups.
"""
import base64
import concurrent.futures
import gzip
import hashlib
import json
import os
from pathlib import Path
import pwd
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
COMMAND = RUNNER['command']
RECORDINGS = Path(os.environ.get('GRADER_RECORDINGS', '/opt/grader-recordings'))
REFERENCE_BIN = Path(os.environ.get('GRADER_REFERENCE', f'/opt/grader-reference/bin/{COMMAND}'))
JAVA_HOME = '/opt/java/openjdk'
JAVA = JAVA_HOME + '/bin/java'
MAVEN = '/opt/maven/bin/mvn'
GRADER_SETTINGS = Path('/opt/grader-m2/settings.xml')
RUN_USER = 'grader'
# Per-case wall-clock timeout (seconds) for the delivered command at grading time. A single hanging case is
# recorded as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the
# groups that list it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and
# defaults to the runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/node-trap/bin'
TRAP_LOG = Path('/var/lib/node-trap')
# The delivered build and every case see the Node.js traps first, then the JDK; a case gets the instruction's
# environment and nothing else (no JAVA_TOOL_OPTIONS or _JAVA_OPTIONS: the JVM would announce them on stderr).
BUILD_PATH = f'{TRAP_BIN}:{JAVA_HOME}/bin:/opt/maven/bin:/usr/local/bin:/usr/bin:/bin'
CASE_ENV = {'PATH': f'{TRAP_BIN}:{JAVA_HOME}/bin:/usr/local/bin:/usr/bin:/bin', **RUNNER['environment']}
# Not part of the delivery's sources: git metadata, build output, node_modules, and the Maven wrapper and its
# per-project configuration (.mvn/maven.config, jvm.config and extensions.xml could change how Maven itself runs).
IGNORED = ('.git', 'target', 'node_modules', '.mvn', 'mvnw', 'mvnw.cmd')
FILE_SIZE_LIMIT = 64 << 20


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool, recording or fixture)."""


def corpus():
    raw = gzip.decompress(base64.b64decode(CONFIG['corpus']['data']))
    return [json.loads(line) for line in raw.decode().split('\n') if line]


# ------------------------------------------------------------------------------------------------ running

def _limit():
    # No address-space limit: the JVM reserves far more address space than it uses.
    resource.setrlimit(resource.RLIMIT_FSIZE, (FILE_SIZE_LIMIT, FILE_SIZE_LIMIT))


def case_input(case):
    if 'stdin_b64' in case:
        return base64.b64decode(case['stdin_b64'])
    return case['stdin'].encode('utf-8', 'surrogatepass')


def run_case(argv, case, timeout, deadline=None):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr]."""
    if deadline is not None and time.time() >= deadline:
        return ['timeout', '', 0, '']
    with tempfile.TemporaryDirectory(prefix='case-', ignore_cleanup_errors=True) as scratch:
        try:
            proc = subprocess.run([*argv, *case['args']], cwd=scratch, env=CASE_ENV, input=case_input(case),
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout,
                                  preexec_fn=_limit)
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
    started = time.time()
    first, second = (run_all([str(REFERENCE_BIN)], cases, RUNNER['record_jobs'], RUNNER['record_timeout_seconds'])
                     for _ in range(2))
    unstable = sorted(cid for cid in first if first[cid] != second[cid] or first[cid][0] == 'timeout')
    if unstable:
        raise Unavailable(f'the original is not deterministic on {len(unstable)} cases: {unstable[:10]}')
    RECORDINGS.mkdir(mode=0o700, parents=True, exist_ok=True)
    (RECORDINGS / 'recordings.json').write_text(json.dumps(first))
    for path in [RECORDINGS, *RECORDINGS.rglob('*')]:
        path.chmod(0o700 if path.is_dir() else 0o600)
    print(f'recorded {len(first)} cases twice in {time.time() - started:.0f}s')


def load_recordings():
    if not (RECORDINGS / 'recordings.json').is_file():
        raise Unavailable('the recordings of the original are missing')
    return json.loads((RECORDINGS / 'recordings.json').read_text())


def run_as_grader(argv, cwd, name, timeout, env=None):
    full_env = {'PATH': BUILD_PATH, 'LANG': 'C.UTF-8', 'HOME': pwd.getpwnam(RUN_USER).pw_dir, **(env or {})}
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


def sources_only(directory, names):
    """copytree filter: the IGNORED names at any depth, and anything that is not a file, directory or symlink."""
    skipped = set(shutil.ignore_patterns(*IGNORED)(directory, names))
    for name in names:
        try:
            mode = os.lstat(os.path.join(directory, name)).st_mode
        except OSError:
            skipped.add(name)
            continue
        if not (stat.S_ISREG(mode) or stat.S_ISDIR(mode) or stat.S_ISLNK(mode)):
            skipped.add(name)
    return skipped


def absent(reason, **details):
    """An absent migration: test.sh writes reward 0 without the judge."""
    summary = {'classification': 'absent_migration', 'reason': reason, **details}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    return None, reason


def compare(expected, got, cases):
    """The failed case ids of each group (a case listed by several groups fails in each of them)."""
    failed = {case['id'] for case in cases if got.get(case['id']) != expected[case['id']]}
    return {key: [cid for cid in group['tests'] if cid in failed] for key, group in CONFIG['groups'].items()}, failed


def measure():
    """Returns (group verdicts, None), or (None, reason) for an absent migration."""
    started = time.time()
    LOGS.mkdir(parents=True, exist_ok=True)
    workspace = Path(CONFIG['workspace'])
    expected = load_recordings()
    if not (os.access(MAVEN, os.X_OK) and os.access(JAVA, os.X_OK) and GRADER_SETTINGS.is_file()):
        raise Unavailable('the JDK, Maven or the grader\'s offline Maven settings are missing')
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'node').is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the Node.js traps are missing')
    if not workspace.is_dir():
        return absent('empty_submission')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()

    scratch = Path(tempfile.mkdtemp(prefix='grade-'))
    saved = []
    try:
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=sources_only)
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, _ = run_as_grader([MAVEN, '-B', '-o', '-q', '-s', str(GRADER_SETTINGS), '-DskipTests', 'package'], tree,
                              'build.log', RUNNER['build_timeout_seconds'],
                              env={'JAVA_HOME': JAVA_HOME, 'MAVEN_SKIP_RC': '1'})
        jar = tree / RUNNER['jar']
        if trap_hits():
            return absent('node_called', trap_hits=trap_hits()[:20])
        if rc != 0 or not jar.is_file():
            return absent('build_failed', build_exit=rc, jar=RUNNER['jar'])
        # The cases run as the grader user through this file's --run mode, from a root-owned copy of this file and
        # its configuration (the copy RewardKit imports may sit in a root-only directory).
        runner_dir = scratch / 'runner'
        runner_dir.mkdir(mode=0o755)
        shutil.copyfile(Path(__file__).resolve(), runner_dir / 'test_outputs.py')
        (runner_dir / 'config.json').write_text(json.dumps(CONFIG))
        listing = runner_dir / 'cases.json'
        listing.write_text(json.dumps(cases))
        for path in runner_dir.iterdir():
            path.chmod(0o644)
        results_path = scratch / 'results.json'
        # Cases still unstarted when the measurement's budget runs out are recorded as timed out.
        deadline = started + CONFIG['timeout_seconds']
        rc, _ = run_as_grader(['python3', '-I', str(runner_dir / 'test_outputs.py'), '--run', str(jar), str(listing),
                               str(results_path)], scratch, 'cases.log',
                              max(60, deadline - time.time()) + VERIFIER_TEST_TIMEOUT + 60,
                              env={'VERIFIER_TEST_TIMEOUT': str(VERIFIER_TEST_TIMEOUT),
                                   'GRADER_DEADLINE': str(deadline)})
        if rc != 0 or not results_path.is_file():
            raise Unavailable(f'the case runner failed (exit {rc}); see cases.log')
        got = json.loads(results_path.read_text())
        if trap_hits():
            return absent('node_called', trap_hits=trap_hits()[:20])
    finally:
        restore_delivery(saved)
        shutil.rmtree(scratch, ignore_errors=True)

    failed, failed_cases = compare(expected, got, cases)
    passed = {key: not ids for key, ids in failed.items()}
    examples = [{'id': cid, 'expected': expected[cid], 'got': got.get(cid)}
                for cid in sorted(failed_cases)[:10]]
    summary = {'classification': 'native_behavior', 'groups_passed': sum(passed.values()),
               'groups_total': len(passed), 'cases_total': len(cases), 'cases_failed': len(failed_cases),
               'cases_timed_out': sorted(cid for cid, r in got.items() if r[0] == 'timeout')[:25],
               'seconds': round(time.time() - started),
               'failed_cases': {key: ids[:25] for key, ids in failed.items() if ids},
               'failed_examples': examples}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return passed, None


def run_cases(jar, listing, out):
    """Grader-user side of --measure: run every case through the delivered jar."""
    cases = json.loads(Path(listing).read_text())
    deadline = float(os.environ['GRADER_DEADLINE']) if os.environ.get('GRADER_DEADLINE') else None
    started = time.time()
    results = run_all([JAVA, '-jar', jar], cases, RUNNER['jobs'], VERIFIER_TEST_TIMEOUT, deadline)
    Path(out).write_text(json.dumps(results))
    timed_out = sum(1 for r in results.values() if r[0] == 'timeout')
    print(f'{len(results)} cases in {time.time() - started:.0f}s ({timed_out} timed out)', flush=True)


def compare_jar(jar):
    """Development aid: run a jar over the corpus against the recordings and list the differences."""
    expected = load_recordings()
    cases = corpus()
    got = run_all([JAVA, '-jar', str(Path(jar).resolve())], cases, RUNNER['record_jobs'],
                  RUNNER['case_timeout_seconds'])
    failed, failed_cases = compare(expected, got, cases)
    for cid in sorted(failed_cases):
        groups = [group for group, ids in failed.items() if cid in ids]
        print(json.dumps({'groups': groups, 'id': cid, 'expected': expected[cid], 'got': got[cid]}))
    print(json.dumps({'groups_failed': sorted(k for k, v in failed.items() if v),
                      'cases_failed': len(failed_cases), 'cases': len(cases)}))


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
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run JAR CASES OUT | --compare JAR')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
