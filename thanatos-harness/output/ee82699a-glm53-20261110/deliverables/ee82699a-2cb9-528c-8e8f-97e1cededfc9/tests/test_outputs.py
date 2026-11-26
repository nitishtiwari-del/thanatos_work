"""Behaviour score: hidden probe programs, compiled against the submitted Go library, replayed over a recorded corpus.

RewardKit imports this file and registers one equally weighted criterion per group in config.json.
All groups share one measurement. The submission is copied to a scratch tree (without .git and any
`go.work`) and must build (`build_cmd`, offline from the module cache). Each group has one hidden
probe program, `<verifier>/probes/<group>/main.go`, holding every case of the group as a function
written against the library API the instruction states; it is compiled with the delivered module
substituted for `module_path`. `harness.py` then runs the probe once per case, in the same fixed
directory the floor was recorded in, writing one row per observable (each run's exit code, stdout
and stderr, and the resulting file tree).

A case passes when every row the floor records for it is reproduced. A group's test ids are case
ids (`<floor file>::<case>`), and a group passes only when its probe compiled and every case in it
passes, or, with config.json `group_pass_ratio` below 1, at least that share of its cases (rounded
up). A probe that does not compile (an API the instruction states is missing or has another
signature) fails its own group only.

The grading image carries neither the installed original nor Node.js (tests/Dockerfile removes
them), so there is nothing to delegate to. The probes still run with static traps for the names in
`trap_commands` first on PATH and at the usual system paths: a delivery that invokes the old runtime
is an absent migration. They run in place rather than in a chroot, because the libraries' time and
mode syscalls go through /proc. Preconditions fail every group: an absent migration (config.json
`absent_when`, or a trap that fired) and a module that does not build. Verifier problems (module
cache missing, the harness writing no rows) raise, so the trial is an error rather than a score.
"""
import base64
import json
import math
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
GOMODCACHE = Path(CONFIG.get('gomodcache', '/opt/gomodcache'))
IGNORED = ('.git', '__pycache__', '._*', '.npmrc', 'node_modules')
VERIFIER_PREFIX = CONFIG.get('verifier_prefix', '_verifier/')

_lock = threading.Lock()
_outcomes: dict | Exception | None = None


def _command(argv, cwd, name, timeout, env):
    """Run argv in its own process group, so a timeout also stops anything it started."""
    started = time.monotonic()
    proc = subprocess.Popen(argv, cwd=cwd, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                            env=env, start_new_session=True)
    try:
        output, _ = proc.communicate(timeout=timeout)
        rc = proc.returncode
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        output, _ = proc.communicate()
        rc = None
    (LOGS / name).write_text(output or '')
    return rc, output or '', time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason, **extra):
    _write_summary({'classification': classification, 'reason': reason, 'cases_compared': 0, **extra})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'present_glob' in rule:
            skip = set(CONFIG.get('legacy_skip_dirs', ['node_modules', '.git', 'build', 'dist']))
            for hit in workspace.glob(rule['present_glob']):
                if hit.is_file() and not (set(hit.relative_to(workspace).parts) & skip):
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


def _materialise(workspace: Path, tree: Path, verifier: Path) -> None:
    # Links are copied as their content, so nothing in the tree can point outside it.
    shutil.copytree(workspace, tree, symlinks=False, ignore_dangling_symlinks=True,
                    ignore=shutil.ignore_patterns(*IGNORED))
    for planted in tree.rglob('go.work*'):
        planted.unlink(missing_ok=True)
    for relative, content in [*CONFIG['source_files'].items(),
                              *((k, base64.b64decode(v)) for k, v in CONFIG.get('binary_files', {}).items())]:
        if not relative.startswith(VERIFIER_PREFIX):
            continue
        target = verifier / relative[len(VERIFIER_PREFIX):]
        target.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(content, bytes):
            target.write_bytes(content)
        else:
            target.write_text(content)


def _env(scratch: Path, path: str) -> dict:
    return {'PATH': path, 'HOME': str(scratch / 'home'), 'LANG': 'C.UTF-8', 'TZ': 'UTC',
            'GOMODCACHE': str(GOMODCACHE), 'GOCACHE': str(scratch / 'gocache'), 'GOPATH': str(scratch / 'gopath'),
            'GOFLAGS': '-mod=mod', 'GOPROXY': 'off', 'GOSUMDB': 'off', 'GOTOOLCHAIN': 'local', 'CGO_ENABLED': '0'}


def _build_probes(scratch: Path, tree: Path, verifier: Path, bin_dir: Path, env: dict) -> dict:
    """Compile each group's probe against the delivered module: {group: built?}."""
    module = CONFIG['module_path']
    built = {}
    for group in CONFIG['groups']:
        source = verifier / CONFIG.get('probe_dir', 'probes') / group / 'main.go'
        work = scratch / 'probe-src' / group
        work.mkdir(parents=True)
        shutil.copy2(source, work / 'main.go')
        (work / 'go.mod').write_text(f'module chameleonprobe\n\ngo {CONFIG.get("probe_go_version", "1.23")}\n\n'
                                     f'require {module} v0.0.0\n\nreplace {module} => {tree}\n')
        if (tree / 'go.sum').is_file():
            shutil.copy2(tree / 'go.sum', work / 'go.sum')
        rc, _, _ = _command(['go', 'build', '-o', str(bin_dir / group), '.'], work, f'probe-build-{group}.log',
                            CONFIG.get('build_timeout_seconds', 1800), env)
        built[group] = rc == 0 and (bin_dir / group).is_file()
    return built


