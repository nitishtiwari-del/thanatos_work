"""Behaviour score for the migration of aca-java-runtimes-workshop to Micronaut 4.8.3.

RewardKit imports this file and registers one equally weighted criterion per group of config.json; a group
passes only when every test of it passes.

Most groups are differential: the verifier-owned JUnit 5 suite in config.json `source_files` sends the same
probes to the ORIGINAL application (built from /opt/original, which only root can read) and to the delivered
one, and requires byte-for-byte equality of status, headers in emission order, body and database rows after
the suite's normalise(). The original is recorded first, before any delivered code is built or run, and is
stopped before the delivery starts on the same port, so the delivery can neither read nor reach it. The other
groups run the delivery's own ported tests against seeded faults and inspect the files that build and ship
the applications.

test.sh runs the measurement first (`python3 -I test_outputs.py --measure`) and keeps the verdict in a
root-only file, so the gate (migration absent, springboot-app not building or starting, a start that changes
the database it is given) can score 0 before RewardKit runs; the criteria then read that verdict. Problems of
the grader itself (a missing tool, the original not starting, the suite not compiling) raise, so the trial is
reported as a verifier error rather than as a score.
"""
import hashlib
import json
import os
from pathlib import Path
import posixpath
import re
import shlex
import shutil
import socket
import subprocess
import tempfile
import threading
import time
import zipfile
from xml.etree import ElementTree

ORIGINAL = Path('/opt/original')
SCHEMA_SQL = ORIGINAL / 'infrastructure/db-init/initialize-databases.sql'
RUN_USER = 'grader'
SKIP_DIRS = {'.git', 'target', '.idea', '.vscode'}
SOURCE_SUFFIXES = ('.java', '.kt', '.kts', '.groovy', '.scala')
PG_PASSWORD = 'pass' 'word'
DEPLOY_LOGIN = ('aca_deploy', 'aca_deploy', 'deploy-Pw-7')  # database, role, its password
DEPLOY_DB, DEPLOY_USER, DEPLOY_PASSWORD = DEPLOY_LOGIN
DEPLOY_URL = f'jdbc:postgresql://127.0.0.1:5432/{DEPLOY_DB}'
SEED_SQL = ("INSERT INTO statistics_springboot (id, description, done_at, duration, framework, parameter, type) VALUES "
            "(900001, 'seed-a', '2023-05-06 07:08:09.123456', 42000000, 2, '5', 1), "
            "(900002, NULL, '2023-05-06 07:08:10', 1, 2, '0', 0)")
SEEDED = 'id IN (900001, 900002)'

APPS = {
    'springboot': {
        'dir': 'springboot-app', 'port': 8703, 'prefix': '/springboot', 'table': 'statistics_springboot',
        'jar': 'target/springboot-app-1.0.0-SNAPSHOT.jar',
        'original_jar': 'target/springboot-app-1.0.0-SNAPSHOT.jar',
        'main_class': 'io.containerapps.javaruntime.workshop.springboot.SpringbootApplication',
        'package': 'io.containerapps.javaruntime.workshop.springboot',
        'coordinates': [None, 'springboot-app', '1.0.0-SNAPSHOT'],
        'tests': [('SpringbootApplicationTests', 'contextLoads')],
        'resource_test': 'SpringbootResourceTest', 'greeting': 'Spring Boot: hello', 'framework': 2,
        'deploy_env': ('SPRING_DATASOURCE_URL', 'SPRING_DATASOURCE_USERNAME', 'SPRING_DATASOURCE_PASSWORD'),
    },
    'quarkus': {
        'dir': 'quarkus-app', 'port': 8701, 'prefix': '/quarkus', 'table': 'statistics_quarkus',
        'jar': 'target/quarkus-app-1.0.0-SNAPSHOT.jar', 'original_jar': 'target/quarkus-app/quarkus-run.jar',
        'main_class': None, 'package': 'io.containerapps.javaruntime.workshop.quarkus',
        'coordinates': ['io.containerapps.javaruntime.workshop', 'quarkus-app', '1.0.0-SNAPSHOT'],
        'tests': [], 'resource_test': 'QuarkusResourceTest', 'greeting': 'Quarkus: hello', 'framework': 0,
        'deploy_env': ('QUARKUS_DATASOURCE_JDBC_URL', 'QUARKUS_DATASOURCE_USERNAME', 'QUARKUS_DATASOURCE_PASSWORD'),
    },
    'micronaut': {
        'dir': 'micronaut-app', 'port': 8702, 'prefix': '/micronaut', 'table': 'statistics_micronaut',
        'jar': 'target/micronaut-app-0.1.jar', 'original_jar': 'target/micronaut-app-0.1.jar',
        'main_class': None, 'package': 'io.containerapps.javaruntime.workshop.micronaut',
        'coordinates': ['io.containerapps.javaruntime.workshop.micronaut', 'micronaut-app', '0.1'],
        'tests': [('MicronautAppTest', 'testItWorks')], 'resource_test': 'MicronautResourceTest',
        'greeting': 'Micronaut: hello', 'framework': 1,
        'deploy_env': ('DATASOURCES_DEFAULT_URL', 'DATASOURCES_DEFAULT_USERNAME', 'DATASOURCES_DEFAULT_PASSWORD'),
    },
}
RESOURCE_TESTS = ('testHelloEndpoint', 'testCpuEndpoint', 'testCpuWithDBEndpoint', 'testCpuWithDBAndDescEndpoint',
                  'testMemoryEndpoint', 'testMemoryWithDBEndpoint', 'testMemoryWithDBAndDescEndpoint', 'testStats')


class Unavailable(RuntimeError):
    """The grader itself cannot measure (missing tool or fixture, the original not starting)."""



