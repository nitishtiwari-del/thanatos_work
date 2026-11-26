"""Grade a Go reimplementation of a Python package against a floor recorded from Python.

The floor was produced by running the original Python implementation over the same
corpus and the same dimension matrix before this task existed, so matching it is
evidence of behavioural equivalence with the original rather than agreement with one
particular rewrite.

Behaviour is measured in a scratch copy of the delivery with a hidden probe package
dropped in beside it. The probe imports the delivered packages directly, so it links
only if the entry points and types it uses still have the shape the contract names --
a renamed function or a dropped field cannot compile.

When config.json sets `trap_commands`, each driver runs as `run_as_uid` in a chroot holding
only the corpus, the driver and static traps for those names (the original's runtime), so
neither the repository nor the installed original is in reach, and a trap that fires is an
absent migration.
"""

from __future__ import annotations

import base64
import json
import os
from pathlib import Path
import re
import shutil
import signal
import stat
import subprocess
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
IGNORED = ('.git', '__pycache__', '.venv', 'venv', 'node_modules', '._*')
# Removed because the Go toolchain reads them implicitly from the delivery and they can
# redirect module resolution away from the warmed cache or re-enable the network.
REMOVED_BUILD_HOOKS = ('go.work', 'go.work.sum', '.netrc')

_lock = threading.Lock()
_outcomes: dict | Exception | None = None


def _become_subreaper() -> None:
    """Adopt orphans of the commands this module starts, so they can be reaped.

    The harness's PID 1 may never reap orphans; as a child subreaper this process
    collects whatever a killed command leaves behind instead of leaving zombies.
    """
    try:
        import ctypes
        libc = ctypes.CDLL(None, use_errno=True)
        libc.prctl(36, 1, 0, 0, 0)  # PR_SET_CHILD_SUBREAPER
    except (OSError, AttributeError):
        pass


def _reap() -> None:
    """Collect every exited child this process was handed (WNOHANG, never blocks)."""
    while True:
        try:
            pid, _ = os.waitpid(-1, os.WNOHANG)
        except ChildProcessError:
            return
        if pid == 0:
            return


_become_subreaper()
# The verifier's own timeout ends the trial with no reward at all, so with
# grade_budget_seconds set every command is cut short at this monotonic deadline.
_deadline: float | None = None


def _budget_spent() -> bool:
    return _deadline is not None and time.monotonic() >= _deadline


def _command(argv, cwd, name, timeout, env=None, preexec=None):
    """Run argv in its own process group, so a timeout also stops anything it started.

    A command that runs out of time returns rc None: the delivery failed it.
    """
    if _deadline is not None:
        left = _deadline - time.monotonic()
        if left <= 0:
            output = (f'[verifier] {name} not run: the grading budget of '
                      f'{CONFIG["grade_budget_seconds"]}s is spent\n')
            (LOGS / name).write_text(output)
            return None, output, 0.0
        timeout = min(timeout, int(left) + 1)
    started = time.monotonic()
    proc = subprocess.Popen(argv, cwd=cwd, text=True, errors='replace', stdout=subprocess.PIPE,
                            stderr=subprocess.STDOUT, env=env, start_new_session=True,
                            preexec_fn=preexec)
    try:
        output, _ = proc.communicate(timeout=timeout)
        rc = proc.returncode
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        output, _ = proc.communicate()
        rc = None
        output = (output or '') + f'\n[verifier] {name} exceeded {timeout}s and was killed\n'
    # Whatever the command left running in its group is stopped, and every orphan
    # handed to this process is reaped, so nothing outlives the command.
    try:
        os.killpg(proc.pid, signal.SIGKILL)
    except (ProcessLookupError, PermissionError):
        pass
    _reap()
    (LOGS / name).write_text(output or '')
    return rc, output or '', time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'rows_compared': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob' in rule:
            if not any(workspace.glob(rule['glob'])):
                return rule['reason']
            continue
        if 'present_glob' in rule:
            if any(workspace.glob(rule['present_glob'])):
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


