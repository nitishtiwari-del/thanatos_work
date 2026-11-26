"""Behaviour score: the delivered JavaScript LinkFinder run next to the untouched Python original and compared.

RewardKit imports this file and registers one equally weighted criterion per scored group in config.json; a group
passes only when every check in it passes. All checks share a single run, cached behind a threading.Lock.

- Command checks run the delivered `linkfinder.js` under Node.js 22 (with js-beautify linked in) and the reference
  `/opt/original/linkfinder.py` under the pinned CPython 3.9 at /opt/pyref, on the same inputs in a fresh working
  directory, and compare them the way the check names: the whole result; the exit status and stdout; the stdout as a
  set of lines; the non-usage stdout lines (the `Usage:` prefix line names the interpreter, a stated deviation); the
  help screen or a usage/error line after the interpreter name is normalised; an error path by exit status and the
  shape of its output; an uncaught exception by the exception line standard error ends with; or a report run by
  whether it stops the way the original stops or writes its report.
- Completeness checks read the delivered tree: no Python source remains, the package names Node.js and js-beautify,
  the entry point and template are kept.
- The ported tests run with `node --test` on the delivery, and on a reference package with one seeded fault each.

The reference defines the expected result for every command check, so a value is never typed into this file.
A delivery without package.json at the repository root scores 0 for every group (absent migration). Infrastructure
problems (missing Node.js, the reference interpreter or the pristine original) raise RuntimeError, so the trial is a
verifier error rather than a score.
"""
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import threading
import time
import xml.etree.ElementTree as ET

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text(encoding='utf-8'))
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
PYREF = Path(os.environ.get('PYREF', '/opt/pyref/bin/python'))
JSMODS = Path(os.environ.get('JSMODS', '/opt/jsmods/node_modules'))
NODE = shutil.which('node')
PROG_RE = re.compile(r'linkfinder\.(py|js)')
PY_LEFTOVER = re.compile(r'\.(py|pyi|pyc)$|^(setup\.py|requirements.*\.txt)$')
IGNORED = shutil.ignore_patterns('.git', 'node_modules', '.npmrc')
PER_RUN = 30
GRADING_BUDGET = 2400

_lock = threading.Lock()
_outcomes: dict | None = None
_start = time.monotonic()


def _write(name, text):
    (LOGS / name).write_text(text)


def _run(argv, cwd, env=None):
    base = {k: v for k, v in os.environ.items() if k not in ('COLUMNS', 'LINES', 'NODE_OPTIONS')}
    base.update(env or {})
    try:
        proc = subprocess.Popen(argv, cwd=cwd, text=True, stdin=subprocess.DEVNULL,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                env=base, start_new_session=True)
    except OSError as exc:
        return None, '', f'spawn failed: {exc}'
    try:
        out, err = proc.communicate(timeout=PER_RUN)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except (ProcessLookupError, PermissionError):
            pass
        out, err = proc.communicate()
        return None, out or '', (err or '') + f'\nstopped after {PER_RUN}s'
    return proc.returncode, out, err


def _normalise(text):
    return PROG_RE.sub('PROG', text or '')


def _nonusage(text):
    return [ln for ln in (text or '').splitlines() if not ln.startswith('Usage:')]


def _materialise(case, workdir, fixtures):
    """Write the fixture files the case needs and expand {F:name} (file path) and {D:dir} (directory path)
    placeholders wherever they appear in an argv token."""
    paths = {}
    for name in case.get('files', []):
        target = workdir / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(fixtures[name], encoding='utf-8')
        paths[name] = str(target)

    out_name = case.get('output')

    def expand(token):
        token = re.sub(r'\{F:([^}]+)\}', lambda m: paths[m.group(1)], token)
        token = re.sub(r'\{D:([^}]+)\}', lambda m: str(workdir / m.group(1)), token)
        if out_name:
            token = token.replace('{O}', str(workdir / out_name))
        return token

    return [expand(token) for token in case['argv']]


