"""Behaviour score: the delivered JavaScript LinkFinder run next to the untouched Python original and compared.

RewardKit imports this file and registers one equally weighted criterion per scored group in config.json; a group
passes only when every check in it passes. All checks share a single run, cached behind a threading.Lock.

- Command checks run the delivered entry point named by package.json `bin.linkfinder` under Node.js 22 (with js-beautify
  linked in) and the reference `/opt/original/linkfinder.py` under the pinned CPython 3.9 at /opt/pyref, on the same
  inputs in a fresh working directory, and compare them the way the case's compare mode names. HTTP inputs go to a
  fake server on 127.0.0.1 inside this process, which also records the requests each side sends.
- Completeness checks read the delivered tree: no Python source remains, the package names Node.js and js-beautify,
  the entry point and template are kept.
- The ported tests run with `node --test` on the delivery, then again on copies of the delivery with one fault seeded
  into the delivered endpoint pattern wherever its source text can be found, so no layout is assumed.

The reference defines the expected result for every command check, so a value is never typed into this file.
A delivery without package.json at the repository root scores 0 for every group (absent migration). Infrastructure
problems (missing Node.js, the reference interpreter or the pristine original) raise RuntimeError, so the trial is a
verifier error rather than a score.
"""
import base64
import http.server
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
PER_RUN = 60
STATUS_LINES = ('URL to access output:', "Output can't be saved")
HEADERS_COMPARED = ('user-agent', 'accept', 'accept-language', 'accept-encoding', 'cookie')
GRADING_BUDGET = 2400

_lock = threading.Lock()
_outcomes: dict | None = None
_start = time.monotonic()
_http_base = ''
_http_log: list = []


