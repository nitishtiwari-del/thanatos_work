"""Behaviour score for the harmonica Go -> Java migration.

RewardKit imports this file and registers one criterion per group in config.json, each with its weight; all groups
share one measurement, and a group passes only when every check in it passes.

Groups: `repository` (no Go left, offline Maven build and tests, the ported Go tests, the examples compile, licence and
notice, .gitignore, no build output, README, workflows), `terminal_examples` (the two terminal examples quit by
themselves with the original's final screen and quit on one key press with the terminal restored) and eleven library
area groups. Each area group holds (1) hidden checks of the delivered library against the original Go library's
recorded results for that area (AreaChecks, one JUnit method per area) and (2) that area's seeded faults: the
delivered JUnit suite runs against the reference implementation (tests failing there are ignored) and against
copies of it that each carry one seeded fault of the area; every fault must make a test that passed on the reference
fail (a run that times out counts as detected). The faults listed in `shared_pool` (those confined to signed zeros,
NaN, infinities or subnormal values) belong to every library area group: one of them left undetected fails all eleven
area groups (not `repository` or `terminal_examples`).

Delivered code always runs as an unprivileged user. A delivery without Java library sources scores 0 for every
group. Infrastructure problems (JDK, Maven, tmux or the JUnit launcher missing, a seeded fault that no longer
applies to the reference) raise, so the trial is reported as a verifier error, not a score. Failing case ids per
group go to /logs/verifier/native-summary.json.
"""
import concurrent.futures
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import tempfile
import threading
import time
import xml.etree.ElementTree as ET

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
SOURCES = CONFIG['source_files']
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
JUNIT = Path('/opt/junit/junit-platform-console-standalone-1.10.1.jar')
M2 = Path('/opt/m2')
TIMEOUT = CONFIG['timeout_seconds']
SANDBOX_UID = 1000
SANDBOX = ['setpriv', f'--reuid={SANDBOX_UID}', f'--regid={SANDBOX_UID}', '--clear-groups'] if os.geteuid() == 0 else []
ENV = {'PATH': '/opt/java/openjdk/bin:/usr/share/maven/bin:/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8',
       'JAVA_HOME': '/opt/java/openjdk', 'TERM': 'xterm-256color'}
IGNORE = shutil.ignore_patterns('target', '._*')
SUITE_GROUPS = list(CONFIG['seeded_faults'])
AREA_METHODS = CONFIG['area_methods']
WORKERS = 4
TUI_KEY = 'z'

_lock = threading.Lock()
_outcomes = None


def _run(argv, cwd, log, timeout, sandbox=True, env=None):
    """Runs a command (as the sandbox user when asked); returns (exit status or None on timeout, output)."""
    full_env = dict(ENV, HOME=str(cwd), **(env or {}))
    command = [*SANDBOX, 'env', '-i', *[f'{k}={v}' for k, v in full_env.items()], *argv] if sandbox else argv
    try:
        done = subprocess.run(command, cwd=cwd, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              timeout=timeout, errors='replace')
        code, output = done.returncode, done.stdout
    except subprocess.TimeoutExpired as exc:
        code, output = None, (exc.stdout or b'').decode(errors='replace') if isinstance(exc.stdout, bytes) \
            else (exc.stdout or '')
    with open(LOGS / 'logs' / log, 'a') as f:
        f.write(f'$ {shlex.join(argv)}\n{output}\n[exit {code}]\n')
    return code, output


def _open(path):
    os.chmod(path, 0o777)
    for root, dirs, files in os.walk(path):
        for name in dirs + files:
            os.chmod(os.path.join(root, name), 0o777 if name in dirs else 0o666)


def _java_files(root):
    return sorted(str(p) for p in Path(root).rglob('*.java')) if Path(root).is_dir() else []


def _compile(sources, out, classpath, cwd, log):
    out.mkdir(parents=True, exist_ok=True)
    _open(out)
    if not sources:
        return False
    code, _ = _run(['javac', '-proc:none', '-nowarn', '-encoding', 'UTF-8', '-d', str(out), '-cp', classpath,
                    *sources], cwd, log, 300)
    return code == 0


