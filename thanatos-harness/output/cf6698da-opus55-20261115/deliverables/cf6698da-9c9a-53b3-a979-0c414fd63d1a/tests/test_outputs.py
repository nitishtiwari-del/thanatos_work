"""Behaviour score for a cross-stack LANGUAGE migration into Go: the verifier-owned `go test` suite.

RewardKit imports this file and registers one equally weighted criterion per group in config.json.
All behaviour groups share one measurement: the submission is copied to a scratch tree, the hidden
test files from config.json are written over the submission's own copies (so a candidate cannot
weaken the tests it is graded on), the ported component is built offline, and `go test -json` is run
as the unprivileged `grader` account with GOPROXY=off. A behaviour group passes only when every
`go test` name it lists reports pass. The `migration_contract` group is scored separately, from a
static read of the submission (the ported component is really Go, declares the pinned toolchain, and
does not shell out to the source-stack interpreter).

Two properties make a shim impossible to pass with:

* the graded packages are built and run with the source-stack interpreter removed from PATH, so a Go
  wrapper that execs the original program cannot work (config `sanitize_path` / `denied_binaries`);
* the build runs before the suite, and a build failure scores 0 for every behaviour group, so test
  credit cannot be earned without a component that compiles offline.

An absent migration (config.json `absent_when`) scores 0 for every group. Verifier problems (go not
runnable, module cache missing when one is required, no parsable test output) raise, so the trial is
reported as a verifier error rather than as a score.
"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
RUNNER = CONFIG.get('runner_user', 'grader')
GOROOT = CONFIG.get('goroot', '/usr/local/go')
MODCACHE = Path(CONFIG.get('prebuilt_modcache_dir', '/opt/verifier-go/modcache'))
GOCACHE = CONFIG.get('prebuilt_gocache_dir', '/opt/verifier-go/gocache')
GRADER_HOME = CONFIG.get('runner_home', '/opt/verifier-go/home')
CONTRACT_GROUP = CONFIG.get('contract_group', 'migration_contract')
REQUIRE_MODCACHE = bool(CONFIG.get('require_modcache', False))
# Agent-planted go configuration (go.work, go.env, .netrc) and VCS metadata are ignored when copying
# the submission; test files still run, but only as the unprivileged runner.
IGNORED = ('.git', '.github', '__pycache__', '.pytest_cache', '._*')
# Binaries the graded build and suite must not be able to reach: the interpreter of the stack being
# migrated away from, so a Go component that shells out to it cannot pass (HARDENING: no shim-outs).
DENIED = tuple(CONFIG.get('denied_binaries', []))
PATH_DIRS = ('/usr/local/sbin', '/usr/local/bin', '/usr/sbin', '/usr/bin', '/sbin', '/bin')

_lock = threading.Lock()
_outcomes: dict | None = None
# Cache measurement failures too, so a go-test crash does not re-run the full suite once per criterion.
_measure_exc: BaseException | None = None


def _give_to_runner(*paths):
    subprocess.run(['chown', '-R', f'{RUNNER}:{RUNNER}', *map(str, paths)], check=True)


def _kill_runner_processes():
    subprocess.run(['pkill', '-KILL', '-u', RUNNER], capture_output=True)


def _as_runner(argv):
    return ['setpriv', f'--reuid={RUNNER}', f'--regid={RUNNER}', '--init-groups', '--', *argv]


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason, **extra):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0, **extra})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'present_glob' in rule:
            if any(p.exists() for p in workspace.glob(rule['present_glob'])):
                return rule['reason']
            continue
        if 'glob' in rule:
            if not any(workspace.glob(rule['glob'])):
                return rule['reason']
            continue
        target = workspace / rule['path']
        if not target.is_file():
            if rule.get('missing_is_absent', False):
                return rule['reason']
            continue
        if re.search(rule['regex'], target.read_text(errors='replace'), re.MULTILINE):
            return rule['reason']
    return None


def _sanitized_bin(scratch: Path) -> Path:
    """A PATH directory that mirrors the image's tools but omits the source-stack interpreter."""
    bindir = scratch / 'bin'
    bindir.mkdir(parents=True, exist_ok=True)
    denied = re.compile('|'.join(DENIED)) if DENIED else None
    for d in PATH_DIRS:
        src = Path(d)
        if not src.is_dir():
            continue
        for entry in sorted(src.iterdir()):
            if denied is not None and denied.fullmatch(entry.name):
                continue
            link = bindir / entry.name
            if not link.exists():
                try:
                    link.symlink_to(entry)
                except OSError:
                    pass
    return bindir


