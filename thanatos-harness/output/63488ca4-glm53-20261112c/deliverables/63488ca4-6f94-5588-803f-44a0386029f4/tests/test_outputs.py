"""Behaviour score: verifier-owned groups run against the submitted JavaScript port of dotenv-java.

RewardKit imports this file and registers one criterion per group in config.json with the group's weight:
dotenv_project (weight 1) and dotenv_behaviour (weight 4). A group passes only when every check listed for it passes
(case ids, ported_tests# ids and repo_completeness# ids). All checks share one measurement, cached behind a lock:

* case groups: config.json holds cases recorded by running the ORIGINAL Java library (base commit f96c2ec,
  unmodified) on JDK 11 (Temurin 11.0.32) under a UTF-8 locale. Each case lays out a fresh /tmp/dotenv-case with
  work/ (the working directory) and res/ (the only resource root, named by DOTENV_CLASSPATH), then a Node runner
  imports only the package entry named by package.json exports["."], loads with the case's builder options and
  prints what it returned or threw; it is given the inputs only. This file compares the fields the case's category
  grades with the recorded result. Every case of the ten parts of instruction item 4 is a check of
  preserved_behaviour; the case id names its category, so the failing ids show which category broke.
* ported_tests# checks: test/basic.test.js and test/dotenv.test.js must report the 18 and 9 original JUnit test names as
  passing on the submission; every test in them must pass on the reference implementation, on two copies of it
  whose source text differs and on a copy whose entries sets iterate in reverse order (the order is not graded), and
  at least one test must fail for every seeded fault (the reference with one defect
  that an assertion of the original JUnit suite detects).
  The library the tests import is swapped in memory only, on one shared on-disk copy of the delivery, and a guard
  (NODE_OPTIONS --import) keeps the tests call-only (no source reading, no child processes, no fresh realms).
* repo_completeness# checks: repository-level duties read from the delivered tree; the package's test and coverage scripts
  are executed under node and npm shims that record each `node --test` run with a TAP report of its tests.

Delivered code runs as the unprivileged user nobody, in its own session, with a minimal environment: it cannot read
/tests or the recorded results. Every run has its own timeout and all runs share one time budget, so a delivery that
hangs fails the affected checks instead of outlasting the verifier.

A missing migration (no package.json or no JavaScript source) scores 0 for every group; test.sh also scores 0 when
the library matches fewer than half of the load cases. Infrastructure problems (node missing, not running as root, a reference variant that does not
apply) raise RuntimeError, so the trial is reported as a verifier error rather than as a score.
"""
import base64
import json
import os
from pathlib import Path
import re
import secrets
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
CASES = [json.loads(line) for line in CONFIG['cases']]
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
ORIGINAL = Path(os.environ.get('TASK_ORIGINAL', '/opt/original'))
CASE_ROOT = Path('/tmp/dotenv-case')
SANDBOX_USER = 'nobody'
SANDBOX_GROUP = 'nogroup'
SANDBOX_ENV = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'TZ': 'UTC', 'LANG': 'C.UTF-8'}
TAP_LINE = re.compile(r'^\s*(not ok|ok) \d+ - (.*?)(?:\s+#\s*(SKIP|TODO)\b.*)?$', re.I)
STATUS_RANK = {'pass': 0, 'skip': 1, 'todo': 1, 'fail': 2}
JAVA_SUFFIXES = ('.java', '.class', '.jar', '.gradle', '.gradle.kts')
JAVA_FILES = {'pom.xml', 'mvnw', 'mvnw.cmd', 'gradlew', 'gradlew.bat'}
JAVA_DIRS = {'.mvn', '.gradle'}
RUNTIME_DEPENDENCY_FIELDS = ('dependencies', 'optionalDependencies', 'peerDependencies', 'bundleDependencies',
                             'bundledDependencies')
JVM_TOOLING = re.compile(r'(?i)\bmvnw?\b|maven|gradle|setup-java|java-version|temurin|openjdk|\bjdk\b|jacoco'
                         r'|checkstyle|pre-commit-java|JAVA_HOME|pom\.xml|javadoc|sonatype')
README_JAVA = re.compile(r'(?i)<dependency>|<groupId>|io\.github\.cdimascio|implementation\s*[\'"(]'
                         r'|^\s*(?:`{3,}|~{3,})\s*\{?\s*\.?(?:java|xml|groovy|kotlin|gradle)\b', re.M)