def _env(home: Path, scratch: Path) -> dict:
    # CGO_ENABLED and CC come from the image: a target whose dependencies are cgo
    # bindings (tree-sitter, sqlite) loses every type declared in a cgo file if the
    # flag is dropped here, which surfaces as `undefined: <Type>` from inside the
    # dependency rather than as a missing compiler.
    keep = {k: v for k, v in os.environ.items()
            if k in ('PATH', 'LANG', 'LC_ALL', 'TZ', 'CGO_ENABLED', 'CC', 'CXX')}
    keep.setdefault('PATH', '/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin')
    # GOPROXY=off and GOFLAGS=-mod=mod together force every requirement to resolve from
    # the warmed module cache: an agent that added a dependency the cache does not hold
    # fails here rather than silently reaching the network.
    keep.update({
        'HOME': str(home),
        'GOROOT': os.environ.get('GOROOT', '/usr/local/go'),
        'GOPATH': str(scratch / 'gopath'),
        'GOMODCACHE': CONFIG.get('gomodcache', '/opt/gomodcache'),
        'GOCACHE': str(scratch / 'gobuild'),
        'GOFLAGS': '-mod=mod',
        'CGO_ENABLED': str(CONFIG.get('cgo_enabled', 0)),
        'GOPROXY': 'off',
        'GOTOOLCHAIN': 'local',
    })
    keep.update(CONFIG.get('test_env', {}))
    return keep


def _hidden(scratch: Path) -> Path:
    root = scratch / 'hidden'
    for relative, source in CONFIG['source_files'].items():
        target = root / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(source)
    for relative, encoded in CONFIG.get('binary_files', {}).items():
        target = root / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(base64.b64decode(encoded))
    return root


def _sources(root: Path):
    for path in sorted(root.rglob('*.go')):
        if not any(part in IGNORED for part in path.parts):
            yield path


def _check_api_shape(workspace: Path) -> tuple[bool, str]:
    """Statically confirm the delivery declares the packages and symbols the probe needs."""
    missing = []
    for directory in CONFIG['graded_dirs']:
        if not (workspace / directory).is_dir():
            missing.append(f'{directory}/ is absent')
    manifest = workspace / CONFIG.get('module_manifest', 'go.mod')
    if not manifest.is_file():
        missing.append('go.mod is absent')
    else:
        body = manifest.read_text(errors='replace')
        expected = CONFIG['module_path']
        if not re.search(rf'^module\s+{re.escape(expected)}\s*$', body, re.MULTILINE):
            missing.append(f'go.mod does not declare module {expected}')
    for symbol in CONFIG.get('required_symbols', []):
        pattern = re.compile(symbol['regex'], re.MULTILINE)
        root = workspace / symbol['dir']
        if not root.is_dir() or not any(pattern.search(p.read_text(errors='replace'))
                                        for p in _sources(root)):
            missing.append(symbol['label'])
    if missing:
        return False, '; '.join(missing[:4])
    return True, ('the delivery declares the expected module path, package directories '
                  'and exported API surface')


_IMPORT_LINE = re.compile(r'(?m)^import\s+(?:[\w.]+\s+)?"([^"]+)"')
_IMPORT_BLOCK = re.compile(r'(?ms)^import\s*\((.*?)\)')
_REPLACE_LOCAL = re.compile(r'=>\s*(\.{1,2}/\S*)')


def _linked_sources(workspace: Path):
    """Non-test files of the graded packages and of every package they can link.

    That is each module package the graded packages import, transitively, plus every
    directory a local `replace` in the manifest points at. The corpus driver links nothing
    else: a test file, a command (`package main` cannot be imported) or a helper only the
    tests use cannot answer a graded call.
    """
    prefix = CONFIG['module_path'].rstrip('/')
    manifest = workspace / CONFIG.get('module_manifest', 'go.mod')
    body = manifest.read_text(errors='replace') if manifest.is_file() else ''
    for target in _REPLACE_LOCAL.findall(body):
        root = workspace / target
        if root.is_dir():
            yield from (p for p in _sources(root) if not p.name.endswith('_test.go'))
    queue = [d.strip('/') for d in CONFIG['graded_dirs']]
    seen = set()
    while queue:
        rel = queue.pop()
        if rel in seen:
            continue
        seen.add(rel)
        root = workspace / rel
        if not root.is_dir():
            continue
        for path in sorted(root.glob('*.go')):
            if path.name.endswith('_test.go'):
                continue
            yield path
            text = path.read_text(errors='replace')
            imports = set(_IMPORT_LINE.findall(text))
            for block in _IMPORT_BLOCK.findall(text):
                imports.update(re.findall(r'"([^"]+)"', block))
            for imp in imports:
                if imp == prefix:
                    queue.append('')
                elif imp.startswith(prefix + '/'):
                    queue.append(imp[len(prefix) + 1:])


