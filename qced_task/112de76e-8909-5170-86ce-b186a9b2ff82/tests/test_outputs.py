"""Behaviour score for the rewrite of go-jsonnet in Rust.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every case of it passes.

Every group is differential. config.json `runner.cases` holds the corpus: Jsonnet programs, files and
command lines for `jsonnet` and `jsonnetfmt`. While the verifier image is built, `--record` runs each case
twice through the ORIGINAL Go tools (built from go-jsonnet at the base commit) and keeps standard output,
standard error, exit status and the files a case writes; the original binaries never reach the final image.
At grading time the delivered crate is built offline from a copy of /workspace (build scripts, Cargo
configuration, toolchain files and prebuilt executables left out) and every case is replayed through the
delivered binaries as the unprivileged `grader` user in the same fixed directory, with byte-for-byte
comparison against the recordings.

Go is not installed in the verifier image. Go-family command names (`go`, `gofmt` and the original tools'
names `jsonnet`, `jsonnetfmt`, `jsonnet-lint`, `jsonnet-deps`) are traps installed by tests/Dockerfile, first
on the PATH of the build and of every case and at /usr/local/go/bin; each call is recorded in
/var/lib/go-trap.

test.sh runs the measurement first (`python3 -I test_outputs.py --measure`) and keeps the verdict in a
root-only file, so the gate can score 0 before RewardKit runs; the criteria then read that verdict. The gate
fails only for an absent migration: no root Cargo.toml or no Rust source, a crate that does not build
target/release/jsonnet and target/release/jsonnetfmt, or a delivery that hands the work to Go (a trap was
called during the build or a case, or a delivered binary carries the Go runtime, as a cgo bridge or an
embedded Go build would). Go files left in the tree are not a gate condition; the judge weighs them. Problems
of the grader itself (missing recordings, toolchain or traps) raise, so the trial is reported as a verifier
error rather than as a score.
"""
import base64
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import threading
import time

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
RUNNER = CONFIG['runner']
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
VERDICT = Path(os.environ.get('JSNT_VERDICT', '/tmp/jsnt-verdict/verdict.json'))
RECORDINGS = Path(RUNNER['recordings'])
PRISTINE = Path(RUNNER['pristine'])
CASE_DIR = Path(RUNNER['case_dir'])
RUN_UID = 1000
BUILD_ROOT = Path('/tmp/jsnt-build')
TRAP_DIR = Path(RUNNER['trap_dir'])
TRAP_BIN = RUNNER['trap_bin']
BINARIES = ('jsonnet', 'jsonnetfmt')
# Byte strings every Go-built program or archive carries (build info, build ID, runtime function table).
GO_RUNTIME_MARKERS = (b'\xff Go buildinf:', b'Go build ID: "', b'runtime.goexit', b'runtime.gopanic')
SKIP_DIRS = {'.git', 'target'}
EXECUTABLE_MAGIC = (b'\x7fELF', b'\xcf\xfa\xed\xfe', b'\xce\xfa\xed\xfe', b'\xca\xfe\xba\xbe', b'MZ')


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing recordings or toolchain)."""


def run_case(bindir, case):
    """Runs one case; returns its observable result."""
    if case.get('cwd'):
        cwd = PRISTINE / case['cwd']
    else:
        shutil.rmtree(CASE_DIR, ignore_errors=True)
        CASE_DIR.mkdir(parents=True)
        for name, text in case['files'].items():
            path = CASE_DIR / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(text.encode('utf-8', 'surrogateescape'))
        for path in [CASE_DIR, *CASE_DIR.rglob('*')]:
            os.chown(path, RUN_UID, RUN_UID)
        cwd = CASE_DIR
    env = {'PATH': TRAP_BIN + ':/usr/bin:/bin', 'HOME': '/tmp', 'LANG': 'C.UTF-8', 'TZ': 'UTC'}
    env.update(case.get('env') or {})
    stdin = case['stdin'].encode('utf-8', 'surrogateescape') if case.get('stdin') is not None else b''
    argv = [str(Path(bindir) / case['tool'])] + case['args']
    try:
        proc = subprocess.run(argv, cwd=cwd, env=env, input=stdin, capture_output=True,
                              timeout=RUNNER['case_timeout_seconds'], user=RUN_UID, group=RUN_UID, extra_groups=[])
        result = {'rc': proc.returncode, 'out': base64.b64encode(proc.stdout).decode(),
                  'err': base64.b64encode(proc.stderr).decode()}
    except subprocess.TimeoutExpired:
        result = {'rc': 'timeout', 'out': '', 'err': ''}
    except OSError as exc:
        result = {'rc': f'not runnable: {exc.strerror}', 'out': '', 'err': ''}
    files = {}
    for name in case.get('outputs') or []:
        path = cwd / name
        files[name] = base64.b64encode(path.read_bytes()).decode() if path.is_file() else None
    result['files'] = files
    return result


def record(refdir, out_path):
    """Runs every case twice through the original tools; unstable cases are recorded as None."""
    recordings = {}
    for case in RUNNER['cases']:
        first = run_case(refdir, case)
        second = run_case(refdir, case)
        recordings[case['id']] = first if first == second else None
    Path(out_path).write_text(json.dumps(recordings))
    unstable = sum(1 for v in recordings.values() if v is None)
    print(json.dumps({'recorded': len(recordings), 'unstable': unstable}))


def walk(tree):
    for dirpath, dirnames, filenames in os.walk(tree):
        dirnames[:] = sorted(d for d in dirnames if d not in SKIP_DIRS)
        for filename in sorted(filenames):
            yield Path(dirpath) / filename


def has_rust_source(workspace):
    return any(path.suffix == '.rs' for path in walk(workspace))


def trap_hits():
    """Calls to a Go-family command recorded by the traps (one file per call)."""
    try:
        return sorted(os.listdir(TRAP_DIR))
    except OSError:
        return []


def clear_traps():
    for name in trap_hits():
        (TRAP_DIR / name).unlink(missing_ok=True)


def go_runtime_in(path):
    """True when the file carries the Go runtime (linked or embedded Go code)."""
    data = path.read_bytes()
    return any(marker in data for marker in GO_RUNTIME_MARKERS)


def is_executable_binary(path):
    try:
        with open(path, 'rb') as f:
            head = f.read(4)
    except OSError:
        return False
    return any(head.startswith(m) for m in EXECUTABLE_MAGIC)


def prepare_sources(workspace, dest):
    """Copies the delivery without build hooks, Cargo configuration, toolchain pins or prebuilt binaries."""
    hooks = shutil.ignore_patterns('.git', 'target', 'build.rs', '.cargo', 'config.toml', 'rust-toolchain', 'rust-toolchain.toml', 'go.work', '.npmrc', 'sitecustomize.py', 'Directory.Build.props', 'Directory.Build.targets')
    shutil.copytree(workspace, dest, symlinks=True, ignore=hooks)
    for path in list(walk(dest)):
        if path.is_symlink() or not path.is_file():
            continue
        if is_executable_binary(path):
            path.unlink()


def build(workspace, logs):
    """Builds the delivered crate offline as the grader user; returns the directory of its binaries."""
    shutil.rmtree(BUILD_ROOT, ignore_errors=True)
    src, home, target = BUILD_ROOT / 'src', BUILD_ROOT / 'home', BUILD_ROOT / 'target'
    prepare_sources(workspace, src)
    cargo_home = BUILD_ROOT / 'cargo'
    shutil.copytree('/opt/cargo', cargo_home, symlinks=True)
    home.mkdir(parents=True)
    target.mkdir()
    subprocess.run(['chown', '-R', f'{RUN_UID}:{RUN_UID}', str(BUILD_ROOT)], check=True)
    env = {'PATH': f'{TRAP_BIN}:/usr/local/cargo/bin:/usr/bin:/bin', 'HOME': str(home),
           'CARGO_HOME': str(cargo_home), 'RUSTUP_HOME': '/usr/local/rustup', 'CARGO_TARGET_DIR': str(target),
           'CARGO_NET_OFFLINE': 'true', 'LANG': 'C.UTF-8'}
    if not Path('/usr/local/cargo/bin/cargo').is_file():
        raise Unavailable('cargo is missing from the verifier image')
    try:
        proc = subprocess.run(['cargo', 'build', '--release', '--offline'], cwd=src, env=env, capture_output=True,
                              text=True, timeout=RUNNER['build_timeout_seconds'], user=RUN_UID, group=RUN_UID,
                              extra_groups=[])
        out, ok = proc.stdout + proc.stderr, proc.returncode == 0
    except subprocess.TimeoutExpired:
        out, ok = 'cargo build timed out', False
    (logs / 'build.log').write_text(out[-200000:])
    bindir = target / 'release'
    return bindir, ok and all((bindir / name).is_file() for name in BINARIES)


def describe(case, want, got):
    """A short, readable account of the first difference."""
    if got is None:
        return {'case': case['id'], 'problem': 'not run'}
    detail = {'case': case['id'], 'args': case['args'][:12]}
    for key in ('rc', 'out', 'err', 'files'):
        if want[key] != got[key]:
            if key in ('out', 'err'):
                detail[key] = {'want': base64.b64decode(want[key]).decode('utf-8', 'replace')[:2000],
                               'got': base64.b64decode(got[key]).decode('utf-8', 'replace')[:2000]}
            else:
                detail[key] = {'want': want[key], 'got': got[key]}
            break
    return detail


def measure_all(logs):
    workspace = Path(CONFIG['workspace'])
    if not RECORDINGS.is_file():
        raise Unavailable(f'recordings missing at {RECORDINGS}')
    if not Path(TRAP_BIN, 'go').is_file() or not TRAP_DIR.is_dir():
        raise Unavailable(f'Go traps missing at {TRAP_BIN} or {TRAP_DIR}')
    recordings = json.loads(RECORDINGS.read_text())
    groups = {key: False for key in CONFIG['groups']}
    gate = {'cargo_manifest': (workspace / 'Cargo.toml').is_file(), 'rust_source': False, 'built': False,
            'go_runtime': [], 'go_trap': [], 'migration': False}
    gate['rust_source'] = gate['cargo_manifest'] and has_rust_source(workspace)
    if not gate['rust_source']:
        return {'gate': gate, 'groups': groups, 'failures': {}}
    clear_traps()
    bindir, built = build(workspace, logs)
    gate['built'] = built
    gate['go_trap'] = trap_hits()[:50]
    if built:
        gate['go_runtime'] = [name for name in BINARIES if go_runtime_in(bindir / name)]
    if not built or gate['go_trap'] or gate['go_runtime']:
        return {'gate': gate, 'groups': groups, 'failures': {}}
    failures = {}
    deadline = time.monotonic() + RUNNER['run_budget_seconds']
    by_group = {}
    for case in RUNNER['cases']:
        by_group.setdefault(case['group'], []).append(case)
    for key in CONFIG['groups']:
        passed = True
        checked = 0
        for case in by_group.get(key, []):
            want = recordings.get(case['id'])
            if want is None:
                continue
            if time.monotonic() > deadline:
                failures[key] = {'problem': 'run budget exhausted'}
                passed = False
                break
            got = run_case(bindir, case)
            checked += 1
            if got != want:
                failures[key] = describe(case, want, got)
                passed = False
                break
        groups[key] = passed and checked > 0
        if passed and checked == 0:
            failures[key] = {'problem': 'no recorded cases'}
    shutil.rmtree(CASE_DIR, ignore_errors=True)
    gate['go_trap'] = trap_hits()[:50]
    gate['migration'] = not gate['go_trap']
    return {'gate': gate, 'groups': groups, 'failures': failures}


_lock = threading.Lock()
_verdict = None


def measure():
    """Measure once; write native-summary.json and suite_states.json (per group)."""
    LOGS.mkdir(parents=True, exist_ok=True)
    result = measure_all(LOGS)
    gate = result['gate']
    gate['passed'] = gate['migration']
    passed = result['groups']
    summary = {'classification': 'native_behavior' if gate['passed'] else 'migration_absent',
               'gate': gate, 'groups_passed': sum(passed.values()), 'groups_total': len(passed),
               'groups': passed, 'first_failures': result['failures']}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2, ensure_ascii=False) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return {'gate': {'migration': gate['migration'], 'passed': gate['passed']}, 'groups': passed}


def _group_outcomes():
    global _verdict
    with _lock:
        if _verdict is None:
            _verdict = json.loads(VERDICT.read_text()) if VERDICT.is_file() else measure()
        return _verdict


if __name__ == '__main__':
    if sys.argv[1:2] == ['--record'] and len(sys.argv) == 4:
        record(sys.argv[2], sys.argv[3])
        sys.exit(0)
    if sys.argv[1:] != ['--measure']:
        sys.exit('usage: test_outputs.py --measure | --record REF_BIN_DIR OUT.json')
    verdict = measure()
    VERDICT.parent.mkdir(parents=True, exist_ok=True)
    VERDICT.write_text(json.dumps(verdict) + '\n')
    print(json.dumps({'gate': verdict['gate'], 'groups_passed': sum(verdict['groups'].values()),
                      'groups_total': len(verdict['groups'])}), flush=True)
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        verdict = _group_outcomes()
        return verdict['gate']['passed'] and verdict['groups'][group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