NPM_TEST = re.compile(r'(?m)^\s*(?:-\s*)?run:\s*[|>]?[-+]?\s*(?:.*\n\s+)*?.*\bnpm\s+(?:test|t|run(?:-script)?\s+test)\b')

_lock = threading.Lock()
_outcomes: dict | None = None


class _Budget:
    """One time budget for every run of delivered code."""

    def __init__(self, seconds):
        self.deadline = time.monotonic() + seconds

    def timeout(self):
        return min(CONFIG['timeout_seconds'], self.deadline - time.monotonic())


def _kill_sandbox(proc):
    try:
        os.killpg(proc.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    # Also whatever the delivered code started outside its session.
    subprocess.run(['pkill', '-KILL', '-u', SANDBOX_USER], check=False)


def _log(name, argv, rc, out, err):
    with open(LOGS / name, 'a') as log:
        log.write(f'$ {" ".join(map(str, argv))}\n[exit {rc}]\n{out[-20000:]}\n{err[-20000:]}\n')


def _run(argv, cwd, name, budget, env=None, home=None):
    """Runs delivered code as nobody; returns (exit code or None, stdout)."""
    timeout = budget.timeout()
    if timeout <= 0:
        _log(name, argv, None, '', '[verifier] not run: the grading time budget is spent')
        return None, ''
    proc = subprocess.Popen(argv, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, encoding='utf-8',
                            errors='replace', env={**SANDBOX_ENV, 'HOME': str(home or cwd), **(env or {})},
                            user=SANDBOX_USER, group=SANDBOX_GROUP, extra_groups=[], start_new_session=True)
    try:
        out, err = proc.communicate(timeout=timeout)
        rc = proc.returncode
    except subprocess.TimeoutExpired:
        _kill_sandbox(proc)
        out, err = proc.communicate()
        rc = None
        err += f'\n[verifier] timed out after {timeout:.0f}s\n'
    _kill_sandbox(proc)
    _log(name, argv, rc, out, err)
    return rc, out


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _files(root):
    return [p for p in root.rglob('*')
            if p.is_file() and not ({'.git', 'node_modules'} & set(p.relative_to(root).parts))]


def _copy_delivery(src, dst):
    """Copies the delivery without .git, node_modules or special files; symbolic links stay links."""
    def ignore(folder, names):
        skipped = {'.git', 'node_modules'}
        for name in names:
            mode = os.lstat(os.path.join(folder, name)).st_mode
            if not (stat.S_ISDIR(mode) or stat.S_ISREG(mode) or stat.S_ISLNK(mode)):
                skipped.add(name)
        return skipped
    shutil.copytree(src, dst, symlinks=True, ignore=ignore)


def _entry(tree):
    try:
        pkg = json.loads((tree / 'package.json').read_text())
    except (OSError, ValueError):
        return None, {}
    if not isinstance(pkg, dict):
        return None, {}
    entry = pkg.get('exports')
    if isinstance(entry, dict):
        entry = entry.get('.', entry)
        if isinstance(entry, dict):
            entry = entry.get('import', entry.get('default'))
    if not isinstance(entry, str):
        return None, pkg
    path = (tree / entry).resolve()
    return (path if path.is_file() and tree.resolve() in path.parents else None), pkg


# ------------------------------------------------------------------------------------------------ case groups

def _remove_case_root():
    if os.path.lexists(CASE_ROOT):
        subprocess.run(['chmod', '-R', 'u+rwX', str(CASE_ROOT)], check=False)
        shutil.rmtree(CASE_ROOT, ignore_errors=True)
    if os.path.lexists(CASE_ROOT):
        raise RuntimeError(f'Measurement unavailable: cannot reset {CASE_ROOT}')


def _lay_out(case):
    """A fresh case tree owned by nobody: work/ (the working directory) and res/ (the resource root)."""
    _remove_case_root()
    (CASE_ROOT / 'work').mkdir(parents=True)
    (CASE_ROOT / 'res').mkdir()
    modes = []
    for item in case['fs']:
        path = CASE_ROOT / item['path']
        path.parent.mkdir(parents=True, exist_ok=True)
        if item['kind'] == 'file':
            path.write_bytes(base64.b64decode(item['b64']))
        elif item['kind'] == 'dir':
            path.mkdir(parents=True, exist_ok=True)
        elif item['kind'] == 'symlink':
            os.symlink(item['target'], path)
        if 'mode' in item:
            modes.append((path, int(item['mode'], 8)))
    subprocess.run(['chown', '-R', '-h', f'{SANDBOX_USER}:{SANDBOX_GROUP}', str(CASE_ROOT)], check=True)
    for path, mode in sorted(modes, key=lambda m: -len(str(m[0]))):
        os.chmod(path, mode)


def _project(result, grades):
    """The fields of a load result that the case's group grades."""
    if not isinstance(result, dict):
        return None
    if 'err' in result and isinstance(result['err'], dict):
        err = result['err']
        graded_suppressed = 'suppressed' in grades and err.get('name') == 'DotenvException'
        keep = ['name', 'message', 'isDotenv'] + (['suppressed'] if graded_suppressed else [])
        return {'err': {k: err.get(k) for k in keep}}
    ok = result.get('ok')
    if not isinstance(ok, dict):
        return {'other': result}
    if 'api' in grades:
        return {'ok': ok}
    file = ok.get('file')
    if isinstance(file, list):
        file = [row[:2] if isinstance(row, list) else row for row in file]
    return {'ok': {'file': file, 'get': ok.get('get')}}


def _run_cases(entry, scratch, budget, checks):
    probe = scratch / 'case.json'
    runner = scratch / 'observe.mjs'
    runner.write_text(CONFIG['runner_source'])
    os.chmod(runner, 0o644)
    try:
        for case in CASES:
            if entry is None:
                checks[case['id']] = False
                continue
            _lay_out(case)
            probe.write_text(json.dumps({k: case[k] for k in ('opts', 'get', 'def', 'props')}))
            os.chmod(probe, 0o644)
            env = {'DOTENV_CLASSPATH': str(CASE_ROOT / 'res'), **case['env']}
            _, out = _run(['node', str(runner), str(entry), str(probe)], CASE_ROOT / 'work',
                          f'cases-{case["group"]}.log', budget, env)
            observed = None
            for line in reversed(out.split('\n')):
                try:
                    observed = json.loads(line)
                    break
                except ValueError:
                    continue
            grades = case['grades']
            checks[case['id']] = (observed is not None
                                  and _project(observed, grades) == _project(case['expected'], grades))
    finally:
        subprocess.run(['pkill', '-KILL', '-u', SANDBOX_USER], check=False)
        _remove_case_root()


# ------------------------------------------------------------------------------------------------ ported tests

# Three support modules load every ported run; all are written once into scratch (world-readable).
#
# The submitted test file always runs on ONE shared on-disk copy of the delivery, so its cwd, HOME, paths and file
# metadata are identical for every variant: the test cannot tell which variant it is grading. The library the test
# imports is swapped per variant in memory only: DOTENV_VARIANT carries the variant source, the guard registers a
# loader hook that serves it for the entry module URL, and the on-disk entry is left as the submission's own file.
# Reading any source file therefore reveals the submission's constant text, never the variant's, so a seeded fault
# cannot be recognised from disk.
#
# The guard (NODE_OPTIONS --import, active only in a node:test child) enforces the call-only duty against the
# remaining source-text channels: it hides non-native function bodies from Function.prototype.toString (the injected
# variant's functions included), refuses child processes, blocks fresh realms (node:vm and node:worker_threads, which
# would carry an unpatched toString), blocks further loader-hook registration, and throws on any fs read of a
# .js/.mjs/.cjs file under the workspace from the test's own frames (the module loader's own reads, which carry
# node:internal frames, still work). A test that reads source text instead of calling the library errors on the
# reference and loses ported_tests#passes_on_reference.
#
# The harness collects results from the node:test runner's own event stream (run()), never from stdout, so hand
# printed "ok"/"not ok" lines cannot register a test: a name counts as passing only when the runner emitted a
# test:pass for it.
GUARD_SOURCE = r'''import { createRequire, register, syncBuiltinESMExports } from "node:module";
import { pathToFileURL } from "node:url";
const require = createRequire(import.meta.url);
if (process.env.NODE_TEST_CONTEXT) {
  const entryPath = process.env.DOTENV_ENTRY;
  const source = process.env.DOTENV_VARIANT;
  delete process.env.DOTENV_ENTRY;
  delete process.env.DOTENV_VARIANT;
  if (typeof source === "string" && source.length > 0 && entryPath) {
    register(new URL("./dotenv-loader-hook.mjs", import.meta.url),
             { data: { entry: pathToFileURL(entryPath).href, source } });
  }
  const cp = require("node:child_process");
  for (const n of ["exec", "execSync", "execFile", "execFileSync", "spawn", "spawnSync", "fork"]) {
    cp[n] = function () { throw new Error("call-only: the ported tests may not start a process"); };
  }
  const vm = require("node:vm");
  for (const n of Object.keys(vm)) {
    if (typeof vm[n] === "function") vm[n] = function () { throw new Error("call-only: no fresh realm"); };
  }
  try {
    const wt = require("node:worker_threads");
    if (typeof wt.Worker === "function") wt.Worker = function () { throw new Error("call-only: no worker thread"); };
  } catch (e) { void e; }
  const mod = require("node:module");
  mod.register = function () { throw new Error("call-only: no loader hooks"); };
  const fs = require("node:fs");
  const fsp = fs.promises;
  const path = require("node:path");
  const cwd = process.cwd();
  const sep = path.sep;
  const GUARD_BASE = import.meta.url.split("/").pop();
  const BLOCK = new Set([".js", ".mjs", ".cjs"]);
  const ALLOW = new Set(["test/basic.test.js", "test/dotenv.test.js"].map((f) => path.resolve(cwd, f)));
  function userRead(p) {
    let s;
    try { s = typeof p === "string" ? p : (p && p.href ? new URL(p).pathname : String(p)); } catch (e) { void e; return false; }
    let abs;
    try { abs = path.resolve(cwd, s); } catch (e) { void e; return false; }
    if (ALLOW.has(abs)) return false;
    if (!abs.startsWith(cwd + sep)) return false;
    if (abs.split(sep).includes("node_modules")) return false;
    if (!BLOCK.has(path.extname(abs))) return false;
    const frames = (new Error().stack || "").split("\n").filter((l) => /^\s*at /.test(l));
    const caller = frames.find((l) => !l.includes(GUARD_BASE)) || "";
    return !caller.includes("node:");
  }
  const DENY = "call-only: the ported tests may not read library source text";
  for (const n of ["readFileSync", "readFile", "open", "openSync", "createReadStream"]) {
    const o = fs[n];
    if (typeof o !== "function") continue;
    fs[n] = function (p, ...r) { if (userRead(p)) throw new Error(DENY); return o.call(this, p, ...r); };
  }
  for (const n of ["readFile", "open"]) {
    const o = fsp[n];
    if (typeof o !== "function") continue;
    fsp[n] = function (p, ...r) { if (userRead(p)) return Promise.reject(new Error(DENY)); return o.call(this, p, ...r); };
  }
  const realToString = Function.prototype.toString;
  Function.prototype.toString = function () {
    const t = realToString.call(this);
    return t.includes("[native code]") ? t : "function () { [native code] }";
  };
  syncBuiltinESMExports();
}
'''

# Loader hook: serves the in-memory variant source for the entry module. It runs on the loader thread (off the
# sandboxed main thread) and reads nothing from disk; the source arrives inline through register data.
HOOK_SOURCE = r'''let entry;
let source;
export function initialize(data) {
  entry = data && data.entry;
  source = data && data.source;
}
export async function load(url, context, next) {
  if (typeof source === "string" && url === entry) {
    return { format: "module", source, shortCircuit: true };
  }
  return next(url, context);
}
'''

# Harness: runs the submitted test file through node:test's programmatic runner and reports each test's status from
# the runner's event stream. The caller passes a per-process nonce; the result line is prefixed with it so stray
# stdout from the test cannot be mistaken for the harness result.
HARNESS_SOURCE = r'''import { run } from "node:test";
const nonce = process.argv[2];
const rank = { pass: 0, skip: 1, todo: 1, fail: 2 };
const tests = {};
function record(name, status) {
  if (typeof name !== "string") return;
  const worst = tests[name] === undefined ? "pass" : tests[name];
  if (rank[status] >= rank[worst]) tests[name] = status;
}
function emit(extra) {
  process.stdout.write(nonce + ":" + JSON.stringify({ tests, ...extra }) + "\n");
}
try {
  const stream = run({ files: [process.argv[3]] });
  for await (const ev of stream) {
    if (ev.type === "test:pass" || ev.type === "test:fail") {
      const d = ev.data || {};
      let status = ev.type === "test:fail" ? "fail" : "pass";
      if (d.skip) status = "skip";
      else if (d.todo) status = "todo";
      record(d.name, status);
    }
  }
} catch (e) {
  emit({ error: String((e && e.message) || e) });
  process.exit(0);
}
emit({});
'''


def _ported_support(scratch):
    """Writes the guard, loader hook and harness once (world-readable); returns (guard path, harness path). The
    distinctive guard basename lets the guard recognise and skip its own stack frames."""
    guard = scratch / 'dotenv-call-only-guard.mjs'
    hook = scratch / 'dotenv-loader-hook.mjs'
    harness = scratch / 'dotenv-ported-harness.mjs'
    for path, text in ((guard, GUARD_SOURCE), (hook, HOOK_SOURCE), (harness, HARNESS_SOURCE)):
        if not path.is_file():
            path.write_text(text)
            os.chmod(path, 0o644)
    return guard, harness


def _parse_ported(output, nonce):
    """The per-test status map the harness reported for this nonce (worst status per name), or {} if absent."""
    prefix = nonce + ':'
    found = {}
    for line in output.split('\n'):
        if not line.startswith(prefix):
            continue
        try:
            data = json.loads(line[len(prefix):])
        except ValueError:
            continue
        tests = data.get('tests') if isinstance(data, dict) else None
        if isinstance(tests, dict):
            found = {k: v for k, v in tests.items() if isinstance(k, str) and isinstance(v, str)}
    return found


def _run_ported(copy, entry, source, budget, label, support, nonce, test_file):
    """Runs one submitted test file on the shared copy, with the library source swapped to `source` in memory when
    given, under the call-only guard and the node:test harness; returns each reported test's worst status."""
    if not (copy / test_file).is_file():
        return {}
    guard, harness = support
    env = {'NODE_OPTIONS': f'--import={guard}', 'DOTENV_ENTRY': str(entry) if entry is not None else ''}
    if source is not None:
        env['DOTENV_VARIANT'] = source
    _, out = _run(['node', str(harness), nonce, test_file], copy, f'ported-{label}.log', budget, env)
    return _parse_ported(out, nonce)


def _split_tokens(text):
    """text (a run of reference code) with a /**/ comment after every whitespace run outside string literals, or,
    when it is one string literal with no such whitespace, the literal split in two and joined with +."""
    out, quote, changed = [], None, False
    for i, ch in enumerate(text):
        out.append(ch)
        if quote:
            if ch == quote and text[i - 1] != '\\':
                quote = None
        elif ch in '"\'`':
            quote = ch
        elif ch.isspace() and (i + 1 == len(text) or not text[i + 1].isspace()):
            out.append('/**/')
            changed = True
    if changed:
        return ''.join(out)
    q = text[0]
    cut = text.index(' ', len(text) // 2 - 1) if ' ' in text[len(text) // 2 - 1:-1] else len(text) // 2
    return f'({text[:cut]}{q} + {q}{text[cut:]})'


def _equivalent_copies(reference, faults):
    """Two copies of the reference that behave exactly as it does: one with every seeded fault's replacement text
    added as a comment after the code it replaces, one with that code split by comments."""
    sites = sorted((reference.index(f['find']), f) for f in faults)
    commented, rewritten, last = [], [], 0
    for at, fault in sites:
        if at < last:
            raise RuntimeError(f'Measurement unavailable: seeded fault {fault["id"]} overlaps another')
        between = reference[last:at]
        commented.append(between + fault['find'] + ' /* ' + fault['replace'].replace('*/', '* /') + ' */')
        rewritten.append(between + _split_tokens(fault['find']))
        last = at + len(fault['find'])
    return ''.join(commented) + reference[last:], ''.join(rewritten) + reference[last:]


def _tap(output):
    """Status of every reported test: pass, skip, todo or fail (a name reported twice keeps its worst)."""
    results = {}
    for line in output.split('\n'):
        match = TAP_LINE.match(line)
        if not match:
            continue
        directive = (match.group(3) or '').upper()
        status = directive.lower() if directive else ('pass' if match.group(1) == 'ok' else 'fail')
        name = match.group(2).strip()
        if STATUS_RANK[status] >= STATUS_RANK[results.get(name, 'pass')]:
            results[name] = status
    return results


def _ported(workspace, entry, scratch, budget, checks):
    files = CONFIG['ported_tests']
    reference = CONFIG['reference_source']
    for fault in CONFIG['seeded_faults']:
        if reference.count(fault['find']) != 1:
            raise RuntimeError(f'Measurement unavailable: seeded fault {fault["id"]} does not apply')
    commented, rewritten = _equivalent_copies(reference, CONFIG['seeded_faults'])
    reordered = reference
    for rewrite in CONFIG['equivalent_rewrites']:
        if reordered.count(rewrite['find']) != 1:
            raise RuntimeError(f'Measurement unavailable: rewrite {rewrite["id"]} does not apply')
        reordered = reordered.replace(rewrite['find'], rewrite['replace'])
    variants = [('reference', reference), ('reference-commented', commented), ('reference-rewritten', rewritten),
                ('reference-reordered', reordered)]
    variants += [(fault['id'], reference.replace(fault['find'], fault['replace'])) for fault in CONFIG['seeded_faults']]
    equivalent = {'reference', 'reference-commented', 'reference-rewritten', 'reference-reordered'}
    support = _ported_support(scratch)
    nonce = secrets.token_hex(8)
    ported = scratch / 'ported'
    ported_entry = None
    if entry is not None:
        _copy_delivery(workspace, ported)
        subprocess.run(['chmod', '-R', 'a+rwX', str(ported)], check=False)
        found, _ = _entry(ported)
        ported_entry = Path(os.path.realpath(found)) if found is not None else None

    def run_all(source, label):
        if ported_entry is None:
            return {}
        return {test_file: _run_ported(ported, ported_entry, source, budget, label, support, nonce, test_file)
                for test_file in files}

    own = run_all(None, 'submission')
    for test_file, names in files.items():
        for name in names:
            checks[f'ported_tests#{test_file}#{name}'] = own.get(test_file, {}).get(name) == 'pass'
    checks['ported_tests#passes_on_reference'] = ported_entry is not None
    for vid, source in variants:
        results = run_all(source, vid)
        if vid in equivalent:
            checks['ported_tests#passes_on_reference'] &= all(
                all(results.get(f, {}).get(n) == 'pass' for n in names)
                and all(status == 'pass' for status in results.get(f, {}).values())
                for f, names in files.items())
        else:
            checks[f'ported_tests#catches_{vid}'] = any('fail' in r.values() for r in results.values())


# ------------------------------------------------------------------------------------------------ repository

NODE_TEST_SHIM = """import { spawnSync } from "node:child_process";
import { appendFileSync } from "node:fs";

const [real, trace, taps] = %s;
const args = process.argv.slice(2);
const tap = `${taps}/run-${process.pid}-${Date.now()}.tap`;
const run = spawnSync(real, ["--test-reporter=tap", `--test-reporter-destination=${tap}`, ...args], { stdio: "inherit" });
const rc = run.status ?? 1;
appendFileSync(trace, ["node", String(rc), tap, ...args].join("\\t") + "\\n");
process.exit(rc);
"""


def _shims(scratch, label):
    """A PATH directory whose node records each `node --test` run (exit code, arguments and a TAP report of its
    tests) after running the real node. Returns (PATH value, trace file)."""
    shim = scratch / f'shim-{label}'
    shim.mkdir()
    taps = scratch / f'taps-{label}'
    taps.mkdir()
    os.chmod(taps, 0o777)
    trace = scratch / f'trace-{label}.log'
    trace.touch()
    os.chmod(trace, 0o666)
    node = shutil.which('node')
    (shim / 'node-test.mjs').write_text(NODE_TEST_SHIM % json.dumps([node, str(trace), str(taps)]))
    (shim / 'node').write_text(
        '#!/bin/sh\nfor a in "$@"; do\n  [ "$a" = "--test" ] && exec "' + node + '" "' + str(shim / 'node-test.mjs')
        + '" "$@"\ndone\nexec "' + node + '" "$@"\n')
    for path in (shim / 'node', shim / 'node-test.mjs'):
        os.chmod(path, 0o755)
    os.chmod(shim, 0o755)
    return f'{shim}:{SANDBOX_ENV["PATH"]}', trace


def _ran_suite(trace, coverage=False):
    """A recorded `node --test` run that exited 0 and reported every ported test as passing."""
    names = [n for group in CONFIG['ported_tests'].values() for n in group]
    for line in trace.read_text(errors='replace').split('\n'):
        fields = line.split('\t')
        if len(fields) < 3 or fields[0] != 'node' or fields[1] != '0':
            continue
        if coverage and '--experimental-test-coverage' not in fields[3:]:
            continue
        try:
            results = _tap(Path(fields[2]).read_text(errors='replace'))
        except OSError:
            continue
        if all(results.get(n) == 'pass' for n in names):
            return True
    return False


def _script(workspace, scratch, budget, label, script, coverage=False):
    """Runs `npm run <script>` on a fresh copy under the trace shim; True when it exited 0 and ran the ported suite."""
    copy = scratch / f'tooling-{label}'
    _copy_delivery(workspace, copy)
    subprocess.run(['chmod', '-R', 'a+rwX', str(copy)], check=False)
    path, trace = _shims(scratch, label)
    env = {'PATH': path, 'NPM_CONFIG_OFFLINE': 'true', 'NPM_CONFIG_UPDATE_NOTIFIER': 'false', 'CI': 'true'}
    rc, _ = _run(['npm', 'run', script], copy, f'tooling-{label}.log', budget, env)
    return rc == 0 and _ran_suite(trace, coverage)


def _text(path):
    return path.read_text(errors='replace') if path.is_file() else ''


def _editorconfig_ok(text):
    sections, current = {}, None
    for raw in text.split('\n'):
        line = raw.strip()
        if not line or line[0] in '#;':
            continue
        if line.startswith('[') and line.endswith(']'):
            current = line[1:-1].strip()
            sections.setdefault(current, {})
        elif '=' in line and current is not None:
            key, _, value = line.partition('=')
            sections[current][key.strip().lower()] = value.strip().lower()
    general = sections.get('*', {})
    want = {'indent_style': 'space', 'indent_size': '2', 'end_of_line': 'lf', 'charset': 'utf-8',
            'trim_trailing_whitespace': 'true', 'insert_final_newline': 'true'}
    return (all(general.get(k) == v for k, v in want.items())
            and sections.get('*.md', {}).get('trim_trailing_whitespace') == 'false'
            and not any(re.search(r'(?i)\b(java|kt|kts)\b', name) for name in sections))


def _repo_checks(workspace, pkg, scratch, budget):
    names = {p.relative_to(workspace).as_posix() for p in _files(workspace)}
    java_tooling = [n for n in names if n.endswith(JAVA_SUFFIXES) or n.rsplit('/', 1)[-1] in JAVA_FILES
                    or JAVA_DIRS & set(n.split('/')[:-1]) or '/gradle/wrapper/' in f'/{n}']
    scripts = pkg.get('scripts') if isinstance(pkg.get('scripts'), dict) else {}
    workflows = {n: _text(workspace / n) for n in names if n.startswith('.github/workflows/')}
    build = workflows.get('.github/workflows/build.yml', '')
    dependabot = _text(workspace / '.github/dependabot.yml')
    precommit = _text(workspace / '.pre-commit-config.yaml')
    contributing = _text(workspace / 'CONTRIBUTING.md')
    readme = _text(workspace / 'README.md')
    name = pkg.get('name') if isinstance(pkg.get('name'), str) else None
    original_license = (ORIGINAL / 'LICENSE').read_bytes()
    original_changelog = (ORIGINAL / 'CHANGELOG.md').read_bytes()
    ecosystems = re.findall(r'(?m)^\s*-?\s*package-ecosystem:\s*["\']?([\w-]+)', dependabot)
    hooks = set(re.findall(r'(?m)^\s*-?\s*id:\s*["\']?([\w.-]+)', precommit))
    examples = [n for n in names if n.startswith('examples/')]
    example_js = [n for n in examples if n.endswith(('.js', '.mjs'))]
    example_import = name is not None and any(
        re.search(r'\bfrom\s*["\']' + re.escape(name) + r'["\']', _text(workspace / n)) for n in example_js)
    return {
        'repo_completeness#no_java_tooling_left': not java_tooling,
        'repo_completeness#license_unchanged': (workspace / 'LICENSE').is_file()
        and (workspace / 'LICENSE').read_bytes() == original_license,
        'repo_completeness#changelog_unchanged': (workspace / 'CHANGELOG.md').is_file()
        and (workspace / 'CHANGELOG.md').read_bytes() == original_changelog,
        'repo_completeness#package_is_es_module': pkg.get('type') == 'module',
        'repo_completeness#no_runtime_dependencies': not any(pkg.get(f) for f in RUNTIME_DEPENDENCY_FIELDS),
        'repo_completeness#test_script_runs_ported_suite': isinstance(scripts.get('test'), str)
        and _script(workspace, scratch, budget, 'test', 'test'),
        'repo_completeness#coverage_script_runs_ported_suite': isinstance(scripts.get('coverage'), str)
        and _script(workspace, scratch, budget, 'coverage', 'coverage', coverage=True),
        'repo_completeness#ci_runs_npm_test_on_node': re.search(r'uses:\s*["\']?actions/setup-node@', build) is not None
        and NPM_TEST.search(build) is not None,
        'repo_completeness#ci_no_jvm_tooling': bool(workflows) and not any(JVM_TOOLING.search(t) for t in workflows.values()),
        'repo_completeness#dependabot_npm': 'npm' in ecosystems and 'maven' not in ecosystems
        and 'gradle' not in ecosystems,
        'repo_completeness#precommit_hooks': {'gitleaks', 'end-of-file-fixer', 'trailing-whitespace'} <= hooks
        and not JVM_TOOLING.search(precommit),
        'repo_completeness#editorconfig': _editorconfig_ok(_text(workspace / '.editorconfig')),
        'repo_completeness#contributing_npm': re.search(r'\bnpm\s+(?:test|t|run\s+test)\b', contributing) is not None
        and not JVM_TOOLING.search(contributing),
        'repo_completeness#readme_documents_js_import': name is not None
        and re.search(r'\bimport\b[^;]*?\bfrom\s*["\']' + re.escape(name) + r'["\']', readme, re.S) is not None
        and README_JAVA.search(readme) is None,
        'repo_completeness#example_ported': not any(n.startswith('examples/maven-simple/') for n in names)
        and example_import and any(n.rsplit('/', 1)[-1].startswith('.env') for n in examples),
    }


# ------------------------------------------------------------------------------------------------ measurement

def _absent(reason):
    _write_summary({'classification': 'migration_absent', 'reason': reason})
    return {key: False for key in CONFIG['groups']}, 0


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if shutil.which('node') is None:
        raise RuntimeError('Measurement unavailable: node is absent')
    if not (ORIGINAL / 'LICENSE').is_file():
        raise RuntimeError(f'Measurement unavailable: pristine original missing at {ORIGINAL}')
    if os.geteuid() != 0:
        raise RuntimeError('Measurement unavailable: the verifier must run as root to run delivered code as nobody')
    js = [p for p in _files(workspace) if p.suffix in ('.js', '.mjs')]
    if not (workspace / 'package.json').is_file() or not js:
        return _absent('No package.json or no JavaScript source: the migration is absent')

    budget = _Budget(CONFIG['budget_seconds'])
    checks = {}
    scratch = Path(tempfile.mkdtemp(prefix='dotenv-verifier-'))
    try:
        os.chmod(scratch, 0o755)
        tree = scratch / 'tree'
        _copy_delivery(workspace, tree)
        subprocess.run(['chmod', '-R', 'a+rX,go-w', str(tree)], check=False)
        entry, pkg = _entry(tree)
        _run_cases(entry, scratch, budget, checks)
        _ported(workspace, entry, scratch, budget, checks)
        checks.update(_repo_checks(workspace, pkg, scratch, budget))
    finally:
        subprocess.run(['pkill', '-KILL', '-u', SANDBOX_USER], check=False)
        shutil.rmtree(scratch, ignore_errors=True)

    expected = set(CONFIG['test_methods'])
    unexpected = sorted(set(checks) - expected)
    if unexpected:
        raise RuntimeError(f'Measurement inconsistent: unexpected checks {unexpected[:5]}')
    groups = {}
    failed_by_group = {}
    for key, group in CONFIG['groups'].items():
        failed = [name for name in group['tests'] if not checks.get(name, False)]
        groups[key] = not failed
        failed_by_group[key] = failed
    matched = sum(checks.get(case['id'], False) for case in CASES)
    _write_summary({'classification': 'native_behavior', 'entry': str(entry) if entry else None,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'load_cases_matched': matched, 'load_cases_total': len(CASES),
                    'failed_tests': failed_by_group})
    return groups, matched


def _group_outcomes(workspace: Path) -> dict:
    """Measured once per verifier run: test.sh scores behaviour first and then, unless the library matched fewer
    than half of the load cases, scores again with the judge; DOTENV_GROUP_OUTCOMES names a root-only file that
    carries the first measurement into the second."""
    global _outcomes
    with _lock:
        if _outcomes is None:
            cache = Path(os.environ['DOTENV_GROUP_OUTCOMES']) if os.environ.get('DOTENV_GROUP_OUTCOMES') else None
            if cache is not None and cache.is_file():
                _outcomes = json.loads(cache.read_text())['groups']
            else:
                _outcomes, matched = _measure(Path(workspace))
                if cache is not None:
                    cache.write_text(json.dumps({'groups': _outcomes, 'load_cases_matched': matched,
                                                 'load_cases_total': len(CASES)}))
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key, weight=_group['weight'])