def _runner_env(scratch: Path, bindir: Path) -> dict:
    env = {
        'PATH': f'{GOROOT}/bin:{bindir}',
        'HOME': GRADER_HOME,
        'USER': RUNNER,
        'LANG': 'C.UTF-8',
        'LC_ALL': 'C.UTF-8',
        'GOROOT': GOROOT,
        'GOMODCACHE': str(MODCACHE),
        'GOCACHE': GOCACHE,
        'GOPROXY': 'off',
        'GOSUMDB': 'off',
        'GOFLAGS': '-mod=mod',
        'GOTOOLCHAIN': 'local',
        'CGO_ENABLED': '0',
        'GOENV': 'off',
        'TMPDIR': str(scratch / 'tmp'),
    }
    env.update(CONFIG.get('test_env', {}))
    return env


def _run(argv, cwd, env, name, timeout):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env,
                                stdin=subprocess.DEVNULL)
        output, code, timed_out = result.stdout, result.returncode, False
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or ''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        code, timed_out = None, True
    finally:
        _kill_runner_processes()
    (LOGS / name).write_text(output)
    return code, output, timed_out, time.monotonic() - started


def _parse_go_json(output: str) -> dict:
    """Return {(import_path, TestName): 'pass'|'fail'|'skip'} from `go test -json` events."""
    outcomes: dict[tuple[str, str], str] = {}
    for line in output.splitlines():
        line = line.strip()
        if not line.startswith('{'):
            continue
        try:
            ev = json.loads(line)
        except json.JSONDecodeError:
            continue
        action = ev.get('Action')
        test = ev.get('Test')
        pkg = ev.get('Package', '')
        if not test or action not in ('pass', 'fail', 'skip'):
            continue
        key = (pkg, test)
        # fail dominates; a later pass does not clear an earlier fail.
        if outcomes.get(key) == 'fail':
            continue
        outcomes[key] = action
    return outcomes


