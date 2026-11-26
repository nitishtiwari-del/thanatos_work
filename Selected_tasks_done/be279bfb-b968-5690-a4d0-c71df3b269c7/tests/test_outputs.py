"""Behaviour score: verifier-owned JUnit 5 groups run against the submitted Java port of pquerna/otp.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one measurement: the submission is copied, built offline with its own
pom.xml, then each hidden group (package otpcheck, public API only, with its own Check helpers holding only
what it uses) is compiled on its own, so an API mismatch fails the groups that use it, and run in its own JVM. Every group also replays the shared pool edge_pool.tsv. Expected values in the hidden
groups were produced by the original Go library at base_commit under Go 1.27.1.

Repository-level duties (build, own suite, pom, CI, no Go files, the ported tests' names) and the
ported suite's fault-finding power against seeded faults in a reference implementation (the test_power
group) are measured here as named checks.

Every JUnit run has a per-test limit (config test_timeout) and a per-run limit (timeout_seconds), and
no run starts after deadline_seconds, so a submission that hangs fails the affected checks instead of
running past the verifier timeout.

A missing migration (no pom.xml or no Java sources) scores 0 for every group. Infrastructure problems
(JDK, Maven or the offline Maven repository missing, a reference variant that does not compile)
raise RuntimeError, so the trial is reported as a verifier error rather than as a score.
"""
from concurrent.futures import ThreadPoolExecutor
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
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
M2 = Path('/opt/m2/repository')
CONSOLE = M2 / 'org/junit/platform/junit-platform-console-standalone/1.10.2/junit-platform-console-standalone-1.10.2.jar'
ZXING = M2 / 'com/google/zxing/core/3.5.3/core-3.5.3.jar'
JAVA_OTP = M2 / 'com/eatthepath/java-otp/0.4.0/java-otp-0.4.0.jar'
POM_NS = {'m': 'http://maven.apache.org/POM/4.0.0'}
BUILD_TIMEOUT = 600

_lock = threading.Lock()
_log_lock = threading.Lock()
_outcomes: dict | None = None
_started = time.monotonic()


def _remaining():
    return CONFIG['deadline_seconds'] - (time.monotonic() - _started)


def _command(argv, cwd, name, timeout, bounded=True):
    """Runs argv; submission-side commands (bounded) never run past the deadline."""
    started = time.monotonic()
    if bounded:
        timeout = max(1, min(timeout, _remaining()))
    # Own session, so a timeout kills the whole process group (Maven's forked test JVM included); output
    # goes to a file, so a leftover child holding the stream can never block the verifier.
    with tempfile.TemporaryFile(mode='w+', errors='replace') as sink:
        proc = subprocess.Popen(argv, cwd=cwd, text=True, stdout=sink, stderr=subprocess.STDOUT, start_new_session=True)
        try:
            rc = proc.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            rc = None
        finally:
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            proc.wait()
        sink.seek(0)
        output = sink.read()
    if rc is None:
        output += f'\n[verifier] timed out after {timeout:.0f}s\n'
    with _log_lock, open(LOGS / name, 'a') as log:
        log.write(f'$ {" ".join(map(str, argv))}\n{output}\n')
    return rc, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _absent(reason):
    _write_summary({'classification': 'migration_absent', 'reason': reason})
    return {key: False for key in CONFIG['groups']}


def _javac(sources, classpath, out, log, timeout=300, bounded=True):
    out.mkdir(parents=True, exist_ok=True)
    argv = ['javac', '-encoding', 'UTF-8', '--release', '17', '-nowarn', '-d', str(out),
            '-cp', os.pathsep.join(map(str, classpath))] + [str(s) for s in sources]
    rc, _ = _command(argv, out, log, timeout, bounded)
    return rc == 0


def _junit_results(reports):
    """{Class#method: passed} from JUnit XML reports (empty if none)."""
    results = {}
    for report in reports.glob('*.xml'):
        try:
            root = ET.parse(report).getroot()
        except ET.ParseError:
            continue
        for case in root.iter('testcase'):
            cls = case.attrib.get('classname', '').rsplit('.', 1)[-1]
            name = case.attrib.get('name', '').split('(')[0]
            ok = not any(child.tag in ('failure', 'error', 'skipped') for child in case)
            key = f'{cls}#{name}'
            results[key] = results.get(key, True) and ok
    return results


