"""Behaviour score for the migration of kpdecker/jsdiff to a Rust crate and `jsdiff` command.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every case listed by it passes.

Every group is differential. config.json `corpus` holds the cases: the arguments of one `jsdiff` run and
its standard input (JSON request lines, or raw bytes for the cases on malformed UTF-8). When the verifier image is
built, `--record` runs the ORIGINAL command (jsdiff at the task's base commit behind the reference front end)
over the corpus twice, requires both runs to agree, stores exit status, the SHA-256 and size of stdout and the exact stderr in a
root-only directory, and then Node.js and the reference command are removed. At grading time `--measure` builds
the delivered crate offline as the unprivileged grader user and runs every case through the delivered binary, also
as that user, in a fresh directory; a case passes when exit status, stdout and stderr are byte-for-byte the
original's. There is no normalisation: the original's output is deterministic for every recorded case. A case
that runs longer than VERIFIER_TEST_TIMEOUT seconds fails on its own; the other cases keep running.

Node.js is not installed at grading time. Node command names are traps installed by tests/Dockerfile:
/opt/node-trap/bin (`node`, `nodejs`, `npm`, `npx`, ...) comes first on the PATH of the delivered build and of
every case, and the paths the task image had (/opt/node/bin/node, /opt/reference/bin/jsdiff) are traps too;
each call is recorded in /var/lib/node-trap. The uploaded tree is closed to the grader user while the build and the
cases run.

test.sh scores an absent migration 0 before RewardKit runs: no Cargo.toml or Rust source (test.sh itself), and
here, `--measure` exiting 10: the `jsdiff` binary does not build, or a trap recorded a call during the
build or the cases. TypeScript and JavaScript files left in the tree are not an absent migration. Problems of the
grader itself (a missing tool or recording, a case runner crash) raise, so the trial is reported as a verifier error
rather than as a score; a measurement that failed once is not repeated for the other groups.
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
import time
import threading

HERE = Path(__file__).resolve().parent
CONFIG = json.loads(Path(os.environ.get('JD_CONFIG', HERE / 'config.json')).read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier')))
RECORDINGS = Path(os.environ.get('JD_RECORDINGS', '/opt/jd-recordings'))
REFERENCE_BIN = Path(os.environ.get('JD_REFERENCE', '/opt/jd-reference/bin/jsdiff'))
GRADER_CARGO_HOME = Path('/opt/grader-cargo')
RUN_USER = 'grader'
RUNNER = CONFIG['runner']
# Per-case wall-clock timeout (seconds) for the delivered binary at grading time. A single hanging case is
# recorded as that case failing (the 'timeout' sentinel from run_case never matches a recording) and only the
# groups that list it fail; the rest of the suite keeps running. Overridable via VERIFIER_TEST_TIMEOUT, and
# defaults to the corpus runner's case_timeout_seconds.
VERIFIER_TEST_TIMEOUT = int(os.environ.get('VERIFIER_TEST_TIMEOUT', RUNNER['case_timeout_seconds']))
TRAP_BIN = '/opt/node-trap/bin'
TRAP_LOG = Path('/var/lib/node-trap')
CASE_ENV = {'PATH': TRAP_BIN + ':/usr/local/bin:/usr/bin:/bin', **RUNNER['environment']}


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


def run_case(binary, case, memory_limit, timeout, deadline=None):
    """Runs one case in a fresh directory; returns [exit status or 'timeout', stdout sha256, size, stderr]."""
    if deadline is not None:
        timeout = min(timeout, deadline - time.monotonic())
        if timeout <= 0:
            return ['timeout', '', 0, '']
    with tempfile.TemporaryDirectory(prefix='jd-case-') as scratch:
        try:
            proc = subprocess.run([RUNNER['argv0'], *case['args']], executable=binary, cwd=scratch, env=CASE_ENV,
                                  input=case_input(case), stdout=subprocess.PIPE,
                                  stderr=subprocess.PIPE, timeout=timeout, preexec_fn=_limit(memory_limit))
        except subprocess.TimeoutExpired:
            return ['timeout', '', 0, '']
    return [proc.returncode, hashlib.sha256(proc.stdout).hexdigest(), len(proc.stdout),
            proc.stderr.decode('utf-8', 'surrogateescape')]


def run_all(binary, cases, jobs, memory_limit, timeout, deadline=None):
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        results = pool.map(lambda c: run_case(binary, c, memory_limit, timeout, deadline), cases)
        return dict(zip((c['id'] for c in cases), results))


def record():
    """Image build: record the original twice and keep the results root-only."""
    if not REFERENCE_BIN.is_file():
        raise Unavailable(f'the reference command {REFERENCE_BIN} is missing')
    # The image build shares its host: the recording runs at the lowest priority.
    os.nice(19)
    cases = corpus()
    first, second = (run_all(str(REFERENCE_BIN), cases, RUNNER['record_jobs'], 0, RUNNER['record_timeout_seconds'])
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
    full_env = {'PATH': '/usr/local/cargo/bin:/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8',
                'RUSTUP_HOME': '/usr/local/rustup', 'HOME': pwd.getpwnam(RUN_USER).pw_dir, **(env or {})}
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
    if shutil.which('cargo', path='/usr/local/cargo/bin') is None or not GRADER_CARGO_HOME.is_dir():
        raise Unavailable('the Rust toolchain or the offline cargo configuration is missing')
    cases = corpus()
    if set(expected) != {c['id'] for c in cases}:
        raise Unavailable('the recordings do not match the corpus')
    if not Path(TRAP_BIN, 'node').is_file() or not TRAP_LOG.is_dir():
        raise Unavailable('the Node.js traps are missing')
    for hit in trap_hits():
        (TRAP_LOG / hit).unlink()

    scratch = Path(tempfile.mkdtemp(prefix='jd-grade-'))
    saved = []
    try:
        tree = scratch / 'tree'
        # The delivery is built from its sources alone: build scripts, cargo configuration, toolchain files,
        # build output, node_modules, .npmrc and git metadata in the tree are not used.
        hooks = shutil.ignore_patterns('.git', 'target', 'node_modules', '.npmrc', 'build.rs', '.cargo', 'config.toml',
                                       'rust-toolchain', 'rust-toolchain.toml')
        shutil.copytree(workspace, tree, symlinks=True, ignore=hooks)
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(scratch)], check=True)
        saved = close_delivery()
        rc, _ = run_as_grader(['cargo', 'build', '--release', '--offline', '--bin', RUNNER['argv0']], tree,
                              'build.log', RUNNER['build_timeout_seconds'],
                              env={'PATH': TRAP_BIN + ':/usr/local/cargo/bin:/usr/local/bin:/usr/bin:/bin',
                                   'CARGO_HOME': str(GRADER_CARGO_HOME), 'CARGO_TARGET_DIR': str(scratch / 'target')})
        binary = scratch / 'target/release' / RUNNER['argv0']
        if trap_hits():
            return absent('node_called', trap_hits=trap_hits()[:20])
        if rc != 0 or not binary.is_file():
            return absent('build_failed', build_exit=rc)
        # The cases run as the grader user through this file's --run mode, which reads the case list.
        listing = scratch / 'cases.json'
        listing.write_text(json.dumps(cases))
        results_path = scratch / 'results.json'
        subprocess.run(['chown', f'{RUN_USER}:{RUN_USER}', str(listing)], check=True)
        rc, out = run_as_grader(['python3', '-I', str(HERE / 'test_outputs.py'), '--run', str(binary), str(listing),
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


def run_cases(binary, listing, out):
    """Grader-user side of --measure: run every case through the delivered binary."""
    cases = json.loads(Path(listing).read_text())
    # Cases not run when the time is nearly up fail, instead of the whole run ending without a verdict.
    deadline = time.monotonic() + CONFIG['timeout_seconds'] - 120
    Path(out).write_text(json.dumps(run_all(binary, cases, RUNNER['jobs'], RUNNER['memory_limit_bytes'],
                                            VERIFIER_TEST_TIMEOUT, deadline)))


def compare_binary(binary):
    """Development aid: run a binary over the corpus against the recordings and list the differences."""
    expected = load_recordings()
    cases = corpus()
    got = run_all(binary, cases, RUNNER['record_jobs'], RUNNER['memory_limit_bytes'], RUNNER['case_timeout_seconds'])
    failed = compare(expected, got, cases)
    for group, ids in failed.items():
        for cid in ids:
            print(json.dumps({'group': group, 'id': cid, 'expected': expected[cid], 'got': got[cid]}))
    print(json.dumps({'groups_failed': sorted(k for k, v in failed.items() if v),
                      'cases_failed': sum(map(len, failed.values())), 'cases': len(cases)}))


_lock = threading.Lock()
_verdict = None
_failure = None
VERDICT = Path(os.environ.get('JD_VERDICT', '/tmp/jd-verdict/verdict.json'))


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
        compare_binary(sys.argv[2])
    else:
        sys.exit('usage: test_outputs.py --record | --measure | --run BINARY CASES OUT | --compare BINARY')
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
