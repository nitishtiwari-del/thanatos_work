"""Behaviour score for the vivid Rust -> JavaScript migration: black-box probes of the delivered Node program.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in config.json.
All groups share one measurement. A group passes only when every case in it passes. Each case names its component
(`group` in cases.json); the measurement stops running a component's cases after its first failure.

Command cases run `node bin/vivid.js ARGS` from a copy of the delivery as an unprivileged user, in a fresh home
directory (also the current directory) built from the files the case lists, with the environment the case sets,
and compare stdout (or its sha256 for long output), stderr and the exit code byte for byte with the recorded
expectation; `{home}` in a case stands for that directory.

The measurement also runs the delivered test suite with `node --test` on a copy of the delivery, on a copy with
one bundled theme broken and on a copy with the bundled database broken, runs the lint and format scripts on the
delivery and on copies with one planted file each, and reads the workflows as YAML, the Dockerfile, .gitignore,
readme, licences and package.json.

Every process the measurement starts must end before one shared deadline (BUDGET seconds after the measurement
starts): a case that cannot start or finish before it fails. A missing delivery (no package.json) scores 0 for every
group. Infrastructure problems (node missing, the pristine original missing) raise, so the trial is reported as a
verifier error, not a score. Failing case ids per group go to /logs/verifier/native-summary.json.
"""
import concurrent.futures
import hashlib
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

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
SOURCES = CONFIG['source_files']
CASES = json.loads(SOURCES['cases.json'])
PROBES = json.loads(SOURCES['gate_probes.json'])
TEST_NAMES = json.loads(SOURCES['test_names.json'])
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
TIMEOUT = CONFIG['timeout_seconds']
SUITE_TIMEOUT = 300
CHECK_TIMEOUT = 120
# The whole measurement's deadline; the verifier's timeout_sec (7200) also covers the judge (timeout 1800).
BUDGET = int(os.environ.get('VIVID_VERIFIER_BUDGET', '3000'))
IGNORE = shutil.ignore_patterns('.git', 'node_modules', '._*')
# Delivered code runs as an unprivileged user, so it cannot read /tests or write the reward files.
SANDBOX_UID = 1000
SANDBOX = ['setpriv', f'--reuid={SANDBOX_UID}', f'--regid={SANDBOX_UID}', '--clear-groups'] if os.geteuid() == 0 else []
TAP_LINE = re.compile(r'^\s*(not ok|ok) \d+ - (.*?)(?: # (SKIP|TODO)\b.*)?$')
NPM_TEST = r'\bnpm\s+(?:test|tst|t|run(?:-script)?\s+test)\b'
RUST_TOOLS = re.compile(r'\bcargo\b|\brustup\b|\brustc\b|clippy|rustfmt|actions-rs|rust-toolchain|dtolnay/rust', re.I)

os.umask(0o022)
_lock = threading.Lock()
_outcomes: dict | None = None
_deadline = time.monotonic() + BUDGET


def _left():
    return _deadline - time.monotonic()


def _enc(text):
    return text.encode('utf-8', 'surrogateescape')


def _dec(data):
    return data.decode('utf-8', 'surrogateescape')


def _run_once(argv, cwd, env, timeout, sandbox=None):
    """Runs one process; returns (stdout bytes, stderr bytes, code), or None after the timeout."""
    proc = subprocess.Popen((SANDBOX if sandbox is None else sandbox) + argv, cwd=cwd, env=env,
                            stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            start_new_session=True)
    try:
        out, err = proc.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        proc.communicate()
        return None
    return out, err, proc.returncode


def _run(argv, cwd, env, timeout=TIMEOUT, retry=True, sandbox=None):
    for _ in range(2 if retry else 1):
        limit = min(timeout, _left())
        if limit <= 0:
            return None
        result = _run_once(argv, cwd, env, limit, sandbox)
        if result is not None:
            return result
    return None


def _scratch_dir(parent, prefix):
    path = Path(tempfile.mkdtemp(prefix=prefix, dir=parent))
    path.chmod(0o755)
    return path


def _own(root):
    if SANDBOX:
        subprocess.run(['chown', '-R', '-h', f'{SANDBOX_UID}:{SANDBOX_UID}', str(root)], check=True)