def _run_junit(classpath, classes, reports, log, jvm_args=()):
    """Runs the given test classes in a fresh JVM; returns {Class#method: passed} (empty if no report)."""
    if _remaining() <= 0:
        return {}
    shutil.rmtree(reports, ignore_errors=True)
    reports.mkdir(parents=True)
    cp = os.pathsep.join(map(str, classpath))
    argv = ['java', *jvm_args, '-jar', str(CONSOLE),
            'execute', '--disable-banner', '--details=summary',
            '--config', f'junit.jupiter.execution.timeout.default={CONFIG["test_timeout"]}',
            '--config', 'junit.jupiter.execution.timeout.thread.mode.default=SEPARATE_THREAD',
            '--class-path', cp, '--reports-dir', str(reports)]
    for c in classes:
        argv += ['--select-class', c]
    rc, _ = _command(argv, reports, log, CONFIG['timeout_seconds'])
    if rc is None:
        return {}
    return _junit_results(reports)


def _write_policy(policy, run, tests, libs):
    """Java policy for the ported tests on the reference and the variants: the JUnit launcher may do anything; the
    tests, the implementation under test and the libraries may read only the run directory, their own classes and the
    libraries, write only below the run directory, start no process, open no socket and define no class loader."""
    def quoted(path):
        return '"' + str(path).replace('\\', '\\\\').replace('"', '\\"') + '"'

    grants = [f'permission java.io.FilePermission {quoted(run)}, "read";',
              f'permission java.io.FilePermission {quoted(run / "-")}, "read,write,delete";',
              f'permission java.io.FilePermission {quoted(tests / "-")}, "read";']
    grants += [f'permission java.io.FilePermission {quoted(lib)}, "read";' for lib in libs]
    grants += ['permission java.util.PropertyPermission "*", "read,write";',
               'permission java.security.SecurityPermission "getProperty.*";']
    grants += [f'permission java.lang.RuntimePermission "{name}";' for name in (
        'modifyThread', 'modifyThreadGroup', 'getenv.*', 'accessDeclaredMembers', 'getProtectionDomain',
        'getClassLoader', 'setContextClassLoader', 'getStackTrace', 'getStackWalkerWithClassReference',
        'setDefaultUncaughtExceptionHandler', 'readFileDescriptor', 'writeFileDescriptor', 'setIO', 'shutdownHooks')]
    launcher = CONSOLE.resolve().as_uri()
    policy.write_text(f'grant codeBase "{launcher}" {{\n    permission java.security.AllPermission;\n}};\n'
                      'grant {\n' + ''.join(f'    {g}\n' for g in grants) + '};\n')