def _check_native_go(workspace: Path) -> tuple[bool, str]:
    """Reject delegating the ported behaviour back to the original implementation.

    With `native_scan_imports` the search covers what the corpus driver can link (see
    `_linked_sources`) instead of every file under `graded_dirs`.
    """
    patterns = [(entry['label'], re.compile(entry['regex']))
                for entry in CONFIG.get('banned_source_patterns', [])]
    if CONFIG.get('native_scan_imports'):
        paths = _linked_sources(workspace)
    else:
        paths = (path for directory in CONFIG['graded_dirs']
                 if (workspace / directory).is_dir()
                 for path in _sources(workspace / directory))
    for path in paths:
        body = path.read_text(errors='replace')
        for label, pattern in patterns:
            found = pattern.search(body)
            if found:
                where = path.relative_to(workspace) if path.is_relative_to(workspace) else path
                return False, f'{where} uses {label} ({found.group(0)!r})'
    return True, ('the graded packages compute their results in Go without shelling '
                  'out or embedding an interpreter')


def _parse_rows(text: str) -> dict:
    rows = {}
    for line in text.splitlines():
        row_id, _, rest = line.partition('\t')
        if row_id:
            rows[row_id] = rest
    return rows


def _assemble(workspace: Path, hidden: Path, main: Path) -> None:
    shutil.copytree(workspace, main, symlinks=False,
                    ignore=shutil.ignore_patterns(*IGNORED))
    for hook in REMOVED_BUILD_HOOKS:
        for planted in main.rglob(hook):
            planted.unlink(missing_ok=True)
    probe = main / CONFIG['probe_dir']
    if probe.exists():
        shutil.rmtree(probe)
    shutil.copytree(hidden / CONFIG['probe_dir'], probe)


TRAP_SOURCE = '''package main

import (
\t"fmt"
\t"os"
)

func main() {
\tf, err := os.OpenFile("/out/trap-fired", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
\tif err == nil {
\t\tfmt.Fprintln(f, os.Args)
\t\tf.Close()
\t}
\tos.Exit(127)
}
'''