def _junit(classpath, select, cwd, reports, log, properties=(), timeout=None):
    """Runs the JUnit console launcher; returns {test id: passed} from its XML report ({} when none)."""
    shutil.rmtree(reports, ignore_errors=True)
    reports.mkdir(parents=True)
    _open(reports)
    argv = ['java', *[f'-D{k}={v}' for k, v in properties], '-jar', str(JUNIT), 'execute', '--disable-banner',
            '--details=none', '--class-path', classpath, '--reports-dir', str(reports), *select]
    _run(argv, cwd, log, timeout or TIMEOUT)
    report = reports / 'TEST-junit-jupiter.xml'
    results = {}
    try:
        tree = ET.parse(report)
    except (OSError, ET.ParseError):
        return results
    for case in tree.iter('testcase'):
        name = f"{case.attrib.get('classname', '')}#{case.attrib.get('name', '')}"
        failed = any(child.tag in ('failure', 'error', 'skipped') for child in case)
        results[name] = results.get(name, True) and not failed
    return results


def _hidden(classes, scratch, failures):
    """Compiles the hidden area checks against the delivered library and runs them (one JUnit method per group)."""
    work = scratch / 'hidden'
    src = work / 'src'
    for name in ('Recorded.java', 'AreaChecks.java'):
        path = src / 'harmonica/checks' / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(SOURCES[f'checks/{name}'])
    data = work / 'data'
    data.mkdir()
    for group in AREA_METHODS.values():
        (data / f'{group}.txt').write_text(SOURCES[f'data/{group}.txt'])
    found = work / 'failures'
    found.mkdir()
    _open(work)
    out = work / 'classes'
    if not _compile(_java_files(src), out, f'{classes}:{JUNIT}', work, 'hidden.log'):
        for group in AREA_METHODS.values():
            failures[group].append('hidden checks do not compile against the delivered API (see logs)')
        return
    results = _junit(f'{out}:{classes}', ['--select-class', 'harmonica.checks.AreaChecks'], work, work / 'reports',
                     'hidden.log', [('checks.data', data), ('checks.failures', found)])
    for method, group in AREA_METHODS.items():
        file = found / f'{group}.txt'
        if file.is_file():
            failures[group].extend(line for line in file.read_text().splitlines() if line)
        if not results.get(f'harmonica.checks.AreaChecks#{method}()'):
            failures[group].append(f'{method}: check failed or did not run')


def _workflow(path):
    """Reads the parts of a GitHub workflow the checks need (top-level sections and run commands) without a YAML
    library: returns {'text', 'on', 'strategy', 'runs', 'uses'} or None when the file is missing."""
    try:
        text = path.read_text()
    except OSError:
        return None
    lines = text.split('\n')
    sections, current = {}, None
    for line in lines:
        top = re.match(r'^["\']?([A-Za-z_-]+)["\']?\s*:(.*)$', line)
        if top:
            current = top.group(1)
            sections[current] = top.group(2) + '\n'
        elif current:
            sections[current] += line + '\n'
    runs, i = [], 0
    while i < len(lines):
        m = re.match(r'^(\s*(?:-\s+)?)run\s*:\s*(.*)$', lines[i])
        if m:
            value = m.group(2).strip()
            if re.fullmatch(r'[|>][+-]?', value):
                indent, block = len(m.group(1)), []
                i += 1
                while i < len(lines) and (not lines[i].strip() or len(lines[i]) - len(lines[i].lstrip()) > indent):
                    block.append(lines[i].strip())
                    i += 1
                runs.append('\n'.join(block))
                continue
            runs.append(value.strip('"\''))
        i += 1
    uses = re.findall(r'uses\s*:\s*["\']?([^\s"\']+)', text)
    strategy = text[text.find('strategy:'):] if 'strategy:' in text else ''
    return {'text': text, 'on': sections.get('on', ''), 'strategy': strategy, 'runs': runs, 'uses': uses}