def _pom_checks(workspace):
    try:
        root = ET.parse(workspace / 'pom.xml').getroot()
    except (ET.ParseError, OSError):
        return False, False, False
    props = {}
    pnode = root.find('m:properties', POM_NS)
    if pnode is not None:
        for child in pnode:
            props[child.tag.split('}')[-1]] = (child.text or '').strip()

    def resolve(value):
        if value is None:
            return None
        value = value.strip()
        for _ in range(10):
            resolved = re.sub(r'\$\{([^}]+)\}', lambda m: props.get(m.group(1), m.group(0)), value)
            if resolved == value:
                break
            value = resolved
        return value

    def text(node, path):
        found = node.find(path, POM_NS)
        return resolve(found.text) if found is not None and found.text else None

    # maven-compiler-plugin settings: build/plugins over pluginManagement over the maven.compiler.* properties; a set
    # release wins over source and target, as in the plugin.
    compiler = {}
    for path in ('m:build/m:pluginManagement/m:plugins/m:plugin', 'm:build/m:plugins/m:plugin'):
        for plugin in root.findall(path, POM_NS):
            if text(plugin, 'm:artifactId') == 'maven-compiler-plugin':
                for key in ('release', 'source', 'target'):
                    value = text(plugin, f'm:configuration/m:{key}')
                    if value is not None:
                        compiler[key] = value

    def setting(key):
        return compiler.get(key, resolve(props.get(f'maven.compiler.{key}')))

    release = setting('release')
    java17 = release == '17' if release else setting('source') == '17' and setting('target') == '17'
    coords = (text(root, 'm:groupId') == 'com.github.pquerna' and text(root, 'm:artifactId') == 'otp'
              and text(root, 'm:packaging') in (None, 'jar') and java17)
    managed, boms = {}, {}
    for dep in root.findall('m:dependencyManagement/m:dependencies/m:dependency', POM_NS):
        key = (text(dep, 'm:groupId'), text(dep, 'm:artifactId'))
        if text(dep, 'm:type') == 'pom' and text(dep, 'm:scope') == 'import':
            boms[key] = text(dep, 'm:version')
        else:
            managed[key] = (text(dep, 'm:version'), text(dep, 'm:scope'))
    declared = []
    for dep in root.findall('m:dependencies/m:dependency', POM_NS):
        key = (text(dep, 'm:groupId'), text(dep, 'm:artifactId'))
        managed_version, managed_scope = managed.get(key, (None, None))
        version = text(dep, 'm:version') or managed_version
        if version is None and key[0] == 'org.junit.jupiter':
            version = boms.get(('org.junit', 'junit-bom'))
        declared.append((key, (version, text(dep, 'm:scope') or managed_scope or 'compile')))
    wanted = {('com.google.zxing', 'core'): ('3.5.3', 'compile'),
              ('org.junit.jupiter', 'junit-jupiter'): ('5.10.2', 'test'),
              ('com.eatthepath', 'java-otp'): ('0.4.0', 'test')}
    # Exactly the three stated dependencies, each once; a profile may add none.
    profile_deps = root.findall('m:profiles/m:profile/m:dependencies/m:dependency', POM_NS)
    deps_ok = len(declared) == len(wanted) and dict(declared) == wanted and not profile_deps

    # maven-surefire-plugin declared in build/plugins or build/pluginManagement; a version in build/plugins wins.
    surefire = {}
    for section, path in (('managed', 'm:build/m:pluginManagement/m:plugins/m:plugin'),
                          ('plugins', 'm:build/m:plugins/m:plugin')):
        for plugin in root.findall(path, POM_NS):
            if (text(plugin, 'm:artifactId') == 'maven-surefire-plugin'
                    and text(plugin, 'm:groupId') in (None, 'org.apache.maven.plugins')):
                surefire[section] = text(plugin, 'm:version')
    surefire_version = surefire.get('plugins') or surefire.get('managed')
    return coords, deps_ok, surefire_version == '3.2.5'


def _read(path):
    try:
        return path.read_text(errors='replace')
    except OSError:
        return ''


def _stack_checks(workspace):
    names = set()
    for p in workspace.rglob('*'):
        rel = p.relative_to(workspace).parts
        if p.is_file() and '.git' not in rel and rel[:1] != ('target',):
            names.add('/'.join(rel))
    go_left = [n for n in names if n.endswith('.go') or n.split('/')[-1] in ('go.mod', 'go.sum')]
    # YAML comments are not settings; a scalar may be quoted. `jdk:` and `arch:` take a scalar, flow or block list.
    travis = re.sub(r'(?m)(^|\s)#.*$', r'\1', _read(workspace / '.travis.yml'))
    def values(key):
        m = re.search(r'(?m)^' + key + r':[ \t]*(.*)((?:\n(?:[ \t]+.*|-.*)?)*)', travis)
        return set(re.split(r'[\s,\[\]\'"-]+', m.group(1) + m.group(2))) if m else set()

    ci = (bool(re.search(r'(?m)^language:\s*["\']?java["\']?\s*$', travis)) and 'openjdk17' in values('jdk')
          and {'amd64', 'ppc64le'} <= values('arch')
          and bool(re.search(r'\bmvn\b[^\n]*\btest\b', travis))
          and not re.search(r'\bgo\b|\bGO111MODULE\b', travis))
    main_java = [n for n in names if n.startswith('src/main/java/com/github/pquerna/otp/') and n.endswith('.java')]
    return {'no_go_files': not go_left, 'travis_runs_maven': ci, 'sources_in_package_layout': bool(main_java)}