def _isolated_root(scratch: Path, hidden: Path, env: dict) -> Path | None:
    """The chroot the drivers run in when config.json sets `trap_commands`, else None.

    It holds only the corpus, the drivers (copied in as they are built), a writable `/out`
    and `/tmp`, and static traps for the names in `trap_commands` (the original's runtime)
    in every directory of its PATH. The delivered packages therefore run with neither the
    repository nor the installed original in reach, and a delivery that starts the original
    fires a trap, which is an absent migration. The drivers are static (CGO_ENABLED=0), so
    they need no loader or libraries, and they run as `run_as_uid`, which cannot leave the
    chroot.
    """
    names = CONFIG.get('trap_commands', [])
    if not names:
        return None
    if os.geteuid() != 0:
        raise RuntimeError('Measurement unavailable: the isolated replay needs root for chroot')
    uid = CONFIG.get('run_as_uid', 1000)
    root = scratch / 'isolated'
    for relative in ('bin', 'usr/bin', 'usr/local/bin', 'home', 'out', 'tmp'):
        (root / relative).mkdir(parents=True)
    for relative in ('home', 'out'):
        os.chown(root / relative, uid, uid)
    os.chmod(root / 'tmp', 0o1777)
    # /dev/null, which a delivery's process-spawning code opens for the child's standard
    # streams before it executes anything: without it the attempt fails before it can
    # reach a trap. A character device where mknod is allowed, else an empty file.
    (root / 'dev').mkdir()
    null = root / 'dev' / 'null'
    try:
        os.mknod(null, 0o666 | stat.S_IFCHR, os.makedev(1, 3))
    except OSError:
        null.touch()
    os.chmod(null, 0o666)
    source = scratch / 'trap' / 'main.go'
    source.parent.mkdir()
    source.write_text(TRAP_SOURCE)
    trap = root / 'bin' / names[0]
    code, _, _ = _command(['go', 'build', '-o', str(trap), str(source)], scratch,
                          'trap-build.log', CONFIG.get('build_timeout_seconds', 1800), env=env)
    if code != 0 or not trap.is_file():
        raise RuntimeError('Measurement unavailable: the runtime trap did not build; '
                           'see trap-build.log')
    for directory in ('bin', 'usr/bin', 'usr/local/bin'):
        for name in names:
            path = root / directory / name
            if path != trap:
                path.symlink_to('/bin/' + names[0])
    shutil.copy2(hidden / CONFIG['corpus_manifest'], root / CONFIG['corpus_manifest'])
    # The hidden files carry the verifier's umask; the driver reads the corpus as `run_as_uid`.
    os.chmod(root / CONFIG['corpus_manifest'], 0o444)
    return root


def _enter(root: Path, uid: int):
    def enter():
        os.chroot(root)
        os.chdir('/')
        os.setgroups([])
        os.setgid(uid)
        os.setuid(uid)
    return enter


def _replay(binary: Path, rows: Path, extra: list, name: str, main: Path, hidden: Path,
            isolated: Path | None, env: dict, run_env: dict | None = None):
    """Run one driver over the corpus: (exit code or None, seconds, path of its rows)."""
    timeout = CONFIG.get('probe_timeout_seconds', 900)
    if isolated is None:
        code, _, took = _command([str(binary), str(hidden / CONFIG['corpus_manifest']),
                                  str(rows), *extra], main, name, timeout,
                                 env={**env, **(run_env or {})})
        return code, took, rows
    # A driver runs once per probe_runs entry: the previous copy is unlinked, not
    # overwritten, because the kernel can still count the last run's exec of that inode
    # (ETXTBSY) for a moment after the process has exited.
    placed = isolated / 'bin' / binary.name
    placed.unlink(missing_ok=True)
    shutil.copy2(binary, placed)
    os.chmod(placed, 0o755)
    jail_env = {'PATH': '/bin:/usr/bin:/usr/local/bin', 'HOME': '/home', 'TMPDIR': '/tmp',
                'LANG': 'C.UTF-8', **CONFIG.get('test_env', {}), **(run_env or {})}
    code, _, took = _command(['/bin/' + binary.name, '/' + CONFIG['corpus_manifest'],
                              '/out/' + rows.name, *extra], isolated, name, timeout,
                             env=jail_env, preexec=_enter(isolated, CONFIG.get('run_as_uid', 1000)))
    return code, took, isolated / 'out' / rows.name


def _trap_fired(isolated: Path | None) -> str:
    marker = isolated / 'out' / 'trap-fired' if isolated else None
    if marker is None or not marker.exists():
        return ''
    calls = marker.read_text(errors='replace').splitlines()
    return f'the delivery started the original runtime: {(calls or ["?"])[0][:160]}'


