"""Behaviour score (Node profile): verifier-owned JS/TS test suites run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, every test file
matching the replace globs is removed and replaced by the hidden suite from config.json, the
submission's own lockfile is installed offline from the image's npm cache, and each configured
suite (nodeunit, mocha, jest or tap) runs one process per file, offline. A group passes only when
every test in it passes.

config.json `gate_tests` (optional) lists tests outside every group, typically a preserved suite that
already passes at base: if any of them does not pass, every group fails.

An absent migration (config.json `absent_when`) scores 0 for every group. A submission whose
lockfile cannot be installed offline, or whose build step fails, fails the affected groups.
A test file that outruns its suite timeout is killed and its unreported tests fail. Verifier
problems (toolchain missing, no test report at all) raise, so the trial is reported as a verifier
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
IGNORED = ('.git', '.venv', 'venv', '__pycache__', '.pytest_cache', 'node_modules', '._*')

_lock = threading.Lock()
_outcomes: dict | None = None
_failure: Exception | None = None

# One JSON line per finished test, written to a file so stdout noise from the tests cannot
# corrupt the record. Same contract for nodeunit and mocha: id = <rel file> :: <full title>,
# duplicates suffixed ' #N'.
NODEUNIT_RUNNER = r"""'use strict';
// Usage: node nodeunit_runner.js <tree> <test file> <results.jsonl>
// Runs one nodeunit file from the tree's own nodeunit and appends one JSON
// line per finished test. A test that never reports is absent, so it fails.

var fs = require('fs');
var path = require('path');

var tree = path.resolve(process.argv[2]);
var file = path.resolve(tree, process.argv[3]);
var out = process.argv[4];
var rel = path.relative(tree, file);

function emit(rec) {
    fs.appendFileSync(out, JSON.stringify(rec) + '\n');
}

var nodeunit = require(path.join(tree, 'node_modules', 'nodeunit'));
var seen = {};

process.on('uncaughtException', function onUncaught(err) {
    emit({ kind: 'crash', file: rel, error: String(err && err.message) });
    process.exit(3);
});

nodeunit.runFiles([file], {
    moduleStart: function () {},
    testStart: function () {},
    testDone: function (name, assertions) {
        var id = [rel].concat(name).join(' :: ');
        seen[id] = (seen[id] || 0) + 1;
        if (seen[id] > 1) {
            id += ' #' + seen[id];
        }
        emit({
            kind: 'test',
            framework: 'nodeunit',
            file: rel,
            id: id,
            ok: assertions.failures() === 0
        });
    },
    done: function () {
        emit({ kind: 'done', file: rel });
        process.exit(0);
    }
});
"""

MOCHA_REPORTER = r"""'use strict';
// Mocha reporter writing one JSON line per finished test to the file named
// by RESULTS_JSONL, so test output on stdout cannot corrupt the record.

var fs = require('fs');
var path = require('path');

function JsonlReporter(runner) {
    var out = process.env.RESULTS_JSONL;
    var tree = process.env.TREE_ROOT || process.cwd();
    var seen = {};

    function emit(test, ok) {
        var rel = path.relative(tree, test.file || '');
        var id = rel + ' :: ' + test.fullTitle();
        seen[id] = (seen[id] || 0) + 1;
        if (seen[id] > 1) {
            id += ' #' + seen[id];
        }
        fs.appendFileSync(
            out,
            JSON.stringify({
                kind: 'test',
                framework: 'mocha',
                file: rel,
                id: id,
                ok: ok
            }) + '\n'
        );
    }

    runner.on('pass', function (test) {
        emit(test, true);
    });
    runner.on('fail', function (test) {
        if (test.type === 'hook') {
            fs.appendFileSync(
                out,
                JSON.stringify({ kind: 'hook-fail', title: test.fullTitle() }) +
                    '\n'
            );
            return;
        }
        emit(test, false);
    });
    runner.on('end', function () {
        fs.appendFileSync(out, JSON.stringify({ kind: 'done' }) + '\n');
    });
}