def _own_suite_ran(tree):
    """Surefire reports exist for the four ported classes, each with tests run and none failed or skipped."""
    reports = tree / 'target/surefire-reports'
    for cls in CONFIG['ported_test_classes']:
        try:
            root = ET.parse(reports / f'TEST-{cls}.xml').getroot()
        except (ET.ParseError, OSError):
            return False
        counts = {k: int(root.attrib.get(k, '0') or 0) for k in ('tests', 'failures', 'errors', 'skipped')}
        if counts['tests'] == 0 or counts['failures'] or counts['errors'] or counts['skipped']:
            return False
    return True


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    for tool in ('java', 'javac', 'mvn'):
        if shutil.which(tool) is None:
            raise RuntimeError(f'Measurement unavailable: {tool} is absent')
    for jar in (CONSOLE, ZXING, JAVA_OTP):
        if not jar.is_file():
            raise RuntimeError(f'Measurement unavailable: offline Maven repository lacks {jar}')
    if not (workspace / 'pom.xml').is_file() or not any((workspace / 'src/main/java').rglob('*.java')):
        return _absent('No pom.xml or no Java sources under src/main/java: the Java migration is absent')

    checks = {}
    with tempfile.TemporaryDirectory(prefix='otp-verifier-') as scratch:
        scratch = Path(scratch)
        # Seeded faults: the reference and each one-change variant are compiled first, outside the submission's
        # time budget (an infrastructure error if they do not compile); the ported tests are later compiled once
        # against the reference and run on each.
        reference = scratch / 'reference'
        for relative, source in CONFIG['reference_sources'].items():
            path = reference / 'base' / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(source)
        variants = {'reference': None}
        variants.update({f['id']: f for f in CONFIG['seeded_faults']})
        for vid, fault in variants.items():
            if fault is not None:
                src_dir = reference / vid
                shutil.copytree(reference / 'base', src_dir)
                target = src_dir / fault['file']
                text = target.read_text()
                if text.count(fault['find']) != 1:
                    raise RuntimeError(f'Measurement unavailable: seeded fault {vid} does not apply to the reference')
                target.write_text(text.replace(fault['find'], fault['replace']))

        def compile_variant(vid):
            src_dir = reference / ('base' if vid == 'reference' else vid)
            return vid, _javac(sorted(src_dir.rglob('*.java')), [ZXING], scratch / 'ref-classes' / vid,
                               f'compile-ref-{vid}.log', bounded=False)

        with ThreadPoolExecutor(4) as pool:
            for vid, ok in pool.map(compile_variant, variants):
                if not ok:
                    raise RuntimeError(f'Measurement unavailable: reference variant {vid} does not compile')


        tree = scratch / 'tree'
        # .mvn/ is not copied: maven.config or jvm.config there could switch the test phase off.
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns('.git', 'target', '._*', '.mvn'))
        subprocess.run(['chmod', '-R', 'a+rwX', str(tree)], check=False)
        rc, build_seconds = _command(['mvn', '-o', '-B', '-q', '-Dmaven.test.skip=true', 'package'], tree,
                                     'build.log', BUILD_TIMEOUT)
        classes = tree / 'target/classes'
        built = rc == 0 and classes.is_dir()
        checks['build_and_stack#offline_package'] = built
        own_rc, _ = _command(['mvn', '-o', '-B', '-q', '-DskipTests=false', '-Dmaven.test.skip=false',
                              '-Dmaven.test.failure.ignore=false', 'test'], tree, 'own-suite.log', BUILD_TIMEOUT)
        checks['build_and_stack#own_suite_passes_offline'] = own_rc == 0 and _own_suite_ran(tree)
        coords, deps, surefire = _pom_checks(workspace)
        checks['build_and_stack#pom_coordinates'] = coords
        checks['build_and_stack#pom_dependencies'] = deps
        checks['build_and_stack#pom_surefire_version'] = surefire
        for key, ok in _stack_checks(workspace).items():
            checks[f'build_and_stack#{key}'] = ok

        libs = [ZXING, CONSOLE]
        hidden = scratch / 'hidden'
        hidden.mkdir()
        for relative, source in CONFIG['source_files'].items():
            (hidden / relative).write_text(source)
        compiled = {}
        for key, group in CONFIG['groups'].items():
            files = group.get('sources')
            if not files:
                continue
            out = scratch / 'out' / key
            ok = built and _javac([hidden / f for f in files], [classes] + libs, out, f'compile-{key}.log')
            compiled[key] = ok
            if ok:
                checks.update(_run_junit([out, classes] + libs, group['classes'], scratch / 'reports' / key,
                                         f'junit-{key}.log',
                                         [f'-Dotpcheck.classpath={os.pathsep.join(map(str, [classes, ZXING]))}',
                                          f'-Dotpcheck.data={hidden}']))

        test_libs = [ZXING, JAVA_OTP, CONSOLE]
        test_root = tree / 'src/test/java'
        ported = [test_root / f for f in CONFIG['ported_test_files']]
        ported_present = all(p.is_file() for p in ported)
        named = {}
        if built and ported_present:
            out = scratch / 'own-tests'
            if _javac(ported, [classes] + test_libs, out, 'compile-own-tests.log'):
                named = _run_junit([out, classes] + test_libs, CONFIG['ported_test_classes'], scratch / 'reports/own',
                                   'junit-own.log')
        for name in CONFIG['ported_test_names']:
            checks[f'ported_tests_named#{name}'] = named.get(name, False)

        fault_results = {vid: None for vid in variants}
        tests_vs = scratch / 'own-tests-vs-reference'
        if ported_present and _javac(ported, [scratch / 'ref-classes/reference'] + test_libs, tests_vs,
                                     'compile-own-vs-reference.log'):
            # The reference and then each variant run in turn from one directory, so no path tells them apart, under a
            # policy that confines reads and writes (_write_policy); the directory is rebuilt before every run, so
            # nothing a run writes reaches the next one.
            run = scratch / 'variant-run'
            policy = scratch / 'variant.policy'
            _write_policy(policy, run, tests_vs, test_libs)
            sandbox = ['-Djava.security.manager', f'-Djava.security.policy=={policy}', f'-Djava.io.tmpdir={run / "tmp"}']
            for vid in variants:
                shutil.rmtree(run, ignore_errors=True)
                shutil.copytree(scratch / 'ref-classes' / vid, run / 'classes')
                (run / 'tmp').mkdir()
                fault_results[vid] = _run_junit([tests_vs, run / 'classes'] + test_libs, CONFIG['ported_test_classes'],
                                                run / 'reports', f'junit-vs-{vid}.log', sandbox)
        ref_runs = fault_results.get('reference')
        ref_ok = bool(ref_runs) and all(ref_runs.values()) and all(
            ref_runs.get(n) for n in CONFIG['ported_test_names'])
        for family, group in CONFIG['fault_groups'].items():
            checks[f'{group}#passes_on_reference'] = ref_ok
            for fault in CONFIG['seeded_faults']:
                if fault['family'] == family:
                    runs = fault_results.get(fault['id'])
                    checks[f'{group}#kills_{fault["id"]}'] = ref_ok and bool(runs) and not all(runs.values())

    expected = set(CONFIG['test_methods'])
    groups = {}
    failed_by_group = {}
    for key, group in CONFIG['groups'].items():
        failed = [name for name in group['tests'] if not checks.get(name, False)]
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior', 'build_seconds': build_seconds,
                    'elapsed_seconds': round(time.monotonic() - _started), 'deadline_reached': _remaining() <= 0,
                    'hidden_groups_compiled': compiled, 'groups_passed': sum(groups.values()),
                    'groups_total': len(groups), 'failed_tests': failed_by_group,
                    'unexpected_results': sorted(set(checks) - expected), 'checks': checks})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes, _started
    with _lock:
        if _outcomes is None:
            _started = time.monotonic()
            _outcomes = _measure(Path(workspace))
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