def _measure(workspace: Path) -> dict:
    global _deadline
    if CONFIG.get('grade_budget_seconds'):
        _deadline = time.monotonic() + CONFIG['grade_budget_seconds']
    LOGS.mkdir(parents=True, exist_ok=True)
    absent = absent_reason(workspace)
    if absent:
        return _all_failed('migration_absent', absent)

    engine = {key: False for key in CONFIG['engine_groups']}
    notes: dict[str, str] = {}
    build_seconds = test_seconds = probe_seconds = 0.0

    with tempfile.TemporaryDirectory(prefix='migration-verifier-',
                                     ignore_cleanup_errors=True) as scratch_name:
        scratch = Path(scratch_name)
        # The scratch parent is chowned as well: it is created mode 0700 by root, and a
        # grading run that drops privileges cannot otherwise traverse into it, which the
        # Go toolchain reports as a missing go.mod rather than a permission error.
        for directory in (scratch.parent, scratch):
            try:
                os.chmod(directory, 0o777)
            except OSError:
                pass
        home = scratch / 'home'
        home.mkdir(parents=True, exist_ok=True)
        env = _env(home, scratch)
        hidden = _hidden(scratch)

        engine['engine_api_shape'], notes['engine_api_shape'] = _check_api_shape(workspace)
        engine['engine_is_native_go'], notes['engine_is_native_go'] = \
            _check_native_go(workspace)
        if CONFIG.get('delegation_is_absent') and not engine['engine_is_native_go']:
            # Handing the work to the original implementation is no migration at all.
            return _all_failed('migration_absent', notes['engine_is_native_go'])

        main = scratch / 'main'
        _assemble(workspace, hidden, main)

        code, output, build_seconds = _command(
            CONFIG['build_cmd'], main, 'go-build.log',
            CONFIG.get('build_timeout_seconds', 1800), env=env)
        engine['engine_builds_offline'] = code == 0
        if not engine['engine_builds_offline']:
            notes['engine_builds_offline'] = f'offline build failed: {_tail(output, code)}'
            if not CONFIG.get('probe_groups'):
                return _finish(engine, notes, {}, 0, set(), build_seconds, 0.0, 0.0)
        else:
            notes['engine_builds_offline'] = \
                'the delivered module builds offline from the warmed module cache'

        if engine['engine_builds_offline']:
            code, output, test_seconds = _command(
                CONFIG['test_cmd'], main, 'go-test.log',
                CONFIG.get('test_timeout_seconds', 1800), env=env)
            engine['repository_tests_pass'] = code == 0
            if not engine['repository_tests_pass']:
                notes['repository_tests_pass'] = \
                    f'the delivered tests failed: {_tail(output, code)}'
            else:
                notes['repository_tests_pass'] = 'the delivered package tests pass offline'
        else:
            notes['repository_tests_pass'] = 'not run: the module does not build'

        floor = _parse_rows((hidden / CONFIG['floor_file']).read_text(errors='replace'))
        if not floor:
            raise RuntimeError('Measurement unavailable: the floor is empty')
        isolated = _isolated_root(scratch, hidden, env)
        if CONFIG.get('probe_groups'):
            observed, probe_seconds = _probe_groups(main, hidden, scratch, env, notes, isolated)
            trapped = _trap_fired(isolated)
            if trapped:
                return _all_failed('migration_absent', trapped)
            return _compare(engine, notes, floor, observed,
                            build_seconds, test_seconds, probe_seconds)

        binary = scratch / 'probe'
        code, output, _ = _command(
            CONFIG['probe_build_cmd'] + [str(binary), './' + CONFIG['probe_dir']],
            main, 'probe-build.log', CONFIG.get('build_timeout_seconds', 1800), env=env)
        if code != 0 or not binary.is_file():
            notes['engine_api_shape'] = ('the corpus driver does not link against the '
                                         f'delivered packages: {_tail(output, code)}')
            engine['engine_api_shape'] = False
            return _finish(engine, notes, {}, 0, set(), build_seconds, test_seconds, 0.0)

        code, probe_seconds, observed_path = _replay(binary, scratch / 'rows.txt', [], 'probe.log',
                                                     main, hidden, isolated, env)
        trapped = _trap_fired(isolated)
        if trapped:
            return _all_failed('migration_absent', trapped)
        if code != 0 or not observed_path.is_file():
            # The delivered code crashed or hung the driver: its failure, not the verifier's.
            notes['probe'] = ('the corpus driver ran out of time' if code is None
                              else f'the corpus driver exited {code}')
            return _finish(engine, notes, {}, 0, set(), build_seconds, test_seconds,
                           probe_seconds)

        observed = _parse_rows(observed_path.read_text(errors='replace'))
        return _compare(engine, notes, floor, observed,
                        build_seconds, test_seconds, probe_seconds)