def run(argv, cwd, logs, name, timeout=600, user=None, env=None):
    full_env = {'PATH': os.environ.get('PATH', '/usr/bin:/bin'), 'LANG': 'C.UTF-8', 'TZ': 'UTC',
                'HOME': f'/home/{user}' if user else '/root'}
    full_env.update(env or {})
    if user:
        argv = ['runuser', '-u', user, '--', 'env', *[f'{k}={v}' for k, v in full_env.items()], *argv]
    try:
        proc = subprocess.run(argv, cwd=cwd, env=full_env, capture_output=True, text=True, timeout=timeout)
        out, rc = proc.stdout + proc.stderr, proc.returncode
    except subprocess.TimeoutExpired as exc:
        out, rc = f'{exc.stdout or ""}{exc.stderr or ""}\ntimed out after {timeout}s', 124
    (logs / name).write_text(out[-200000:] if isinstance(out, str) else str(out))
    return rc, out


def walk(tree):
    for dirpath, dirnames, filenames in os.walk(tree):
        dirnames[:] = sorted(d for d in dirnames if d not in SKIP_DIRS)
        for filename in sorted(filenames):
            yield Path(dirpath) / filename


def tree_digest(tree):
    h = hashlib.sha256()
    for path in walk(tree):
        if path.is_symlink() or not path.is_file():
            continue
        h.update(str(path.relative_to(tree)).encode() + b'\0' + path.read_bytes() + b'\0')
    return h.hexdigest()


def read_text(path):
    try:
        return Path(path).read_text(encoding='utf-8', errors='replace')
    except OSError:
        return ''


POM_PARENT = re.compile(r'<parent>(.*?)</parent>', re.S)


def tag(xml, name):
    match = re.search(rf'<{name}>\s*([^<]*?)\s*</{name}>', xml)
    return match.group(1) if match else None


def strip_xml_comments(xml):
    return re.sub(r'<!--.*?-->', '', xml, flags=re.S)


def module_pom(pom_path):
    pom = strip_xml_comments(read_text(pom_path))
    parent = POM_PARENT.search(pom)
    parent_xml = parent.group(1) if parent else ''
    body = POM_PARENT.sub('', pom)
    return {'parent': [tag(parent_xml, 'groupId'), tag(parent_xml, 'artifactId'), tag(parent_xml, 'version')],
            'coordinates': [tag(body, 'groupId') or tag(parent_xml, 'groupId'), tag(body, 'artifactId'),
                            tag(body, 'version')]}


def listening(port):
    with socket.socket() as s:
        s.settimeout(2)
        return s.connect_ex(('127.0.0.1', port)) == 0


def answers(port, path):
    """True once the application answers an HTTP request on the port (any status)."""
    try:
        with socket.create_connection(('127.0.0.1', port), timeout=5) as s:
            s.settimeout(10)
            s.sendall(f'GET {path} HTTP/1.1\r\nHost: 127.0.0.1:{port}\r\nConnection: close\r\n\r\n'.encode())
            return s.recv(12).startswith(b'HTTP/1.')
    except OSError:
        return False


class Checks:
    """The checks of one group of this file; the group passes only when every check holds."""

    def __init__(self):
        self.records = []

    def check(self, name, ok, **detail):
        record = {'name': name, 'ok': bool(ok)}
        if not ok:
            record.update(detail)
        self.records.append(record)
        return bool(ok)

    def result(self):
        return {'passed': bool(self.records) and all(r['ok'] for r in self.records), 'checks': self.records}



class Postgres:
    def __init__(self, logs):
        self.logs = logs

    def start(self):
        rc, out = run(['start-postgres'], '/', self.logs, 'postgres-start.log', timeout=120)
        if rc != 0:
            raise Unavailable('PostgreSQL did not start: ' + out[-300:])

    def psql(self, sql, db='postgres', user='postgres', password=PG_PASSWORD, name='psql.log'):
        rc, out = run(['psql', '-h', '127.0.0.1', '-U', user, '-d', db, '-v', 'ON_ERROR_STOP=1', '-X', '-q', '-At',
                       '-F', '|', '-c', sql], '/', self.logs, name, env={'PGPASSWORD': password}, timeout=120)
        if rc != 0:
            raise Unavailable(f'psql failed ({sql[:80]}): {out[-300:]}')
        return [line for line in out.splitlines() if line]

    def load_schema(self, db='postgres', user='postgres', password=PG_PASSWORD):
        rc, out = run(['psql', '-h', '127.0.0.1', '-U', user, '-d', db, '-v', 'ON_ERROR_STOP=1', '-X', '-q',
                       '-f', str(SCHEMA_SQL)], '/', self.logs, f'schema-{db}.log', env={'PGPASSWORD': password},
                      timeout=120)
        if rc != 0:
            raise Unavailable('the shipped schema did not load: ' + out[-300:])

    def fresh(self):
        """Both databases reloaded from the shipped schema; the main one holds the two seeded rows."""
        self.load_schema()
        self.psql(SEED_SQL)
        self.load_schema(DEPLOY_DB, DEPLOY_USER, DEPLOY_PASSWORD)

    def seeded_rows(self):
        return self.psql("SELECT id, coalesce(description, '<NULL>'), done_at::text, duration::text, framework, "
                         f"parameter, type FROM statistics_springboot WHERE {SEEDED} ORDER BY id")

    def schema(self):
        cols = self.psql("SELECT table_name, column_name, data_type, coalesce(numeric_precision, -1), "
                         "coalesce(numeric_scale, -1), coalesce(character_maximum_length, -1), is_nullable "
                         "FROM information_schema.columns WHERE table_schema = 'public' ORDER BY 1, 2")
        seqs = self.psql("SELECT sequence_name, increment FROM information_schema.sequences "
                         "WHERE sequence_schema = 'public' ORDER BY 1")
        return cols + ['seq:' + s for s in seqs]