class _FakeServer(http.server.BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'

    def do_GET(self):
        _http_log.append((self.path, {k.lower(): self.headers.get(k) for k in self.headers.keys()
                                      if k.lower() in HEADERS_COMPARED}))
        route = CONFIG.get('http_routes', {}).get(self.path)
        if route is None:
            route = {'status': 404, 'reason': 'Not Found', 'body': 'nothing here'}
        if route.get('delay'):
            time.sleep(route['delay'])
        if 'body_b64' in route:
            body = base64.b64decode(route['body_b64'])
        else:
            body = route.get('body', '').replace('{H}', _http_base).encode('utf-8')
        self.send_response(route.get('status', 200), route.get('reason'))
        for key, value in route.get('headers', []):
            self.send_header(key, value.replace('{H}', _http_base))
        self.send_header('Content-Length', str(len(body)))
        self.send_header('Connection', 'close')
        self.end_headers()
        self.close_connection = True
        try:
            self.wfile.write(body)
        except OSError:
            pass

    def log_message(self, *args):
        pass


def _start_server():
    global _http_base
    server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), _FakeServer)
    server.daemon_threads = True
    threading.Thread(target=server.serve_forever, daemon=True).start()
    _http_base = f'http://127.0.0.1:{server.server_address[1]}'
    return server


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
        if name in CONFIG.get('fixtures_b64', {}):
            target.write_bytes(base64.b64decode(CONFIG['fixtures_b64'][name]))
        elif name in CONFIG.get('fixtures_gen', {}):
            target.write_text(''.join(text * count for text, count in CONFIG['fixtures_gen'][name]), encoding='utf-8')
        else:
            target.write_text(fixtures[name], encoding='utf-8')
        paths[name] = str(target)

    out_name = case.get('output')

    def expand(token):
        token = token.replace('{H}', _http_base)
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
        return rc_d == rc_r and set(_nonusage(out_d)) == set(_nonusage(out_r))
    if mode == 'msg':
        return rc_d == rc_r and _nonusage(out_d) == _nonusage(out_r)
    if mode == 'help':
        return rc_d == rc_r and _normalise(out_d) == _normalise(out_r) and out_d != ''
    if mode == 'error2':
        return (rc_d == rc_r == 2 and out_d == '' == out_r
                and _normalise(err_d) == _normalise(err_r) and err_d != '')
    if mode == 'auto':
        # Same exit, same stdout outside the `Usage:` line, and on a non-zero exit the same final stderr line.
        return (rc_d == rc_r and _nonusage(out_d) == _nonusage(out_r)
                and (rc_r == 0 or _normalise(_lastline(err_d)) == _normalise(_lastline(err_r))))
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
        if case['compare'] == 'report':
            # A report run: same exit, same report bytes (or no report on both sides), same stdout apart from the
            # status line the original sends to /dev/null, and on a non-zero exit the same final stderr line.
            outfile = cwd / case['output']
            sides = []
            for runner in ([NODE, str(bin_path)], [str(PYREF), str(ORIGINAL / 'linkfinder.py')]):
                outfile.unlink(missing_ok=True)
                argv = _materialise(case, cwd, fixtures)
                res = _run([*runner, *argv], cwd, env)
                sides.append((res, outfile.read_bytes() if outfile.is_file() else None))
            outfile.unlink(missing_ok=True)
            (deliver, html_d), (reference, html_r) = sides
            keep = lambda text: [ln for ln in _nonusage(text) if not ln.startswith(STATUS_LINES)]
            ok = (deliver[0] == reference[0] and html_d == html_r and keep(deliver[1]) == keep(reference[1])
                  and (reference[0] == 0 or _normalise(_lastline(deliver[2])) == _normalise(_lastline(reference[2]))))
            results[cid] = ok
            if not ok:
                reasons[cid] = {'argv': case['argv'], 'compare': 'report',
                                'deliver': [deliver[0], (deliver[1] or '')[:200], _lastline(deliver[2])[:200], len(html_d or b'')],
                                'reference': [reference[0], (reference[1] or '')[:200], _lastline(reference[2])[:200], len(html_r or b'')]}
            continue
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
        _http_log.clear()
        deliver = _run([NODE, str(bin_path), *argv_d], cwd, env)
        requests_d = list(_http_log)
        _http_log.clear()
        argv_r = _materialise(case, cwd, fixtures)
        reference = _run([str(PYREF), str(ORIGINAL / 'linkfinder.py'), *argv_r], cwd, env)
        ok = _compare(case, deliver, reference)
        if case.get('requests') and requests_d != list(_http_log):
            ok = False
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
    checks['completeness::dockerfile'] = bool(re.search(r'(?im)^\s*(FROM\s+\S*node|RUN.*\bnode\b|ENTRYPOINT.*\bnode\b|CMD.*\bnode\b)', dockerfile))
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

    sources = [p for p in tree.rglob('*.js') if 'node_modules' not in p.parts and test_dir not in p.parents]
    for fault in CONFIG['seeded_faults']:
        key = f'ported::fault_{fault["id"]}'
        rel = [p.relative_to(tree) for p in sources if fault['old'] in p.read_text(errors='replace')]
        if not rel:
            # The pattern is written in some other form in this delivery, so there is nowhere to seed this fault.
            results[key] = True
            detail[key] = 'not applicable: fragment not found'
            continue
        work = scratch / f'fault-{fault["id"]}'
        shutil.copytree(tree, work, ignore=IGNORED, symlinks=True)
        for item in rel:
            (work / item).write_text((work / item).read_text().replace(fault['old'], fault['new']))
        _link_jsmods(work)
        cases, _ = _junit(work, files, scratch / f'fault-{fault["id"]}.xml')
        results[key] = cases is not None and any(not cases.get(n, False) for n in required)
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
        server = _start_server()
        cmd, cmd_reasons = _command_checks(tree, bin_path, CONFIG['fixtures'], scratch)
        server.shutdown()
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
    by_group = {key: [t for t in group['tests'] if not results[t]] for key, group in CONFIG['groups'].items()}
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