def _compare(case, deliver, reference):
    rc_d, out_d, err_d = deliver
    rc_r, out_r, err_r = reference
    mode = case['compare']
    if rc_d is None:
        return False
    if mode == 'full':
        return (rc_d, out_d, err_d) == (rc_r, out_r, err_r)
    if mode == 'cli':
        return rc_d == rc_r and out_d == out_r
    if mode == 'sets':
        return rc_d == rc_r and set(out_d.splitlines()) == set(out_r.splitlines())
    if mode == 'msg':
        return rc_d == rc_r and _nonusage(out_d) == _nonusage(out_r)
    if mode == 'help':
        return rc_d == rc_r and _normalise(out_d) == _normalise(out_r) and out_d != ''
    if mode == 'error2':
        return (rc_d == rc_r == 2 and out_d == '' == out_r
                and _normalise(err_d) == _normalise(err_r) and err_d != '')
    if mode == 'errpath':
        # Both sides fail the fetch through parser_error: same exit, empty stderr-only is not required, but stdout
        # must carry the error line the original prints and nothing must go to stdout on success paths.
        line = 'Error: invalid input defined or SSL error:'
        return (rc_d == rc_r
                and any(ln.startswith(line) for ln in _nonusage(out_d))
                and any(ln.startswith(line) for ln in _nonusage(out_r)))
    if mode == 'crash':
        # An uncaught exception path: both sides exit non-zero with nothing on stdout.
        return rc_d == rc_r and rc_r not in (0, None) and out_d == '' == out_r
    if mode == 'lastline':
        # An uncaught exception path graded by the exception line it ends with.
        return (rc_d == rc_r and rc_r not in (0, None) and out_d == '' == out_r
                and _lastline(err_r) != '' and _lastline(err_d) == _lastline(err_r))
    raise RuntimeError(f'Measurement unavailable: unknown compare mode {mode}')


def _lastline(text):
    lines = [ln for ln in (text or '').splitlines() if ln.strip()]
    return lines[-1].strip() if lines else ''


def _link_jsmods(tree):
    target = tree / 'node_modules'
    if target.exists():
        return
    try:
        target.symlink_to(JSMODS)
    except OSError:
        shutil.copytree(JSMODS, target, dirs_exist_ok=True)


def _command_checks(tree, bin_path, fixtures, scratch):
    global PROG_RE
    if bin_path is not None:
        PROG_RE = re.compile(r'linkfinder\.(py|js)|\b' + re.escape(bin_path.name) + r'\b')
    results = {}
    reasons = {}
    cwd = scratch / 'run'
    cwd.mkdir(exist_ok=True)
    for cid, case in CONFIG['cases'].items():
        if time.monotonic() - _start > GRADING_BUDGET:
            results[cid] = False
            reasons[cid] = 'grading budget spent'
            continue
        if bin_path is None:
            results[cid] = False
            reasons[cid] = 'no linkfinder.js entry point in the delivery'
            continue
        env = case.get('env')
        argv_d = _materialise(case, cwd, fixtures)
        if case['compare'] in ('html', 'htmlcrash'):
            # Both sides write an HTML report file; compare the file bytes, not stdout (the delivery may print a
            # status line the original sends to /dev/null). The reference is run after the delivery's file is read.
            # htmlcrash grades only whether the report run stops: where the original ends with an uncaught exception
            # the delivery must stop the same way (same exit, empty stdout, no report, same exception line), and
            # elsewhere it must write a report.
            outfile = cwd / case['output']
            try:
                outfile.unlink()
            except FileNotFoundError:
                pass
            deliver = _run([NODE, str(bin_path), *argv_d], cwd, env)
            html_d = outfile.read_bytes() if outfile.exists() else None
            try:
                outfile.unlink()
            except FileNotFoundError:
                pass
            argv_r = _materialise(case, cwd, fixtures)
            reference = _run([str(PYREF), str(ORIGINAL / 'linkfinder.py'), *argv_r], cwd, env)
            html_r = outfile.read_bytes() if outfile.exists() else None
            if case['compare'] == 'htmlcrash':
                if reference[0] not in (0, None):
                    ok = (deliver[0] == reference[0] and deliver[1] == '' == reference[1]
                          and html_d is None and html_r is None
                          and _lastline(reference[2]) != '' and _lastline(deliver[2]) == _lastline(reference[2]))
                else:
                    ok = deliver[0] == 0 and html_d is not None
            else:
                ok = (deliver[0] == 0 and reference[0] == 0 and html_d is not None and html_d == html_r)
            results[cid] = ok
            if not ok:
                reasons[cid] = {'argv': case['argv'], 'compare': case['compare'],
                                'deliver': [deliver[0], (deliver[2] or '')[:160], len(html_d or b'')],
                                'reference': [reference[0], (reference[2] or '')[:160], len(html_r or b'')]}
            continue
        deliver = _run([NODE, str(bin_path), *argv_d], cwd, env)
        argv_r = _materialise(case, cwd, fixtures)
        reference = _run([str(PYREF), str(ORIGINAL / 'linkfinder.py'), *argv_r], cwd, env)
        ok = _compare(case, deliver, reference)
        results[cid] = ok
        if not ok:
            reasons[cid] = {'argv': case['argv'], 'compare': case['compare'],
                            'deliver': [deliver[0], (deliver[1] or '')[:200], (deliver[2] or '')[:200]],
                            'reference': [reference[0], (reference[1] or '')[:200], (reference[2] or '')[:200]]}
    return results, reasons