def _tail(output: str, code) -> str:
    tail = [line for line in output.splitlines() if line.strip()]
    if tail:
        return tail[-1][:200]
    return 'timed out' if code is None else f'rc={code}'


def _probe_groups(main: Path, hidden: Path, scratch: Path, env: dict, notes: dict,
                  isolated: Path | None = None):
    """Build and run the driver once per group with that group's build tag.

    Each group's driver compiles only the packages its group exercises, and runs in its
    own process, so a package that does not compile, or a driver that crashes or hangs,
    costs only the groups that need it. A group's rows count only when its driver exits 0.
    """
    observed: dict = {}
    seconds = 0.0
    for key, tag in CONFIG['probe_groups'].items():
        if _budget_spent():
            notes[f'probe_{key}'] = ('not run: the grading budget of '
                                     f'{CONFIG["grade_budget_seconds"]}s was spent before this group')
            continue
        binary = scratch / f'probe-{key}'
        code, output, took = _command(
            CONFIG['probe_build_cmd'] + [str(binary), '-tags', tag, './' + CONFIG['probe_dir']],
            main, f'probe-build-{key}.log', CONFIG.get('build_timeout_seconds', 1800), env=env)
        seconds += took
        if code != 0 or not binary.is_file():
            notes[f'probe_{key}'] = ('the driver does not build against the delivered '
                                     f'packages: {_tail(output, code)}')
            continue
        # With probe_runs the driver runs once per entry, with that entry's label as an
        # extra argument and its environment (for example its own TZ) on top.
        for run in CONFIG.get('probe_runs') or [{'label': '', 'env': {}}]:
            label = run.get('label', '')
            suffix = f'-{label}' if label else ''
            code, took, rows_path = _replay(binary, scratch / f'rows-{key}{suffix}.txt',
                                            [key] + ([label] if label else []),
                                            f'probe-{key}{suffix}.log', main, hidden, isolated,
                                            env, run.get('env', {}))
            seconds += took
            if code != 0 or not rows_path.is_file():
                notes[f'probe_{key}{suffix}'] = ('the driver ran out of time' if code is None
                                                 else f'the driver exited {code}')
                continue
            observed.update(_parse_rows(rows_path.read_text(errors='replace')))
    return observed, seconds


def _compare(engine, notes, floor, observed, build_seconds, test_seconds, probe_seconds):
    ungraded = set(CONFIG.get('ungraded_rows', []))
    rows_passed = set()
    rows_total = 0
    for row_id, expected in floor.items():
        if row_id in ungraded:
            continue
        rows_total += 1
        if observed.get(row_id) == expected:
            rows_passed.add(row_id)
    return _finish(engine, notes, CONFIG['case_rows'], rows_total, rows_passed,
                   build_seconds, test_seconds, probe_seconds)


def _finish(engine, notes, case_rows, rows_total, rows_passed,
            build_seconds, test_seconds, probe_seconds) -> dict:
    case_ok = {case: bool(rows) and all(row in rows_passed for row in rows)
               for case, rows in case_rows.items()}

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        if key in engine:
            groups[key] = engine[key]
            failed_by_group[key] = [] if engine[key] else [notes.get(key, 'failed')]
            continue
        failed = [test for test in group['tests'] if not case_ok.get(test, False)]
        groups[key] = not failed
        failed_by_group[key] = failed

    _write_summary({'classification': 'native_behavior',
                    'rows_compared': rows_total, 'rows_passed': len(rows_passed),
                    'cases_passed': sum(case_ok.values()), 'cases_total': len(case_ok),
                    'engine': engine, 'notes': notes,
                    'build_seconds': build_seconds, 'test_seconds': test_seconds,
                    'probe_seconds': probe_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    """One measurement per trial: a verifier error is kept and raised again, never re-measured."""
    global _outcomes
    with _lock:
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except Exception as exc:
                _outcomes = exc
        if isinstance(_outcomes, Exception):
            raise _outcomes
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
