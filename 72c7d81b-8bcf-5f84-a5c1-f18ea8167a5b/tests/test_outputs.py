"""Behaviour score: verifier-owned Go test suite run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, every Go test
file inside the module is replaced by the hidden suite from config.json, the module is compiled
once with `qc.build_cmd`, and `qc.test_cmd` runs `go test -json` once. A group passes only when
every test in it passes.

The module graph is never resolved at grading time. It is downloaded once while the image is built,
for the union of the starting dependencies and the migration target pins, and lives in the
image-owned module cache (config `gomodcache`) with a warm build cache beside it, so a submission
cannot shadow a dependency and cgo packages are not rebuilt per run. `GOPROXY=off` means a
submission that declares a module which is not in that cache cannot be built and fails every group.

An absent migration (config.json `absent_when`) scores 0 for every group, and so does a submission
that has dropped a required manifest, left an Echo-era import pattern behind, failed to declare the
target dependency, or does not compile. Verifier problems (module cache missing, Python environment
missing, Go toolchain missing, timeout, no report) raise, so the trial is reported as a verifier
error rather than as a score.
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
GOMODCACHE = Path(CONFIG.get('gomodcache', '/opt/gomodcache'))
PYTHON_BIN = CONFIG.get('python_bin', '/opt/pytest-venv/bin/python')
PACKAGE_DIR = CONFIG.get('package_dir', '.')
IGNORED = ('.git', '.venv', 'venv', '__pycache__', '.pytest_cache', 'vendor', 'bin', 'dist', '._*')

_lock = threading.Lock()
_outcomes: dict | None = None
_measure_error: BaseException | None = None


def _command(argv, cwd, name, timeout, env=None, capture=False):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout)
    elapsed = time.monotonic() - started
    if capture:
        return result.returncode, elapsed, result.stdout
    return result.returncode, elapsed


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason, extra=None):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0,
                    **(extra or {})})
    return {key: False for key in CONFIG['groups']}


def _tree_matches(tree: Path, suffix: str, regex: str) -> bool:
    """True when any delivered file with this suffix matches, anywhere in the tree.

    A fixed-path rule only sees the module directory, so a surviving copy of the
    pre-migration sources parked elsewhere in the workspace would slip past it.
    """
    owned = set(CONFIG.get('files', {}))
    expression = re.compile(regex, re.MULTILINE)
    for directory, subdirectories, names in os.walk(tree, followlinks=False):
        subdirectories[:] = [name for name in subdirectories
                             if name != '.git' and not (Path(directory) / name).is_symlink()]
        for name in sorted(names):
            if not name.endswith(suffix):
                continue
            source = Path(directory) / name
            if source.is_symlink():
                continue
            if source.relative_to(tree).as_posix() in owned:
                continue
            try:
                text = source.read_text(errors='replace')
            except OSError:
                continue
            if expression.search(text):
                return True
    return False


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
        if 'tree_suffix' in rule:
            if _tree_matches(workspace, rule['tree_suffix'], rule['regex']):
                return rule['reason']
            continue
        if 'glob' in rule:
            matched = any(workspace.glob(rule['glob']))
            if matched if rule.get('present_is_absent', False) else not matched:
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


def _base_id(name: str) -> str:
    """Collapse Go subtests (`TestX/case`) onto their top-level test."""
    return name.split('/', 1)[0]


def _code_only(text: str) -> str:
    """Drop Go comments, so prose naming the old framework is not read as surviving code."""
    out, index, length = [], 0, len(text)
    while index < length:
        char = text[index]
        following = text[index + 1] if index + 1 < length else ''
        if char == '/' and following == '/':
            while index < length and text[index] != '\n':
                index += 1
        elif char == '/' and following == '*':
            index += 2
            while index < length and not (text[index] == '*' and text[index + 1:index + 2] == '/'):
                index += 1
            index += 2
        elif char in '"`\'':
            quote = char
            out.append(char)
            index += 1
            while index < length:
                if text[index] == '\\' and quote != '`':
                    out.append(text[index:index + 2])
                    index += 2
                    continue
                out.append(text[index])
                index += 1
                if text[index - 1] == quote:
                    break
        else:
            out.append(char)
            index += 1
    return ''.join(out)


def _legacy_leftovers(tree: Path) -> list[str]:
    """Echo-era import and API patterns that must be gone from the whole delivery.

    The scan covers every Go file in the workspace, not just the module directory: a delivery
    that keeps the pre-migration sources alive anywhere in the tree has not removed Echo, even
    when the copy sits outside the module root and therefore never reaches the compiler.
    """
    leftovers = []
    owned = set(CONFIG['files'])
    patterns = [(pattern, re.compile(pattern)) for pattern in CONFIG.get('legacy_patterns', [])]
    for directory, subdirectories, names in os.walk(tree, followlinks=False):
        subdirectories[:] = [name for name in subdirectories
                             if name != '.git' and not (Path(directory) / name).is_symlink()]
        for name in sorted(names):
            if not name.endswith('.go'):
                continue
            source = Path(directory) / name
            relative = source.relative_to(tree).as_posix()
            if relative in owned:
                continue
            text = _code_only(source.read_text(errors='replace'))
            for pattern, expression in patterns:
                if expression.search(text):
                    leftovers.append(f'{relative}: {pattern}')
    return sorted(leftovers)


def _declares_target(tree: Path) -> str | None:
    """None when go.mod requires the target module at the expected version."""
    target = CONFIG.get('target_dependency')
    if not target:
        return None
    manifest = tree / PACKAGE_DIR / 'go.mod'
    if not manifest.is_file():
        return f'{PACKAGE_DIR}/go.mod is missing from the submission'
    requirement = re.compile(r'(?m)^\s*' + re.escape(target['name']) + r'\s+(\S+)')
    match = requirement.search(manifest.read_text(errors='replace'))
    if not match:
        return f"go.mod does not require {target['name']}"
    if match.group(1).lstrip('v') != target['version'].lstrip('v'):
        return (f"go.mod requires {target['name']} {match.group(1)}, "
                f"expected v{target['version'].lstrip('v')}")
    return None


def _package_dirs(tree: Path, env: dict, timeout: int) -> dict[str, str]:
    """Map Go import paths onto their directory relative to the tree root."""
    try:
        result = subprocess.run(['go', 'list', '-f', '{{.ImportPath}}\t{{.Dir}}', './...'],
                                cwd=tree / PACKAGE_DIR, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.DEVNULL, timeout=timeout, env=env)
    except (OSError, subprocess.TimeoutExpired):
        return {}
    mapping = {}
    for line in result.stdout.splitlines():
        if '\t' not in line:
            continue
        import_path, directory = line.split('\t', 1)
        try:
            relative = Path(directory).resolve().relative_to(tree.resolve()).as_posix()
        except ValueError:
            continue
        mapping[import_path] = relative or PACKAGE_DIR
    return mapping


def _parse_go_test_json(stream: str, packages: dict[str, str]) -> tuple[dict, list[str]]:
    """Fold `go test -json` events into one outcome per top-level test, plus build failures."""
    outcomes: dict[str, list[str]] = {}
    build_errors: list[str] = []
    for line in stream.splitlines():
        line = line.strip()
        if not line.startswith('{'):
            continue
        try:
            event = json.loads(line)
        except ValueError:
            continue
        action = event.get('Action')
        package = event.get('Package', '')
        test = event.get('Test')
        if not test:
            if action == 'fail' and package:
                build_errors.append(package)
            continue
        if action not in ('pass', 'fail', 'skip'):
            continue
        directory = packages.get(package, PACKAGE_DIR)
        key = f'{directory}::{_base_id(test)}'
        outcomes.setdefault(key, []).append('passed' if action == 'pass' else action)
    return outcomes, sorted(set(build_errors))


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not GOMODCACHE.is_dir() or not any(GOMODCACHE.iterdir()):
        raise RuntimeError(f'Measurement unavailable: module cache {GOMODCACHE} is absent')
    if not Path(PYTHON_BIN).is_file():
        raise RuntimeError(f'Measurement unavailable: python environment {PYTHON_BIN} is absent')
    if shutil.which('go') is None:
        raise RuntimeError('Measurement unavailable: the Go toolchain is not on PATH')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        for relative in CONFIG.get('replace_dirs', []):
            shutil.rmtree(tree / relative, ignore_errors=True)

        package = tree / PACKAGE_DIR
        if not package.is_dir():
            return _all_failed('install_failed', f'{PACKAGE_DIR} is missing from the submission')
        missing = [relative for relative in CONFIG.get('required_manifests', [])
                   if not (tree / relative).is_file()]
        if missing:
            return _all_failed('install_failed',
                               'declared manifest missing: ' + ', '.join(missing))

        # A submission's own Go test files are removed before the hidden suite is planted: they share
        # the package namespace with it, so a stale Echo-era test file would break compilation and a
        # planted one could rewrite outcomes. Only verifier-owned copies run.
        owned = set(CONFIG['files'])
        for planted in sorted(package.rglob('*_test.go')):
            if planted.relative_to(tree).as_posix() not in owned:
                planted.unlink()
        # A planted go.work silently overrides the module configuration being graded (it can add
        # replace directives or pull in a second module), so remove it from both possible locations.
        for root in (tree, package):
            (root / 'go.work').unlink(missing_ok=True)
            (root / 'go.work.sum').unlink(missing_ok=True)
        # Delete python startup hooks sitecustomize.py, usercustomize.py from the copied tree: any
        # interpreter the grader starts with this tree importable would run them before the suite
        # does anything, which would let a submission rewrite its own measurement.
        for hook in sorted(tree.rglob('sitecustomize.py')) + sorted(tree.rglob('usercustomize.py')):
            hook.unlink(missing_ok=True)
        for relative, source in CONFIG['files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        leftovers = _legacy_leftovers(tree)
        if leftovers:
            return _all_failed('migration_absent',
                               'Echo-era patterns survive in the delivery: '
                               + ', '.join(leftovers[:10]), {'legacy_leftovers': leftovers})
        undeclared = _declares_target(tree)
        if undeclared:
            return _all_failed('install_failed', undeclared)

        env = {k: v for k, v in os.environ.items() if not k.startswith(('PYTEST_', 'PYTHON'))}
        env.update(CONFIG.get('test_env', {}))
        env.update({'VERIFIER_TREE': str(tree), 'VERIFIER_PACKAGE_DIR': PACKAGE_DIR,
                    'VERIFIER_PACKAGE_PATH': str(package), 'VERIFIER_GOMODCACHE': str(GOMODCACHE)})

        build_timeout = int(env.get('VERIFIER_BUILD_TIMEOUT',
                                    CONFIG.get('install_timeout_seconds', 900)))
        rc, build_seconds = _command(['bash', '-c', CONFIG['qc']['build_cmd']], package,
                                     'build.log', build_timeout, env)
        if rc:
            return _all_failed('build_failed',
                               'the submitted module does not compile offline; see build.log',
                               {'build_seconds': build_seconds})

        packages = _package_dirs(tree, env, min(build_timeout, 120))
        rc, test_seconds, stream = _command(['bash', '-c', CONFIG['qc']['test_cmd']], package,
                                            'gotest.log', CONFIG.get('timeout_seconds', 1200),
                                            env, capture=True)
        outcomes, build_errors = _parse_go_test_json(stream, packages)
        if not outcomes:
            raise RuntimeError('Measurement unavailable: go test produced no test events '
                               f'(exit {rc}); see gotest.log')

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [test for test in group['tests']
                  if not outcomes.get(test) or any(o != 'passed' for o in outcomes[test])]
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior',
                    'tests_executed': sum(map(len, outcomes.values())),
                    'tests_passed': sum(o == 'passed' for v in outcomes.values() for o in v),
                    'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
                    'package_build_failures': build_errors, 'go_test_exit_code': rc,
                    'build_seconds': build_seconds, 'test_seconds': test_seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group, 'outcomes': outcomes})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    # The measurement runs once for the whole suite. A failure is cached and re-raised, so a broken
    # submission cannot make every group call _measure() again and burn groups x timeout_seconds of
    # the verifier budget.
    global _outcomes, _measure_error
    with _lock:
        if _measure_error is not None:
            raise _measure_error
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except BaseException as exc:
                _measure_error = exc
                raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