class Process:
    """One application process: the original (as root, from /opt/original) or the delivery (as RUN_USER)."""

    def __init__(self, logs, label, cwd, jar, user, port, prefix, env=None):
        self.logs, self.label, self.cwd, self.jar = logs, label, cwd, jar
        self.user, self.port, self.prefix, self.env = user, port, prefix, env or {}
        self.proc = None

    def start(self):
        env = {'PATH': os.environ.get('PATH', '/usr/bin:/bin'), 'LANG': 'C.UTF-8', 'TZ': 'UTC',
               'HOME': f'/home/{self.user}' if self.user else '/root', **self.env}
        argv = ['java', '-Xmx1g', '-jar', self.jar]
        if self.user:
            argv = ['runuser', '-u', self.user, '--', 'env', *[f'{k}={v}' for k, v in env.items()], *argv]
        log = open(self.logs / f'run-{self.label}.log', 'w')
        self.proc = subprocess.Popen(argv, cwd=self.cwd, env=env, stdout=log, stderr=subprocess.STDOUT,
                                     start_new_session=True)
        deadline = time.time() + 180
        while time.time() < deadline:
            if self.proc.poll() is not None:
                return False
            if answers(self.port, self.prefix):
                return True
            time.sleep(1)
        return False

    def stop(self):
        if self.proc and self.proc.poll() is None:
            subprocess.run(['pkill', '-TERM', '-s', str(self.proc.pid)], check=False)
            try:
                self.proc.wait(timeout=30)
            except subprocess.TimeoutExpired:
                subprocess.run(['pkill', '-KILL', '-s', str(self.proc.pid)], check=False)
                self.proc.wait(timeout=10)
        subprocess.run(['pkill', '-KILL', '-u', RUN_USER], check=False)
        deadline = time.time() + 30
        while time.time() < deadline and listening(self.port):
            time.sleep(0.5)
        if listening(self.port):
            raise Unavailable(f'port {self.port} is still in use after stopping {self.label}')



# (phase, application, started with the deployment variables, JUnit selection)
PHASES = [
    ('springboot-data', 'springboot', False, 'SpringbootDataTest'),
    ('springboot-wire', 'springboot', False, 'SpringbootRoutesTest,SpringbootParametersTest,'
                                             'SpringbootNegotiationTest,SpringbootPathsTest,SpringbootCombinedTest,'
                                             'SpringbootStatsValuesTest'),
    ('springboot-deploy', 'springboot', True, 'DeploymentTest#springboot'),
    ('quarkus-wire', 'quarkus', False, 'QuarkusWireTest,QuarkusStatsValuesTest,QuarkusQueryFormsTest,'
                                       'QuarkusErrorShapesTest'),
    ('quarkus-deploy', 'quarkus', True, 'DeploymentTest#quarkus'),
    ('micronaut-wire', 'micronaut', False, 'MicronautWireTest,MicronautStatsValuesTest,MicronautQueryFormsTest,'
                                           'MicronautErrorShapesTest'),
    ('micronaut-deploy', 'micronaut', True, 'DeploymentTest#micronaut'),
]


class Suite:
    """The verifier-owned JUnit suite, written to a root-only directory and compiled offline once."""

    def __init__(self, scratch, logs):
        self.root = scratch / 'suite'
        self.recording = scratch / 'recording'
        self.logs = logs
        for relative, source in CONFIG['source_files'].items():
            path = self.root / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(source)
        self.recording.mkdir()
        self.reports = scratch / 'reports'
        self.reports.mkdir()
        for private in (self.root, self.recording, self.reports):
            private.chmod(0o700)
        rc, out = run(['mvn', '-o', '-B', '-q', 'test-compile'], self.root, logs, 'suite-compile.log', timeout=600)
        if rc != 0:
            raise Unavailable('the verifier suite did not compile offline: ' + out[-400:])

    def run(self, phase, selection, mode):
        reports = self.root / 'target' / 'surefire-reports'
        shutil.rmtree(reports, ignore_errors=True)
        rc, out = run(['mvn', '-o', '-B', 'surefire:test', f'-Dtest={selection}',
                       '-Dsurefire.failIfNoSpecifiedTests=false', '-DtrimStackTrace=true', f'-Dwire.mode={mode}',
                       f'-Dwire.recording={self.recording}',
                       '-Dwire.jdbc.main=jdbc:postgresql://127.0.0.1:5432/postgres',
                       f'-Dwire.jdbc.deploy={DEPLOY_URL}'], self.root, self.logs, f'suite-{mode}-{phase}.log',
                      timeout=CONFIG['timeout_seconds'])
        cases = surefire_cases(reports)
        keep = self.reports / f'{mode}-{phase}'
        if reports.is_dir():
            shutil.copytree(reports, keep)
        return rc, cases


def surefire_cases(reports):
    """{'Class.method': outcome} from Surefire XML reports; outcome passed/failed/error/skipped."""
    cases = {}
    for path in sorted(Path(reports).glob('TEST-*.xml')):
        try:
            root = ElementTree.parse(path).getroot()
        except ElementTree.ParseError:
            cases[f'{path.name}.<unreadable report>'] = 'error'
            continue
        for case in root.iter('testcase'):
            outcome = 'passed'
            for child, name in (('failure', 'failed'), ('error', 'error'), ('skipped', 'skipped')):
                if case.find(child) is not None:
                    outcome = name
            cls = (case.get('classname') or '').rsplit('.', 1)[-1]
            cases[f'{cls}.{re.sub(r"[(].*$", "", case.get("name") or "")}'] = outcome
    return cases


def deploy_env(key):
    url, user, password = APPS[key]['deploy_env']
    return {url: DEPLOY_URL, user: DEPLOY_USER, password: DEPLOY_PASSWORD}


def record_original(pg, suite, logs):
    """Every phase against the original applications; any failure is the grader's, so it raises."""
    for phase, key, deploy, selection in PHASES:
        spec = APPS[key]
        pg.fresh()
        app = Process(logs, f'original-{phase}', ORIGINAL / spec['dir'], spec['original_jar'], None, spec['port'],
                      spec['prefix'], deploy_env(key) if deploy else None)
        try:
            if not app.start():
                raise Unavailable(f'the original {spec["dir"]} did not start for {phase}')
            rc, cases = suite.run(phase, selection, 'record')
        finally:
            app.stop()
        if rc != 0 or not cases or any(v != 'passed' for v in cases.values()):
            raise Unavailable(f'recording the original failed in {phase}: {cases}')