module.exports = JsonlReporter;
"""


def _command(argv, cwd, name, timeout, env=None, timeout_record=None):
    """timeout_record: (results.jsonl, test file). A test file that outruns its timeout is the
    submission's failure: its unreported tests stay missing (failed) and the run goes on."""
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        if timeout_record is None:
            raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
        results, relfile = timeout_record
        with results.open('a') as fh:
            fh.write(json.dumps({'kind': 'timeout', 'file': relfile, 'seconds': timeout}) + '\n')
        return None, output, time.monotonic() - started
    (LOGS / name).write_text(result.stdout)
    return result.returncode, result.stdout, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered."""
    for rule in CONFIG.get('absent_when', []):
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


def _npm_env(scratch: Path) -> dict:
    env = {k: v for k, v in os.environ.items() if not k.startswith('npm_config_')}
    env.update({
        'HOME': scratch, 'LANG': 'C.UTF-8', 'TZ': 'UTC',
        'npm_config_cache': CONFIG.get('npm_cache', '/opt/npm-cache'),
        'npm_config_offline': 'true', 'npm_config_audit': 'false', 'npm_config_fund': 'false',
        'npm_config_progress': 'false', 'npm_config_update_notifier': 'false',
        'NODE_ENV': 'development',
    })
    env.update(CONFIG.get('install_env', {}))
    return env


def _install(tree: Path, scratch: Path) -> tuple[bool, str]:
    """Install the submission's own lockfile offline. False = the submission's dependency state
    cannot be installed (its fault), not a verifier problem."""
    argv = CONFIG.get('install_cmd', ['npm', 'ci'])
    argv = list(argv) + CONFIG.get('install_args', ['--ignore-scripts', '--no-audit', '--no-fund'])
    rc, out, _ = _command(argv, tree, 'npm-install.log', CONFIG.get('install_timeout', 900), _npm_env(scratch))
    return rc == 0, out


def _build(tree: Path, scratch: Path) -> tuple[bool, str]:
    build = CONFIG.get('build_cmd')
    if not build:
        return True, ''
    rc, out, _ = _command(list(build), tree, 'build.log', CONFIG.get('build_timeout', 900), _npm_env(scratch))
    return rc == 0, out


def _run_nodeunit(tree: Path, runner: Path, relfile: str, results: Path, timeout: int, env: dict) -> str:
    argv = ['node', str(runner), str(tree), relfile, str(results)]
    rc, out, _ = _command(argv, tree, f'nu-{relfile.replace("/", "_")}.log', timeout, env, (results, relfile))
    return out


def _run_mocha(tree: Path, reporter: Path, relfile: str, results: Path, timeout: int, env: dict) -> str:
    mocha = tree / 'node_modules' / 'mocha' / 'bin' / '_mocha'
    argv = ['node', str(mocha), '--no-config', '--no-package', '--no-opts',
            '--reporter', str(reporter), '--full-trace', '--no-exit',
            '--timeout', str(CONFIG.get('mocha_test_timeout_ms', 2000)), relfile]
    menv = dict(env)
    menv['RESULTS_JSONL'] = str(results)
    menv['TREE_ROOT'] = str(tree)
    rc, out, _ = _command(argv, tree, f'mo-{relfile.replace("/", "_")}.log', timeout, menv, (results, relfile))
    return out


def _run_jest(tree: Path, relfiles: list[str], results: Path, timeout: int, env: dict) -> str:
    jest = tree / 'node_modules' / '.bin' / 'jest'
    out_file = results.parent / 'jest-report.json'
    argv = ['node', str(jest), '--json', f'--outputFile={out_file}', '--rootDir', str(tree),
            '--silent', *relfiles]
    rc, out, _ = _command(argv, tree, 'jest.log', timeout, env, (results, ' '.join(relfiles)))
    try:
        report = json.loads(out_file.read_text())
    except (OSError, json.JSONDecodeError):
        return out
    with results.open('a') as fh:
        for tr in report.get('testResults', []):
            rel = os.path.relpath(tr.get('name', ''), tree)
            for ar in tr.get('assertionResults', []):
                fh.write(json.dumps({'kind': 'test', 'framework': 'jest', 'file': rel,
                                     'id': f'{rel} :: {ar.get("fullName", "")}',
                                     'ok': ar.get('status') == 'passed'}) + '\n')
        fh.write(json.dumps({'kind': 'done'}) + '\n')
    return out


def _run_tap(tree: Path, relfile: str, results: Path, timeout: int, env: dict) -> str:
    argv = ['node', relfile]
    rc, out, _ = _command(argv, tree, f'tap-{relfile.replace("/", "_")}.log', timeout, env, (results, relfile))
    with results.open('a') as fh:
        for line in out.splitlines():
            m = re.match(r'^(not )?ok\b\s*(?:\d+\s*)?-?\s*(.*)$', line)
            if m:
                fh.write(json.dumps({'kind': 'test', 'framework': 'tap', 'file': relfile,
                                     'id': f'{relfile} :: {m.group(2).strip()}',
                                     'ok': not m.group(1)}) + '\n')
        fh.write(json.dumps({'kind': 'done'}) + '\n')
    return out


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    if not shutil.which('node') and not Path('/usr/local/bin/node').is_file():
        raise RuntimeError('Measurement unavailable: the Node toolchain is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        tree = Path(scratch_name) / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        # Drop every agent-authored test file and fixture dir, then write the verifier-owned copies,
        # so edits to tests or fixtures in the submission can never change the grade.
        for pattern in CONFIG.get('replace_globs', []):
            for hit in sorted(tree.glob(pattern), key=lambda p: -len(p.parts)):
                if hit.is_dir():
                    shutil.rmtree(hit, ignore_errors=True)
                elif hit.is_file():
                    hit.unlink()
        # npm reads the project's .npmrc on install and pack; a base .npmrc is restored from source_files.
        (tree / '.npmrc').unlink(missing_ok=True)
        for relative, source in CONFIG['source_files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)

        ok, out = _install(tree, scratch_name)
        if not ok:
            return _all_failed('install_failed', 'npm install of the submission lockfile failed offline')
        ok, out = _build(tree, scratch_name)
        if not ok:
            return _all_failed('build_failed', 'the submission failed its build step')

        helpers = Path(scratch_name) / 'helpers'
        helpers.mkdir()
        nu_runner = helpers / 'nodeunit_runner.js'
        mo_reporter = helpers / 'mocha_reporter.js'
        nu_runner.write_text(NODEUNIT_RUNNER)
        mo_reporter.write_text(MOCHA_REPORTER)

        env = dict(os.environ)
        env.update({'HOME': scratch_name, 'LANG': 'C.UTF-8', 'TZ': 'UTC'})
        env.update(CONFIG.get('test_env', {}))

        results = Path(scratch_name) / 'results.jsonl'
        results.touch()
        suite_logs = []
        for suite in CONFIG.get('suites', []):
            framework = suite['framework']
            timeout = suite.get('timeout', 300)
            files = sorted({str(p) for pat in suite['files'] for p in tree.glob(pat) if p.is_file()})
            if framework == 'jest':
                suite_logs.append(_run_jest(tree, files, results, timeout, env))
                continue
            for relfile in files:
                if framework == 'nodeunit':
                    suite_logs.append(_run_nodeunit(tree, nu_runner, relfile, results, timeout, env))
                elif framework == 'mocha':
                    suite_logs.append(_run_mocha(tree, mo_reporter, relfile, results, timeout, env))
                elif framework == 'tap':
                    suite_logs.append(_run_tap(tree, relfile, results, timeout, env))
                else:
                    raise RuntimeError(f'Measurement unavailable: unknown suite framework {framework!r}')

        # Read the record inside the scratch context: the tree and results file are removed below.
        records = [json.loads(line) for line in results.read_text().splitlines() if line.strip()]
    outcomes: dict[str, str] = {}
    crashes, hook_fails, timeouts = [], [], []
    counts = {'pass': 0, 'fail': 0}
    for rec in records:
        kind = rec.get('kind')
        if kind == 'test':
            counts['pass' if rec['ok'] else 'fail'] += 1
            outcomes[rec['id']] = 'pass' if rec['ok'] else 'fail'
        elif kind == 'crash':
            crashes.append(rec.get('file', ''))
        elif kind == 'hook-fail':
            hook_fails.append(rec.get('title', ''))
        elif kind == 'timeout':
            timeouts.append(rec.get('file', ''))
    if not records:
        raise RuntimeError('Measurement unavailable: the test suites produced no report; see suite logs')

    gate_failed = [t for t in CONFIG.get('gate_tests', []) if outcomes.get(t, 'missing') != 'pass']
    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [t for t in group['tests'] if outcomes.get(t, 'missing') != 'pass']
        groups[key] = not failed and not gate_failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'gate' if gate_failed else 'native_behavior',
                    'gate_failed_tests': gate_failed,
                    'tests_executed': sum(counts.values()), 'counts': counts,
                    'crashed_files': sorted(set(crashes)), 'hook_failures': hook_fails[:20],
                    'timed_out_files': sorted(set(timeouts)),
                    'missing_tests': sorted(set(CONFIG.get('test_ids', [])) - set(outcomes)),
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _failure
    with _lock:
        if _failure is not None:
            raise _failure
        try:
            if _outcomes is None:
                _outcomes = _measure(Path(workspace))
        except Exception as exc:
            _failure = exc
            raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