def _workflow_checks(tree, failures):
    flows = tree / '.github/workflows'
    build, lint = _workflow(flows / 'build.yml'), _workflow(flows / 'lint.yml')
    go_words = re.compile(r'setup-go|golangci|\bgo (build|test|mod|run|vet|get)\b|go-version', re.I)
    for name, flow in (('build.yml', build), ('lint.yml', lint)):
        if flow is None:
            failures['repository'].append(f'repo-workflow-{name}: missing')
            continue
        if go_words.search(flow['text']):
            failures['repository'].append(f'repo-workflow-{name}: still uses Go tooling')
        if not (re.search(r'\bpush\b', flow['on']) and re.search(r'\bpull_request\b', flow['on'])):
            failures['repository'].append(f'repo-workflow-{name}: not triggered on push and pull_request')
        if not any(u.startswith('actions/setup-java') for u in flow['uses']):
            failures['repository'].append(f'repo-workflow-{name}: does not set up Java with actions/setup-java')
    if build is not None:
        matrix = build['strategy']
        if not all(os_name in matrix for os_name in ('ubuntu-latest', 'macos-latest', 'windows-latest')) \
                or not re.search(r'\b17\b', matrix) or not re.search(r'\b21\b', matrix):
            failures['repository'].append('repo-workflow-build-matrix: needs the three OSes and Java 17 and 21')
        if not any(re.search(r'\bmvn\b', r) and re.search(r'\b(test|package|verify|install)\b', r) for r in build['runs']):
            failures['repository'].append('repo-workflow-build-test: no Maven step that runs the tests')
        if not any(re.search(r'\bexamples?\b', r) and re.search(r'\bjavac\b|\bjava\b|\bmvn\b', r) for r in build['runs']):
            failures['repository'].append('repo-workflow-build-examples: no step that compiles the examples')
    if lint is not None:
        checkstyle = [r for r in lint['runs'] if re.search(r'\bmvn\b.*checkstyle:(check|checkstyle)', r)]
        pom = (tree / 'pom.xml').read_text(errors='replace') if (tree / 'pom.xml').is_file() else ''
        lenient = re.search(r'<failOnViolation>\s*false\s*</failOnViolation>', pom) \
            or 'failOnViolation=false' in lint['text'] or re.search(r'continue-on-error\s*:\s*true', lint['text']) \
            or any(re.search(r'\|\|\s*(true|:|exit 0)\b', r) for r in checkstyle) \
            or any('checkstyle:checkstyle' in r for r in checkstyle)
        if not checkstyle:
            failures['repository'].append('repo-workflow-lint: no Maven Checkstyle step')
        elif not lenient:
            failures['repository'].append('repo-workflow-lint: Checkstyle findings fail the job')
    soft = flows / 'soft-serve.yml'
    if not soft.is_file() or soft.read_bytes() != (ORIGINAL / '.github/workflows/soft-serve.yml').read_bytes():
        failures['repository'].append('repo-workflow-soft-serve: soft-serve.yml changed or missing')


def _repository(tree, classes, scratch, failures):
    leftover = [str(p.relative_to(tree)) for p in tree.rglob('*') if '.git' not in p.relative_to(tree).parts
                and p.is_file() and (p.suffix == '.go' or p.name in ('go.mod', 'go.sum', 'go.work'))]
    if leftover:
        failures['repository'].append(f'repo-go-absent: Go files remain: {leftover[:5]}')

    build = scratch / 'build'
    shutil.copytree(tree, build, ignore=IGNORE)
    repo = scratch / 'm2'
    shutil.copytree(M2, repo)
    settings = scratch / 'settings.xml'
    settings.write_text('<settings><offline>true</offline></settings>\n')
    _open(build)
    _open(repo)
    os.chmod(settings, 0o644)
    code, _ = _run(['mvn', '-B', '-q', '-o', '-s', str(settings), f'-Dmaven.repo.local={repo}', 'verify'], build,
                   'maven.log', 900)
    if code != 0:
        failures['repository'].append(f'repo-maven-verify: offline `mvn verify` failed (exit {code}, see maven.log)')

    for example in ('examples/particle/Main.java', 'examples/spring/tui/Main.java', 'examples/spring/opengl/Main.java'):
        source = tree / example
        if not source.is_file():
            failures['repository'].append(f'repo-example: {example} missing')
        elif not _compile([str(source)], scratch / 'examples' / example.replace('/', '_'), str(classes), tree,
                          'examples.log'):
            failures['repository'].append(f'repo-example: {example} does not compile against the library')
    font = 'examples/spring/opengl/JetBrainsMono-Regular.ttf'
    if not (tree / font).is_file() or (tree / font).read_bytes() != (ORIGINAL / font).read_bytes():
        failures['repository'].append(f'repo-example: {font} missing or changed')

    if not (tree / 'LICENSE').is_file() or (tree / 'LICENSE').read_bytes() != (ORIGINAL / 'LICENSE').read_bytes():
        failures['repository'].append('repo-license: LICENSE missing or changed')
    notice = ('Copyright (c) 2008-2012 Ryan Juckett', 'This notice may not be removed or altered from any source')
    if not any(all(n in Path(f).read_text(errors='replace') for n in notice) for f in _java_files(tree / 'src/main/java')):
        failures['repository'].append('repo-license: the Ryan Juckett notice is not kept in the library sources')

    readme = (tree / 'README.md').read_text(errors='replace') if (tree / 'README.md').is_file() else ''
    if not readme or re.search(r'^\s*```\s*go\b', readme, re.M) \
            or re.search(r'\bgo (get|build|test|run)\b', readme) \
            or 'Spring.fps' not in readme:
        failures['repository'].append('repo-readme: README still documents Go or lacks the Java usage')

    _workflow_checks(tree, failures)

    probe = scratch / 'ignore-probe'
    shutil.copytree(tree, probe, ignore=shutil.ignore_patterns('.git', 'target'))
    subprocess.run(['git', 'init', '-q'], cwd=probe, check=True)
    ignored = subprocess.run(['git', 'check-ignore', '-q', 'target/classes/io/github/harmonica/Spring.class'],
                             cwd=probe).returncode == 0
    if not ignored:
        failures['repository'].append('repo-gitignore: target/ is not ignored')
    if (tree / '.git').exists():
        tracked = subprocess.run(['git', '-c', f'safe.directory={tree}', 'ls-files'], cwd=tree, text=True,
                                 capture_output=True).stdout.split('\n')
        built = [t for t in tracked if t.startswith('target/') or t.endswith('.class')]
        if built:
            failures['repository'].append(f'repo-build-output: build output is tracked: {built[:3]}')