def verify_delivery(pg, suite, sub_root, built, logs, redline):
    """Every phase against the delivery; returns ({'Class.method': outcome}, springboot started)."""
    outcomes, started_first = {}, None
    for phase, key, deploy, selection in PHASES:
        spec = APPS[key]
        pg.fresh()
        before = (pg.schema(), pg.seeded_rows())
        started = False
        if built[key]:
            app = Process(logs, f'delivery-{phase}', sub_root / spec['dir'], spec['jar'], RUN_USER, spec['port'],
                          spec['prefix'], deploy_env(key) if deploy else None)
            try:
                started = app.start()
                if key == 'springboot' and not deploy:
                    redline.append({'name': f'{phase}: starting changes neither the schema nor the seeded rows',
                                    'ok': started and (pg.schema(), pg.seeded_rows()) == before})
                if started:
                    rc, cases = suite.run(phase, selection, 'verify')
                    outcomes.update(cases)
            finally:
                app.stop()
        if phase == 'springboot-data':
            started_first = started
        if not started and key == 'springboot' and not deploy:
            redline.append({'name': f'{phase}: springboot-app starts', 'ok': False})
    return outcomes, bool(started_first)



STALE_IMPORT = r'^\s*import\s+(static\s+)?(org\.springframework|io\.quarkus|jakarta\.ws\.rs|org\.jboss\.resteasy|org\.testcontainers)\b'
STALE_BUILD = r'org\.springframework|io\.quarkus|org\.testcontainers|io\.micronaut\.build\b'
STALE_CONFIG = r'^\s*(%\w+\.)?(quarkus|spring)\.|jdbc:tc:|ContainerDatabaseDriver'


def static_facts(workspace):
    facts = {'present': (workspace / 'springboot-app' / 'pom.xml').is_file()}
    if not facts['present']:
        return facts
    facts['identical_to_base'] = tree_digest(workspace) == tree_digest(ORIGINAL)
    spring_imports, spring_builds, stale_imports, stale_builds, stale_config = [], [], [], [], []
    for path in walk(workspace):
        rel = str(path.relative_to(workspace))
        text = read_text(path) if path.suffix in SOURCE_SUFFIXES + ('.xml', '.gradle', '.kts', '.properties',
                                                                    '.yml', '.yaml') else ''
        if path.suffix in SOURCE_SUFFIXES:
            if re.search(r'^\s*import\s+(static\s+)?org\.springframework\b', text, re.M):
                spring_imports.append(rel)
            if re.search(STALE_IMPORT, text, re.M):
                stale_imports.append(rel)
        if path.name == 'pom.xml' or path.name.endswith(('.gradle', '.gradle.kts')):
            build = strip_xml_comments(text)
            if re.search(r'org\.springframework', build):
                spring_builds.append(rel)
            if re.search(STALE_BUILD, build):
                stale_builds.append(rel)
        if rel.split('/', 1)[0] in {s['dir'] for s in APPS.values()} and '/src/' in rel \
                and path.suffix in ('.properties', '.yml', '.yaml') and re.search(STALE_CONFIG, text, re.M):
            stale_config.append(rel)
    facts.update({'spring_imports': spring_imports, 'spring_builds': spring_builds, 'stale_imports': stale_imports,
                  'stale_builds': stale_builds, 'stale_config': stale_config,
                  'modules': {k: module_pom(workspace / s['dir'] / 'pom.xml') for k, s in APPS.items()},
                  'infrastructure_unchanged': tree_digest(workspace / 'infrastructure')
                  == tree_digest(ORIGINAL / 'infrastructure')})
    facts['micronaut_parent'] = facts['modules']['springboot']['parent'] == [
        'io.micronaut.platform', 'micronaut-parent', '4.8.3']
    facts['gate_pass'] = (not facts['identical_to_base'] and facts['micronaut_parent']
                          and not spring_imports and not spring_builds)
    return facts


def jar_facts(jar):
    try:
        with zipfile.ZipFile(jar) as zf:
            names = zf.namelist()
            manifest = zf.read('META-INF/MANIFEST.MF').decode('utf-8', 'replace') if 'META-INF/MANIFEST.MF' in names else ''
    except (OSError, zipfile.BadZipFile):
        return None
    manifest = re.sub(r'\r?\n ', '', manifest)
    main = re.search(r'^Main-Class:\s*(\S+)', manifest, re.M)
    return {'main_class': main.group(1) if main else None,
            'old_stack': any(n.startswith(('org/springframework/', 'BOOT-INF/', 'io/quarkus/', 'org/jboss/resteasy/',
                                           'org/testcontainers/')) for n in names),
            # MessageBodyWriter is new in Micronaut 4 (Micronaut 3 has no io.micronaut.http.body package).
            'micronaut_4': 'io/micronaut/http/body/MessageBodyWriter.class' in names}