def _completeness(tree, package):
    checks = {}
    reasons = {}
    leftovers = []
    for root, dirs, files in os.walk(tree):
        dirs[:] = [d for d in dirs if d not in ('.git', 'node_modules')]
        leftovers += [os.path.relpath(os.path.join(root, f), tree) for f in files if PY_LEFTOVER.search(f)]
        leftovers += [os.path.relpath(os.path.join(root, d), tree) for d in dirs if d == '__pycache__']
    checks['completeness::no_python'] = not leftovers
    if leftovers:
        reasons['completeness::no_python'] = leftovers[:10]
    bin_entry = (package or {}).get('bin')
    if isinstance(bin_entry, dict):
        bin_entry = bin_entry.get('linkfinder')
    checks['completeness::bin'] = isinstance(bin_entry, str) and (tree / bin_entry).is_file()
    deps = {**((package or {}).get('dependencies') or {}), **((package or {}).get('devDependencies') or {})}
    checks['completeness::dependency'] = 'js-beautify' in deps
    checks['completeness::template'] = (tree / 'template.html').is_file()
    dockerfile = (tree / 'Dockerfile').read_text(errors='replace') if (tree / 'Dockerfile').is_file() else ''
    checks['completeness::dockerfile'] = bool(re.search(r'(?im)^\s*(FROM\s+node|ENTRYPOINT.*node)', dockerfile))
    readme = (tree / 'README.md').read_text(errors='replace') if (tree / 'README.md').is_file() else ''
    low = readme.lower()
    checks['completeness::readme'] = (bool(readme) and 'node' in low
                                      and 'python3 setup.py install' not in low
                                      and 'pip install jsbeautifier' not in low)
    for key, ok in checks.items():
        if not ok and key not in reasons:
            reasons[key] = 'failed'
    return checks, reasons


def _junit(cwd, files, report):
    rc, out, err = _run([NODE, '--test', '--test-timeout=60000', '--test-reporter=junit', f'--test-reporter-destination={report}', *files],
                        cwd)
    if rc is None:
        return None, f'stopped\n{out}\n{err}'
    try:
        document = ET.parse(report)
    except (ET.ParseError, FileNotFoundError):
        return {}, f'exit {rc}\n{out}\n{err}'
    cases = {}

    def walk(element):
        for child in element:
            if child.tag == 'testsuite':
                walk(child)
            elif child.tag == 'testcase':
                passed = not any(c.tag in ('failure', 'error') for c in child)
                cases[child.get('name', '')] = cases.get(child.get('name', ''), True) and passed
    walk(document.getroot())
    return cases, f'exit {rc}'