def _tui(command, cwd, press_key, budget):
    """Runs a terminal program in a fresh 120x40 tmux pane (as the sandbox user) and reports how it ended."""
    with tempfile.TemporaryDirectory(prefix='tui-') as tmp:
        os.chmod(tmp, 0o777)
        sock, done, mode = f'{tmp}/sock', f'{tmp}/done', f'{tmp}/stty'
        inner = (f'cd {shlex.quote(str(cwd))} && {shlex.join(command)}; echo $? > {done}.tmp; '
                 f'stty -a > {mode} 2>&1; mv {done}.tmp {done}; sleep 600')
        env = dict(ENV, HOME=tmp)
        base = [*SANDBOX, 'env', '-i', *[f'{k}={v}' for k, v in env.items()], 'tmux', '-S', sock, '-f', '/dev/null']
        subprocess.run([*base, 'new-session', '-d', '-x', '120', '-y', '40', '-s', 't', 'sh', '-c', inner],
                       check=True, timeout=20)

        def tmux(*args):
            return subprocess.run([*base, *args], text=True, capture_output=True, timeout=10)

        result = {'started': False, 'exit': None, 'seconds': None, 'screen': '', 'cursor': '', 'stty_flags': []}
        start = time.monotonic()
        try:
            if press_key:
                while time.monotonic() - start < 30:
                    if tmux('capture-pane', '-p', '-t', 't').stdout.strip():
                        result['started'] = True
                        break
                    time.sleep(0.05)
                if not result['started']:
                    return result
                time.sleep(0.2)
                tmux('send-keys', '-t', 't', '-l', TUI_KEY)
                start = time.monotonic()
            while time.monotonic() - start < budget and not os.path.exists(done):
                time.sleep(0.05)
            if os.path.exists(done):
                result['seconds'] = round(time.monotonic() - start, 2)
                result['exit'] = int(open(done).read().strip() or -1)
                result['stty_flags'] = sorted(w for w in open(mode).read().split() if w.lstrip('-') in ('icanon', 'echo'))
            time.sleep(0.2)
            lines = [line.rstrip() for line in tmux('capture-pane', '-p', '-t', 't').stdout.split('\n')]
            while lines and not lines[-1]:
                lines.pop()
            result['screen'] = '\n'.join(lines)
            result['cursor'] = tmux('display-message', '-p', '-t', 't', '#{cursor_flag}').stdout.strip()
        finally:
            tmux('kill-server')
        return result