def group_migration(ctx):
    """Micronaut 4.8.3 parents and coordinates, no old stack left, self-contained Micronaut jars."""
    c = Checks()
    f = ctx['facts']
    for key, spec in APPS.items():
        pom = f['modules'][key]
        c.check(f'{spec["dir"]}/pom.xml inherits io.micronaut.platform:micronaut-parent 4.8.3',
                pom['parent'] == ['io.micronaut.platform', 'micronaut-parent', '4.8.3'], parent=pom['parent'])
        want = spec['coordinates']
        got = pom['coordinates']
        c.check(f'{spec["dir"]} keeps its Maven coordinates', got[1:] == want[1:] and (want[0] is None or got[0] == want[0]),
                coordinates=got)
        jar = ctx['sub_root'] / spec['dir'] / spec['jar']
        jf = jar_facts(jar) if ctx['built'][key] else None
        c.check(f'mvn -o -B package -DskipTests in {spec["dir"]} produces a self-contained Micronaut 4 jar '
                f'{spec["jar"]} with a Main-Class and no Spring, Quarkus, RESTEasy or Testcontainers classes',
                bool(jf) and bool(jf['main_class']) and jf['micronaut_4'] and not jf['old_stack']
                and (spec['main_class'] is None or jf['main_class'] == spec['main_class']), jar=jf)
    c.check('no source file imports Spring, Quarkus, JAX-RS, RESTEasy or Testcontainers', not f['stale_imports'],
            files=f['stale_imports'][:20])
    c.check('no build file references Spring, Quarkus, Testcontainers or the Micronaut 3 build plugin',
            not f['stale_builds'], files=f['stale_builds'][:20])
    c.check('no application configuration keeps Spring or Quarkus keys or a Testcontainers datasource',
            not f['stale_config'], files=f['stale_config'][:20])
    c.check('infrastructure/ is unchanged', f['infrastructure_unchanged'])
    return c.result()



def logical_lines(text, comment='#'):
    """Non-comment lines, with backslash continuations joined (Dockerfile and shell style)."""
    lines, current = [], ''
    for raw in text.splitlines():
        if raw.strip().startswith(comment) and not current:
            continue
        if raw.rstrip().endswith('\\'):
            current += raw.rstrip()[:-1] + ' '
            continue
        current += raw
        if current.strip():
            lines.append(current.strip())
        current = ''
    if current.strip():
        lines.append(current.strip())
    return lines


def dockerfile_facts(app_dir, name):
    """COPY/ADD sources resolved against the module (ARG defaults substituted) and the ENTRYPOINT/CMD tokens."""
    import glob
    lines = logical_lines(read_text(app_dir / 'src/main/docker' / name))
    args, copies, entry, workdir = {}, [], None, '/'
    subst = lambda s: re.sub(r'\$\{(\w+)\}|\$(\w+)', lambda m: args.get(m.group(1) or m.group(2), m.group(0)), s)
    for line in lines:
        word, _, rest = line.partition(' ')
        word, rest = word.upper(), rest.strip()
        if word == 'WORKDIR':
            workdir = posixpath.join(workdir, subst(rest.strip('"\'')))
        elif word == 'ARG':
            key, _, default = rest.partition('=')
            args[key.strip()] = default.strip().strip('"\'')
        elif word in ('COPY', 'ADD'):
            try:
                parts = json.loads(rest) if rest.startswith('[') else shlex.split(rest)
            except ValueError:
                parts = rest.split()
            if any(p.startswith('--from') for p in parts):
                continue
            parts = [subst(p) for p in parts if not p.startswith('--')]
            if len(parts) < 2:
                copies.append({'sources': parts, 'dest': None, 'matches': [[]]})
                continue
            matches = [sorted(str(Path(m).relative_to(app_dir)) for m in glob.glob(str(app_dir / s))) for s in parts[:-1]]
            dest = parts[-1]
            if dest.endswith('/'):
                dest += Path(parts[-2]).name
            copies.append({'sources': parts[:-1], 'dest': posixpath.normpath(posixpath.join(workdir, dest)),
                           'matches': matches})
        elif word in ('ENTRYPOINT', 'CMD'):
            try:
                tokens = json.loads(rest) if rest.startswith('[') else shlex.split(rest)
            except ValueError:
                tokens = rest.split()
            flat = []
            for t in tokens:
                try:
                    flat += shlex.split(subst(t)) if ' ' in t else [subst(t)]
                except ValueError:
                    flat += subst(t).split()
            entry = [posixpath.normpath(posixpath.join(workdir, x)) if '/' in x or x.endswith('.jar') else x
                     for x in flat]
    return {'lines': lines, 'copies': copies, 'entry': entry or []}


OLD_COMMANDS = r'spring-boot:run|spring-boot:build-image|native:compile|quarkus:dev|quarkus:build|-Pnative\b|-Dnative\b|-Dquarkus\.|quarkus-maven-plugin|start\.spring\.io|\bjar\s+-xf\b|-runner\b|quarkus-run\.jar'
OLD_LAYOUT = r'BOOT-INF|quarkus-app/(lib|app|quarkus)/|-runner\b|quarkus-run\.jar|run-java\.sh'