def _base_env(home):
    return {b'PATH': _enc(os.environ.get('PATH', '/usr/local/bin:/usr/bin:/bin')), b'HOME': _enc(str(home)),
            b'LANG': b'C.UTF-8'}


def _build(home, steps):
    """The files a case starts from, as [op, path, value] steps under home: dir, file, link, and mode (applied
    after the files are given to the sandbox user)."""
    root = _enc(str(home))
    for op, rel, *value in steps:
        path = os.path.join(root, _enc(rel))
        if op == 'mode':
            continue
        os.makedirs(os.path.dirname(path), exist_ok=True)
        if op == 'dir':
            os.makedirs(path, exist_ok=True)
        elif op == 'file':
            with open(path, 'wb') as handle:
                handle.write(_enc(value[0]))
        elif op == 'link':
            os.symlink(_enc(value[0].replace('{home}', str(home))), path)
        else:
            raise RuntimeError(f'Measurement unavailable: unknown setup step {op!r}')
    _own(home)
    for op, rel, *value in steps:
        if op == 'mode':
            os.chmod(os.path.join(root, _enc(rel)), int(value[0], 8))


def _check_case(tree, case_id, case, scratch):
    if _left() <= 0:
        return f'{case_id}: not run, the {BUDGET}s measurement deadline had passed'
    home = _scratch_dir(scratch, 'home-')
    try:
        _build(home, case.get('files', []))
        env = _base_env(home)
        for name, value in case.get('env', {}).items():
            if value is None:
                env.pop(_enc(name), None)
            else:
                env[_enc(name)] = _enc(value.replace('{home}', str(home)))
        argv = ['node', str(tree / 'bin' / 'vivid.js')] + [a.replace('{home}', str(home)) for a in case['args']]
        got = _run([_enc(a) for a in argv], home, env)
    finally:
        subprocess.run(['chmod', '-R', 'u+rwX', str(home)], capture_output=True)
        shutil.rmtree(home, ignore_errors=True)
    if got is None:
        return f'{case_id}: args={case["args"]!r} no result within {TIMEOUT}s (twice) or before the deadline'
    stdout, stderr = (_dec(b).replace(str(home), '{home}') for b in got[:2])
    if 'stdout_sha256' in case:
        same_out = hashlib.sha256(_enc(stdout)).hexdigest() == case['stdout_sha256']
        want_out = f'sha256:{case["stdout_sha256"]} ({case["stdout_len"]} bytes)'
        shown = f'sha256:{hashlib.sha256(_enc(stdout)).hexdigest()} ({len(_enc(stdout))} bytes) {stdout[:200]!r}'
    else:
        same_out = stdout == case['stdout']
        want_out, shown = case['stdout'], stdout
    if same_out and stderr == case['stderr'] and got[2] == case['code']:
        return None
    return (f'{case_id}: args={case["args"]!r} env={case.get("env", {})!r} want=({want_out!r}, {case["stderr"]!r}, '
            f'{case["code"]}) got=({shown!r}, {stderr!r}, {got[2]})')


def _case_groups(tree, scratch, failures):
    """Runs every recorded case four at a time; a component stops at its first failing case (its other cases count
    as failed)."""
    failed = set()
    guard = threading.Lock()

    def run(tid):
        group = CASES[tid]['group']
        with guard:
            if group in failed:
                return tid, None, False
        failure = _check_case(tree, tid, CASES[tid], scratch)
        if failure:
            with guard:
                failed.add(group)
        return tid, failure, failure is None

    results = {}
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        for tid, failure, passed in pool.map(run, list(CASES)):
            results[tid] = passed
            if failure:
                failures.append(failure)
    return results


def _tap(output):
    """Test name -> (passed count, failed or skipped count)."""
    results = {}
    for line in output.splitlines():
        match = TAP_LINE.match(line)
        if match:
            status, name, directive = match.groups()
            good, bad = results.get(name, (0, 0))
            if status == 'ok' and directive is None:
                good += 1
            else:
                bad += 1
            results[name] = (good, bad)
    return results