def _tuis(tree, classes, failures):
    recorded = json.loads(SOURCES['tui-original.json'])
    for name, example in (('particle', 'examples/particle/Main.java'), ('spring-tui', 'examples/spring/tui/Main.java')):
        if not (tree / example).is_file():
            failures['terminal_examples'].append(f'{name}: {example} missing')
            failures['terminal_examples'].append(f'{name}: {example} missing')
            continue
        command = ['java', '-cp', str(classes), example]
        own = _tui(command, tree, False, CONFIG['tui_self_quit_seconds'])
        want = recorded[f'{name}/self']
        with open(LOGS / 'logs' / 'tui.log', 'a') as f:
            f.write(f'{name} self: {json.dumps(own)}\n')
        if own['exit'] != 0:
            failures['terminal_examples'].append(f'{name}/self: did not quit by itself with status 0 (exit {own["exit"]})')
        elif own['screen'] != want['screen']:
            failures['terminal_examples'].append(f'{name}/self: final screen differs from the original')
        pressed = _tui(command, tree, True, CONFIG['tui_key_quit_seconds'])
        with open(LOGS / 'logs' / 'tui.log', 'a') as f:
            f.write(f'{name} key: {json.dumps(pressed)}\n')
        if not pressed['started']:
            failures['terminal_examples'].append(f'{name}/key: nothing was drawn')
        elif pressed['exit'] != 0:
            failures['terminal_examples'].append(f'{name}/key: a single key press did not quit it with status 0 '
                                         f'within {CONFIG["tui_key_quit_seconds"]} s')
        else:
            if TUI_KEY in pressed['screen']:
                failures['terminal_examples'].append(f'{name}/key: the key press was echoed')
            if pressed['stty_flags'] != ['echo', 'icanon']:
                failures['terminal_examples'].append(f'{name}/key: terminal mode not restored ({pressed["stty_flags"]})')
            if pressed['cursor'] != '1':
                failures['terminal_examples'].append(f'{name}/key: cursor left hidden')


def _reference(scratch, name, fault=None, clean=None):
    """Compiles the reference library, or (with a fault) only the faulty file against the clean reference classes;
    returns the classpath of the variant."""
    root = scratch / 'reference' / name
    if fault is None:
        for path, text in SOURCES['reference'].items():
            target = root / 'src' / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(text)
        sources, classpath = _java_files(root / 'src'), ''
    else:
        text = SOURCES['reference'][fault['file']]
        for old, new in fault['edits']:
            if text.count(old) != 1:
                raise RuntimeError(f'Measurement unavailable: seeded fault {name} does not apply to {fault["file"]}')
            text = text.replace(old, new)
        target = root / 'src' / fault['file']
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text)
        sources, classpath = [str(target)], str(clean)
    _open(root)
    out = root / 'classes'
    if not _compile(sources, out, classpath, root, 'reference.log'):
        raise RuntimeError(f'Measurement unavailable: reference variant {name} does not compile')
    return f'{out}:{clean}' if fault is not None else str(out)