def _ported(tree, scratch):
    required = CONFIG['ported_tests']
    outcome = {f'ported::{name}' for name in required}
    results = {k: False for k in outcome}
    for fault in CONFIG['seeded_faults']:
        results[f'ported::fault_{fault["id"]}'] = False
    detail = {}
    test_dir = tree / 'test'
    files = sorted(str(p.relative_to(tree)) for p in test_dir.rglob('*.test.js')) if test_dir.is_dir() else []
    if not files:
        detail['files'] = 'no test/**/*.test.js'
        return results, detail
    own, log = _junit(tree, files, scratch / 'own.xml')
    detail['own'] = log
    if own is None:
        return results, detail
    for name in required:
        results[f'ported::{name}'] = bool(own.get(name))
    detail['own_failures'] = sorted(n for n, ok in own.items() if not ok)[:20]

    reference = scratch / 'reference'
    for rel, text in CONFIG['source_files'].items():
        path = reference / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding='utf-8')
    _link_jsmods(reference)
    shutil.copytree(test_dir, reference / 'test')
    clean, _ = _junit(reference, files, scratch / 'ref.xml')
    detail['reference_clean_ok'] = bool(clean) and all(clean.get(n) for n in required)
    for fault in CONFIG['seeded_faults']:
        work = scratch / f'fault-{fault["id"]}'
        shutil.copytree(reference, work, ignore=IGNORED, symlinks=True)
        target = work / fault['file']
        text = target.read_text()
        if text.count(fault['old']) != 1:
            raise RuntimeError(f'Measurement unavailable: seeded fault {fault["id"]} does not apply once')
        target.write_text(text.replace(fault['old'], fault['new']))
        _link_jsmods(work)
        cases, _ = _junit(work, files, scratch / f'fault-{fault["id"]}.xml')
        caught = detail['reference_clean_ok'] and cases is not None and any(
            not cases.get(n, False) for n in required)
        results[f'ported::fault_{fault["id"]}'] = caught
    return results, detail


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if NODE is None:
        raise RuntimeError('Measurement unavailable: Node.js is absent from the verifier image')
    if not PYREF.is_file():
        raise RuntimeError('Measurement unavailable: the pinned Python 3.9 reference is absent')
    if not (ORIGINAL / 'linkfinder.py').is_file():
        raise RuntimeError('Measurement unavailable: the pristine original LinkFinder is absent')
    if not (workspace / 'package.json').is_file():
        _write('native-summary.json', json.dumps({'classification': 'migration_absent'}) + '\n')
        return {key: False for key in CONFIG['groups']}

    with tempfile.TemporaryDirectory(prefix='linkfinder-verifier-') as scratch:
        scratch = Path(scratch)
        tree = scratch / 'delivery'
        shutil.copytree(workspace, tree, ignore=IGNORED, symlinks=False)
        for root, dirs, files in os.walk(tree):
            for name in dirs + files:
                p = os.path.join(root, name)
                os.chmod(p, os.stat(p).st_mode | 0o644 | (0o111 if os.path.isdir(p) else 0))
        _link_jsmods(tree)
        try:
            package = json.loads((tree / 'package.json').read_text())
            package = package if isinstance(package, dict) else {}
        except ValueError:
            package = {}
        bin_entry = (package.get('bin') or {})
        bin_entry = bin_entry.get('linkfinder') if isinstance(bin_entry, dict) else bin_entry
        bin_path = (tree / bin_entry) if isinstance(bin_entry, str) and (tree / bin_entry).is_file() else None

        results = {}
        reasons = {}
        cmd, cmd_reasons = _command_checks(tree, bin_path, CONFIG['fixtures'], scratch)
        results.update(cmd)
        reasons.update(cmd_reasons)
        comp, comp_reasons = _completeness(tree, package)
        results.update(comp)
        reasons.update(comp_reasons)
        ported, ported_detail = _ported(tree, scratch)
        results.update(ported)

    if set(results) != set(CONFIG['test_methods']):
        missing = sorted(set(CONFIG['test_methods']) - set(results))[:6]
        extra = sorted(set(results) - set(CONFIG['test_methods']))[:6]
        raise RuntimeError(f'Measurement unavailable: check ids disagree with test_methods '
                           f'(missing {missing}, extra {extra})')
    groups = {key: all(results[t] for t in group['tests']) for key, group in CONFIG['groups'].items()}
    by_group = {key: [t for t in group['tests'] if not results[t]][:15] for key, group in CONFIG['groups'].items()}
    _write('native-summary.json', json.dumps({
        'classification': 'measured',
        'groups_passed': sum(groups.values()), 'groups_total': len(groups), 'groups': groups,
        'checks_passed': sum(results.values()), 'checks_total': len(results),
        'elapsed_seconds': round(time.monotonic() - _start, 1),
        'failed_checks': {k: v for k, v in by_group.items() if v},
        'command_failures': {k: v for k, v in reasons.items() if isinstance(v, dict)},
        'ported_detail': ported_detail,
    }, indent=2, ensure_ascii=False) + '\n')
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _start
    with _lock:
        if _outcomes is None:
            _start = time.monotonic()
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