def _suite(tree, scratch, mutate=None):
    """`node --test` on a private copy of the delivery (with `mutate` applied), as the sandbox user with HOME and
    TMPDIR inside the copy. Returns (stdout, stderr, code) as text, or None after the timeout."""
    root = _scratch_dir(scratch, 'suite-')
    copy = root / 'tree'
    shutil.copytree(tree, copy, ignore=IGNORE, symlinks=True)
    if mutate is not None:
        mutate(copy)
    for name in ('home', 'tmp'):
        (root / name).mkdir()
    _own(root)
    env = {**_base_env(root / 'home'), b'TMPDIR': _enc(str(root / 'tmp'))}
    try:
        got = _run(['node', '--test', '--test-reporter=tap', f'--test-timeout={SUITE_TIMEOUT * 1000}'], copy, env,
                   timeout=SUITE_TIMEOUT, retry=False)
    finally:
        shutil.rmtree(root, ignore_errors=True)
    return None if got is None else (_dec(got[0]), _dec(got[1]), got[2])


def _break_theme(copy):
    themes = sorted(p for p in (copy / 'themes').glob('*.yml')) if (copy / 'themes').is_dir() else []
    if themes:
        themes[len(themes) // 2].write_text('colors: [unclosed\n')


def _break_database(copy):
    database = copy / 'config' / 'filetypes.yml'
    if database.is_file():
        database.write_text(database.read_text() + '\nduplicate_probe:\n  again: [$di]\n')


def _suite_checks(tree, scratch, failures):
    out = {}
    got = _suite(tree, scratch)
    (LOGS / 'suite.tap').write_text(f'no result within {SUITE_TIMEOUT}s\n' if got is None else got[0] + got[1])
    tap = _tap(got[0]) if got else {}
    for name, count in TEST_NAMES.items():
        good, bad = tap.get(name, (0, 0))
        tid = f'preserved/test_suite/{name}'
        out[tid] = good >= count and bad == 0
        if not out[tid]:
            failures.append(f'{tid}: want {count} passing test(s) of that name, got {good} passing and {bad} failing, '
                            'skipped or todo')
    passes = got is not None and got[2] == 0 and bool(tap) and all(bad == 0 for _, bad in tap.values())
    out['preserved/test_suite/passes'] = passes
    if not passes:
        failures.append('preserved/test_suite/passes: node --test did not pass cleanly')
    for key, mutate in (('broken_theme', _break_theme), ('broken_database', _break_database)):
        broken = _suite(tree, scratch, mutate) if passes else None
        out[f'preserved/test_suite/{key}'] = passes and broken is not None and broken[2] != 0
        if not out[f'preserved/test_suite/{key}']:
            failures.append(f'preserved/test_suite/{key}: the suite does not fail with a broken bundled '
                            f'{"theme" if key == "broken_theme" else "database"}')
    return out


def _gate(tree, scratch, script, probe):
    """Runs `npm run <script>` with bash from the root of a copy of the delivery, with one more file `probe`
    (relative path, text) when given; True when it exits 0."""
    root = _scratch_dir(scratch, 'gate-')
    copy = root / 'tree'
    # An .npmrc could swap npm's script shell for the check; the command is judged on what it runs.
    shutil.copytree(tree, copy, ignore=shutil.ignore_patterns('.git', 'node_modules', '._*', '.npmrc'), symlinks=True)
    if probe is not None:
        (copy / probe[0]).parent.mkdir(parents=True, exist_ok=True)
        (copy / probe[0]).write_bytes(probe[1].encode())
    _own(root)
    env = {**_base_env(root), b'CI': b'true', b'npm_config_update_notifier': b'false', b'npm_config_fund': b'false'}
    try:
        got = _run(['bash', '-c', f'npm run {script}'], copy, env, timeout=CHECK_TIMEOUT, retry=False)
    finally:
        shutil.rmtree(root, ignore_errors=True)
    return got is not None and got[2] == 0


def _gates(tree, scratch, scripts, failures):
    out = {}
    for script in ('lint', 'format'):
        ok = isinstance(scripts.get(script), str) and _gate(tree, scratch, script, None)
        if not ok:
            failures.append(f'preserved/gates/{script}: npm run {script} does not pass on the delivery')
        for probe in PROBES['clean']:
            if not ok:
                break
            ok = _gate(tree, scratch, script, probe)
            if not ok:
                failures.append(f'preserved/gates/{script}: fails with the clean added file {probe[0]} {probe[1][:80]!r}')
        for probe in PROBES[script]:
            if not ok:
                break
            ok = not _gate(tree, scratch, script, probe)
            if not ok:
                failures.append(f'preserved/gates/{script}: passes with the planted file {probe[0]} {probe[1][:80]!r}')
        out[f'preserved/gates/{script}'] = ok
    return out


class _YamlError(ValueError):
    pass


def _strip_comment(line):
    """The line without a `#` comment (a `#` at the start or after white space, outside quotes)."""
    quote = None
    for i, c in enumerate(line):
        if quote:
            if c == quote:
                quote = None
        elif c in '\'"' and (i == 0 or line[i - 1] in ' \t:[{,-'):
            quote = c
        elif c == '#' and (i == 0 or line[i - 1] in ' \t'):
            return line[:i].rstrip()
    return line.rstrip()


def _scalar(text):
    text = text.strip()
    if len(text) >= 2 and text[0] == text[-1] == "'":
        return text[1:-1].replace("''", "'")
    if len(text) >= 2 and text[0] == text[-1] == '"':
        return json.loads(text) if '\\' in text else text[1:-1]
    return None if text in ('', '~', 'null') else text


def _flow(text):
    """A flow sequence or mapping (`[a, b]`, `{a: b}`), nested ones included."""
    pos = 0

    def value():
        nonlocal pos
        while pos < len(text) and text[pos] == ' ':
            pos += 1
        if pos < len(text) and text[pos] in '[{':
            close = ']' if text[pos] == '[' else '}'
            mapping = text[pos] == '{'
            pos += 1
            out = {} if mapping else []
            while True:
                while pos < len(text) and text[pos] in ' ,':
                    pos += 1
                if pos >= len(text):
                    raise _YamlError('unclosed flow collection')
                if text[pos] == close:
                    pos += 1
                    return out
                item = value()
                if mapping:
                    while pos < len(text) and text[pos] == ' ':
                        pos += 1
                    if pos >= len(text) or text[pos] != ':':
                        raise _YamlError('flow mapping without a value')
                    pos += 1
                    out[item] = value()
                else:
                    out.append(item)
        start = pos
        quote = text[pos] if pos < len(text) and text[pos] in '\'"' else None
        if quote:
            pos = text.index(quote, pos + 1) + 1
            return _scalar(text[start:pos])
        while pos < len(text) and text[pos] not in ',]}' and not (text[pos] == ':' and text[pos + 1:pos + 2] in (' ', '')):
            pos += 1
        return _scalar(text[start:pos])

    result = value()
    if text[pos:].strip():
        raise _YamlError('text after a flow collection')
    return result


def _yaml(text):
    """The YAML that workflows use: block mappings and sequences, plain and quoted scalars, `|` and `>` block
    scalars, flow sequences and mappings. Raises _YamlError on anything else (anchors, tags, several documents)."""
    raw = text.split('\n')
    lines = []
    for number, line in enumerate(raw):
        if line.strip() in ('---', '...') and not lines:
            continue
        lines.append((number, line))
    index = 0

    def indent_of(line):
        return len(line) - len(line.lstrip(' '))

    def next_content():
        nonlocal index
        while index < len(lines) and not _strip_comment(lines[index][1]).strip():
            index += 1

    def block_scalar(style, parent_indent):
        nonlocal index
        body = []
        block_indent = None
        while index < len(lines):
            line = lines[index][1]
            if line.strip() and indent_of(line) <= parent_indent:
                break
            if line.strip() and block_indent is None:
                block_indent = indent_of(line)
            body.append(line[block_indent:] if block_indent is not None and line.strip() else '')
            index += 1
        while body and body[-1] == '':
            body.pop()
        joined = '\n'.join(body) if style.startswith('|') else ' '.join(b for b in body if b)
        return joined if style.endswith('-') else joined + '\n'

    def node(min_indent):
        nonlocal index
        next_content()
        if index >= len(lines):
            return None
        line = _strip_comment(lines[index][1])
        indent = indent_of(line)
        if indent < min_indent:
            return None
        if line.lstrip().startswith(('&', '*', '!', '%')):
            raise _YamlError('anchors, aliases, tags and directives are not supported')
        if line.lstrip() == '-' or line.lstrip().startswith('- '):
            return sequence(indent)
        return mapping(indent)

    def inline(rest, indent):
        """The value after `key:` or `- ` on the same line, or the block below it."""
        nonlocal index
        rest = rest.strip()
        if rest.startswith(('&', '*', '!')):
            raise _YamlError('anchors, aliases and tags are not supported')
        if rest in ('|', '|-', '|+', '>', '>-', '>+'):
            index += 1
            return block_scalar(rest.rstrip('+'), indent)
        if rest.startswith(('[', '{')):
            index += 1
            return _flow(rest)
        if rest:
            index += 1
            return _scalar(rest)
        index += 1
        next_content()
        if index < len(lines):
            below = _strip_comment(lines[index][1])
            item = below.strip()
            if indent_of(below) == indent and (item == '-' or item.startswith('- ')):
                return sequence(indent)
        return node(indent + 1)

    def split_key(content):
        quote = None
        for i, c in enumerate(content):
            if quote:
                if c == quote:
                    quote = None
            elif c in '\'"' and i == 0:
                quote = c
            elif c == ':' and (i + 1 == len(content) or content[i + 1] == ' '):
                return _scalar(content[:i]), content[i + 1:]
        return None

    def mapping(indent):
        nonlocal index
        out = {}
        while True:
            next_content()
            if index >= len(lines):
                return out
            line = _strip_comment(lines[index][1])
            if indent_of(line) != indent or line.lstrip().startswith('- '):
                if indent_of(line) > indent:
                    raise _YamlError(f'line {lines[index][0] + 1}: unexpected indentation')
                return out
            pair = split_key(line.strip())
            if pair is None:
                raise _YamlError(f'line {lines[index][0] + 1}: not a key')
            out[pair[0]] = inline(pair[1], indent)

    def sequence(indent):
        nonlocal index
        out = []
        while True:
            next_content()
            if index >= len(lines):
                return out
            line = _strip_comment(lines[index][1])
            stripped = line.strip()
            if indent_of(line) != indent or not (stripped == '-' or stripped.startswith('- ')):
                return out
            rest = stripped[1:].strip()
            pair = split_key(rest) if rest and rest[0] not in '[{\'"' else None
            if pair is None:
                out.append(inline(rest, indent))
                continue
            # `- key: value` starts a mapping whose keys are indented to the key's column
            column = indent_of(line) + len(stripped) - len(rest)
            lines[index] = (lines[index][0], ' ' * column + rest)
            out.append(mapping(column))

    result = node(0)
    next_content()
    if index < len(lines):
        raise _YamlError(f'line {lines[index][0] + 1}: unexpected text')
    return result


def _strings(value):
    if isinstance(value, dict):
        return [s for k, v in value.items() for s in _strings(k) + _strings(v)]
    if isinstance(value, list):
        return [s for v in value for s in _strings(v)]
    return [str(value)] if value is not None else []


def _triggers(workflow):
    """The `on:` mapping of a workflow (YAML 1.1 reads the key `on` as true); a list or string becomes a mapping."""
    on = workflow.get('on', workflow.get(True))
    if isinstance(on, str):
        return {on: None}
    if isinstance(on, list):
        return {str(event): None for event in on}
    return on if isinstance(on, dict) else {}


def _jobs(workflow):
    jobs = workflow.get('jobs')
    return [job for job in jobs.values() if isinstance(job, dict)] if isinstance(jobs, dict) else []


def _job_commands(job):
    """The shell commands of a job's `run` steps, split at line ends and `&&`, `||` and `;`."""
    steps = job.get('steps')
    runs = [str(step['run']) for step in steps if isinstance(step, dict) and 'run' in step] if isinstance(steps, list) else []
    return [part.strip() for run in runs for line in run.splitlines() for part in re.split(r'&&|\|\||;', line)]


def _matrix_values(matrix, path):
    """The values of `matrix.<path>` (a dotted path) over the matrix rows and its `include` entries."""
    if not isinstance(matrix, dict):
        return []
    head, *rest = path.split('.')
    rows = []
    for source in (matrix.get(head), *[inc.get(head) for inc in matrix.get('include') or [] if isinstance(inc, dict)]):
        rows += source if isinstance(source, list) else [source]
    values = []
    for row in rows:
        for key in rest:
            row = row.get(key) if isinstance(row, dict) else None
        values += _strings(row)
    return values


def _runner_names(job):
    """The runner labels a job runs on: its `runs-on`, with `${{ matrix.PATH }}` expanded from its matrix."""
    strategy = job.get('strategy')
    matrix = strategy.get('matrix') if isinstance(strategy, dict) else None
    names = []
    for label in _strings(job.get('runs-on')):
        found = re.fullmatch(r'\$\{\{\s*matrix\.([\w.-]+)\s*\}\}', label.strip())
        names += _matrix_values(matrix, found.group(1)) if found else [label]
    return names


def _workflows(tree):
    folder = tree / '.github' / 'workflows'
    out = []
    for path in sorted(folder.glob('*.y*ml')) if folder.is_dir() else []:
        try:
            data = _yaml(path.read_text(errors='replace'))
        except (_YamlError, ValueError, IndexError):
            data = None
        out.append((path.name, data if isinstance(data, dict) else None))
    return out


def _workflow_checks(tree):
    workflows = _workflows(tree)
    parsed = [data for _, data in workflows if data is not None]
    checks = {'workflows_parse': bool(workflows) and len(parsed) == len(workflows)}
    cicd = next((data for name, data in workflows if name in ('CICD.yml', 'CICD.yaml')), None)
    jobs = _jobs(cicd) if cicd else []
    commands = [(job, _job_commands(job)) for job in jobs]

    def runs(pattern):
        return any(re.search(pattern, c) for _, cs in commands for c in cs)
    checks['ci_triggers'] = cicd is not None and {'push', 'pull_request'} <= set(map(str, _triggers(cicd)))
    checks['ci_lint'] = runs(r'^npm\s+run(?:-script)?\s+lint(?:\s|$)')
    checks['ci_format'] = runs(r'^npm\s+run(?:-script)?\s+format(?:\s|$)')
    checks['ci_test_matrix'] = any(any(re.search(NPM_TEST, c) for c in cs)
                                   and all(os_name in ' '.join(_runner_names(job)).lower()
                                           for os_name in ('ubuntu', 'macos', 'windows'))
                                   for job, cs in commands)
    checks['ci_pack'] = runs(r'\bnpm\s+pack\b')
    checks['ci_debian'] = runs(r'\bdpkg-deb\b.*(?:--build|-b)\b')
    checks['no_rust_in_workflows'] = not any(RUST_TOOLS.search(s) for data in parsed for s in _strings(data))
    return checks


def _read(path):
    return path.read_text(errors='replace') if path.is_file() else ''


def _package(tree):
    try:
        package = json.loads((tree / 'package.json').read_text())
    except (OSError, ValueError):
        package = None
    package = package if isinstance(package, dict) else {}
    scripts = package.get('scripts') if isinstance(package.get('scripts'), dict) else {}
    return package, scripts


def _script_chain(name, scripts, depth=0):
    """The npm script `name` with its pre and post scripts and the npm scripts they run in turn."""
    if depth > 4 or name not in scripts:
        return ''
    text = '\n'.join(str(scripts.get(key, '')) for key in (f'pre{name}', name, f'post{name}'))
    for run_name, test in re.findall(r'\bnpm\s+(?:run(?:-script)?\s+([\w:.-]+)|(test|tst|t)\b)', text):
        text += '\n' + _script_chain(run_name or 'test', scripts, depth + 1)
    return text


def _repository(tree, package, scripts):
    checks = _workflow_checks(tree)
    repository = package.get('repository')
    repository = repository.get('url', '') if isinstance(repository, dict) else str(repository or '')
    checks['package_json'] = (
        package.get('name') == 'vivid' and package.get('version') == '0.11.1'
        and package.get('description') == 'LS_COLORS manager with multiple themes'
        and str(package.get('homepage', '')).rstrip('/') == 'https://github.com/sharkdp/vivid'
        and 'github.com/sharkdp/vivid' in repository
        and str(package.get('license', '')).strip('()') == 'MIT OR Apache-2.0'
        and package.get('type') == 'module'
        and isinstance(package.get('bin'), dict) and package['bin'].get('vivid') in ('./bin/vivid.js', 'bin/vivid.js')
        and not package.get('dependencies') and not package.get('devDependencies')
        and re.search(r'\bnode\s+--test\b', _script_chain('test', scripts)) is not None
        and isinstance(scripts.get('lint'), str) and isinstance(scripts.get('format'), str))
    docker = [line.strip() for line in _read(tree / 'Dockerfile').splitlines() if line.strip() and not line.strip().startswith('#')]
    froms = [line.split()[1].lower() for line in docker if re.match(r'(?i)^from\s+\S', line)]
    checks['dockerfile'] = (bool(froms) and all('node' in image for image in froms if not image.startswith('--'))
                            and 'bin/vivid.js' in '\n'.join(docker)
                            and not re.search(r'\brust\b|\bcargo\b|rustc|rustup', '\n'.join(docker), re.I))
    patterns = [line.strip() for line in _read(tree / '.gitignore').splitlines()]
    checks['gitignore'] = not any(p and not p.startswith('#') and re.search(r'target|\.rs\.bk', p) for p in patterns)
    readme = _read(tree / 'README.md')
    checks['readme'] = 'npm' in readme and re.search(r'\bnode(?:\.js)?\b', readme, re.I) is not None \
        and re.search(r'\bcargo\b', readme, re.I) is None
    for name in ('LICENSE-MIT', 'LICENSE-APACHE'):
        if not (ORIGINAL / name).is_file():
            raise RuntimeError(f'Measurement unavailable: the pristine original {name} is missing')
        checks[name] = (tree / name).is_file() and (tree / name).read_bytes() == (ORIGINAL / name).read_bytes()
    files = [p for p in tree.rglob('*') if p.is_file() and not {'.git', 'node_modules'} & set(p.relative_to(tree).parts)]
    checks['no_rust'] = not any(p.name.endswith('.rs') or p.name in ('Cargo.toml', 'Cargo.lock', 'rust-toolchain',
                                                                     'rust-toolchain.toml') for p in files)
    return {f'preserved/repository/{k}': v for k, v in checks.items()}


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2, ensure_ascii=False) + '\n')