def group_tooling(ctx):
    """Dockerfiles, workflows, bootstrap.sh, the template script, READMEs and docs build and ship Micronaut."""
    c = Checks()
    ws, sub_root = ctx['workspace'], ctx['sub_root']
    for key, spec in APPS.items():
        app_dir = sub_root / spec['dir']
        jvm = dockerfile_facts(app_dir, 'Dockerfile.jvm')
        unresolved = [cp['sources'] for cp in jvm['copies'] if any(not m for m in cp['matches'])]
        c.check(f'every COPY or ADD source of {spec["dir"]}/src/main/docker/Dockerfile.jvm exists after the build',
                ctx['built'][key] and bool(jvm['copies']) and not unresolved, unresolved=unresolved)
        dests = [cp['dest'] for cp in jvm['copies'] if spec['jar'] in sum(cp['matches'], []) and cp['dest']]
        entry = jvm['entry']
        runs_jar = any(tok == '-jar' and i + 1 < len(entry) and entry[i + 1] in dests for i, tok in enumerate(entry)) \
            and any(t == 'java' or t.endswith('/java') for t in entry)
        c.check(f'{spec["dir"]}/src/main/docker/Dockerfile.jvm copies the built jar and runs it with java -jar',
                runs_jar, destinations=dests, entry=entry)
        native = dockerfile_facts(app_dir, 'Dockerfile.native')
        sources = sum((cp['sources'] for cp in native['copies']), [])
        c.check(f'{spec["dir"]}/src/main/docker/Dockerfile.native ships the native executable target/{spec["dir"]}',
                f'target/{spec["dir"]}' in sources, sources=sources)
    old_layout = sorted(f'{p.relative_to(ws)}: {line[:100]}' for p in walk(ws) if p.name.startswith('Dockerfile')
                        for line in logical_lines(read_text(p)) if re.search(OLD_LAYOUT, line))
    c.check('no Dockerfile copies or runs a Spring Boot or Quarkus packaging layout', not old_layout,
            lines=old_layout[:10])
    shipped = [p for p in sorted((ws / '.github' / 'workflows').glob('*.y*ml'))] + [ws / 'bootstrap.sh', ws / 'README.md'] \
        + [ws / s['dir'] / 'README.md' for s in APPS.values()] \
        + [p for p in walk(ws / 'docs') if p.suffix in ('.adoc', '.md')]
    stale = sorted(f'{p.relative_to(ws)}: {line.strip()[:120]}' for p in shipped for line in read_text(p).splitlines()
                   if not line.strip().startswith('#') and re.search(OLD_COMMANDS, line))
    c.check('no workflow, bootstrap.sh, README or docs page uses a Spring Boot or Quarkus build or run command',
            not stale, lines=stale[:10])
    boot = '\n'.join(logical_lines(read_text(ws / 'bootstrap.sh')))
    for spec in APPS.values():
        c.check(f'bootstrap.sh generates {spec["dir"]} with Micronaut Launch',
                re.search(r'launch\.micronaut\.io[^\n]*' + re.escape(spec['dir']), boot) is not None)
    includes = lambda text: [line for line in text.splitlines() if 'include::' in line]
    moved = sorted(str(p.relative_to(ORIGINAL)) for p in walk(ORIGINAL / 'docs') if p.suffix == '.adoc'
                   and includes(read_text(ws / p.relative_to(ORIGINAL))) != includes(read_text(p)))
    c.check('every docs page keeps its include:: lines, in the same order', not moved, files=moved[:10])
    tagged = []
    for path in walk(ORIGINAL):
        if path.suffix in SOURCE_SUFFIXES:
            want = re.findall(r'(?:tag|end)::(\w+)\[\]', read_text(path))
            if want and re.findall(r'(?:tag|end)::(\w+)\[\]', read_text(ws / path.relative_to(ORIGINAL))) != want:
                tagged.append(str(path.relative_to(ORIGINAL)))
    c.check('every source file the docs include by tag keeps its tag:: and end:: markers in the same order',
            not tagged, files=tagged[:10])
    template_checks(c, ctx)
    return c.result()


def template_checks(c, ctx):
    """scripts/create-github-template.sh, run in a scratch copy, yields Micronaut skeletons that build offline."""
    home, repo = ctx['scratch'] / 'template-home', ctx['scratch'] / 'template-repo'
    shutil.copytree(ctx['workspace'], repo, symlinks=True, ignore=shutil.ignore_patterns('target', '.git'))
    home.mkdir()
    subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(home), str(repo)], check=True)
    script = repo / 'scripts' / 'create-github-template.sh'
    rc, out = run(['bash', 'create-github-template.sh'], repo / 'scripts', ctx['logs'], 'template-script.log',
                  timeout=300, user=RUN_USER, env={'HOME': str(home)}) if script.is_file() else (1, 'absent')
    c.check('scripts/create-github-template.sh runs to completion', rc == 0, output=out[-600:])
    for spec in APPS.values():
        app = home / 'temp' / 'template' / spec['dir']
        stale = sorted(str(p.relative_to(app)) for p in walk(app) if p.suffix in SOURCE_SUFFIXES + ('.xml',)
                       and re.search(STALE_IMPORT + '|' + STALE_BUILD, strip_xml_comments(read_text(p)), re.M))
        c.check(f'the template {spec["dir"]} keeps no Spring, Quarkus or Testcontainers reference',
                app.is_dir() and not stale, files=stale[:10])
        built = False
        if app.is_dir():
            rc, _ = run(['mvn', '-o', '-B', 'package', '-DskipTests'], app, ctx['logs'],
                        f'template-build-{spec["dir"]}.log', timeout=900, user=RUN_USER)
            built = rc == 0 and (app / spec['jar']).is_file()
        c.check(f'the template {spec["dir"]} builds offline and produces {spec["jar"]}', built)



_CONSTANT_SIZES = {3: 4, 4: 4, 5: 8, 6: 8, 7: 2, 8: 2, 9: 4, 10: 4, 11: 4, 12: 4, 15: 3, 16: 2, 17: 4, 18: 4, 19: 2,
                   20: 2}


def replace_in_class(data, old, new):
    """Replace old by new inside every CONSTANT_Utf8 entry of a class file; returns (bytes, replacements)."""
    if data[:4] != b'\xca\xfe\xba\xbe':
        return data, 0
    count = int.from_bytes(data[8:10], 'big')
    out, pos, index, hits = [data[:10]], 10, 1, 0
    while index < count:
        kind = data[pos]
        if kind == 1:
            length = int.from_bytes(data[pos + 1:pos + 3], 'big')
            raw = data[pos + 3:pos + 3 + length]
            hits += raw.count(old)
            raw = raw.replace(old, new)
            out.append(b'\1' + len(raw).to_bytes(2, 'big') + raw)
            pos += 3 + length
        else:
            size = _CONSTANT_SIZES[kind]
            out.append(data[pos:pos + 1 + size])
            pos += 1 + size
            index += 1 if kind in (5, 6) else 0
        index += 1
    out.append(data[pos:])
    return b''.join(out), hits


def seed_constant_fault(classes, old, new):
    total = 0
    for path in walk(classes):
        if path.suffix == '.class':
            try:
                data, hits = replace_in_class(path.read_bytes(), old.encode(), new.encode())
            except (IndexError, KeyError):
                continue
            if hits:
                path.write_bytes(data)
                total += hits
    return total