def _contract_outcome(build: Path) -> tuple[bool, dict]:
    """Static migration contract. Every check is stated verbatim in instruction.md; none inspects a
    gold-internal name, a symbol or a line number."""
    checks = {}
    for rule in CONFIG.get('contract_checks', []):
        kind = rule['kind']
        if kind == 'file_regex_present':
            paths = [p for p in build.glob(rule['glob']) if p.is_file()]
            ok = any(re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        elif kind == 'file_regex_absent':
            paths = [p for p in build.glob(rule['glob']) if p.is_file()]
            ok = all(not re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        elif kind == 'any_file_regex_absent':
            paths = [p for p in build.rglob(rule['glob']) if p.is_file()]
            ok = all(not re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        elif kind == 'any_file_regex_present':
            paths = [p for p in build.rglob(rule['glob']) if p.is_file()]
            ok = any(re.search(rule['regex'], p.read_text(errors='replace'), re.MULTILINE) for p in paths)
        elif kind == 'glob_present':
            ok = any(p.exists() for p in build.glob(rule['glob']))
        elif kind == 'glob_absent':
            ok = not any(p.exists() for p in build.glob(rule['glob']))
        else:
            raise RuntimeError(f'unknown contract check kind {kind!r}')
        checks[rule['id']] = ok
    return all(checks.values()), checks


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not MODCACHE.is_dir():
        raise RuntimeError(f'Measurement unavailable: Go module cache dir {MODCACHE} is absent')
    download = MODCACHE / 'cache' / 'download'
    if REQUIRE_MODCACHE and (not download.is_dir() or not any(download.iterdir())):
        raise RuntimeError(f'Measurement unavailable: prebuilt Go module cache under {MODCACHE} is empty')
    if not shutil.which('go', path=f'{GOROOT}/bin'):
        raise RuntimeError(f'Measurement unavailable: no go toolchain under {GOROOT}/bin')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        os.chmod(scratch, 0o755)
        build = scratch / 'build'
        shutil.copytree(workspace, build, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        (scratch / 'tmp').mkdir()

        # The migration contract is a static read of the *submission*, before any hidden test file is
        # written over it, so it describes what the candidate delivered.
        contract_ok, contract_checks = _contract_outcome(build)

        for rel in CONFIG.get('remove_files', []):
            (build / rel).unlink(missing_ok=True)
        # The graded packages must contain only verifier-owned test files: the submission's own
        # tests are removed before the hidden suite is written, so a candidate's broken or weakened
        # test file can neither be graded nor stop the graded packages from compiling.
        for pattern in CONFIG.get('remove_globs', []):
            for planted in build.glob(pattern):
                if planted.is_file() and planted.relative_to(build).as_posix() not in CONFIG['source_files']:
                    planted.unlink()
        for relative, source in CONFIG['source_files'].items():
            target = build / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        bindir = _sanitized_bin(scratch)
        _give_to_runner(build, scratch / 'tmp')
        env = _runner_env(scratch, bindir)
        module_dir = build / CONFIG.get('module_dir', '.')

        # Build first: without a component that compiles offline there is no test credit at all.
        build_ok, build_seconds = True, 0.0
        build_packages = CONFIG.get('build_packages', [])
        if build_packages:
            if not module_dir.is_dir():
                return _all_failed('build_failed',
                                   f"the ported component directory {CONFIG.get('module_dir', '.')} is missing",
                                   contract=contract_checks)
            rc, _, timed_out, build_seconds = _run(_as_runner(['go', 'build', *build_packages]),
                                                   module_dir, env, 'go-build.log',
                                                   CONFIG.get('build_timeout_seconds', 900))
            build_ok = (rc == 0) and not timed_out
        if not build_ok:
            return _all_failed('build_failed',
                               'the ported Go component does not build offline; see go-build.log',
                               contract=contract_checks, build_seconds=build_seconds)

        # test id = '<repo-relative file>::<TestName>'; the file's directory maps to a Go import path
        # via config.file_packages so `go test -json` events can be matched back to each id.
        file_packages = CONFIG['file_packages']
        all_ids = [t for g in CONFIG['groups'].values() for t in g['tests']
                   if not t.endswith('::__contract__')]
        run_names = sorted({tid.split('::', 1)[1] for tid in all_ids})
        packages = sorted({file_packages[tid.split('::', 1)[0]] for tid in all_ids})
        run_arg = '^(' + '|'.join(re.escape(n) for n in run_names) + ')$'
        # Per-binary go test timeout below the suite limit: a hanging test panics with its name and the
        # other package's results are still parsed, instead of a suite_timeout zeroing every group.
        argv = ['go', 'test', '-json', '-count=1', '-vet=off',
                '-timeout', CONFIG.get('go_test_timeout', '600s'), '-run', run_arg, *packages]
        rc, output, timed_out, test_seconds = _run(_as_runner(argv), module_dir, env, 'go-test.log',
                                                   CONFIG.get('timeout_seconds', 1800))

    if timed_out:
        return _all_failed('suite_timeout', 'go test exceeded its time limit; see go-test.log',
                           contract=contract_checks)
    outcomes = _parse_go_json(output)
    if not outcomes:
        raise RuntimeError(f'Measurement unavailable: go test produced no parsable results '
                           f'(exit {rc}); see go-test.log')

    def _verdict(tid: str) -> str | None:
        file, name = tid.split('::', 1)
        return outcomes.get((file_packages[file], name))

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        if key == CONTRACT_GROUP:
            groups[key] = bool(contract_ok)
            failed_by_group[key] = [cid for cid, ok in contract_checks.items() if not ok]
            continue
        failed = [t for t in group['tests'] if _verdict(t) != 'pass']
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'go_test',
                    'tests_executed': len(outcomes),
                    'tests_passed': sum(1 for s in outcomes.values() if s == 'pass'),
                    'missing_tests': sorted(tid for tid in all_ids if _verdict(tid) is None),
                    'contract_checks': contract_checks,
                    'go_exit_code': rc, 'build_seconds': build_seconds, 'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_groups': {k: v for k, v in failed_by_group.items() if v}})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _measure_exc
    with _lock:
        if _measure_exc is not None:
            raise _measure_exc
        try:
            if _outcomes is None:
                _outcomes = _measure(Path(workspace))
        except BaseException as exc:
            _measure_exc = exc
            raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