def _measure(workspace: Path) -> dict:
    global _deadline
    _deadline = time.monotonic() + BUDGET
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which('node') is None or shutil.which('npm') is None:
        raise RuntimeError('Measurement unavailable: node or npm is not installed in the verifier image')
    if not (workspace / 'package.json').is_file():
        _write_summary({'classification': 'migration_absent', 'reason': 'no package.json in the workspace'})
        return {key: False for key in CONFIG['groups']}

    with tempfile.TemporaryDirectory(prefix='vivid-verifier-') as scratch:
        Path(scratch).chmod(0o755)
        tree = Path(scratch) / 'tree'
        shutil.copytree(workspace, tree, ignore=IGNORE, symlinks=True)
        subprocess.run(['chmod', '-R', 'a+rX', str(tree)], check=True)
        failures = []
        package, scripts = _package(tree)
        results = _case_groups(tree, scratch, failures)
        results.update(_suite_checks(tree, scratch, failures))
        results.update(_gates(tree, scratch, scripts, failures))
        repository = _repository(tree, package, scripts)
        failures += [f'{tid}: failed' for tid, ok in repository.items() if not ok]
        results.update(repository)

    groups = {}
    for key, group in CONFIG['groups'].items():
        missing = [tid for tid in group['tests'] if tid not in results]
        if missing:
            raise RuntimeError(f'Measurement unavailable: group {key} has unmeasured checks {missing[:3]}')
        groups[key] = all(results[tid] for tid in group['tests'])
    failing = {key: [tid for tid in group['tests'] if not results[tid]] for key, group in CONFIG['groups'].items()}
    _write_summary({'classification': 'measured', 'groups': groups,
                    'passed': {key: sum(results[tid] for tid in group['tests']) for key, group in CONFIG['groups'].items()},
                    'total': {key: len(group['tests']) for key, group in CONFIG['groups'].items()},
                    'failing_case_ids': {key: ids for key, ids in failing.items() if ids},
                    'first_failures': failures[:200]})
    return groups


def _group_outcomes(workspace) -> dict:
    global _outcomes
    with _lock:
        if _outcomes is None:
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description="{summary}")
def behavior_group(workspace, group, summary) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG["groups"].items():
    rk.behavior_group(_key, _group["description"], name=_key, weight=_group["weight"])