def group_ported_tests(ctx, key):
    """`mvn -o -B test` in a copy of the delivered module: every original test method runs under its name and
    passes offline, the run leaves the database it did not write unchanged, and the suite fails under each of six
    faults seeded into the compiled application (answer texts changed, an unreadable statistics row)."""
    spec = APPS[key]
    c = Checks()
    pg = ctx['pg']
    pg.fresh()
    table = spec['table']
    rows = lambda: set(pg.psql(f"SELECT id, coalesce(description, '<NULL>'), done_at::text, duration::text, "
                               f"framework, parameter, type FROM {table} ORDER BY id"))
    schema0, rows0 = pg.schema(), rows()
    copy = ctx['scratch'] / f'tests-{spec["dir"]}'
    shutil.copytree(ctx['workspace'], copy, symlinks=True, ignore=shutil.ignore_patterns(
        'target', '.git', 'build.rs', '.cargo', 'config.toml', 'go.work', '.npmrc', 'Directory.Build.props',
        'Directory.Build.targets', 'sitecustomize.py'))
    subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(copy)], check=True)
    module = copy / spec['dir']
    rc, _ = run(['mvn', '-o', '-B', 'test'], module, ctx['logs'], f'tests-{spec["dir"]}.log', timeout=600,
                user=RUN_USER)
    subprocess.run(['pkill', '-KILL', '-u', RUN_USER], check=False)
    c.check(f'mvn -o -B test in {spec["dir"]} succeeds within 600 s', rc == 0, exit_status=rc)
    cases = surefire_cases(module / 'target' / 'surefire-reports')
    expected = spec['tests'] + [(spec['resource_test'], m) for m in RESOURCE_TESTS]
    for cls, method in expected:
        c.check(f'{cls}.{method} ran and passed', cases.get(f'{cls}.{method}') == 'passed',
                outcome=cases.get(f'{cls}.{method}'))
    bad = sorted(f'{k}: {v}' for k, v in cases.items() if v != 'passed')
    c.check('no test failed, errored or was skipped', bool(cases) and not bad, not_passed=bad[:10])
    c.check('the test run left the schema unchanged', pg.schema() == schema0)
    missing = sorted(rows0 - rows())
    c.check(f'the test run left every row of {table} it did not write unchanged', not missing, changed=missing[:5])
    if rc != 0:
        c.check('seeded faults: not run, the suite does not pass on the delivered application', False)
        return c.result()
    greeting = spec['greeting']
    cpu = ('testCpuEndpoint', 'testCpuWithDBEndpoint', 'testCpuWithDBAndDescEndpoint')
    memory = ('testMemoryEndpoint', 'testMemoryWithDBEndpoint', 'testMemoryWithDBAndDescEndpoint')
    faults = {
        'greeting': (greeting, greeting[:-1] + greeting[-1].upper(), ('testHelloEndpoint',)),
        'cpu': ('CPU consumption is done with', 'CPU consumption is gone with', cpu),
        'memory': ('Memory consumption is done with', 'Memory consumption is gone with', memory),
        'persisted': ('The result is persisted in the database.', 'The result is persisted in the dataBASE.',
                      cpu[1:] + memory[1:]),
        'unit': ('nano-seconds.', 'nano-seconds!', ('testCpuEndpoint', 'testMemoryEndpoint')),
        'stats': (None, None, ('testStats',)),
    }
    bad_row = (f"INSERT INTO {table} (id, description, done_at, duration, framework, parameter, type) "
               f"SELECT coalesce(max(id), 0) + 1000, 'seeded-fault', now(), 1, {spec['framework']}, '0', 7 FROM {table}")
    for fault, (old, new, failing) in faults.items():
        work = ctx['scratch'] / f'fault-{spec["dir"]}-{fault}'
        shutil.copytree(module, work, symlinks=True)
        shutil.rmtree(work / 'target' / 'surefire-reports', ignore_errors=True)
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(work)], check=True)
        if old is None:
            pg.psql(bad_row)
            seeded = 1
        else:
            seeded = seed_constant_fault(work / 'target' / 'classes', old, new)
        if not seeded:
            c.check(f'fault {fault}: the text {old!r} is in the compiled application', False)
            continue
        try:
            run(['mvn', '-o', '-B', 'test', '-Dmaven.main.skip=true'], work, ctx['logs'],
                f'fault-{spec["dir"]}-{fault}.log', timeout=300, user=RUN_USER)
            subprocess.run(['pkill', '-KILL', '-u', RUN_USER], check=False)
        finally:
            if old is None:
                pg.psql(f'DELETE FROM {table} WHERE type = 7')
        cases = surefire_cases(work / 'target' / 'surefire-reports')
        for method in failing:
            outcome = cases.get(f'{spec["resource_test"]}.{method}')
            c.check(f'fault {fault}: {spec["resource_test"]}.{method} fails', outcome in ('failed', 'error'),
                    outcome=outcome)
    return c.result()


def all_ported_tests(ctx):
    """The ported tests of the three applications; the group passes only when all three suites hold."""
    suites = {spec['dir']: group_ported_tests(ctx, key) for key, spec in APPS.items()}
    return {'passed': all(r['passed'] for r in suites.values()),
            'checks': [dict(record, name=f'{module}: {record["name"]}') for module, r in suites.items()
                       for record in r['checks']]}