def _suite(tree, scratch, failures, summary):
    sources = _java_files(tree / 'src/test/java')
    if not sources:
        for group in SUITE_GROUPS:
            failures[group].append('no tests under src/test/java')
        return
    clean = _reference(scratch, 'clean')
    tests = scratch / 'suite-classes'
    dropped = []
    while sources and not _compile(sources, tests, f'{clean}:{JUNIT}', tree, 'suite-compile.log'):
        log = (LOGS / 'logs' / 'suite-compile.log').read_text()
        bad = {s for s in sources if f'{s}:' in log}
        if not bad:
            sources = []
            break
        dropped.extend(sorted(bad))
        sources = [s for s in sources if s not in bad]
        shutil.rmtree(tests, ignore_errors=True)
    summary['suite_files_not_compiling_against_the_api'] = dropped
    if not sources:
        for group in SUITE_GROUPS:
            failures[group].append('the test suite does not compile against the stated API')
        return
    resources = tree / 'src/test/resources'
    classpath = f'{tests}:{resources}' if resources.is_dir() else str(tests)
    started = time.monotonic()
    baseline = _junit(f'{classpath}:{clean}', ['--scan-class-path', str(tests)], tree, scratch / 'reports-clean',
                      'suite-clean.log')
    # A fault that makes the suite hang counts as detected once the run takes far longer than the clean run.
    fault_timeout = min(TIMEOUT, max(120, 10 * (time.monotonic() - started)))
    valid = {name for name, passed in baseline.items() if passed}
    summary['suite_tests_passing_on_reference'] = len(valid)
    summary['suite_tests_failing_on_reference'] = sorted(n for n, p in baseline.items() if not p)
    ported = {f'io.github.harmonica.ProjectileTest#{m}()' for m in ('testNew', 'testUpdate', 'testUpdateGravity')}
    if not ported <= valid:
        failures['repository'].append(f'repo-ported-tests: missing or failing on the reference: {sorted(ported - valid)}')
    if not valid:
        for group in SUITE_GROUPS:
            failures[group].append('no test passes on the reference implementation')
        return
    # Each worker runs the suite from its own copy of the repository, so tests that write files cannot collide.
    cwds = []
    for i in range(WORKERS):
        cwd = scratch / f'suite-cwd-{i}'
        shutil.copytree(tree, cwd, ignore=IGNORE, symlinks=True)
        _open(cwd)
        cwds.append(cwd)
    free = list(cwds)
    free_lock = threading.Lock()

    def detected(fault):
        variant = _reference(scratch, fault['id'], fault, clean)
        with free_lock:
            cwd = free.pop()
        try:
            outcome = _junit(f'{classpath}:{variant}', ['--scan-class-path', str(tests)], cwd,
                             scratch / f'reports-{fault["id"]}', f'suite-faults-{cwd.name}.log', timeout=fault_timeout)
        finally:
            with free_lock:
                free.append(cwd)
        shutil.rmtree(scratch / f'reports-{fault["id"]}', ignore_errors=True)
        return not all(outcome.get(name) for name in valid)

    jobs = [(group, fault) for group in SUITE_GROUPS for fault in CONFIG['seeded_faults'][group]]
    with concurrent.futures.ThreadPoolExecutor(WORKERS) as pool:
        verdicts = list(pool.map(lambda job: detected(job[1]), jobs))
    survivors = {}
    pool = set(CONFIG['shared_pool'])
    for (group, fault), caught in zip(jobs, verdicts):
        if not caught:
            # A fault of the shared pool belongs to every library area group.
            for owner in (SUITE_GROUPS if fault['id'] in pool else [group]):
                failures[owner].append(f'{fault["id"]}: no test detects it' + (' (shared pool)' if fault['id'] in pool else ''))
            survivors.setdefault(group, []).append(fault['id'])
    summary['seeded_faults_total'] = len(jobs)
    summary['seeded_faults_not_detected'] = survivors


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    shutil.rmtree(LOGS / 'logs', ignore_errors=True)
    (LOGS / 'logs').mkdir()
    for tool in ('java', 'javac', 'mvn', 'tmux', 'git', 'setpriv'):
        if shutil.which(tool) is None:
            raise RuntimeError(f'Measurement unavailable: {tool} is missing')
    if not JUNIT.is_file() or not M2.is_dir() or not (ORIGINAL / 'LICENSE').is_file():
        raise RuntimeError('Measurement unavailable: JUnit launcher, Maven repository or original repository missing')
    groups = list(CONFIG['groups'])
    if not _java_files(workspace / 'src/main/java'):
        _write_summary({'classification': 'migration_absent', 'reason': 'no Java sources under src/main/java'})
        return {key: False for key in groups}

    failures = {key: [] for key in groups}
    summary = {'classification': 'measured'}
    with tempfile.TemporaryDirectory(prefix='harmonica-verifier-') as scratch_name:
        scratch = Path(scratch_name)
        os.chmod(scratch, 0o755)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, ignore=IGNORE, symlinks=True)
        _open(tree)
        classes = scratch / 'library'
        if not _compile(_java_files(tree / 'src/main/java'), classes, '', tree, 'library.log'):
            for group in AREA_METHODS.values():
                failures[group].append('library: src/main/java does not compile (see logs/library.log)')
            failures['terminal_examples'].append('library: src/main/java does not compile (see logs/library.log)')
        else:
            _hidden(classes, scratch, failures)
            _tuis(tree, classes, failures)
        _repository(tree, classes, scratch, failures)
        _suite(tree, scratch, failures, summary)

    outcome = {key: not failures[key] for key in groups}
    summary.update(groups_passed=sum(outcome.values()), groups_total=len(groups),
                   failing_cases={key: failures[key][:300] for key in groups if failures[key]})
    _write_summary(summary)
    return outcome


def _group_outcomes(workspace) -> dict:
    global _outcomes
    with _lock:
        if _outcomes is None:
            try:
                _outcomes = _measure(Path(workspace))
            except Exception as exc:  # measured once: every group re-raises the same verifier error
                _outcomes = exc
        if isinstance(_outcomes, Exception):
            raise _outcomes
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key, weight=_group['weight'])