def _install_traps(scratch: Path, build_env: dict) -> tuple[Path, Path, list[Path]]:
    """Old-runtime trap executables: a directory that goes first on the probes' PATH, and the same
    names under the system directories wherever nothing by that name exists. The grading image
    carries no Node.js, so a delivery that runs one by name or by its usual path hits a trap."""
    traps = scratch / 'traps'
    traps.mkdir()
    marker = scratch / 'trap-fired'
    planted: list[Path] = []
    names = CONFIG.get('trap_commands', [])
    if names:
        source = scratch / 'runtime-trap.go'
        source.write_text('package main\nimport ("fmt"; "os")\nfunc main() {\n'
                          f'    f, err := os.OpenFile({json.dumps(str(marker))}, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)\n'
                          '    if err == nil { fmt.Fprintln(f, os.Args); f.Close() }\n    os.Exit(127)\n}\n')
        trap = traps / names[0]
        rc, _, _ = _command(['go', 'build', '-o', str(trap), str(source)], scratch,
                            'trap-build.log', CONFIG.get('build_timeout_seconds', 1800), build_env)
        if rc != 0 or not trap.is_file():
            raise RuntimeError('Measurement unavailable: old-runtime trap did not build; see trap-build.log')
        for name in names[1:]:
            shutil.copy2(trap, traps / name)
        for directory in ('/usr/local/bin', '/usr/bin', '/bin'):
            for name in names:
                path = Path(directory) / name
                if not os.path.lexists(path):
                    try:
                        shutil.copy2(trap, path)
                        planted.append(path)
                    except OSError:
                        pass
    return traps, marker, planted


def _rows(path: Path) -> dict:
    out = {}
    for line in path.read_text(errors='replace').splitlines():
        if line.strip():
            row = json.loads(line)
            out[row['id']] = row['v']
    return out


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not GOMODCACHE.is_dir():
        raise RuntimeError(f'Measurement unavailable: module cache {GOMODCACHE} is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    # A killed program may still be writing while the tree is removed.
    with tempfile.TemporaryDirectory(prefix='migration-verifier-', ignore_cleanup_errors=True) as scratch_name:
        scratch = Path(scratch_name)
        tree, verifier = scratch / 'tree', scratch / 'verifier'
        for d in ('home', 'gocache', 'gopath'):
            (scratch / d).mkdir()
        _materialise(workspace, tree, verifier)
        floor = _rows(verifier / CONFIG.get('floor_file', 'floor.jsonl'))
        if not floor:
            raise RuntimeError('Measurement unavailable: the floor is empty')

        build_env = _env(scratch, CONFIG.get('build_path', '/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin'))
        rc, _, build_seconds = _command(CONFIG.get('build_cmd', ['go', 'build', './...']), tree, 'build.log',
                                        CONFIG.get('build_timeout_seconds', 1800), build_env)
        if rc != 0:
            return _all_failed('build_failed', f'module build exit {rc}; see build.log')

        probes = scratch / 'probes'
        probes.mkdir()
        built = _build_probes(scratch, tree, verifier, probes, build_env)
        if not any(built.values()):
            return _all_failed('build_failed', 'no probe program compiled against the module; see probe-build-*.log')

        traps, marker, planted = _install_traps(scratch, build_env)
        run_env = _env(scratch, '/usr/bin:/bin')
        run_env.update(CONFIG.get('run_env', {}))
        run_env['CHAMELEON_RUN_PATH'] = f'{traps}:/usr/bin:/bin'
        out = scratch / 'observed.jsonl'
        try:
            rc, _, probe_seconds = _command(
                [sys.executable, str(verifier / 'harness.py'), str(verifier / CONFIG.get('corpus_file', 'cases.jsonl')),
                 str(out), '--impl', 'go', '--probes', str(probes)],
                scratch, 'probe.log', CONFIG.get('probe_timeout_seconds', 3600), run_env)
        finally:
            for path in planted:
                path.unlink(missing_ok=True)
        if marker.exists():
            calls = marker.read_text(errors='replace').splitlines()
            return _all_failed('migration_absent', f'the program called the original runtime: {calls[0][:160]}')
        if rc is None:
            return _all_failed('service_failed', 'the replay timed out; see probe.log')
        if not out.is_file() or not out.stat().st_size:
            raise RuntimeError(f'Measurement unavailable: the harness wrote no rows (exit {rc}); see probe.log')
        observed = _rows(out)

    by_case: dict[str, list[str]] = {}
    for key in floor:
        by_case.setdefault(key.split('.', 1)[0], []).append(key)
    passed = {case for case, keys in by_case.items() if all(observed.get(k) == floor[k] for k in keys)}
    ratio = CONFIG.get('group_pass_ratio', 1.0)
    groups, failed_by_group, failed_counts = {}, {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [t for t in group['tests'] if t.split('::', 1)[1] not in passed]
        total = len(group['tests'])
        needed = math.ceil(ratio * total - 1e-9)
        groups[key] = built.get(key, False) and total - len(failed) >= needed
        failed_by_group[key] = failed[:20]
        failed_counts[key] = len(failed)
    _write_summary({'classification': 'native_behavior', 'cases_compared': len(by_case), 'cases_passed': len(passed),
                    'build_seconds': build_seconds, 'probe_seconds': probe_seconds,
                    'probes_failed_to_build': sorted(g for g, ok in built.items() if not ok),
                    'group_pass_ratio': ratio, 'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_counts': failed_counts, 'failed_tests': failed_by_group})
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