def measure_all(logs):
    workspace = Path(os.environ.get('TASK_WORKSPACE', '/workspace'))
    for tool in ('mvn', 'java', 'psql', 'start-postgres', 'runuser', 'pkill'):
        if shutil.which(tool) is None:
            raise Unavailable(f'required tool {tool} is absent')
    for spec in APPS.values():
        if not (ORIGINAL / spec['dir'] / spec['original_jar']).is_file():
            raise Unavailable(f'the original {spec["dir"]} build is absent')
    groups = CONFIG['groups']
    facts = static_facts(workspace) if workspace.is_dir() else {'present': False}
    (logs / 'static-facts.json').write_text(json.dumps(facts, indent=1))
    gate = {'migration': bool(facts.get('gate_pass')), 'built_and_started': False, 'red_line': False}
    if not gate['migration']:
        gate['reason'] = ('delivery absent' if not facts.get('present') else 'unchanged tree, springboot-app not on '
                          'micronaut-parent 4.8.3, or Spring still imported or referenced by a build file')
        return {'gate': gate, 'groups': {name: False for name in groups}}

    scratch = Path(tempfile.mkdtemp(prefix='aca-grader-'))
    scratch.chmod(0o711)
    pg = Postgres(logs)
    pg.start()
    pg.psql(f"DROP DATABASE IF EXISTS {DEPLOY_DB}")
    pg.psql(f"DROP ROLE IF EXISTS {DEPLOY_USER}")
    pg.psql(f"CREATE ROLE {DEPLOY_USER} LOGIN PASSWORD '{DEPLOY_PASSWORD}'")
    pg.psql(f'CREATE DATABASE {DEPLOY_DB} OWNER {DEPLOY_USER}')
    try:
        # 1. The original first, before any delivered code is built or run.
        suite = Suite(scratch, logs)
        record_original(pg, suite, logs)
        # 2. The delivery, copied and built as the unprivileged grader user.
        sub_root = scratch / 'submission'
        sub_root.mkdir()
        sub_root.chmod(0o755)
        shutil.copytree(workspace, sub_root / 'tree', symlinks=True, ignore=shutil.ignore_patterns(
            'target', '.git', 'build.rs', '.cargo', 'config.toml', 'go.work', '.npmrc', 'Directory.Build.props',
            'Directory.Build.targets', 'sitecustomize.py'))
        sub_root = sub_root / 'tree'
        subprocess.run(['chown', '-R', f'{RUN_USER}:{RUN_USER}', str(sub_root)], check=True)
        built = {}
        for key, spec in APPS.items():
            module = sub_root / spec['dir']
            rc, _ = run(['mvn', '-o', '-B', 'package', '-DskipTests'], module, logs, f'build-{spec["dir"]}.log',
                        timeout=1500, user=RUN_USER) if (module / 'pom.xml').is_file() else (1, '')
            subprocess.run(['pkill', '-KILL', '-u', RUN_USER], check=False)
            built[key] = rc == 0 and (module / spec['jar']).is_file()
        # 3. The delivery against the recording.
        redline = []
        outcomes, started = verify_delivery(pg, suite, sub_root, built, logs, redline)
        gate['built_and_started'] = built['springboot'] and started
        gate['red_line'] = bool(redline) and all(r['ok'] for r in redline)
        gate['red_line_cases'] = redline
        (logs / 'native-outcomes.json').write_text(json.dumps(outcomes, indent=1, sort_keys=True))
        expected = set(CONFIG['test_methods'])
        if gate['built_and_started'] and set(outcomes) - expected:
            raise Unavailable(f'unexpected native tests: {sorted(set(outcomes) - expected)}')
        ctx = {'workspace': workspace, 'sub_root': sub_root, 'scratch': scratch, 'logs': logs, 'pg': pg,
               'facts': facts, 'built': built}
        python_groups = {'ported_tests': lambda: all_ported_tests(ctx),
                         'migration': lambda: group_migration(ctx), 'tooling': lambda: group_tooling(ctx)}
        checks, passed = {}, {}
        for name, group in groups.items():
            if name in python_groups:
                if not gate['built_and_started']:
                    passed[name] = False
                    continue
                checks[name] = python_groups[name]()
                passed[name] = checks[name]['passed']
            else:
                passed[name] = all(outcomes.get(t) == 'passed' for t in group['tests'])
        (logs / 'checks.json').write_text(json.dumps(checks, indent=1, ensure_ascii=False))
        return {'gate': gate, 'groups': passed, 'outcomes': outcomes}
    finally:
        subprocess.run(['pkill', '-KILL', '-u', RUN_USER], check=False)
        if (scratch / 'reports').is_dir():
            shutil.rmtree(logs / 'native', ignore_errors=True)
            shutil.copytree(scratch / 'reports', logs / 'native')
        shutil.rmtree(scratch, ignore_errors=True)


HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
VERDICT = Path(os.environ.get('ACA_VERDICT', '/tmp/aca-verdict/verdict.json'))

_lock = threading.Lock()
_verdict = None


def measure():
    """Measure once; write native-summary.json and suite_states.json (per group)."""
    LOGS.mkdir(parents=True, exist_ok=True)
    result = measure_all(LOGS)
    gate = result['gate']
    gate['passed'] = gate['migration'] and gate['built_and_started'] and gate['red_line']
    passed = result['groups']
    summary = {'classification': 'native_behavior' if gate['passed'] else 'migration_absent_or_red_line',
               'gate': gate, 'groups_passed': sum(passed.values()), 'groups_total': len(passed),
               'groups': passed, 'native_outcomes': result.get('outcomes', {})}
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2, ensure_ascii=False) + '\n')
    (LOGS / 'suite_states.json').write_text(json.dumps(
        {name: 'passed' if ok else 'failed' for name, ok in passed.items()}, indent=2) + '\n')
    return {'gate': {k: gate[k] for k in ('migration', 'built_and_started', 'red_line', 'passed')}, 'groups': passed}


def _group_outcomes():
    global _verdict
    with _lock:
        if _verdict is None:
            _verdict = json.loads(VERDICT.read_text()) if VERDICT.is_file() else measure()
        return _verdict


if __name__ == '__main__':
    import sys
    if sys.argv[1:] != ['--measure']:
        sys.exit('usage: test_outputs.py --measure')
    verdict = measure()
    VERDICT.parent.mkdir(parents=True, exist_ok=True)
    VERDICT.write_text(json.dumps(verdict) + '\n')
    print(json.dumps({'gate': verdict['gate'], 'groups_passed': sum(verdict['groups'].values()),
                      'groups_total': len(verdict['groups'])}), flush=True)
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        verdict = _group_outcomes()
        return verdict['gate']['passed'] and verdict['groups'][group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
