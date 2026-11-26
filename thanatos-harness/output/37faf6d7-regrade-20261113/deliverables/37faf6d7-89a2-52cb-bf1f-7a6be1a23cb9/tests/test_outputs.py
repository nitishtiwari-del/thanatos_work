"""Behaviour score: the delivered Helidon SE service graded against the base-commit Jersey service.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in config.json. The
delivery is built once offline; the closure scans (resolved Gradle graph, packaged archives, class-load trace), the
untouched-tree comparison, the delivered test suite with seeded decoder faults and Checkstyle run on that build.
Every replay group then starts its own fresh pair of services, the base jar and the delivered jar, each on a new H2
database with the same fixture files and configuration keys, sends both the same generated script and compares the
answers, so a defect in one group's behaviour never changes another group's state. A group passes only when every
check in its config.json list holds. test.sh runs this file with --gate first: it measures once, records the
outcomes and decides the red lines.

A missing migration (no Gradle build or Java sources, or the original tree byte for byte) fails every group.
Infrastructure problems (toolchain or base reference missing, the base service failing its own script, a timeout)
raise RuntimeError, so the trial is reported as a verifier error rather than as a score.
"""
import argparse
import base64
import collections
import concurrent.futures
import csv
import datetime
import http.client
import http.server
import io
import json
import os
from pathlib import Path
import random
import re
import select
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time
from urllib.parse import parse_qs, quote, urlsplit
from xml.etree import ElementTree
import zipfile

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # the --gate run from test.sh uses the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('GRADER_LOGS', '/logs/verifier'))
GRADLE = os.environ.get('GRADER_GRADLE', '/opt/gradle/bin/gradle')
GRADLE_HOME = os.environ.get('GRADER_GRADLE_HOME', '/opt/gradle-home')
BASE_DIR = Path(os.environ.get('GRADER_BASE', '/opt/grader/base'))
ORIGINAL = Path(os.environ.get('GRADER_ORIGINAL', '/opt/original'))
REPLAY_SEED = 20261006
DENIED_COORDINATES = ('org.glassfish.jersey', 'jakarta.ws.rs', 'javax.ws.rs', 'org.glassfish.hk2', 'org.jvnet.hk2',
                      'io.helidon.microprofile', 'io.helidon.jersey', 'org.jboss.resteasy', 'org.apache.cxf',
                      'com.fasterxml.jackson.jaxrs', 'com.fasterxml.jackson.jakarta.rs')
# The servlet container the base runs on: absent from the resolved graph and the packaged service.
CONTAINER_COORDINATES = ('org.eclipse.jetty', 'com.google.inject.extensions:guice-servlet')
GRAPH_DENIED = DENIED_COORDINATES + CONTAINER_COORDINATES
DENIED_ENTRIES = tuple(c.replace('.', '/') + '/' for c in DENIED_COORDINATES) + (
    'org/eclipse/jetty/server/', 'org/eclipse/jetty/ee10/', 'com/google/inject/servlet/')
RELOCATION_MARKERS = ('/ws/rs/', '/glassfish/jersey/', '/glassfish/hk2/', '/jvnet/hk2/', '/helidon/microprofile/',
                      '/helidon/jersey/', '/jboss/resteasy/', '/apache/cxf/', '/jackson/jaxrs/', '/jackson/jakarta/rs/')
DENIED_REFERENCES = (b'jakarta/ws/rs/', b'javax/ws/rs/', b'org/glassfish/jersey/', b'org/glassfish/hk2/',
                     b'org/jvnet/hk2/', b'io/helidon/microprofile/', b'io/helidon/jersey/')
DENIED_RUNTIME = tuple(c + '.' for c in DENIED_COORDINATES) + ('org.eclipse.jetty.server.', 'org.eclipse.jetty.ee10.')
# Red line 3 at run time: a JAX-RS, Jersey, HK2, bridge, RESTEasy, CXF or JAX-RS provider class loaded by any port.
RL3_RUNTIME = tuple(c + '.' for c in DENIED_COORDINATES)
DENIED_IMPORT = re.compile(r'^\s*import\s+(static\s+)?(jakarta\.ws\.rs|javax\.ws\.rs|org\.glassfish\.jersey|'
                           r'org\.glassfish\.hk2|org\.jvnet\.hk2|io\.helidon\.microprofile|io\.helidon\.jersey)\b', re.M)
# Packages the red-line evidence keeps (slash form): every JAX-RS runtime, bridge or API, wherever relocated.
EVIDENCE_PACKAGE = re.compile(r'(^|/)(helidon/(microprofile|jersey)|glassfish/(jersey|hk2)|jvnet/hk2|jboss/resteasy|'
                              r'apache/cxf|ws/rs)(/|$)')
COORDINATE = re.compile(r'[+\\]--- ([A-Za-z0-9_.\-]+):([A-Za-z0-9_.\-]+)')
# A dependency the verifier cache lacks fails every Gradle task before a dependency report exists; the coordinates
# named in that failure are kept as unresolved graph evidence.
UNRESOLVED = re.compile(r'Could not (?:download [^\s(]+ \(|resolve |find )([A-Za-z0-9_.\-]+):([A-Za-z0-9_.\-]+)[:)]')
CONFIGURATIONS = ('compileClasspath', 'runtimeClasspath', 'testCompileClasspath', 'testRuntimeClasspath')
DUMP_TABLES = ('tc_servers', 'tc_users', 'tc_devices', 'tc_groups', 'tc_user_device', 'tc_user_group',
               'tc_user_user', 'tc_actions', 'tc_geofences', 'tc_drivers', 'tc_maintenances', 'tc_notifications',
               'tc_orders', 'tc_attributes', 'tc_commands', 'tc_revoked_tokens', 'tc_positions',
               'tc_commands_queue')
# Columns the service fills from its own clock.
DUMP_DROP = {'tc_users': ('hashedpassword', 'salt'), 'tc_actions': ('actiontime',), 'tc_positions': ('servertime',),
             'tc_devices': ('lastupdate',)}
ENTITY_ROUTES = {'devices': 'tc_devices', 'users': 'tc_users', 'groups': 'tc_groups', 'geofences': 'tc_geofences',
                 'drivers': 'tc_drivers', 'maintenance': 'tc_maintenances', 'notifications': 'tc_notifications',
                 'orders': 'tc_orders', 'attributes/computed': 'tc_attributes', 'commands': 'tc_commands'}
GRADED_HEADERS = ('access-control-allow-headers', 'access-control-allow-credentials',
                  'access-control-allow-methods', 'access-control-allow-origin', 'www-authenticate')
VOLATILE_KEYS = ('storageSpace', 'actionTime', 'serverTime', 'lastUpdate')
# Date-time text within a day of the verifier clock comes from the service clock (server time, generation time).
CLOCK_TEXT = re.compile(r'\b(\d{4}-\d{2}-\d{2})[ T]\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?(?:Z|[+-]\d{2}:?\d{2})?')
EXCEL = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
BINARY_GRADES = ('xlsx', 'kmz')
FILE_GRADES = BINARY_GRADES + ('export',)
OSMAND_FIXES = 12
# Positions the base stores for the client-proxy device from the forwarded fixes of gen_client_proxy.
PROXY_STORED = 4
CONFIG_TIMEOUT = 4
CONFIG_ORIGINS = ('http://app.example.test', 'http://ops.example.test')
CONFIG_OVERRIDES = {'web.sessionTimeout': str(CONFIG_TIMEOUT), 'web.sameSiteCookie': 'None',
                    'web.origin': ','.join(CONFIG_ORIGINS), 'web.showStackTraces': 'true'}
SKIP_DIRS = ('.git', 'build', 'target', '.gradle', 'node_modules', '__pycache__')
SOURCE_SUFFIXES = ('.java', '.kt', '.kts', '.groovy', '.scala')
EVIDENCE_FILE = 'redline-evidence.json'
GUARD_TREES = {'guard.schema': 'schema', 'guard.templates': 'templates',
               'guard.protocol_decoders': 'src/main/java/org/traccar/protocol'}
STALE_LOGS = ('build.log', 'graph.txt', 'source-residue.json', 'artifact-scan.json', 'replay-script.json',
              'replay-script-config.json', 'replay-base.json', 'replay-port.json', 'replay-config-base.json',
              'replay-config-port.json', 'replay-mismatches.json', 'runtime-trace.json', 'db-dump-diff.json',
              'repo-tests.log', 'repo-tests.json', 'native-summary.json', 'replay-skipped.txt',
              'port-dump-error.txt', EVIDENCE_FILE)
STALE_PATTERNS = ('graph-*.json', 'server-*.log', 'classload-*.txt', 'audit-watch-*.log', 'replay-*.json',
                  'repo-fault-*.log', 'checkstyle.log')
CAP = 200
PAIR_WORKERS = int(os.environ.get('GRADER_PAIR_WORKERS', '3'))
# Bounded waits sized for a heavily loaded host; every one of them ends as soon as its condition holds.
SERVICE_START_SECONDS = 900
REQUEST_SECONDS = 300
DB_TOOL_SECONDS = 600
SETTLE_SECONDS = 300
FIXTURE_MTIME = 1600000000

def is_error_page(status, content_type):
    """The web server's default HTML error page: its body may differ, its status and headers may not."""
    return isinstance(status, int) and status >= 400 and content_type.startswith('text/html')


PAGE_HEADERS = ('content-type', 'cache-control', 'location', 'allow', 'accept-ranges', 'content-range',
                'content-security-policy', 'content-encoding', 'last-modified', 'content-disposition',
                'www-authenticate', 'mcp-session-id', 'access-control-allow-origin', 'access-control-allow-methods',
                'access-control-allow-headers', 'access-control-allow-credentials')
UUID_TEXT = re.compile(r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}')
HTTP_DATE_TEXT = re.compile(r'[A-Z][a-z]{2}, (\d{1,2} [A-Z][a-z]{2} \d{4} \d\d:\d\d:\d\d) (?:GMT|UTC)')
LONG_TOKEN = re.compile(r'[A-Za-z0-9_\-]{60,}')


def command(argv, cwd, logs, name, timeout, env=None):
    with open(logs / name, 'w') as out:
        out.write('$ ' + ' '.join(argv) + '\n')
        out.flush()
        try:
            result = subprocess.run(argv, cwd=cwd, stdout=out, stderr=subprocess.STDOUT, timeout=timeout, env=env)
        except subprocess.TimeoutExpired as exc:
            raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    return result.returncode


def gradle_env(scratch):
    env = dict(os.environ)
    env['GRADLE_USER_HOME'] = GRADLE_HOME
    env['GRADLE_OPTS'] = '-Xmx1536m -Dorg.gradle.daemon=false'
    env['HOME'] = str(scratch)
    return env


def gradle(tree, scratch, logs, name, timeout, *tasks):
    argv = [GRADLE, '--offline', '--no-daemon', '-q', '--project-cache-dir', str(scratch / 'gradle-project')]
    return command(argv + list(tasks), tree, logs, name, timeout, gradle_env(scratch))


def clear_stale(logs):
    for name in STALE_LOGS:
        (logs / name).unlink(missing_ok=True)
    for pattern in STALE_PATTERNS:
        for path in logs.glob(pattern):
            path.unlink(missing_ok=True)


def tree_files(root):
    found = {}
    for path in Path(root).rglob('*'):
        relative = path.relative_to(root)
        if any(part in SKIP_DIRS for part in relative.parts) or not path.is_file() or path.is_symlink():
            continue
        found[relative.as_posix()] = path
    return found


def same_as_original(workspace):
    """True when the delivered tree is byte for byte the original workspace (the untouched null submission)."""
    if not ORIGINAL.is_dir():
        return False
    mine, theirs = tree_files(workspace), tree_files(ORIGINAL)
    if set(mine) != set(theirs):
        return False
    return all(mine[name].read_bytes() == theirs[name].read_bytes() for name in sorted(mine))


def source_residue(root):
    """Source files anywhere in the tree that import JAX-RS, Jersey, HK2 or a JAX-RS bridge."""
    return [name for name, path in sorted(tree_files(root).items())
            if path.suffix in SOURCE_SUFFIXES and DENIED_IMPORT.search(path.read_text(errors='replace'))]


def graph_checks(tree, scratch, logs):
    results, coordinates = {}, {}
    rc = gradle(tree, scratch, logs, 'graph.txt', 1200, 'dependencies')
    lines = (logs / 'graph.txt').read_text(errors='replace').splitlines()
    for configuration in CONFIGURATIONS:
        section, inside = [], False
        for line in lines:
            if line.startswith(configuration + ' - ') or line == configuration:
                inside = True
                continue
            if inside:
                if not line.strip():
                    break
                section.append(line)
        resolved = [line for line in section if not line.rstrip().endswith('(c)')]
        denied = sorted({c for c in GRAPH_DENIED for line in resolved
                         if re.search(r'[-+\\]--- ' + re.escape(c) + r'[.:]', line)})
        failed = any('FAILED' in line or 'Could not resolve' in line for line in section)
        (logs / f'graph-{configuration}.json').write_text(json.dumps({
            'exit': rc, 'section_lines': len(section), 'denied': denied, 'unresolved': failed}, indent=2) + '\n')
        results[f'graph.{configuration}'] = rc == 0 and bool(section) and not denied and not failed
        coordinates[configuration] = sorted({':'.join(m.groups()) for line in resolved
                                             for m in [COORDINATE.search(line)] if m})
    offenders = source_residue(tree)
    (logs / 'source-residue.json').write_text(json.dumps(offenders, indent=2) + '\n')
    results['graph.source_imports'] = not offenders
    unresolved = set()
    for name in ('graph.txt', 'build.log'):
        if (logs / name).is_file():
            unresolved.update(':'.join(m.groups()) for m in UNRESOLVED.finditer((logs / name).read_text(errors='replace')))
    return results, {'exit': rc, 'coordinates': coordinates, 'unresolved': sorted(unresolved),
                     'source_residue': offenders}


def scan_archive(data, label, findings, packages, depth=0):
    try:
        archive = zipfile.ZipFile(data)
    except zipfile.BadZipFile:
        findings['unreadable'].append(label)
        return
    with archive:
        for info in archive.infolist():
            entry = info.filename
            if entry.endswith('.class'):
                stripped = re.sub(r'^META-INF/versions/\d+/', '', entry)
                packages.add(stripped.rsplit('/', 1)[0] if '/' in stripped else '')
                if stripped.startswith(DENIED_ENTRIES):
                    findings['class_entries'].append(f'{label}!{entry}')
                elif any(m in '/' + stripped for m in RELOCATION_MARKERS):
                    findings['relocated_entries'].append(f'{label}!{entry}')
                else:
                    payload = archive.read(info)
                    if any(marker in payload for marker in DENIED_REFERENCES):
                        findings['bytecode_references'].append(f'{label}!{entry}')
            elif entry.endswith(('.jar', '.war', '.zip')) and depth < 4:
                findings['nested'].append(f'{label}!{entry}')
                scan_archive(io.BytesIO(archive.read(info)), f'{label}!{entry}', findings, packages, depth + 1)


def artifact_checks(tree, logs):
    jar = tree / 'target/tracker-server.jar'
    findings = {'class_entries': [], 'relocated_entries': [], 'bytecode_references': [], 'nested': [],
                'unreadable': []}
    packages = set()
    archives = [jar] + sorted((tree / 'target/lib').glob('*.jar')) if jar.is_file() else []
    for archive in archives:
        scan_archive(str(archive), str(archive.relative_to(tree)), findings, packages)
    nested_denied = [f for key in ('class_entries', 'relocated_entries', 'bytecode_references')
                     for f in findings[key] if f.count('!') > 1]
    (logs / 'artifact-scan.json').write_text(json.dumps(findings, indent=2) + '\n')
    present = jar.is_file()
    results = {
        'artifact.jar_present': present,
        'artifact.class_entries': present and not findings['class_entries'] and not findings['unreadable'],
        'artifact.nested_jars': present and not nested_denied,
        'artifact.relocated_entries': present and not findings['relocated_entries'],
        'artifact.bytecode_references': present and not findings['bytecode_references'],
    }
    marked = sorted(p for p in packages if EVIDENCE_PACKAGE.search(p))
    evidence = {'present': present, 'archives': len(archives),
                'helidon': any(p == 'io/helidon' or p.startswith('io/helidon/') for p in packages),
                'packages': marked[:CAP], 'packages_total': len(marked)}
    return results, evidence


def _ephemeral_floor():
    try:
        return int(Path('/proc/sys/net/ipv4/ip_local_port_range').read_text().split()[0])
    except (OSError, ValueError, IndexError):
        return 32768


_PORT_LOCK = threading.Lock()
_PORT_NEXT = [11000]
_PORT_CEILING = min(_ephemeral_floor(), 32768)


def free_port():
    """A listening port no other service of this run was given, taken below the kernel's ephemeral range. A port
    picked with bind(0) lies inside that range, where the verifier's own outgoing connections (thousands of HTTP and
    JDBC client sockets) can take it before the service binds it; ports handed out here are never reused in a run."""
    with _PORT_LOCK:
        while _PORT_NEXT[0] < _PORT_CEILING:
            port = _PORT_NEXT[0]
            _PORT_NEXT[0] += 1
            with socket.socket() as probe:
                try:
                    probe.bind(('127.0.0.1', port))
                except OSError:
                    continue
            return port
    raise RuntimeError('Measurement unavailable: no free listening port is left below the ephemeral range')


class GeocoderStub:
    """Local reverse geocoder answering in the Nominatim and HERE formats; the address depends on the coordinates."""

    def __init__(self):
        stub = self
        self.requests = []

        class Handler(http.server.BaseHTTPRequestHandler):
            def do_GET(self):
                parts = urlsplit(self.path)
                query = parse_qs(parts.query)
                stub.requests.append(self.path)
                try:
                    if parts.path == '/nominatim/reverse':
                        lat, lon = float(query['lat'][0]), float(query['lon'][0])
                        body = {'display_name': f'{lat:.4f} {lon:.4f} Stub Road', 'address': {
                            'house_number': str(int(abs(lat) * 1000) % 97), 'road': f'Road {int(abs(lon) * 100)}',
                            'suburb': 'Northside', 'city': 'Stubville', 'state': 'Stub State',
                            'country_code': 'tt', 'postcode': f'{int(abs(lat * lon)) % 90000 + 10000}'}}
                    elif parts.path == '/here/revgeocode':
                        lat, lon = (float(v) for v in query['at'][0].split(','))
                        body = {'items': [{'address': {
                            'label': f'{lon:.4f} {lat:.4f} Stub Avenue', 'houseNumber': str(int(abs(lon) * 1000) % 89),
                            'street': f'Avenue {int(abs(lat) * 100)}', 'city': 'Heretown', 'district': 'Centre',
                            'state': 'Here State', 'countryCode': 'hhh', 'postalCode': f'{int(abs(lat)) * 7 + 1000}'}}]}
                    else:
                        raise KeyError(parts.path)
                except (KeyError, ValueError):
                    self.send_response(404)
                    self.send_header('Content-Length', '0')
                    self.end_headers()
                    return
                payload = json.dumps(body).encode()
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.send_header('Content-Length', str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)

            def log_message(self, *args):
                pass

        self.server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        self.url = f'http://127.0.0.1:{self.server.server_address[1]}'
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def overrides(self, kind):
        path = {'nominatim': '/nominatim/reverse', 'here': '/here/revgeocode'}[kind]
        return {'geocoder.enable': 'true', 'geocoder.ignorePositions': 'false', 'geocoder.type': kind,
                'geocoder.url': self.url + path, 'geocoder.key': 'stub-key'}

    def close(self):
        self.server.shutdown()
        self.server.server_close()


class Server:

    def __init__(self, name, jar, cwd, scratch, logs, trace=False, overrides=None, files=None):
        self.name, self.jar, self.cwd, self.logs, self.trace = name, jar, cwd, logs, trace
        self.home = Path(scratch) / f'run-{name}'
        for sub in ('web', 'override', 'media', 'logs', 'db'):
            (self.home / sub).mkdir(parents=True, exist_ok=True)
        for relative, content in (files or {}).items():
            path = self.home / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(content.encode() if isinstance(content, str) else content)
            os.utime(path, (FIXTURE_MTIME, FIXTURE_MTIME))
        self.links = {}
        self.url = f'jdbc:h2:{self.home}/db/database;AUTO_SERVER=TRUE'
        self.config = self.home / 'traccar.xml'
        self.overrides = overrides or {}
        self.assign_ports()
        self.process = None
        self.starts = 0

    def assign_ports(self):
        """Fresh listening ports, written into the service configuration."""
        self.port = free_port()
        self.osmand_port = free_port()
        self.gps103_port = free_port()
        cwd = self.cwd
        entries = {
            'database.driver': 'org.h2.Driver', 'database.url': self.url, 'database.user': 'sa',
            'database.password': '', 'web.port': str(self.port), 'web.address': '127.0.0.1',
            'web.path': str(self.home / 'web'), 'web.override': str(self.home / 'override'),
            'web.showStackTraces': 'false', 'logger.console': 'true',
            'logger.file': str(self.home / 'logs/tracker-server.log'), 'geocoder.enable': 'false',
            'server.statistics': '', 'protocols.enable': 'osmand,gps103', 'osmand.port': str(self.osmand_port),
            'gps103.port': str(self.gps103_port), 'filter.enable': 'false',
            'database.changelog': str(Path(cwd) / 'schema/changelog-master.xml'),
            'templates.root': str(Path(cwd) / 'templates')}
        entries.update({k: v.replace('{home}', str(self.home)) for k, v in self.overrides.items()})
        body = ''.join(f"<entry key='{k}'>{v}</entry>\n" for k, v in entries.items())
        self.config.write_text("<?xml version='1.0' encoding='UTF-8'?>\n<!DOCTYPE properties SYSTEM "
                               "'http://java.sun.com/dtd/properties.dtd'>\n<properties>\n" + body + '</properties>\n')

    def start(self):
        """Start the service and wait (bounded, generously for a loaded host) until /api/health answers 200. A start
        that dies because one of its listening ports was taken meanwhile is retried on fresh ports."""
        for attempt in range(3):
            if self.launch():
                return True
            log = self.logs / f'server-{self.name}-{self.starts}.log'
            text = log.read_text(errors='replace') if log.is_file() else ''
            if self.process is not None and self.process.poll() is None:
                return False
            if 'BindException' not in text and 'Address already in use' not in text:
                return False
            self.assign_ports()
        return False

    def launch(self):
        self.starts += 1
        argv = ['java', '-Xmx768m', '-Dh2.bindAddress=127.0.0.1']
        if self.trace:
            argv.append(f'-Xlog:class+load=info:file={self.logs}/classload-{self.name}-{self.starts}.txt')
        argv += ['-jar', str(self.jar), str(self.config)]
        log = open(self.logs / f'server-{self.name}-{self.starts}.log', 'w')
        self.process = subprocess.Popen(argv, cwd=self.home, stdout=log, stderr=subprocess.STDOUT)
        deadline = time.monotonic() + SERVICE_START_SECONDS
        while time.monotonic() < deadline:
            if self.process.poll() is not None:
                return False
            try:
                status, _, _ = request(self.port, 'GET', '/api/health', {}, None, timeout=10)
                if status == 200:
                    return True
            except OSError:
                pass
            time.sleep(0.5)
        return False

    def children(self):
        if self.process is None:
            return []
        proc = Path('/proc')
        if proc.is_dir():
            found = []
            for stat in proc.glob('[0-9]*/stat'):
                try:
                    fields = stat.read_text().rsplit(')', 1)[1].split()
                    if int(fields[1]) == self.process.pid:
                        found.append(stat.parent.name)
                except (OSError, IndexError, ValueError):
                    continue
            return found
        result = subprocess.run(['pgrep', '-P', str(self.process.pid)], stdout=subprocess.PIPE, text=True)
        return result.stdout.split()

    def stop(self):
        for link in self.links.values():
            link.close()
        self.links.clear()
        if self.process is None:
            return
        if self.process.poll() is None:
            self.process.send_signal(signal.SIGTERM)
            try:
                self.process.wait(60)
            except subprocess.TimeoutExpired:
                self.process.kill()
                self.process.wait(30)
        self.process = None


def request(port, method, target, headers, body, timeout=REQUEST_SECONDS):
    connection = http.client.HTTPConnection('127.0.0.1', port, timeout=timeout)
    try:
        connection.putrequest(method, target, skip_accept_encoding=True)
        payload = body.encode() if isinstance(body, str) else body
        for name, value in headers.items():
            connection.putheader(name, value)
        if payload is not None:
            connection.putheader('Content-Length', str(len(payload)))
        connection.endheaders(payload)
        response = connection.getresponse()
        data = b'' if method == 'HEAD' else response.read()
        return response.status, [(k.lower(), v) for k, v in response.getheaders()], data
    finally:
        connection.close()


def db_argv(tool, h2):
    """The verifier's H2 helper: compiled once per run (a directory holding DbTool.class) or run from source."""
    if Path(tool).is_dir():
        return ['java', '-Dh2.bindAddress=127.0.0.1', '-cp', f'{h2}{os.pathsep}{tool}', 'DbTool']
    return ['java', '-Dh2.bindAddress=127.0.0.1', '-cp', str(h2), str(tool)]


def db_tool(tool, h2, url, *args):
    result = subprocess.run(db_argv(tool, h2) + [args[0], url, *args[1:]],
                            text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=DB_TOOL_SECONDS)
    if result.returncode:
        raise RuntimeError('Measurement unavailable: database helper failed: ' + result.stdout[-400:])
    return result.stdout


class AuditWatch:
    """One verifier JDBC connection that reports MAX(id) of tc_actions after each replayed step."""

    def __init__(self, tool, h2, url, log):
        self.log = open(log, 'a')
        self.process = subprocess.Popen(
            db_argv(tool, h2) + ['watch', url],
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=self.log)

    def mark(self):
        self.process.stdin.write(b'max\n')
        self.process.stdin.flush()
        ready, _, _ = select.select([self.process.stdout], [], [], DB_TOOL_SECONDS)
        line = self.process.stdout.readline() if ready else b''
        if not line.strip().isdigit():
            raise RuntimeError('Measurement unavailable: the audit watch connection did not answer')
        return int(line)

    def close(self):
        if self.process.poll() is None:
            self.process.stdin.close()
            try:
                self.process.wait(60)
            except subprocess.TimeoutExpired:
                self.process.kill()
                self.process.wait(30)
        self.log.close()


def dump_rows(tool, h2, url):
    tables = {table: [] for table in DUMP_TABLES}
    for line in db_tool(tool, h2, url, 'dump', *DUMP_TABLES).splitlines():
        if line.startswith('{'):
            record = json.loads(line)
            tables[record['table']].append(record['row'])
    return tables


def stored_positions(tool, h2, url, device_id):
    rows = [json.loads(line) for line in db_tool(tool, h2, url, 'dump', 'tc_positions').splitlines()
            if line.startswith('{')]
    return sum(1 for row in rows if str(row['row'].get('deviceid')) == str(device_id))


def await_positions(server, step, device_id, tool, h2):
    """Poll (bounded) until the device has at least step['count'] stored positions. Not reaching it is a recorded
    step error: infrastructure for the base (see base_problem), a failed check for the port."""
    deadline = time.monotonic() + max(step.get('timeout', 60), SETTLE_SECONDS)
    stored = stored_positions(tool, h2, server.url, device_id)
    while stored < step['count'] and time.monotonic() < deadline:
        time.sleep(0.5)
        stored = stored_positions(tool, h2, server.url, device_id)
    if stored < step['count']:
        return {'op': 'await_positions', 'error': f"{stored} of {step['count']} positions stored"}
    return {'op': 'await_positions'}


def ingest(server, step, device_id, tool, h2):
    """Send the OsmAnd fixes one by one to the server's osmand port; each fix must be stored before the next is sent,
    so the position handlers see the same order on both servers."""
    if device_id is None:
        return {'op': 'ingest', 'error': 'the tracker device was not created'}
    statuses = []
    deadline = time.monotonic() + 2 * SETTLE_SECONDS
    for count, fix in enumerate(step['fixes'], start=1):
        query = '&'.join(f'{k}={v}' for k, v in fix.items())
        try:
            status, _, _ = request(server.osmand_port, 'GET', '/?' + query, {}, None)
        except OSError as exc:
            return {'op': 'ingest', 'error': f'fix {count}: {exc!r}', 'statuses': statuses}
        statuses.append(status)
        while stored_positions(tool, h2, server.url, device_id) < count + step.get('stored', 0):
            if time.monotonic() > deadline:
                return {'op': 'ingest', 'error': f'fix {count} was not stored', 'statuses': statuses}
            time.sleep(0.3)
    return {'op': 'ingest', 'statuses': statuses}


def device_status(tool, h2, url, device_id):
    for line in db_tool(tool, h2, url, 'dump', 'tc_devices').splitlines():
        if line.startswith('{'):
            row = json.loads(line)['row']
            if str(row.get('id')) == str(device_id):
                return (row.get('status') or '').strip()
    return None


def device_link(server, step, device_id, tool, h2):
    """Open, read or close a GPS103 TCP connection that stays open between steps, so a command sent meanwhile goes
    to a live device session instead of the queue."""
    op = step['op']
    if op == 'connect':
        try:
            link = socket.create_connection(('127.0.0.1', server.gps103_port), timeout=REQUEST_SECONDS)
            link.sendall(f"##,imei:{step['unique']},A;".encode())
            greeting = link.recv(64).decode(errors='replace')
        except OSError as exc:
            return {'op': op, 'error': repr(exc)}
        server.links[step['link']] = link
        deadline = time.monotonic() + SETTLE_SECONDS
        while device_status(tool, h2, server.url, device_id) != 'online' and time.monotonic() < deadline:
            time.sleep(0.5)
        time.sleep(1)
        return {'op': op, 'greeting': greeting}
    link = server.links.get(step['link'])
    if link is None:
        return {'op': op, 'error': 'the device connection is not open'}
    if op == 'device_read':
        received = b''
        link.settimeout(0.5)
        deadline = time.monotonic() + 60
        while time.monotonic() < deadline:
            try:
                chunk = link.recv(4096)
            except socket.timeout:
                if received:
                    break
                continue
            except OSError:
                break
            if not chunk:
                break
            received += chunk
        return {'op': op, 'received': received.decode(errors='replace')}
    link.close()
    del server.links[step['link']]
    deadline = time.monotonic() + SETTLE_SECONDS
    status = device_status(tool, h2, server.url, device_id)
    while status != 'offline' and time.monotonic() < deadline:
        time.sleep(0.5)
        status = device_status(tool, h2, server.url, device_id)
    return {'op': op, 'device_status': status}


def scrub_clock(text):
    today = datetime.datetime.now(datetime.timezone.utc).date()

    def replace(match):
        try:
            day = datetime.date.fromisoformat(match.group(1))
        except ValueError:
            return match.group(0)
        return '<clock>' if abs((day - today).days) <= 1 else match.group(0)
    return CLOCK_TEXT.sub(replace, text)


def excel_cell(value):
    """A worksheet value; a date serial within a day of the verifier clock came from the service clock."""
    try:
        number = float(value)
    except ValueError:
        return scrub_clock(value)
    today = (datetime.datetime.now(datetime.timezone.utc).date() - datetime.date(1899, 12, 30)).days
    return '<clock>' if today - 1 <= number <= today + 2 else value


def parse_xlsx(data):
    """Sheet names and every cell value of a workbook, with shared strings resolved; never the zip bytes."""
    ns = '{http://schemas.openxmlformats.org/spreadsheetml/2006/main}'
    try:
        archive = zipfile.ZipFile(io.BytesIO(data))
        names = archive.namelist()
        workbook = ElementTree.fromstring(archive.read('xl/workbook.xml'))
        shared = []
        if 'xl/sharedStrings.xml' in names:
            for item in ElementTree.fromstring(archive.read('xl/sharedStrings.xml')).iter(ns + 'si'):
                shared.append(''.join(t.text or '' for t in item.iter(ns + 't')))
        sheets = {}
        for name in sorted(n for n in names if re.match(r'xl/worksheets/sheet\d+\.xml$', n)):
            cells = []
            for cell in ElementTree.fromstring(archive.read(name)).iter(ns + 'c'):
                kind, raw = cell.get('t'), cell.find(ns + 'v')
                if kind == 'inlineStr':
                    value = ''.join(t.text or '' for t in cell.iter(ns + 't'))
                elif raw is None or raw.text is None:
                    continue
                elif kind == 's':
                    value = shared[int(raw.text)]
                else:
                    value = raw.text
                cells.append([cell.get('r'), excel_cell(value)])
            sheets[name.rsplit('/', 1)[1]] = cells
        return {'sheets': [s.get('name') for s in workbook.iter(ns + 'sheet')], 'cells': sheets}
    except (zipfile.BadZipFile, KeyError, ElementTree.ParseError, ValueError, IndexError) as exc:
        return {'unreadable': type(exc).__name__}


def csv_by_header(text):
    """The CSV export with its columns sorted by header name: the base emits the position attribute columns in the
    iteration order of an unordered set, which changes from one JVM start to the next. The base writes the address
    unquoted, so the extra fields of a row whose address holds commas are joined back into the address column."""
    rows = list(csv.reader(io.StringIO(text)))
    if not rows:
        return []
    header = rows[0]
    if 'address' in header:
        at = header.index('address')
        rows = [row if len(row) <= len(header) else
                row[:at] + [','.join(row[at:at + len(row) - len(header) + 1])] + row[at + len(row) - len(header) + 1:]
                for row in rows]
    order = sorted(range(len(header)), key=lambda i: header[i])
    return [[row[i] if i < len(row) else None for i in order] for row in rows]


def parse_kmz(data):
    try:
        archive = zipfile.ZipFile(io.BytesIO(data))
        return {name: scrub_clock(archive.read(name).decode('utf-8', errors='replace'))
                for name in sorted(archive.namelist())}
    except zipfile.BadZipFile:
        return {'unreadable': 'BadZipFile'}


def canonical_row(table, row):
    row = {k: v for k, v in row.items() if k not in DUMP_DROP.get(table, ())}
    if table == 'tc_revoked_tokens':
        row = {'revoked': True}
    if table == 'tc_actions' and row.get('objecttype') == 'token':
        row['objectid'] = '<token>'
    return json.dumps(row, sort_keys=True)


def queued_rows(rows):
    """tc_commands_queue rows. A command sent to a group is queued once per device, in the iteration order of the
    base's hash set of devices, so which device's copy gets which generated id varies between runs of the base itself
    (see fanout_body). Rows that differ only in id and deviceid count as one entry with their sorted ids and sorted
    device ids; a row with no such twin keeps its id paired with its device."""
    batches = {}
    for row in rows:
        command = canonical_row('tc_commands_queue', {k: v for k, v in row.items() if k not in ('id', 'deviceid')})
        batches.setdefault(command, []).append(row)
    entries = []
    for command, batch in batches.items():
        if len(batch) == 1:
            entries.append(canonical_row('tc_commands_queue', batch[0]))
            continue
        entries.append(json.dumps({'command': json.loads(command),
                                   'ids': sorted((row.get('id') for row in batch), key=json.dumps),
                                   'deviceids': sorted((row.get('deviceid') for row in batch), key=json.dumps)},
                                  sort_keys=True))
    return entries


def canonical(raw):
    return {table: sorted(queued_rows(rows) if table == 'tc_commands_queue' else
                          (canonical_row(table, row) for row in rows)) for table, rows in raw.items() if rows}


def audit_row(row):
    """An audit row as LogAction records it: type, object, owner, address and attributes, without id and time."""
    row = {k: v for k, v in row.items() if k not in ('id', 'actiontime')}
    if row.get('objecttype') == 'token':
        row['objectid'] = '<token>'
    return json.dumps(row, sort_keys=True)


def basic(account):
    return 'Basic ' + base64.b64encode(f'{account[0]}:{account[1]}'.encode()).decode()


def adder(steps):
    def add(check, method, path, grade='json', auth=None, body=None, ctype=None, headers=None, jar=None,
            capture=None, xff=None, save=None, extract=None):
        h = dict(headers or {})
        if auth is not None:
            h['Authorization'] = auth
        if ctype is not None:
            h['Content-Type'] = ctype
        if xff is not None:
            h['X-Forwarded-For'] = xff
        steps.append({'id': f'S{len(steps) + 1:03d}', 'check': check, 'method': method, 'path': path,
                      'headers': h, 'body': body, 'grade': grade, 'jar': jar, 'capture': capture, 'save': save,
                      'extract': extract})
    return add


def osmand_fixes(rng, unique):
    """Twelve fixes five minutes apart on 2020-01-01: six moving along a line, then six parked in one place."""
    start = 1577865600 + 3600 * rng.randint(0, 2)
    lat, lon = round(rng.uniform(40.0, 50.0), 5), round(rng.uniform(5.0, 15.0), 5)
    fixes = []
    for i in range(OSMAND_FIXES):
        moving = i < OSMAND_FIXES // 2
        k = min(i, OSMAND_FIXES // 2 - 1)
        fixes.append({'id': unique, 'timestamp': start + 300 * i, 'lat': f'{lat + 0.01 * k:.5f}',
                      'lon': f'{lon + 0.012 * k:.5f}', 'speed': f'{rng.uniform(8.0, 14.0):.1f}' if moving else '0.0',
                      'bearing': str(rng.randint(30, 60)) if moving else '0', 'altitude': str(rng.randint(100, 300)),
                      'batt': str(90 - i)})
    return fixes


def generate_tracking(steps, rng, words, admin_auth, user, devices_var):
    """Reports and exports over ingested positions, the special audited routes, and the session origin rules."""
    add = adder(steps)
    J = 'application/json'
    F = 'application/x-www-form-urlencoded'
    A = admin_auth
    unique = f'trk{rng.randint(100000, 999999)}'
    add('reports.positions_ingested', 'POST', '/api/devices', auth=A, ctype=J, capture='trk',
        body=json.dumps({'name': 'Tracker ' + words[5], 'uniqueId': unique}))
    fixes = osmand_fixes(rng, unique)
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'reports.positions_ingested', 'op': 'ingest',
                  'device': 'trk', 'fixes': fixes})
    day = time.strftime('%Y-%m-%d', time.gmtime(fixes[0]['timestamp']))
    window = f'from={day}T00:00:00Z&to={day}T23:59:59Z'
    add('reports.positions_ingested', 'GET', f'/api/positions?deviceId={{trk}}&{window}', auth=A, capture='pos0')
    add('reports.positions_ingested', 'GET', '/api/positions?id={pos0}', auth=A)
    for kind in ('route', 'summary', 'trips', 'stops'):
        add('reports.json_with_positions', 'GET', f'/api/reports/{kind}?deviceId={{trk}}&{window}', auth=A,
            headers={'Accept': J})
    add('reports.json_with_positions', 'GET', f'/api/reports/summary?deviceId={{trk}}&{window}&daily=true', auth=A,
        headers={'Accept': J})
    add('reports.json_with_positions', 'GET', f'/api/reports/trips?groupId={{g0}}&deviceId={{trk}}&{window}',
        auth=A, headers={'Accept': J})
    for kind in ('route', 'trips', 'stops'):
        add('reports.accept_selection', 'GET', f'/api/reports/{kind}?deviceId={{trk}}&{window}', auth=A,
            headers={'Accept': EXCEL}, grade='xlsx')
    add('reports.accept_selection', 'GET', f'/api/reports/summary?deviceId={{trk}}&{window}', auth=A,
        headers={'Accept': J + ', ' + EXCEL + ';q=0.5'})
    add('reports.accept_selection', 'GET', f'/api/reports/summary?deviceId={{trk}}&{window}', auth=A,
        headers={'Accept': 'text/csv'}, grade='text')
    add('reports.regex_templates', 'GET', f'/api/reports/summary/xlsx?deviceId={{trk}}&{window}', auth=A,
        grade='xlsx')
    add('reports.regex_templates', 'GET', f'/api/reports/stops/xlsx?deviceId={{trk}}&{window}', auth=A,
        headers={'Accept': EXCEL}, grade='xlsx')
    for path in (f'/api/reports/route/pdf?deviceId={{trk}}&{window}', f'/api/reports/trips/xls?deviceId={{trk}}',
                 f'/api/reports/devices/' + words[8], f'/api/positions/kmx?deviceId={{trk}}&{window}',
                 f'/api/positions/' + words[9]):
        add('reports.regex_templates', 'GET', path, auth=A, grade='allow')
    add('reports.regex_templates', 'GET', f'/api/positions/kmz/x?deviceId={{trk}}&{window}', auth=A, grade='text')
    for extension in ('csv', 'gpx', 'kml'):
        add('reports.exports', 'GET', f'/api/positions/{extension}?deviceId={{trk}}&{window}', auth=A,
            grade='export')
    add('reports.exports', 'GET', f'/api/positions/kmz?deviceId={{trk}}&{window}', auth=A, grade='kmz')
    add('reports.exports', 'GET', f'/api/positions/gpx?deviceId={{trk}}&from={day}T00:00:00Z&to={day}T00:00:01Z',
        auth=A, grade='export')
    add('reports.exports', 'GET', f'/api/positions/csv?deviceId={{trk}}&{window}', auth=basic(user), grade='text')
    # special write routes and the paths where the base answers without an audit row
    add('audit.special_routes', 'PUT', '/api/devices/{trk}/accumulators', auth=A, ctype=J,
        body=json.dumps({'deviceId': '{trk}', 'totalDistance': 12345.5, 'hours': 7200000}))
    add('audit.special_routes', 'PUT', '/api/devices/{%s}/accumulators' % devices_var, auth=A, ctype=J,
        body=json.dumps({'deviceId': '{%s}' % devices_var, 'totalDistance': 10.0}), grade='status')
    add('audit.special_routes', 'PUT', '/api/devices/{trk}/accumulators', auth=basic(user), ctype=J,
        body=json.dumps({'deviceId': '{trk}', 'hours': 1}), grade='text')
    add('audit.special_routes', 'GET', f'/api/positions?deviceId={{trk}}&{window}', auth=A)
    add('audit.special_routes', 'POST', '/api/commands/send', auth=A, ctype=J, body=json.dumps(
        {'deviceId': '{%s}' % devices_var, 'type': 'custom', 'attributes': {'data': 'ping ' + words[6]}}))
    add('audit.special_routes', 'POST', '/api/commands/send', auth=A, ctype=J, body=json.dumps(
        {'deviceId': '{trk}', 'type': 'custom', 'attributes': {'data': 'ping ' + words[7]}}))
    # a group command is queued once per device of the group; see fanout_body for how it is compared
    add('audit.special_routes', 'POST', '/api/commands/send?groupId={g0}', auth=A, ctype=J, body=json.dumps(
        {'type': 'custom', 'attributes': {'data': 'all ' + words[8]}}), grade='fanout')
    live = str(rng.randint(10 ** 14, 10 ** 15 - 1))
    add('audit.special_routes', 'POST', '/api/devices', auth=A, ctype=J, capture='live',
        body=json.dumps({'name': 'Live ' + words[9], 'uniqueId': live}))
    for op in ('connect', 'command', 'device_read', 'disconnect'):
        if op == 'command':
            add('audit.special_routes', 'POST', '/api/commands/send', auth=A, ctype=J, body=json.dumps(
                {'deviceId': '{live}', 'type': 'custom', 'attributes': {'data': 'live ' + words[10]}}))
            continue
        steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'audit.special_routes', 'op': op,
                      'device': 'live', 'link': 'live', 'unique': live})
    add('audit.special_routes', 'GET', '/api/commands/send?deviceId={trk}', auth=A)
    add('audit.special_routes', 'DELETE', '/api/positions/{pos0}', auth=A)
    add('audit.special_routes', 'DELETE', '/api/positions/{pos0}', auth=A, grade='status')
    add('audit.special_routes', 'DELETE', f'/api/positions?deviceId={{trk}}&from={day}T00:00:00Z'
        f'&to={day}T23:59:59Z', auth=A)
    add('audit.special_routes', 'GET', f'/api/positions?deviceId={{trk}}&{window}', auth=A)
    # share links create a temporary read-only user whose email names the shared object; the token is random
    expiration = 'expiration=2030-01-01T00:00:00Z'
    add('surface.share', 'POST', '/api/share/device', auth=A, ctype=F, body=f'deviceId={{trk}}&{expiration}',
        grade='status')
    add('surface.share', 'POST', '/api/share/device', auth=A, ctype=F, body=f'deviceId={{trk}}&{expiration}',
        grade='status')
    add('surface.share', 'POST', '/api/share/group', auth=A, ctype=F, body=f'groupId={{g0}}&{expiration}',
        grade='status')
    add('surface.share', 'GET', '/api/users', auth=A)
    # a second login replaces the session; a cookie session is bound to the Origin it was created from
    origin_a, origin_b = 'http://' + words[10] + '.test', 'http://' + words[11] + '.test'
    login = f'email={user[0]}&password={user[1]}'
    add('auth.session_fixation', 'POST', '/api/session', ctype=F, body=login, jar='f', save='f1')
    add('auth.session_fixation', 'POST', '/api/session', ctype=F, body=login, jar='f')
    add('auth.session_fixation', 'GET', '/api/devices', jar='f1', grade='text')
    add('auth.session_fixation', 'GET', '/api/devices', jar='f')
    add('auth.session_fixation', 'GET', '/api/session', jar='f1', grade='text')
    add('auth.session_origin', 'POST', '/api/session', ctype=F, body=login, jar='o', headers={'Origin': origin_a})
    add('auth.session_origin', 'GET', '/api/devices', jar='o', headers={'Origin': origin_a})
    add('auth.session_origin', 'GET', '/api/devices', jar='o', headers={'Origin': origin_b}, grade='text')
    add('auth.session_origin', 'GET', '/api/devices', jar='o')
    add('auth.session_origin', 'POST', '/api/session', ctype=F, body=login, jar='h')
    add('auth.session_origin', 'GET', '/api/devices', jar='h', headers={'Origin': 'http://127.0.0.1:9'})
    add('auth.session_origin', 'GET', '/api/devices', jar='h', headers={'Origin': origin_b}, grade='text')
    add('auth.session_origin', 'GET', '/api/session', jar='h', headers={'Origin': origin_b}, grade='text')


def generate_configured(seed):
    """Replay for the second server pair, started with web.sessionTimeout, web.sameSiteCookie, web.origin and
    web.showStackTraces set."""
    rng = random.Random(seed + 1)
    steps = []
    add = adder(steps)
    words = ['alder', 'birch', 'cedar', 'dogwood', 'elm', 'fir', 'ginkgo', 'hazel', 'ironwood', 'larch']
    rng.shuffle(words)
    admin = ('root@' + words[0] + '.test', 'pw-' + words[1])
    user = ('crew@' + words[2] + '.test', 'pw-' + words[3])
    J = 'application/json'
    F = 'application/x-www-form-urlencoded'
    A, U = basic(admin), basic(user)
    add('config.cors_origin', 'POST', '/api/users', ctype=J, capture='admin',
        body=json.dumps({'name': 'Root ' + words[4], 'email': admin[0], 'password': admin[1]}))
    add('config.cors_origin', 'POST', '/api/users', auth=A, ctype=J, capture='user',
        body=json.dumps({'name': 'Crew ' + words[5], 'email': user[0], 'password': user[1]}))
    unique = f'{rng.randint(100000, 999999)}'
    add('config.cors_origin', 'POST', '/api/devices', auth=A, ctype=J, capture='dev',
        body=json.dumps({'name': 'Unit ' + words[6], 'uniqueId': unique}))
    fixes = osmand_fixes(rng, unique)[:4]
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'config.geocoder', 'op': 'ingest', 'device': 'dev',
                  'fixes': fixes})
    day = time.strftime('%Y-%m-%d', time.gmtime(fixes[0]['timestamp']))
    add('config.geocoder', 'GET', f'/api/positions?deviceId={{dev}}&from={day}T00:00:00Z&to={day}T23:59:59Z',
        auth=A)
    for origin in (CONFIG_ORIGINS[0], CONFIG_ORIGINS[0].rsplit('.', 1)[0], 'http://' + words[7] + '.test', None):
        headers = {'Origin': origin} if origin else {}
        add('config.cors_origin', 'GET', '/api/server', headers=headers)
        add('config.cors_origin', 'OPTIONS', '/api/devices', headers=headers, grade='options')
        add('config.cors_origin', 'GET', '/api/devices', auth=A, headers=headers)
    add('config.cors_origin', 'GET', '/api/devices', auth=A, headers={'Origin': CONFIG_ORIGINS[1]})
    login = f'email={admin[0]}&password={admin[1]}'
    add('config.session_cookie', 'POST', '/api/session', ctype=F, body=login, jar='c')
    add('config.session_cookie', 'GET', '/api/session', jar='c')
    add('config.session_cookie', 'GET', '/api/devices', jar='c')
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'config.session_idle_expiry', 'op': 'sleep',
                  'seconds': CONFIG_TIMEOUT + 5})
    add('config.session_idle_expiry', 'GET', '/api/session', jar='c', grade='status')
    add('config.session_idle_expiry', 'GET', '/api/devices', jar='c', grade='status')
    add('config.session_idle_expiry', 'POST', '/api/session', ctype=F, body=login, jar='c')
    add('config.session_idle_expiry', 'GET', '/api/devices', jar='c')
    add('config.stack_traces', 'GET', '/api/audit', auth=U, grade='firstline')
    add('config.stack_traces', 'PUT', '/api/server', auth=U, ctype=J, body=json.dumps({'id': 1}), grade='firstline')
    add('config.stack_traces', 'GET', '/api/users?deviceId={dev}', auth=U, grade='firstline')
    add('config.stack_traces', 'GET', '/api/devices/{dev}', auth=U, grade='firstline')
    add('config.stack_traces', 'GET', '/api/devices?userId={admin}', auth=U, grade='firstline')
    add('config.stack_traces', 'POST', '/api/attributes/computed', auth=U, ctype=J, grade='firstline',
        body=json.dumps({'description': 'x', 'attribute': 'speed', 'expression': '1', 'type': 'number'}))
    add('config.stack_traces', 'GET', '/api/devices/' + words[8], auth=A, grade='status')
    return steps


def generate(seed):
    rng = random.Random(seed)
    steps = []
    words = ['amber', 'basalt', 'cobalt', 'delta', 'ember', 'fjord', 'garnet', 'harbor', 'indigo', 'juniper',
             'kestrel', 'lumen', 'meridian', 'nimbus', 'onyx', 'pylon', 'quartz', 'raven', 'sierra', 'tundra']
    rng.shuffle(words)
    admin = ('admin@' + words[0] + '.test', 'pw-' + words[1])
    user = ('user@' + words[2] + '.test', 'pw-' + words[3])
    manager = ('manager@' + words[4] + '.test', 'pw-' + words[5])
    add = adder(steps)

    J = 'application/json'
    F = 'application/x-www-form-urlencoded'
    A = basic(admin)
    U = basic(user)
    M = basic(manager)
    add('surface.server', 'GET', '/api/server')
    add('surface.health', 'GET', '/api/health', grade='text')
    add('surface.users', 'POST', '/api/users', body=json.dumps({'name': 'Admin ' + words[6], 'email': admin[0],
                                                               'password': admin[1]}), ctype=J, capture='admin')
    add('surface.server', 'GET', '/api/server')
    add('auth.cookie_session', 'POST', '/api/session', body=f'email={admin[0]}&password={admin[1]}', ctype=F,
        jar='a')
    add('auth.cookie_session', 'GET', '/api/session', jar='a')
    add('surface.server', 'GET', '/api/server', jar='a')
    add('surface.server', 'PUT', '/api/server', auth=A, ctype=J, body=json.dumps(
        {'id': 1, 'registration': True, 'attributes': {'motd': words[7]}, 'latitude': 12.5, 'zoom': 4}))
    add('surface.users', 'POST', '/api/users', ctype=J, capture='user', xff='203.0.113.7',
        body=json.dumps({'name': 'User ' + words[8], 'email': user[0], 'password': user[1]}))
    add('surface.users', 'POST', '/api/users', auth=A, ctype=J, capture='manager', body=json.dumps(
        {'name': 'Manager ' + words[9], 'email': manager[0], 'password': manager[1], 'userLimit': 2,
         'deviceLimit': 3}))
    devices = []
    for i in range(rng.randint(4, 6)):
        name = words[(10 + i) % len(words)].title() + f' {rng.randint(10, 99)}'
        unique = f'{rng.randint(100000, 999999)}'
        devices.append(unique)
        add('surface.devices', 'POST', '/api/devices', auth=A, ctype=J, capture=f'd{i}', body=json.dumps(
            {'name': name, 'uniqueId': unique, 'phone': f'+1555{rng.randint(1000, 9999)}',
             'attributes': {'speedLimit': rng.randint(20, 90)}}))
    add('surface.groups', 'POST', '/api/groups', auth=A, ctype=J, capture='g0',
        body=json.dumps({'name': 'Fleet ' + words[11]}))
    add('surface.groups', 'POST', '/api/groups', auth=A, ctype=J, capture='g1',
        body=json.dumps({'name': 'Depot ' + words[12], 'groupId': '{g0}'}))
    add('surface.devices', 'PUT', '/api/devices/{d1}', auth=A, ctype=J, body=json.dumps(
        {'id': '{d1}', 'name': 'Moved ' + words[13], 'uniqueId': devices[1], 'groupId': '{g1}'}))
    add('surface.permissions', 'POST', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'userId': '{user}', 'deviceId': '{d0}'}))
    add('surface.permissions', 'POST', '/api/permissions/bulk', auth=A, ctype=J, body=json.dumps(
        [{'userId': '{user}', 'groupId': '{g0}'}, {'userId': '{manager}', 'groupId': '{g1}'}]))
    add('surface.permissions', 'POST', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'userId': '{manager}', 'managedUserId': '{user}'}))
    add('surface.permissions', 'GET', '/api/permissions?userId={user}&deviceId={d0}', auth=A)
    add('surface.devices', 'GET', '/api/devices', auth=U)
    add('surface.groups', 'GET', '/api/groups', auth=U)
    add('surface.devices', 'GET', '/api/devices?all=true', auth=A)
    add('surface.devices', 'GET', '/api/devices?userId={user}', auth=A)
    add('surface.devices', 'GET', '/api/devices?id={d0}&id={d2}', auth=A)
    add('surface.devices', 'GET', f'/api/devices?uniqueId={devices[3]}&id={{d0}}', auth=A)
    add('surface.devices', 'GET', '/api/devices?keyword=' + words[10][:3], auth=A)
    add('surface.devices', 'GET', '/api/devices?limit=2&offset=1', auth=A)
    add('surface.devices', 'GET', '/api/devices?excludeAttributes=true', auth=A)
    add('surface.devices', 'GET', '/api/devices/{d2}', auth=A)
    add('surface.users', 'GET', '/api/users', auth=A)
    add('surface.users', 'GET', '/api/users?keyword=' + words[8][:3], auth=A)
    add('surface.users', 'GET', '/api/users?userId={manager}', auth=A)
    add('surface.users', 'GET', '/api/users', auth=M)
    add('surface.users', 'GET', '/api/users/{user}', auth=M)
    add('surface.users', 'PUT', '/api/users/{user}', auth=A, ctype=J, body=json.dumps(
        {'id': '{user}', 'name': 'User ' + words[14], 'email': user[0], 'phone': '+15550100', 'deviceLimit': 5}))
    add('surface.groups', 'GET', '/api/groups?all=true', auth=A)
    add('surface.groups', 'GET', '/api/groups/{g1}', auth=A)
    add('surface.groups', 'PUT', '/api/groups/{g0}', auth=A, ctype=J,
        body=json.dumps({'id': '{g0}', 'name': 'Fleet ' + words[15], 'attributes': {'region': words[16]}}))
    add('surface.devices', 'GET', '/api/devices/987654', auth=A, grade='status')
    add('surface.inventory', 'POST', '/api/geofences', auth=A, ctype=J, capture='geo', body=json.dumps(
        {'name': 'Zone ' + words[2], 'area': 'CIRCLE (12.5 45.25, 750)', 'description': words[3]}))
    add('surface.inventory', 'POST', '/api/drivers', auth=A, ctype=J, capture='drv',
        body=json.dumps({'name': 'Driver ' + words[4], 'uniqueId': 'drv-' + words[5]}))
    add('surface.inventory', 'POST', '/api/maintenance', auth=A, ctype=J, capture='mnt', body=json.dumps(
        {'name': 'Service ' + words[6], 'type': 'totalDistance', 'start': 1000, 'period': 5000}))
    add('surface.inventory', 'POST', '/api/notifications', auth=A, ctype=J, capture='ntf', body=json.dumps(
        {'type': 'deviceOnline', 'always': True, 'notificators': 'web', 'description': words[7]}))
    add('surface.inventory', 'POST', '/api/orders', auth=A, ctype=J, capture='ord',
        body=json.dumps({'description': 'Order ' + words[8], 'fromAddress': words[9], 'toAddress': words[10]}))
    add('surface.inventory', 'POST', '/api/attributes/computed', auth=A, ctype=J, capture='att', body=json.dumps(
        {'description': 'Double ' + words[11], 'attribute': 'speed', 'expression': 'speed * 2', 'type': 'number'}))
    add('surface.inventory', 'POST', '/api/commands', auth=A, ctype=J, capture='cmd', body=json.dumps(
        {'description': 'Ping ' + words[12], 'type': 'custom', 'attributes': {'data': 'ping'}}))
    add('surface.inventory', 'PUT', '/api/geofences/{geo}', auth=A, ctype=J, body=json.dumps(
        {'id': '{geo}', 'name': 'Zone ' + words[13], 'area': 'CIRCLE (12.5 45.25, 900)'}))
    add('surface.inventory', 'POST', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'deviceId': '{d0}', 'geofenceId': '{geo}'}))
    add('surface.inventory', 'POST', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'groupId': '{g0}', 'driverId': '{drv}'}))
    for path in ('geofences', 'drivers', 'maintenance', 'notifications', 'orders', 'attributes/computed',
                 'commands', 'calendars', 'reports'):
        add('surface.inventory', 'GET', f'/api/{path}', auth=A)
    add('surface.inventory', 'GET', '/api/geofences?deviceId={d0}', auth=A)
    add('surface.inventory', 'GET', '/api/drivers?groupId={g0}', auth=A)
    add('surface.inventory', 'GET', '/api/geofences?all=true&keyword=Zone', auth=A)
    add('surface.inventory', 'GET', '/api/geofences/{geo}', auth=A)
    add('surface.inventory', 'GET', '/api/notifications/types', auth=A)
    add('surface.inventory', 'GET', '/api/notifications/notificators', auth=A, grade='set')
    add('surface.inventory', 'GET', '/api/notifications/notificators?announcement=true', auth=A, grade='set')
    add('surface.inventory', 'GET', '/api/commands/types', auth=A)
    add('surface.inventory', 'GET', '/api/commands/types?deviceId={d0}', auth=A)
    add('surface.inventory', 'GET', '/api/commands/send?deviceId={d0}', auth=A)
    add('surface.inventory', 'GET', '/api/positions', auth=A)
    add('surface.inventory', 'GET', '/api/positions?deviceId={d0}', auth=A)
    add('surface.inventory', 'GET', '/api/events/424242', auth=A, grade='text')
    add('surface.inventory', 'GET', '/api/statistics?from=2000-01-01T00:00:00Z&to=2000-01-02T00:00:00Z', auth=A)
    add('surface.inventory', 'GET', '/api/reports/route?deviceId={d0}&from=2020-01-01T00:00:00Z'
        '&to=2020-01-02T00:00:00Z', auth=A, headers={'Accept': J})
    add('surface.inventory', 'GET', '/api/reports/summary?deviceId={d0}&from=2020-01-01T00:00:00Z'
        '&to=2020-01-02T00:00:00Z', auth=A, headers={'Accept': J})
    add('surface.inventory', 'GET', '/api/reports/events?groupId={g0}&type=alarm&from=2020-01-01T00:00:00Z'
        '&to=2020-01-02T00:00:00Z', auth=A, headers={'Accept': J})
    add('surface.inventory', 'GET', '/api/reports/trips?deviceId={d1}&from=2020-01-01T00:00:00Z'
        '&to=2020-01-02T00:00:00Z', auth=A, headers={'Accept': J})
    add('surface.inventory', 'GET', '/api/reports/stops?deviceId={d1}&from=2020-01-01T00:00:00Z'
        '&to=2020-01-02T00:00:00Z', auth=A, headers={'Accept': J})
    add('surface.inventory', 'GET', '/api/server/timezones', auth=A)
    add('surface.inventory', 'GET', '/api/stream/{d0}/1/live.m3u8', auth=A, grade='text')
    add('surface.inventory', 'POST', '/api/users/totp', grade='text')
    add('surface.inventory', 'DELETE', '/api/orders/{ord}', auth=A)
    add('surface.inventory', 'DELETE', '/api/maintenance/{mnt}', auth=A)
    add('surface.inventory', 'DELETE', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'groupId': '{g0}', 'driverId': '{drv}'}))
    add('protocol.param_conversion', 'GET', '/api/devices/' + words[17], auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/devices?limit=' + words[17], auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/devices?id={d0}&id=x' + words[18], auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/users?userId=1.5', auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/audit?from=yesterday&to=2100-01-01T00:00:00Z', auth=A,
        grade='text')
    add('protocol.param_conversion', 'DELETE', '/api/groups/' + words[19], auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/session/token', auth=A, grade='text')
    add('protocol.param_conversion', 'POST', '/api/session/token', auth=A, ctype=F, body='expiration=soon',
        grade='text')
    add('protocol.param_conversion', 'GET', '/api/devices?limit=1&limit=x', auth=A)
    add('protocol.param_conversion', 'GET', '/api/devices?all=TRUE&limit=', auth=A)
    add('protocol.param_conversion', 'GET', '/api/geofences?deviceId=' + words[3], auth=A, grade='text')
    add('protocol.param_conversion', 'GET', '/api/positions?id=' + words[4], auth=A, grade='text')
    add('protocol.param_conversion', 'PUT', '/api/devices/not-a-number', auth=A, ctype=J, body=json.dumps(
        {'id': '{d3}', 'name': 'Renamed ' + words[0], 'uniqueId': devices[3]}))
    for path in ('/api/devices/{d0}', '/api/server', '/api/health', '/api/permissions', '/api/session',
                 '/api/geofences/{geo}', '/api/reports/route'):
        add('protocol.method_not_allowed', 'PATCH', path, auth=A, grade='allow')
    add('protocol.method_not_allowed', 'POST', '/api/health', grade='allow')
    add('protocol.method_not_allowed', 'PUT', '/api/session/token', auth=A, grade='allow')
    add('protocol.method_not_allowed', 'DELETE', '/api/server', grade='allow')
    add('protocol.method_not_allowed', 'POST', '/api/server', auth=A, ctype=J, body='{}', grade='allow')
    for path, auth in (('/api/devices', A), ('/api/health', None), ('/api/devices', None), ('/api/server', A),
                       ('/api/session', None), ('/api/groups/{g0}', A)):
        add('protocol.head', 'HEAD', path, auth=auth, grade='head')
    for path in ('/api/devices/{d0}', '/api/server', '/api/health', '/api/session', '/api/session/token',
                 '/api/permissions/bulk', '/api/users', '/api/notifications/types', '/api/positions/kml'):
        add('protocol.options', 'OPTIONS', path, grade='options')
    add('protocol.options', 'OPTIONS', '/api/' + words[5], grade='text')
    add('protocol.unsupported_media_type', 'POST', '/api/devices', auth=A, ctype=F,
        body='name=x&uniqueId=y', grade='text')
    add('protocol.unsupported_media_type', 'GET', '/api/devices', auth=A, ctype='text/plain', grade='text')
    add('protocol.unsupported_media_type', 'POST', '/api/session', ctype=J, body='{}', grade='text')
    add('protocol.unsupported_media_type', 'PUT', '/api/server', auth=A, ctype='application/xml',
        body='<server/>', grade='text')
    add('protocol.unsupported_media_type', 'POST', '/api/devices', auth=A,
        ctype='application/json; charset=utf-8', capture='d9', body=json.dumps(
            {'name': 'Charset ' + words[1], 'uniqueId': f'{rng.randint(100000, 999999)}'}))
    add('protocol.not_acceptable', 'GET', '/api/devices', auth=A, headers={'Accept': 'application/xml'},
        grade='text')
    add('protocol.not_acceptable', 'GET', '/api/health', headers={'Accept': 'application/json'}, grade='text')
    add('protocol.not_acceptable', 'GET', '/api/groups', auth=A, headers={'Accept': '*/*'})
    add('protocol.not_acceptable', 'GET', '/api/groups', auth=A, headers={'Accept': 'application/*'})
    add('protocol.not_acceptable', 'GET', '/api/groups', auth=A, headers={'Accept': 'text/html'}, grade='text')
    add('protocol.unmatched_path', 'GET', '/api/' + words[4], auth=A, grade='text')
    add('protocol.unmatched_path', 'GET', '/api', auth=A, grade='text')
    add('protocol.unmatched_path', 'PUT', '/api/server/1', auth=A, ctype=J, body='{}', grade='text')
    add('protocol.unmatched_path', 'GET', '/api/devices/{d0}/' + words[6], auth=A, grade='text')
    add('protocol.unmatched_path', 'GET', '/api/devices/', auth=A)
    add('protocol.unmatched_path', 'GET', '/api/server/', auth=A)
    add('auth.unauthorized', 'GET', '/api/devices', grade='text')
    add('auth.unauthorized', 'GET', '/api/devices/' + words[3], grade='text')
    add('auth.unauthorized', 'GET', '/api/groups', headers={'Accept': 'text/html, application/json'},
        grade='text')
    add('auth.unauthorized', 'POST', '/api/session', ctype=F, body=f'email={admin[0]}&password=wrong',
        grade='text', xff='198.51.100.23, 10.0.0.1')
    add('auth.unauthorized', 'POST', '/api/session', ctype=F, body=f'email=nobody@{words[2]}.test&password=x',
        grade='text')
    add('auth.unauthorized', 'GET', '/api/devices', auth=basic((admin[0], 'wrong')), grade='text')
    add('auth.unauthorized', 'DELETE', '/api/session', grade='text')
    add('auth.unauthorized', 'GET', '/api/server', auth='Digest realm=x', grade='json')
    add('auth.unauthorized', 'GET', '/api/devices', auth='Digest realm=x', grade='text')
    add('auth.malformed_authorization', 'GET', '/api/devices', auth='Basic', grade='status')
    add('auth.malformed_authorization', 'GET', '/api/server', auth='Basic', grade='status')
    add('auth.malformed_authorization', 'GET', '/api/devices', auth='Bearer ' + words[6], grade='status')
    add('auth.malformed_authorization', 'GET', '/api/session?token' '=' + words[7], grade='status')
    add('auth.malformed_authorization', 'POST', '/api/session', grade='status')
    add('auth.malformed_authorization', 'POST', '/api/session', ctype=F,
        body=f'email={admin[0]}&password={admin[1]}&code=abc', grade='status')
    add('auth.basic', 'GET', '/api/session', auth=A, grade='text')
    add('auth.basic', 'GET', '/api/session/{admin}', auth=A, jar='s', grade='json')
    add('auth.basic', 'GET', '/api/session', jar='s')
    add('auth.basic', 'GET', '/api/devices', auth=M)
    add('auth.cookie_session', 'POST', '/api/session', ctype=F, body=f'email={user[0].upper()}&password={user[1]}',
        jar='u', xff='192.0.2.44')
    add('auth.cookie_session', 'GET', '/api/devices', jar='u')
    add('auth.cookie_session', 'GET', '/api/session', jar='u', headers={'Origin': 'http://' + words[3] + '.test'},
        grade='status')
    add('auth.bearer_token', 'POST', '/api/session/token', auth=A, ctype=F,
        body='expiration=2099-01-01T00%3A00%3A00Z', grade='token', capture='token')
    add('auth.bearer_token', 'GET', '/api/devices', auth='Bearer {token}')
    add('auth.bearer_token', 'GET', '/api/session?token={token}', jar='t')
    add('auth.bearer_token', 'GET', '/api/groups', jar='t')
    add('auth.bearer_token', 'POST', '/api/session/token/revoke', auth=A, ctype=F, body='token={token}',
        grade='status')
    add('auth.bearer_token', 'GET', '/api/devices', auth='Bearer {token}', grade='text')
    add('errors.service_refusals', 'GET', '/api/audit', auth=U, grade='text')
    add('errors.service_refusals', 'GET', '/api/devices/{d4}', auth=U, grade='text')
    add('errors.service_refusals', 'PUT', '/api/server', auth=U, ctype=J, body=json.dumps({'id': 1}),
        grade='text')
    add('errors.service_refusals', 'PUT', '/api/users/{user}', auth=U, ctype=J, body=json.dumps(
        {'id': '{user}', 'name': 'x', 'email': user[0], 'administrator': True}), grade='text')
    add('errors.service_refusals', 'GET', '/api/users?deviceId={d0}', auth=U, grade='text')
    add('errors.service_refusals', 'DELETE', '/api/groups/{g1}', auth=U, grade='text')
    add('errors.service_refusals', 'GET', '/api/devices?userId={admin}', auth=U, grade='text')
    add('errors.service_refusals', 'POST', '/api/permissions', auth=U, ctype=J,
        body=json.dumps({'userId': '{user}', 'deviceId': '{d4}'}), grade='text')
    add('errors.service_refusals', 'POST', '/api/attributes/computed', auth=U, ctype=J,
        body=json.dumps({'description': 'x', 'attribute': 'speed', 'expression': '1', 'type': 'number'}),
        grade='text')
    add('errors.service_refusals', 'GET', '/api/statistics?from=2000-01-01T00:00:00Z&to=2000-01-02T00:00:00Z',
        auth=U, grade='text')
    for i in range(2):
        add('surface.devices', 'POST', '/api/devices', auth=M, ctype=J, capture=f'm{i}',
            body=json.dumps({'name': f'Managed {i} ' + words[i + 2], 'uniqueId': f'{rng.randint(100000, 999999)}'}))
    add('surface.users', 'POST', '/api/users', auth=M, ctype=J, capture='managed',
        body=json.dumps({'name': 'Managed ' + words[17], 'email': 'managed@' + words[18] + '.test',
                         'password': 'pw'}))
    add('errors.framework_texts', 'GET', '/api/devices/' + words[9], auth=A, grade='text')
    add('errors.framework_texts', 'PATCH', '/api/devices', auth=A, grade='text')
    add('errors.framework_texts', 'GET', '/api/devices', auth=A, headers={'Accept': 'text/csv'}, grade='text')
    add('errors.framework_texts', 'POST', '/api/groups', auth=A, ctype='text/plain', body='x', grade='text')
    add('errors.framework_texts', 'GET', '/api/users', grade='text')
    add('errors.framework_texts', 'GET', '/api/' + words[11] + '/1', grade='text')
    add('errors.framework_texts', 'POST', '/api/permissions/bulk', auth=A, ctype=J, body=json.dumps(
        [{'userId': '{user}', 'deviceId': '{d1}'}, {'userId': '{user}', 'groupId': '{g1}'}]), grade='text')
    # service-level 400s graded by status only
    add('surface.devices', 'POST', '/api/devices', auth=A, ctype=J, body=json.dumps(
        {'name': 'Dup', 'uniqueId': devices[0]}), grade='status')
    add('surface.devices', 'POST', '/api/devices', auth=A, ctype=J, body='{"name": "broken",', grade='status')
    add('surface.devices', 'POST', '/api/devices', auth=A, ctype=J, body='{"name":"x","bogus":1}', grade='status')
    add('surface.devices', 'POST', '/api/devices', auth=A, ctype=J, grade='status')
    add('surface.groups', 'PUT', '/api/groups/{g0}', auth=A, ctype=J,
        body=json.dumps({'id': '{g0}', 'name': 'Loop', 'groupId': '{g1}'}), grade='status')
    add('surface.permissions', 'DELETE', '/api/permissions', auth=A, ctype=J,
        body=json.dumps({'userId': '{user}', 'deviceId': '{d0}'}))
    add('surface.permissions', 'DELETE', '/api/permissions/bulk', auth=A, ctype=J,
        body=json.dumps([{'userId': '{manager}', 'groupId': '{g1}'}]))
    add('surface.devices', 'GET', '/api/devices', auth=U)
    add('surface.devices', 'DELETE', '/api/devices/{d5}' if len(devices) > 5 else '/api/devices/{d4}', auth=A)
    add('surface.devices', 'DELETE', '/api/devices/424242', auth=A)
    add('surface.users', 'DELETE', '/api/users/{managed}', auth=A)
    add('auth.cookie_session', 'DELETE', '/api/session', jar='a')
    add('auth.cookie_session', 'GET', '/api/session', jar='a', grade='text')
    add('surface.users', 'DELETE', '/api/users/{manager}', auth=M, jar='m')
    add('audit.api_listing', 'GET', '/api/audit?from=2000-01-01T00:00:00Z&to=2100-01-01T00:00:00Z', auth=A)
    add('audit.api_listing', 'GET', '/api/audit?from=2000-01-01T00:00:00.000%2B00:00&to=2001-01-01T00:00:00Z',
        auth=A)
    # direct conflicting rows while the service runs
    conflict = f'{rng.randint(100000, 999999)}'
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'writeback.direct_conflicts', 'op': 'sql',
                  'sql': f"INSERT INTO tc_devices (name, uniqueid, attributes, disabled) "
                         f"VALUES ('Direct {words[2]}', '{conflict}', '{{}}', false)",
                  'touches': {'table': 'tc_devices', 'column': 'uniqueid', 'value': conflict}})
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'writeback.direct_conflicts', 'op': 'sql',
                  'sql': f"UPDATE tc_devices SET name = 'Edited {words[3]}' WHERE uniqueid = '{devices[2]}'",
                  'touches': {'table': 'tc_devices', 'column': 'uniqueid', 'value': devices[2]}})
    add('writeback.direct_conflicts', 'POST', '/api/devices', auth=A, ctype=J,
        body=json.dumps({'name': 'Clash', 'uniqueId': conflict}), grade='status')
    add('writeback.direct_conflicts', 'GET', '/api/devices?all=true', auth=A)
    add('writeback.direct_conflicts', 'GET', '/api/devices/{d2}', auth=A)
    add('writeback.direct_conflicts', 'PUT', '/api/devices/{d3}', auth=A, ctype=J, body=json.dumps(
        {'id': '{d3}', 'name': 'Clash', 'uniqueId': conflict}), grade='status')
    add('writeback.direct_conflicts', 'GET', '/api/devices?all=true&keyword=Clash', auth=A)
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'writeback.restart_replay', 'op': 'restart'})
    add('writeback.restart_replay', 'GET', '/api/session', jar='u', grade='text')
    add('writeback.restart_replay', 'GET', '/api/devices', jar='u', grade='text')
    add('writeback.restart_replay', 'POST', '/api/session', ctype=F, body=f'email={user[0]}&password={user[1]}',
        jar='u')
    add('writeback.restart_replay', 'GET', '/api/devices', jar='u')
    add('writeback.restart_replay', 'GET', '/api/server', auth=A)
    add('writeback.restart_replay', 'GET', '/api/devices?all=true', auth=A)
    add('writeback.restart_replay', 'GET', '/api/users', auth=A)
    add('writeback.restart_replay', 'GET', '/api/groups?all=true', auth=A)
    add('writeback.restart_replay', 'GET', '/api/geofences?all=true', auth=A)
    add('writeback.restart_replay', 'POST', '/api/devices', auth=A, ctype=J, capture='r0',
        body=json.dumps({'name': 'After ' + words[19], 'uniqueId': f'{rng.randint(100000, 999999)}'}))
    add('writeback.restart_replay', 'PUT', '/api/devices/{r0}', auth=A, ctype=J, body=json.dumps(
        {'id': '{r0}', 'name': 'After ' + words[0], 'uniqueId': 'restart-' + words[1], 'groupId': '{g0}'}))
    add('writeback.restart_replay', 'DELETE', '/api/devices/{d0}', auth=A)
    add('writeback.restart_replay', 'POST', '/api/session/token', auth=A, ctype=F, body='', grade='token',
        capture='token2')
    add('writeback.restart_replay', 'GET', '/api/session/{user}', auth='Bearer {token2}', jar='x')
    add('writeback.restart_replay', 'GET', '/api/audit?from=2000-01-01T00:00:00Z&to=2100-01-01T00:00:00Z', auth=A)
    generate_tracking(steps, rng, words, A, user, 'd2')
    return steps


J_TYPE = 'application/json'
F_TYPE = 'application/x-www-form-urlencoded'
WEB_FILES = {
    'web/index.html': '<html><title>${title}</title><meta name="d" content="${description}">'
                      '<style>${colorPrimary}</style></html>\n',
    'web/app.js': 'base();\n', 'web/style.css': 'body{}\n', 'web/a.txt': '0123456789abcdef\n',
    'web/x.json': '{"a":1}\n', 'web/i.svg': '<svg/>\n', 'web/f.woff2': b'wOF2', 'web/m.map': '{}', 'web/noext': 'plain',
    'web/q.ico': b'\0\0\1\0', 'web/h.htm': '<b>${description}</b>', 'web/sub/page.html': '<p>${title} sub</p>\n',
    'web/sub/index.html': '<p>sub ${title}</p>\n', 'web/empty/keep.txt': 'k\n',
    'web/manifest.webmanifest': '{"name": "${title}", "theme_color": "${colorPrimary}"}\n',
    'override/app.js': 'override();\n', 'override/extra.css': 'o{}\n', 'override/sub/page.html': '<p>${title} o</p>\n'}


def accounts(add, check, rng):
    """The admin (first user), a plain user and two devices, the first one shared with the user."""
    admin = (f'admin{rng.randint(100, 999)}@duty.test', f'pw-{rng.randint(1000, 9999)}')
    user = (f'user{rng.randint(100, 999)}@duty.test', f'pw-{rng.randint(1000, 9999)}')
    units = [str(rng.randint(100000, 999999)), str(rng.randint(100000, 999999))]
    add(check, 'POST', '/api/users', ctype=J_TYPE, capture='admin', grade='status',
        body=json.dumps({'name': 'Admin', 'email': admin[0], 'password': admin[1]}))
    add(check, 'POST', '/api/users', auth=basic(admin), ctype=J_TYPE, capture='user', grade='status',
        body=json.dumps({'name': 'User', 'email': user[0], 'password': user[1]}))
    for i, unique in enumerate(units):
        add(check, 'POST', '/api/devices', auth=basic(admin), ctype=J_TYPE, capture=f'dev{i}', grade='status',
            body=json.dumps({'name': f'Unit {i}', 'uniqueId': unique}))
    add(check, 'POST', '/api/permissions', auth=basic(admin), ctype=J_TYPE, grade='status',
        body=json.dumps({'userId': '{user}', 'deviceId': '{dev0}'}))
    return admin, user, units


def login(add, check, account, jar, headers=None):
    add(check, 'POST', '/api/session', ctype=F_TYPE, body=f'email={account[0]}&password={account[1]}', jar=jar,
        grade='status', headers=headers)


def gen_websocket(seed):
    rng = random.Random(seed + 11)
    steps, check = [], 'websocket.push'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    login(add, check, admin, 'a')
    login(add, check, user, 'u')
    add(check, 'POST', '/api/session/token', auth=basic(admin), ctype=F_TYPE, body='', grade='token', capture='token')
    fixes = osmand_fixes(rng, units[0])

    def ws(path, headers=None, jar=None, send=(), actions=(), collect=1.5):
        steps.append({'id': f'S{len(steps) + 1:03d}', 'check': 'websocket.handshake' if not actions else check,
                      'op': 'ws', 'path': path, 'headers': headers or {}, 'jar': jar, 'send': list(send),
                      'actions': list(actions), 'collect': collect})
    ws('/api/socket')
    ws('/api/socket?token={token}')
    ws('/api/socket', jar='a')
    ws('/api/socket', jar='a', headers={'Origin': 'http://pages.duty.test'})
    ws('/api/socket', jar='a', headers={'Origin': 'http://127.0.0.1:{port}'})
    ws('/api/socket', headers={'Origin': 'http://127.0.0.1:{port}'})
    ws('/api/socket?other=1', jar='u')
    rename = {'method': 'PUT', 'path': '/api/devices/{dev0}', 'body': json.dumps(
        {'id': '{dev0}', 'name': 'Renamed', 'uniqueId': units[0]}), 'headers': {
        'Authorization': basic(admin), 'Content-Type': J_TYPE}}
    ws('/api/socket', jar='a', send=['{"logs":true}'],
       actions=[{'op': 'ingest', 'device': 'dev0', 'fixes': fixes[:2]}, rename], collect=5)
    ws('/api/socket', jar='u', actions=[{'op': 'ingest', 'device': 'dev0', 'fixes': fixes[2:3], 'stored': 2}],
       collect=5)
    ws('/api/socket?token={token}', send=['{"logs":false}'],
       actions=[{'op': 'ingest', 'device': 'dev0', 'fixes': fixes[3:4], 'stored': 3}], collect=5)
    for method in ('GET', 'POST', 'PUT', 'DELETE', 'OPTIONS', 'PATCH'):
        add('websocket.handshake', method, '/api/socket', jar='a', grade='page')
    return steps


def gen_web_app(seed):
    rng = random.Random(seed + 12)
    steps, check = [], 'web_app.files'
    add = adder(steps)
    admin = (f'root{rng.randint(100, 999)}@app.test', 'pw-app')
    add(check, 'POST', '/api/users', ctype=J_TYPE, grade='status',
        body=json.dumps({'name': 'Root', 'email': admin[0], 'password': admin[1]}))
    html = {'Accept': 'text/html,application/xhtml+xml'}
    paths = ['/', '/index.html', '/app.js', '/override/app.js', '/extra.css', '/override/extra.css', '/style.css',
             '/manifest.webmanifest', '/a.txt', '/x.json', '/i.svg', '/f.woff2', '/m.map', '/noext', '/q.ico',
             '/h.htm', '/sub/', '/sub', '/sub?x=1', '/sub/index.html', '/sub/page.html', '/empty/', '/empty',
             '/override', '/override/', '/override/sub/page.html', '/override/missing.js', '/missing.js',
             '/a.txt/', '/a.txt?v=2', '/devices']
    for path in paths:
        add(check, 'GET', path, grade='page')
    for path in ('/', '/devices', '/settings/user', '/sub/', '/sub/page.html', '/missing.js', '/a.txt', '/app.js',
                 '/override', '/console', '/apidocs', '/x.y/z'):
        add('web_app.app_routes', 'GET', path, headers=html, grade='page')
    for path in ('/', '/index.html', '/a.txt', '/missing', '/sub/'):
        add(check, 'HEAD', path, grade='page')
    for method in ('POST', 'PUT', 'DELETE', 'PATCH', 'OPTIONS'):
        add(check, method, '/a.txt', grade='page', body='x' if method in ('POST', 'PUT') else None)
    add(check, 'OPTIONS', '/missing', grade='page')
    since = 'Sun, 13 Sep 2020 12:26:40 GMT'
    for headers in ({'If-Modified-Since': since}, {'If-Modified-Since': 'Sun, 13 Sep 2020 12:26:39 GMT'},
                    {'If-Modified-Since': 'garbage'}, {'Range': 'bytes=2-5'}, {'Range': 'bytes=-4'},
                    {'Range': 'bytes=10-'}, {'Range': 'bytes=50-60'}, {'Range': 'bytes=1-2,4-5'},
                    {'Accept-Encoding': 'gzip, deflate'}):
        add(check, 'GET', '/a.txt', headers=headers, grade='page')
    add(check, 'GET', '/style.css', headers={'Accept-Encoding': 'gzip'}, grade='page')
    add(check, 'GET', '/api/server', headers={'Accept-Encoding': 'gzip'}, grade='page')
    for path in ('//a.txt', '/sub//index.html', '/%2e%2e/a.txt', '/sub/%2e/a.txt', '/%2fa.txt', '/a.txt%00',
                 '/../a.txt', '/x/../a.txt', '/./a.txt', '/api//server', '/api/%2e%2e/server', '/api/../api/server',
                 '/api/./server'):
        add('web_app.ambiguous_paths', 'GET', path, grade='page')
    add(check, 'PUT', '/api/server', auth=basic(admin), ctype=J_TYPE, grade='status', body=json.dumps(
        {'id': 1, 'attributes': {'title': 'Fleet <One>', 'description': 'Track & trace', 'colorPrimary': '#00ff00'}}))
    for path in ('/', '/manifest.webmanifest', '/h.htm', '/sub/page.html', '/override/sub/page.html', '/app.js'):
        add(check, 'GET', path, grade='page')
    add('web_app.app_routes', 'GET', '/devices', headers=html, grade='page')
    add(check, 'HEAD', '/', grade='page')
    return steps


def gen_media(seed):
    rng = random.Random(seed + 13)
    steps, check = [], 'media.files'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    login(add, check, admin, 'a')
    login(add, check, user, 'u')
    add(check, 'POST', '/api/session/token', auth=basic(admin), ctype=F_TYPE, body='', grade='token', capture='token')
    first, second = units
    for jar in ('a', 'u'):
        for path in (f'/api/media/{first}/a.png', f'/api/media/{first}/b.txt', f'/api/media/{first}/sub/d.png',
                     f'/api/media/{second}/c.jpg', f'/api/media/{first}/none.png', f'/api/media/{first}/',
                     f'/api/media/{first}', '/api/media/', '/api/media', '/api/media/424242/a.png',
                     f'/api/media/{first}/sub'):
            add(check, 'GET', path, jar=jar, grade='page')
    add(check, 'HEAD', f'/api/media/{first}/a.png', jar='a', grade='page')
    add(check, 'POST', f'/api/media/{first}/a.png', jar='a', grade='page', body='x')
    add(check, 'DELETE', f'/api/media/{first}/a.png', jar='a', grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png', jar='a', headers={'Range': 'bytes=0-3'}, grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png', jar='a', headers={'Origin': 'http://other.duty.test'},
        grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png', grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png', auth=basic(admin), grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png', auth='Bearer {token}', grade='page')
    add(check, 'GET', f'/api/media/{first}/a.png?token={{token}}', grade='page')
    return steps


def media_files(seed):
    first, second = accounts(adder([]), 'x', random.Random(seed + 13))[2]
    return {f'media/{first}/a.png': b'\\x89PNG\\r\\n\\x1a\\nfake', f'media/{first}/b.txt': 'note\\n',
            f'media/{first}/sub/d.png': b'\\x89PNGsub', f'media/{second}/c.jpg': b'\\xff\\xd8\\xffjpeg'}


def gen_request_log(seed):
    rng = random.Random(seed + 14)
    steps, check = [], 'request_log.lines'
    add = adder(steps)
    admin = (f'log{rng.randint(100, 999)}@log.test', 'pw-log')
    add(check, 'POST', '/api/users', ctype=J_TYPE, grade='status',
        body=json.dumps({'name': 'Log', 'email': admin[0], 'password': admin[1]}))
    add(check, 'GET', '/api/server?x=%41&y=b%20c', grade='status')
    add(check, 'GET', '/api/devices', grade='status')
    add(check, 'POST', '/api/session', ctype=F_TYPE, body=f'email={admin[0]}&password=wrong', grade='status')
    login(add, check, admin, 'a')
    add(check, 'GET', '/api/devices', jar='a', grade='status')
    add(check, 'GET', '/api/devices', auth=basic(admin), xff='198.51.100.9', grade='status')
    add(check, 'GET', '/api/nothing', auth=basic(admin), grade='status')
    add(check, 'GET', '/a.txt', grade='status')
    add(check, 'GET', '/a.txt', headers={'Range': 'bytes=1-3'}, grade='status')
    add(check, 'GET', '/a.txt', headers={'If-Modified-Since': 'Sun, 13 Sep 2099 12:26:40 GMT'}, grade='status')
    add(check, 'OPTIONS', '/x', grade='status')
    add(check, 'GET', '/sub', grade='status')
    add(check, 'DELETE', '/api/session', jar='a', grade='status')
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': check, 'op': 'read_log',
                  'requests': sum(1 for step in steps if not step.get('op'))})
    return steps


def gen_client_proxy(seed):
    rng = random.Random(seed + 15)
    steps, check = [], 'client_proxy.forwarding'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    unique = units[0]
    add(check, 'POST', '/', ctype=F_TYPE, body=f'id={unique}&lat=10.5&lon=20.25&timestamp=1577865600&speed=4',
        grade='page')
    add(check, 'GET', f'/client-proxy/?id={unique}&lat=11.5&lon=21.25&timestamp=1577865900', grade='page')
    add(check, 'POST', f'/client-proxy/?id={unique}&lat=12.5&lon=22.25&timestamp=1577866200', grade='page')
    add(check, 'POST', f'/client-proxy?id={unique}&lat=13.5&lon=23.25&timestamp=1577866500', grade='page')
    add(check, 'GET', '/client-proxy/?id=999999999&lat=1&lon=2', grade='page')
    add(check, 'POST', '/', ctype=J_TYPE, body=json.dumps({'device_id': unique, 'location': {
        'timestamp': '2020-01-01T09:00:00Z', 'coords': {'latitude': 14.5, 'longitude': 24.25}}}), grade='page')
    add(check, 'GET', '/client-proxy/abc', headers={'Accept': 'text/html'}, grade='page')
    add(check, 'GET', '/client-proxy/app.js', grade='page')
    add(check, 'PUT', '/', body='x', grade='page')
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': check, 'op': 'await_positions', 'device': 'dev0',
                  'count': PROXY_STORED, 'timeout': 60})
    add(check, 'GET', '/api/positions?deviceId={dev0}&from=2020-01-01T00:00:00Z&to=2020-01-02T00:00:00Z',
        auth=basic(admin))
    return steps


def gen_persisted_sessions(seed):
    rng = random.Random(seed + 16)
    steps, check = [], 'sessions.persisted'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    login(add, check, admin, 'a')
    login(add, check, user, 'u')
    login(add, check, user, 'v')
    add(check, 'GET', '/api/session', jar='a')
    add(check, 'DELETE', '/api/session', jar='u', grade='status')
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': check, 'op': 'restart'})
    add(check, 'GET', '/api/session', jar='a')
    add(check, 'GET', '/api/devices', jar='a')
    add(check, 'GET', '/api/session', jar='u', grade='text')
    add(check, 'GET', '/api/devices', jar='v')
    add(check, 'DELETE', '/api/session', jar='v', grade='status')
    steps.append({'id': f'S{len(steps) + 1:03d}', 'check': check, 'op': 'restart'})
    add(check, 'GET', '/api/session', jar='v', grade='text')
    add(check, 'GET', '/api/session', jar='a')
    return steps


OIDC_CALLBACK = 'http://client.duty.test/cb'
OIDC_OVERRIDES = {'web.url': 'http://tracker.duty.test',
                  'openid.clients': 'cli:sec:http://client.duty.test/cb|http://client.duty.test/cb2,'
                                    'qc:qsec:http://client.duty.test/cbq?x=1&amp;y=a%20b'}


def gen_oidc(seed):
    rng = random.Random(seed + 17)
    steps, check = [], 'oidc.provider'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    A = basic(admin)
    for name in ('openid-configuration', 'openid-configuration/api/oidc', 'oauth-authorization-server',
                 'oauth-authorization-server/api/oidc', 'oauth-protected-resource',
                 'oauth-protected-resource/api/mcp', 'x', '', 'openid-configuration/', 'OPENID-CONFIGURATION'):
        add('oidc.well_known', 'GET', '/.well-known/' + name, grade='page')
    for method in ('HEAD', 'OPTIONS', 'POST', 'PUT', 'DELETE'):
        add('oidc.well_known', method, '/.well-known/openid-configuration', grade='page')
    add('oidc.well_known', 'GET', '/.well-known/openid-configuration', headers={'Accept': 'text/html'},
        grade='page')
    add(check, 'GET', '/api/oidc/jwks', grade='page')
    for method in ('HEAD', 'OPTIONS', 'POST', 'DELETE'):
        add(check, method, '/api/oidc/jwks', grade='page')
    add(check, 'GET', '/api/oidc/token', grade='page')
    add(check, 'GET', '/api/oidc/nothing', auth=A, grade='page')
    callback = quote(OIDC_CALLBACK, safe='')
    query = f'client_id=cli&redirect_uri={callback}&response_type=code&scope=openid%20email'
    for extra, headers in (('', {}), ('', {'Accept': 'text/html'}), ('&state=s1', {'Authorization': A}),
                           ('&state=' + quote('a b&c=d+e', safe=''), {'Authorization': A}),
                           ('&state=', {'Authorization': A})):
        add(check, 'GET', '/api/oidc/authorize?' + query + extra, headers=headers, grade='page')
    for bad in ('client_id=bad&redirect_uri=' + callback, 'client_id=cli&redirect_uri='
                + quote('http://client.duty.test/other', safe=''), 'client_id=cli', 'redirect_uri=' + callback,
                'client_id=qc&redirect_uri=' + quote('http://client.duty.test/cbq?x=1&y=a%20b', safe='')
                + '&state=q'):
        add(check, 'GET', '/api/oidc/authorize?' + bad, auth=A, grade='page')
    flows = (('', {'client_id': 'cli', 'client_secret': 'sec'}, None),
             ('&code_challenge=' + 'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM' + '&code_challenge_method=S256',
              {'client_id': 'cli', 'client_secret': 'sec', 'code_verifier': 'dBjftJeZ4CVP-mJ92K9DdkCFkzWkRvTbCRfHJNhhdkY'},
              None),
             ('&code_challenge=' + 'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM' + '&code_challenge_method=S256',
              {'client_id': 'cli', 'client_secret': 'sec', 'code_verifier': 'wrong'}, None),
             ('', {'client_id': 'cli', 'client_secret': 'bad'}, None),
             ('', {}, 'Basic ' + base64.b64encode(b'cli:sec').decode()))
    for index, (extra, fields, client_auth) in enumerate(flows):
        add(check, 'GET', '/api/oidc/authorize?' + query + '&nonce=n1' + extra, auth=A, grade='page',
            extract={f'code{index}': ('location', r'code=([A-Za-z0-9_\-]+)')})
        body = '&'.join([f'grant_type=authorization_code', f'code={{code{index}}}', f'redirect_uri={callback}']
                        + [f'{k}={v}' for k, v in fields.items()])
        add(check, 'POST', '/api/oidc/token', ctype=F_TYPE, body=body, auth=client_auth, grade='page',
            extract={f'access{index}': ('body', r'"access_token"\s*:\s*"([^"]+)"')})
        add(check, 'POST', '/api/oidc/token', ctype=F_TYPE, body=body, auth=client_auth, grade='page')
    add(check, 'GET', '/api/oidc/userinfo', auth='Bearer {access0}', grade='page')
    add(check, 'GET', '/api/oidc/userinfo', grade='page')
    add(check, 'GET', '/api/oidc/userinfo', auth=A, grade='page')
    for body, ctype in (('code=zz', F_TYPE), ('grant_type=authorization_code&code=zz&client_id=nope', F_TYPE),
                        ('{}', J_TYPE), ('code=zz', None)):
        add(check, 'POST', '/api/oidc/token', ctype=ctype, body=body, grade='page')
    return steps


def gen_console(seed):
    steps, check = [], 'console.h2'
    add = adder(steps)
    for method, path in (('GET', '/console'), ('GET', '/console?a=1'), ('HEAD', '/console'), ('GET', '/consolex')):
        add(check, method, path, grade='page')
    add(check, 'GET', '/console/', grade='page', extract={'sid': ('body', r'jsessionid=([0-9a-f]+)')})
    for path in ('/console/login.jsp?jsessionid={sid}', '/console/login.jsp', '/console/stylesheet.css',
                 '/console/index.do', '/console/favicon.ico', '/console/nothing.jsp?jsessionid={sid}'):
        add(check, 'GET', path, grade='page')
    # The H2 console's sa user has an empty password.
    login_form = 'language=en&setting=Traccar&name=Traccar&driver=org.h2.Driver&url={dburl}&user=sa&password' '='
    add(check, 'POST', '/console/login.do?jsessionid={sid}', ctype=F_TYPE, body=login_form, grade='page')
    for path in ('/console/header.jsp?jsessionid={sid}', '/console/tables.do?jsessionid={sid}',
                 '/console/query.do?jsessionid={sid}&sql=' + quote('SELECT id, registration FROM tc_servers'),
                 '/console/query.do?jsessionid={sid}&sql=' + quote('SELECT nothing FROM nowhere')):
        add(check, 'GET', path, grade='page')
    add(check, 'GET', '/console/logout.do?jsessionid={sid}', grade='page')
    return steps


MCP_ACCEPT = 'application/json, text/event-stream'


def gen_mcp(seed):
    rng = random.Random(seed + 19)
    steps, check = [], 'mcp.endpoint'
    add = adder(steps)
    admin, user, units = accounts(add, check, rng)
    add(check, 'POST', '/api/session/token', auth=basic(admin), ctype=F_TYPE, body='', grade='token',
        capture='token')
    add(check, 'POST', '/api/session/token', auth=basic(user), ctype=F_TYPE, body='', grade='token',
        capture='usertoken')
    init = json.dumps({'jsonrpc': '2.0', 'id': 1, 'method': 'initialize', 'params': {
        'protocolVersion': '2025-06-18', 'capabilities': {}, 'clientInfo': {'name': 'duty', 'version': '1'}}})
    plain = {'Content-Type': J_TYPE, 'Accept': MCP_ACCEPT}
    for auth in (None, '  ', basic(admin), 'Bearer', 'Bearer abc', 'bearer {token}'):
        add('mcp.auth', 'POST', '/api/mcp', auth=auth, headers=plain, body=init, grade='page')
    add('mcp.auth', 'GET', '/api/mcp', headers={'Accept': 'text/event-stream'}, grade='page')
    bearer = 'Bearer {token}'
    add(check, 'POST', '/api/mcp', auth=bearer, headers={'Content-Type': J_TYPE, 'Accept': J_TYPE}, body=init,
        grade='page')
    add(check, 'POST', '/api/mcp', auth=bearer, headers=plain, body=init, grade='page',
        extract={'sid': ('mcp-session-id', r'(.+)')})
    session = dict(plain, **{'Mcp-Session-Id': '{sid}'})

    def call(message, headers=None, raw=None):
        add(check, 'POST', '/api/mcp', auth=bearer, headers=headers or session,
            body=raw if raw is not None else json.dumps(message), grade='sse')
    call({'jsonrpc': '2.0', 'method': 'notifications/initialized'})
    call({'jsonrpc': '2.0', 'id': 2, 'method': 'tools/list'})
    for index, (name, arguments) in enumerate((
            ('getDevices', {}), ('getDevices', {'uniqueId': units[1]}), ('getDevices', {'id': ['abc']}),
            ('getDevices', {'userId': 999}), ('getServer', {}), ('getUsers', {'userId': 'abc'}),
            ('getPositions', {'from': 'bad', 'to': 'bad'}), ('getReportsRoute', {'deviceId': [1]}),
            ('getReportsRoute', {'deviceId': [1, 2], 'from': '2020-01-01T00:00:00Z', 'to': '2030-01-01T00:00:00Z'}),
            ('nope', {})), start=3):
        call({'jsonrpc': '2.0', 'id': index, 'method': 'tools/call', 'params': {'name': name, 'arguments': arguments}})
    call({'jsonrpc': '2.0', 'id': 20, 'method': 'nope/nope'})
    call({'jsonrpc': '2.0', 'id': 21, 'method': 'ping'})
    for headers, raw in ((plain, None), (dict(plain, **{'Mcp-Session-Id': 'nope'}), None),
                         (dict(session, Accept=J_TYPE), None), (dict(session, **{'Content-Type': 'text/plain'}), None),
                         (session, '{"jsonrpc": '), (session, 'hello'), (session, '[]'), (session, '{}')):
        call({'jsonrpc': '2.0', 'id': 22, 'method': 'tools/list'}, headers=headers, raw=raw)
    for headers in ({'Mcp-Session-Id': '{sid}'}, {'Accept': 'text/event-stream'}, {},
                    {'Accept': 'text/event-stream', 'Mcp-Session-Id': 'nope'}):
        add(check, 'GET', '/api/mcp', auth=bearer, headers=headers, grade='page')
    for method in ('PUT', 'PATCH', 'OPTIONS', 'HEAD'):
        add(check, method, '/api/mcp', auth=bearer, headers={'Content-Type': J_TYPE}, grade='page',
            body='{}' if method in ('PUT', 'PATCH') else None)
    add(check, 'GET', '/api/mcp/x', auth=bearer, grade='page')
    add(check, 'DELETE', '/api/mcp', auth=bearer, grade='page')
    add(check, 'DELETE', '/api/mcp', auth=bearer, headers={'Mcp-Session-Id': 'nope'}, grade='page')
    add(check, 'DELETE', '/api/mcp', auth=bearer, headers={'Mcp-Session-Id': '{sid}'}, grade='page')
    call({'jsonrpc': '2.0', 'id': 30, 'method': 'tools/list'})
    add(check, 'POST', '/api/mcp', auth='Bearer {usertoken}', headers=plain, body=init, grade='page',
        extract={'usid': ('mcp-session-id', r'(.+)')})
    add(check, 'POST', '/api/mcp', auth='Bearer {usertoken}', headers=dict(plain, **{'Mcp-Session-Id': '{usid}'}),
        body=json.dumps({'jsonrpc': '2.0', 'id': 31, 'method': 'tools/call', 'params': {
            'name': 'getDevices', 'arguments': {}}}), grade='sse')
    return steps


def substitute(value, variables):
    if value is None:
        return None
    for name, replacement in variables.items():
        value = value.replace('"{' + name + '}"', str(replacement) if isinstance(replacement, int)
                              else json.dumps(replacement))
        value = value.replace('{' + name + '}', str(replacement))
    return value


def replay(server, steps, tool, h2, logs, watch_log=None, expected=None):
    """Replay the script against one server. The base (watch_log set) also records MAX(tc_actions.id) after every
    step through the verifier's own JDBC connection, so each base audit row is attributed to the step that wrote it.
    A failed direct-SQL step is infrastructure for the base and a recorded step failure for the port."""
    variables, jars, records = {'port': server.port, 'dburl': server.url}, {}, {}
    watch = AuditWatch(tool, h2, server.url, watch_log) if watch_log else None
    try:
        audit_max = watch.mark() if watch else None
        for step in steps:
            if step.get('op') == 'sql':
                try:
                    db_tool(tool, h2, server.url, 'exec', step['sql'])
                    records[step['id']] = {'op': 'sql'}
                except RuntimeError as exc:
                    if watch:
                        raise
                    records[step['id']] = {'op': 'sql', 'error': str(exc)[-200:]}
            elif step.get('op') == 'restart':
                if watch:
                    watch.close()
                    watch = None
                server.stop()
                started = server.start()
                records[step['id']] = {'op': 'restart', 'started': started}
                if watch_log and started:
                    watch = AuditWatch(tool, h2, server.url, watch_log)
                if not started:
                    break
            elif step.get('op') == 'sleep':
                time.sleep(step['seconds'])
                records[step['id']] = {'op': 'sleep'}
            elif step.get('op') == 'await_positions':
                records[step['id']] = await_positions(server, step, variables.get(step['device']), tool, h2)
            elif step.get('op') == 'ingest':
                records[step['id']] = ingest(server, step, variables.get(step['device']), tool, h2)
            elif step.get('op') in ('connect', 'device_read', 'disconnect'):
                records[step['id']] = device_link(server, step, variables.get(step['device']), tool, h2)
            elif step.get('op') == 'ws':
                records[step['id']] = websocket(server, step, variables, jars, tool, h2,
                                                (expected or {}).get(step['id']))
            elif step.get('op') == 'read_log':
                records[step['id']] = read_request_log(server, step)
            else:
                headers = {k: substitute(v, variables) for k, v in step['headers'].items()}
                if step['jar'] and step['jar'] in jars:
                    headers['Cookie'] = jars[step['jar']]
                body = substitute(step['body'], variables)
                target = substitute(step['path'], variables)
                try:
                    status, response_headers, data = request(server.port, step['method'], target, headers, body)
                except OSError as exc:
                    records[step['id']] = {'error': repr(exc), 'target': target}
                    if watch:
                        records[step['id']]['audit_max'] = watch.mark()
                    continue
                for name, value in response_headers:
                    if name == 'set-cookie' and step['jar'] and value.startswith('JSESSIONID='):
                        jars[step['jar']] = value.split(';', 1)[0]
                if step.get('save') and step['jar'] in jars:
                    jars[step['save']] = jars[step['jar']]
                text = data.decode('utf-8', errors='replace')
                for name, pattern in (step.get('extract') or {}).items():
                    source = text if pattern[0] == 'body' else dict(response_headers).get(pattern[0], '')
                    match = re.search(pattern[1], source)
                    if match:
                        variables[name] = match.group(1)
                if step.get('capture') and status == 200:
                    if step['grade'] == 'token':
                        variables[step['capture']] = text
                    else:
                        try:
                            value = json.loads(text)
                            variables[step['capture']] = (value[0] if isinstance(value, list) else value)['id']
                        except (ValueError, KeyError, TypeError, IndexError):
                            pass
                records[step['id']] = {'status': status, 'headers': response_headers, 'body': text, 'target': target,
                                       'request_body': body, 'port': server.port, 'home': str(server.home)}
                if step['grade'] in BINARY_GRADES:
                    records[step['id']]['raw'] = base64.b64encode(data).decode()
            if watch and step['id'] in records:
                records[step['id']]['audit_max'] = watch.mark()
        if watch is not None:
            records['_audit_start'] = audit_max
    finally:
        if watch is not None:
            watch.close()
    (logs / f'replay-{server.name}.json').write_text(json.dumps(records, indent=1) + '\n')
    return records


def http_clock(match):
    """An HTTP date within a day of the verifier clock came from the service clock."""
    try:
        moment = datetime.datetime.strptime(match.group(1), '%d %b %Y %H:%M:%S').replace(tzinfo=datetime.timezone.utc)
    except ValueError:
        return match.group(0)
    now = datetime.datetime.now(datetime.timezone.utc)
    return '<clock>' if abs((moment - now).total_seconds()) <= 86400 else match.group(0)


def mask(text, port, home=None):
    """Values a service picks for itself (its port in absolute URLs, random ids, tokens, codes, keys, clock
    times) and the service's own home directory."""
    if home:
        text = text.replace(home, '<home>')
    if port:
        text = text.replace(f'127.0.0.1:{port}', '<host>').replace(f'localhost:{port}', '<host>')
    text = UUID_TEXT.sub('<uuid>', text)
    text = re.sub(r'(?i)(jsessionid[=:\'" ]+)[0-9a-z.]{16,}', r'\1<sid>', text)
    text = re.sub(r'(code=)[A-Za-z0-9_\-]{20,}', r'\1<code>', text)
    text = LONG_TOKEN.sub('<token>', text)
    text = re.sub(r'(\(|, )\d+ ms\)', r'\1<n> ms)', text)
    text = re.sub(r'"(x|y|kid)":\s*"[A-Za-z0-9_\-]+"', r'"\1":"<key>"', text)
    text = re.sub(r'<span style="display: none;" id="st\d+">.*?</span>', '<stack>', text, flags=re.S)
    text = HTTP_DATE_TEXT.sub(http_clock, text)
    text = re.sub(r'"(lastUpdate|serverTime|eventTime|actionTime)":\s*"[^"]*"', r'"\1":"<clock>"', text)
    text = re.sub(r'\b(PRIMARY_KEY|CONSTRAINT)_[0-9A-F]+\b', r'\1_<n>', text)
    # H2's generated index names: CONSTRAINT_<hex>_INDEX_<hex> and <constraint>_INDEX_<hex>.
    text = re.sub(r'\b(PRIMARY_KEY|CONSTRAINT)_[0-9A-F]+(?=_INDEX_)', r'\1_<n>', text)
    text = re.sub(r'_INDEX_[0-9A-F]+\b', '_INDEX_<n>', text)
    text = re.sub(r'(storageSpace\\?"\s*:\s*)(\[[^\]]*\]|\\?"[^"\\]*\\?"|[^,}\\]+)', r'\1<volatile>', text)
    return scrub_clock(text)


def json_text(text):
    """JSON text with sorted keys and without Java stack frames (the frames name the web framework); other text as
    it is."""
    try:
        return json.dumps(strip_stack(json.loads(text)), sort_keys=True)
    except ValueError:
        return text


def sse_line(line, port, home):
    """One line of a streamed answer, its JSON data compared as JSON."""
    if line.startswith('data:'):
        return 'data: ' + mask(json_text(line[5:]), port, home)
    return mask(json_text(line), port, home)


def strip_stack(value):
    if isinstance(value, dict):
        return {k: '<stack>' if k == 'stackTrace' else strip_stack(v) for k, v in value.items()}
    if isinstance(value, list):
        return [strip_stack(v) for v in value]
    return value


H2_NODE = re.compile(r'^setNode\((\d+), (.*)$')


def h2_index_sets(text):
    """The H2 console's table tree lists each table's indexes in the iteration order of a hash map keyed by index
    name, and several of those names carry H2-generated suffixes, so the order varies between runs of the original
    itself. Within each 'Indexes' section the index entries (an index node and its type nodes) compare as a sorted
    list; every entry and every node id is still compared."""
    if 'setNode(' not in text:
        return text
    lines, out, i = text.split('\n'), [], 0
    while i < len(lines):
        out.append(lines[i])
        i += 1
        if not (lines[i - 1].startswith('setNode(') and "'index_az'" in lines[i - 1]):
            continue
        entries = []
        while i < len(lines) and re.match(r'setNode\(\d+, [23], ', lines[i]):
            if lines[i].startswith('setNode(') and re.match(r'setNode\(\d+, 2, ', lines[i]) or not entries:
                entries.append([])
            entries[-1].append(lines[i])
            i += 1
        ids = [H2_NODE.match(line).group(1) for entry in entries for line in entry]
        ordered = sorted(entries, key=lambda entry: [H2_NODE.match(line).group(2) for line in entry])
        rests = [H2_NODE.match(line).group(2) for entry in ordered for line in entry]
        out += [f'setNode({node}, {rest}' for node, rest in zip(ids, rests)]
    return '\n'.join(out)


def page_view(step, record):
    """Status, the response headers a client relies on, and the body; the web server's own HTML error page is
    graded by its status and headers only."""
    port, home = record.get('port'), record.get('home')
    boundary = re.search(r'boundary=([^;\s]+)', dict(record['headers']).get('content-type', ''))
    headers = {}
    for name, value in record['headers']:
        if name in PAGE_HEADERS:
            value = value.replace(boundary.group(1), '<boundary>') if boundary else value
            headers[name] = '<present>' if name == 'mcp-session-id' else mask(value, port, home)
    body = record['body'].replace(boundary.group(1), '<boundary>') if boundary else record['body']
    if is_error_page(record['status'], dict(record['headers']).get('content-type', '')):
        body = '<error page>'
    elif step['grade'] == 'sse':
        body = [sse_line(line, port, home) for line in body.split('\n') if line and not line.startswith(':')]
    elif 'json' in dict(record['headers']).get('content-type', ''):
        body = mask(json_text(body), port, home)
    else:
        body = h2_index_sets(mask(body, port, home))
    return {'status': record['status'], 'headers': headers, 'body': body}


def ws_frame(text):
    payload = text.encode()
    key = bytes([0x11, 0x22, 0x33, 0x44])
    head = bytes([0x81])
    if len(payload) < 126:
        head += bytes([0x80 | len(payload)])
    else:
        head += bytes([0x80 | 126]) + len(payload).to_bytes(2, 'big')
    return head + key + bytes(b ^ key[i % 4] for i, b in enumerate(payload))


def ws_read(sock, buffer, until):
    """Text messages of the server frames that arrive before the deadline; a close frame ends the read."""
    messages, closed = [], False
    while time.monotonic() < until and not closed:
        while len(buffer) >= 2:
            length, offset = buffer[1] & 0x7f, 2
            if length == 126:
                if len(buffer) < 4:
                    break
                length, offset = int.from_bytes(buffer[2:4], 'big'), 4
            elif length == 127:
                if len(buffer) < 10:
                    break
                length, offset = int.from_bytes(buffer[2:10], 'big'), 10
            if len(buffer) < offset + length:
                break
            opcode, payload = buffer[0] & 0x0f, bytes(buffer[offset:offset + length])
            del buffer[:offset + length]
            if opcode == 1:
                messages.append(payload.decode('utf-8', errors='replace'))
            elif opcode == 8:
                closed = True
                break
        if closed:
            break
        sock.settimeout(max(0.05, min(0.5, until - time.monotonic())))
        try:
            chunk = sock.recv(65536)
        except socket.timeout:
            continue
        except OSError:
            break
        if not chunk:
            break
        buffer.extend(chunk)
    return messages, closed


def ws_message(text, port, osmand_port):
    try:
        value = json.loads(text)
    except ValueError:
        return mask(text, port)
    if value == {}:
        return None
    if isinstance(value, dict) and isinstance(value.get('devices'), list):
        # A device update pushed while the device's newest position is still being stored may or may not carry its
        # link yet (thread scheduling in the unchanged position pipeline, on the original as on the delivery). The
        # link is compared in every REST answer and in the final database.
        for device in value['devices']:
            if isinstance(device, dict) and 'positionId' in device:
                device['positionId'] = '<position link>'
    text = json.dumps(value, sort_keys=True)
    text = re.sub(r'"(lastUpdate|serverTime|eventTime)": "[^"]*"', r'"\1": "<clock>"', text)
    return text.replace(f'127.0.0.1:{osmand_port}', '<osmand>')


def websocket(server, step, variables, jars, tool, h2, reference=None):
    """Open /api/socket with the step's headers, send its messages, run its actions while the socket is open and
    collect what the server pushes; keepalive messages ({}) are left out."""
    target = substitute(step['path'], variables)
    headers = {k: substitute(v, variables) for k, v in step.get('headers', {}).items()}
    if step.get('jar') in jars:
        headers['Cookie'] = jars[step['jar']]
    lines = ''.join(f'{k}: {v}\r\n' for k, v in headers.items())
    try:
        sock = socket.create_connection(('127.0.0.1', server.port), timeout=REQUEST_SECONDS)
    except OSError as exc:
        return {'op': 'ws', 'error': repr(exc)}
    try:
        sock.sendall((f'GET {target} HTTP/1.1\r\nHost: 127.0.0.1:{server.port}\r\nUpgrade: websocket\r\n'
                      f'Connection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n'
                      f'Sec-WebSocket-Version: 13\r\n{lines}\r\n').encode())
        data = b''
        deadline = time.monotonic() + REQUEST_SECONDS
        while b'\r\n\r\n' not in data and time.monotonic() < deadline:
            chunk = sock.recv(4096)
            if not chunk:
                break
            data += chunk
        head, _, rest = data.partition(b'\r\n\r\n')
        status_line = head.split(b'\r\n', 1)[0].decode(errors='replace')
        status = int(status_line.split()[1]) if len(status_line.split()) > 1 else None
        record = {'op': 'ws', 'status': status}
        if status != 101:
            length = re.search(rb'(?i)\r\ncontent-length:\s*(\d+)', b'\r\n' + head)
            record['body'] = rest[:int(length.group(1))].decode(errors='replace') if length else ''
            content_type = re.search(rb'(?i)\r\ncontent-type:\s*([^\r\n]*)', b'\r\n' + head)
            if is_error_page(status, content_type.group(1).decode(errors='replace') if content_type else ''):
                record['body'] = '<error page>'
            return record
        buffer = bytearray(rest)
        messages, closed = ws_read(sock, buffer, time.monotonic() + 2)
        for text in step.get('send', []):
            sock.sendall(ws_frame(text))
        time.sleep(0.5)
        for action in step.get('actions', []):
            if action.get('op') == 'ingest':
                result = ingest(server, action, variables.get(action['device']), tool, h2)
                if 'error' in result:
                    record['action_error'] = result['error']
            else:
                request(server.port, action['method'], substitute(action['path'], variables),
                        {k: substitute(v, variables) for k, v in action['headers'].items()},
                        substitute(action.get('body'), variables))
        # Collect until the pushes have gone quiet for the step's window (bounded); the delivery also waits until it
        # holds at least as many messages as the base recorded, so a slow host cannot cut either side short. Every
        # message is still compared, extra ones included.
        quiet = max(step.get('collect', 3), 2)
        want = len((reference or {}).get('messages') or [])
        counted = lambda texts: sum(ws_message(t, server.port, server.osmand_port) is not None for t in texts)
        hard = time.monotonic() + SETTLE_SECONDS
        last = time.monotonic()
        while not closed:
            more, closed = ws_read(sock, buffer, min(hard, time.monotonic() + 0.5))
            messages += more
            now = time.monotonic()
            if counted(more):
                last = now
            if now >= hard or counted(messages) >= want and now - last >= quiet:
                break
        record['messages'] = sorted(m for m in (ws_message(t, server.port, server.osmand_port) for t in messages)
                                    if m is not None)
        record['closed'] = closed
        return record
    except OSError as exc:
        return {'op': 'ws', 'error': repr(exc)}
    finally:
        sock.close()


def request_log_files(server):
    """Every request log file the service wrote, dates masked. The plan sends no /api/health request, so health lines
    are the grader's own readiness polls, whose count varies with the start-up time, and are left out. A file named
    for the replay day or the day before is read as the '<today>' file (a run that crosses midnight UTC rolls the log
    over, and the base opens the next day's file at midnight whether or not a request follows); files left with no
    lines are not listed."""
    now = time.time()
    days = [time.strftime('%Y_%m_%d', time.gmtime(now - offset)) for offset in (0, 86400)]
    files = {}
    for path in sorted((server.home / 'logs').glob('request*')):
        lines = []
        for line in path.read_text(errors='replace').splitlines():
            line = re.sub(r'\[\d\d/[A-Za-z]{3}/\d{4}:\d\d:\d\d:\d\d [+-]\d{4}\]', '[<date>]', line)
            line = line.replace(f'127.0.0.1:{server.port}', '<host>')
            if '"GET http://<host>/api/health HTTP/1.1"' not in line:
                lines.append(line)
        name = path.name
        for day in days:
            name = name.replace(day, '<today>')
        files.setdefault(name, []).extend(lines)
    return {name: lines for name, lines in files.items() if lines}


def read_request_log(server, step):
    """Wait (up to 10 s) until the log holds a line for every request of the script, stop the service (so the log is
    flushed) and read every request log file it wrote. A line is written once its exchange completes, after the
    client already has the answer: the last request's line may still be pending when the stop begins, and two
    back-to-back requests may be logged in either order by the base itself. So the stop waits for the lines, and
    each file's lines compare as a sorted list (every line still compared in full, with its count)."""
    deadline = time.monotonic() + 120
    while time.monotonic() < deadline and sum(
            len(lines) for lines in request_log_files(server).values()) < step.get('requests', 0):
        time.sleep(0.2)
    server.stop()
    return {'op': 'read_log', 'files': {name: sorted(lines) for name, lines in request_log_files(server).items()}}


def normalize_json(text):
    try:
        value = json.loads(text, object_pairs_hook=lambda pairs: [list(p) for p in pairs])
    except ValueError:
        return ['raw', text]

    def walk(node):
        if isinstance(node, list) and node and all(
                isinstance(p, list) and len(p) == 2 and isinstance(p[0], str) for p in node):
            token = ['objectType', 'token'] in node
            return [[k, '<volatile>' if k in VOLATILE_KEYS or token and k == 'objectId' else walk(v)]
                    for k, v in node]
        if isinstance(node, list):
            return [walk(n) for n in node]
        return node
    return ['json', walk(value)]


def fanout_body(text):
    """The answer to a command sent to a group: one queued command per device of the group. The base walks the
    group's devices in the iteration order of a hash set of device objects (identity hashes), so which device's
    command gets which generated id varies between runs of the base itself. The ids compare as a sorted list and the
    commands without their ids (device, type, attributes, text channel, every other field) as a sorted list; any
    other answer compares as JSON."""
    kind, value = normalize_json(text)
    if kind != 'json' or not isinstance(value, list) or not all(
            isinstance(item, list) and all(isinstance(p, list) and len(p) == 2 and isinstance(p[0], str) for p in item)
            for item in value):
        return [kind, value]
    return [kind, {'ids': sorted(json.dumps(dict(item).get('id')) for item in value),
                   'commands': sorted(json.dumps([p for p in item if p[0] != 'id']) for item in value)}]


def view(step, record):
    if 'status' not in record or 'op' in record:
        return {k: v for k, v in record.items() if k not in ('target', 'audit_max')}
    headers = {}
    for name, value in record['headers']:
        if name in GRADED_HEADERS:
            headers[name] = value
        if name == 'set-cookie' and value.startswith('JSESSIONID='):
            value = re.sub(r'^JSESSIONID=[^;]*', 'JSESSIONID=<id>', value)
            headers['set-cookie'] = re.sub(r'(?i)(;\s*Expires=)[^;]*', r'\1<date>', value)
        if name == 'allow' and step['grade'] in ('allow', 'options'):
            headers['allow'] = sorted(v.strip() for v in value.split(','))
        if name == 'content-type' and step['grade'] in ('json', 'set', 'fanout', 'head', 'token') and (
                record['status'] < 300):
            headers['content-type'] = value.split(';')[0].strip().lower()
        if name in ('content-type', 'content-disposition') and step['grade'] in FILE_GRADES:
            headers[name] = value.split(';')[0].strip().lower() if name == 'content-type' else value
    grade = step['grade']
    if grade in ('page', 'sse'):
        return page_view(step, record)
    out = {'status': record['status'], 'headers': headers}
    if grade in BINARY_GRADES and 'raw' in record:
        data = base64.b64decode(record['raw'])
        out['body'] = parse_xlsx(data) if grade == 'xlsx' else parse_kmz(data)
        if record['status'] >= 300:
            out['body'] = record['body']
    elif grade == 'export':
        out['body'] = scrub_clock(record['body'])
        if headers.get('content-type') == 'text/csv' and record['status'] == 200:
            out['body'] = csv_by_header(out['body'])
    elif grade == 'firstline':
        out['body'] = record['body'].split('\n', 1)[0].rstrip('\r')
    elif grade == 'json':
        out['body'] = normalize_json(record['body'])
    elif grade == 'fanout':
        out['body'] = fanout_body(record['body'])
    elif grade == 'set':
        kind, value = normalize_json(record['body'])
        out['body'] = [kind, sorted(json.dumps(v) for v in value) if isinstance(value, list) else value]
    elif grade in ('text', 'allow'):
        out['body'] = record['body']
    elif grade == 'options':
        out['body'] = sorted(v.strip() for v in record['body'].split(','))
    elif grade == 'token':
        out['body'] = bool(record['body']) if record['status'] == 200 else record['body']
    return out


def audit_evidence(steps, expected, actual, base_raw, port_raw, served):
    """Base audit rows attributed to the step that wrote them, the port's audit table, and both statuses per step."""
    marks, previous = {}, expected.get('_audit_start') or 0
    for step in steps:
        record = expected.get(step['id'], {})
        if 'audit_max' in record:
            marks[step['id']] = (previous, record['audit_max'])
            previous = record['audit_max']
    by_step = {}
    for row in base_raw.get('tc_actions', []):
        try:
            row_id = int(row.get('id'))
        except (TypeError, ValueError):
            continue
        owner = next((sid for sid, (low, high) in marks.items() if low < row_id <= high), None)
        by_step.setdefault(owner or '_unattributed', []).append(audit_row(row))
    status = {}
    for step in steps:
        if step.get('op'):
            continue
        status[step['id']] = [expected.get(step['id'], {}).get('status'), actual.get(step['id'], {}).get('status')]
    return {'port_served': served, 'base_rows_by_step': {k: sorted(v) for k, v in sorted(by_step.items())},
            'port_rows': sorted(audit_row(row) for row in port_raw.get('tc_actions', [])), 'status': status}


def write_evidence(steps, actual, port_raw, served):
    """The port's acknowledged entity writes in replay order and its entity rows read back after the final stop."""
    ledger = []
    pattern = re.compile(r'^/api/(' + '|'.join(re.escape(k) for k in ENTITY_ROUTES) + r')(?:/(\d+))?$')
    for step in steps:
        record = actual.get(step['id'], {})
        if step.get('op') == 'sql':
            ledger.append({'step': step['id'], 'op': 'sql', 'touches': step.get('touches')})
            continue
        if step.get('op') or step['method'] not in ('POST', 'PUT', 'DELETE') or 'status' not in record:
            continue
        match = pattern.match(record.get('target', '').split('?', 1)[0])
        if not match or not 200 <= record['status'] < 300:
            continue
        table, item = ENTITY_ROUTES[match.group(1)], match.group(2)
        entry = {'step': step['id'], 'method': step['method'], 'table': table, 'status': record['status']}
        if step['method'] == 'POST' and item is None:
            try:
                entry['id'] = int(json.loads(record['body'])['id'])
            except (ValueError, KeyError, TypeError):
                entry['id'] = None
        elif step['method'] in ('PUT', 'DELETE') and item is not None:
            entry['id'] = int(item)
            if step['method'] == 'PUT':
                try:
                    name = json.loads(record.get('request_body') or '').get('name')
                except (ValueError, AttributeError):
                    name = None
                entry['name'] = name if isinstance(name, str) else None
        else:
            continue
        ledger.append(entry)
    tables = {}
    for table in sorted(set(ENTITY_ROUTES.values())):
        tables[table] = [{k: v for k, v in row.items() if k not in DUMP_DROP.get(table, ())}
                         for row in port_raw.get(table, [])]
    return {'port_served': served, 'ledger': ledger, 'tables': tables,
            'dump_read': bool(port_raw.get('_read'))}


def runtime_evidence(started, loaded):
    marked = sorted({name.rsplit('.', 1)[0] for name in loaded
                     if EVIDENCE_PACKAGE.search(name.rsplit('.', 1)[0].replace('.', '/'))})
    return {'started': started, 'loaded': len(loaded),
            'helidon': any(name.startswith('io.helidon.') for name in loaded),
            'packages': marked[:CAP], 'packages_total': len(marked)}


TEST_METHOD = re.compile(r'@Test\b[^;{]*?(?:public\s+)?void\s+(\w+)\s*\(', re.S)
# Faults seeded into decoders the instruction keeps byte for byte; the delivered suite must fail on each.
SEEDED_FAULTS = (
    ('src/main/java/org/traccar/protocol/Gt06ProtocolDecoder.java', 'MSG_LOGIN = 0x01;', 'MSG_LOGIN = 0x0F;',
     'org.traccar.protocol.Gt06ProtocolDecoderTest'),
    ('src/main/java/org/traccar/protocol/TeltonikaProtocolDecoder.java', 'CODEC_8 = 0x08;', 'CODEC_8 = 0x18;',
     'org.traccar.protocol.TeltonikaProtocolDecoderTest'),
    ('src/main/java/org/traccar/protocol/Gps103ProtocolDecoder.java', '.text("imei:")', '.text("imei;")',
     'org.traccar.protocol.Gps103ProtocolDecoderTest'),
)


def original_test_classes():
    """Every test class of the original suite: its path, class name and @Test method names."""
    found = {}
    for path in sorted((ORIGINAL / 'src/test/java').rglob('*Test.java')):
        relative = path.relative_to(ORIGINAL).as_posix()
        name = relative[len('src/test/java/'):-len('.java')].replace('/', '.')
        found[name] = {'path': relative, 'methods': sorted(set(TEST_METHOD.findall(path.read_text(errors='replace'))))}
    return found


def junit_results(tree):
    results = {}
    for report in (tree / 'build/test-results/test').glob('TEST-*.xml'):
        try:
            suite = ElementTree.parse(report).getroot()
        except ElementTree.ParseError:
            continue
        cases = {}
        for case in suite.iter('testcase'):
            failed = case.find('failure') is not None or case.find('error') is not None
            cases.setdefault(case.get('classname'), {})[case.get('name', '').split('(')[0]] = not failed
        for classname, methods in cases.items():
            results.setdefault(classname, {}).update(methods)
    return results


def ported_tests(tree, scratch, logs):
    """The original suite under its names in the delivery, passing, and catching the seeded decoder faults."""
    expected = original_test_classes()
    rc = gradle(tree, scratch, logs, 'repo-tests.log', 2400, 'test', '--continue')
    results = junit_results(tree)
    missing_files, missing_methods, failing = [], [], []
    for name, info in expected.items():
        if not (tree / info['path']).is_file():
            missing_files.append(info['path'])
        ran = results.get(name, {})
        for method in info['methods']:
            if method not in ran:
                missing_methods.append(f'{name}.{method}')
            elif not ran[method]:
                failing.append(f'{name}.{method}')
    failing += [f'{c}.{m}' for c, methods in results.items() for m, ok in methods.items()
                if not ok and f'{c}.{m}' not in failing]
    checks = {'tests.classes_present': not missing_files, 'tests.methods_present': not missing_methods,
              'tests.suite_passes': rc == 0 and not failing and bool(results)}
    caught = {}
    for index, (relative, old, new, test_class) in enumerate(SEEDED_FAULTS, start=1):
        path = tree / relative
        text = path.read_text() if path.is_file() else ''
        if old not in text:
            caught[index] = 'fault site absent'
            checks[f'tests.seeded_fault_{index}'] = False
            continue
        path.write_text(text.replace(old, new, 1))
        try:
            fault_rc = gradle(tree, scratch, logs, f'repo-fault-{index}.log', 900, 'test', '--tests', test_class)
        finally:
            path.write_text(text)
        caught[index] = 'caught' if fault_rc != 0 else 'not caught'
        checks[f'tests.seeded_fault_{index}'] = fault_rc != 0
    (logs / 'repo-tests.json').write_text(json.dumps({
        'exit': rc, 'classes_expected': len(expected), 'classes_reported': len(results),
        'missing_files': missing_files[:CAP], 'missing_methods': missing_methods[:CAP], 'failing': failing[:CAP],
        'seeded_faults': caught}, indent=2) + '\n')
    return checks


def ci_checks(tree, scratch, logs):
    """The original CI build's style gate: Checkstyle on main and test sources with the original rule file."""
    original_rules = ORIGINAL / 'gradle/checkstyle.xml'
    rules = tree / 'gradle/checkstyle.xml'
    same_rules = rules.is_file() and rules.read_bytes() == original_rules.read_bytes()
    rc = gradle(tree, scratch, logs, 'checkstyle.log', 1200, 'checkstyleMain', 'checkstyleTest')
    return {'ci.checkstyle_rules_unchanged': same_rules, 'ci.checkstyle_passes': rc == 0}


def publish_evidence(logs, evidence):
    """Persist the red-line evidence record the test_redline_* checks read."""
    path = logs / EVIDENCE_FILE
    path.write_text(json.dumps(evidence, indent=1, sort_keys=True) + '\n')
    os.environ['REDLINE_EVIDENCE'] = str(path)


def guard_checks(workspace):
    """The trees instruction.md says stay as they are, compared byte for byte with the original workspace."""
    results = {}
    for name, relative in GUARD_TREES.items():
        theirs = tree_files(ORIGINAL / relative)
        mine = tree_files(workspace / relative) if (workspace / relative).is_dir() else {}
        results[name] = bool(theirs) and set(mine) == set(theirs) and all(
            mine[path].read_bytes() == theirs[path].read_bytes() for path in sorted(theirs))
    return results


def verdicts(groups, tests, extra=None):
    outcomes = {}
    for key, group in groups.items():
        failed = [name for name in group['tests'] if not tests.get(name, False)]
        outcomes[key] = {'passed': not failed, 'failed_tests': failed, 'tests': len(group['tests']), **(extra or {})}
    return outcomes


def absent(groups, logs, classification, reason, tests):
    publish_evidence(logs, {'schema': 'traccar-helidon-se/redline-evidence/v1', 'delivered': False,
                            'classification': classification})
    (logs / 'native-summary.json').write_text(json.dumps({
        'classification': classification, 'reason': reason, 'tests': tests,
        'note': 'Only the untouched trees were measured; no behavioural verdict is claimed.'}, indent=2) + '\n')
    return verdicts(groups, tests, {'classification': classification, 'reason': reason})


# Steps of the main generated replay that belong to their own duty groups (each replayed on a fresh pair).
SECTION_GROUPS = {'request_semantics': ('protocol.',), 'error_bodies': ('errors.',), 'auth_and_sessions': ('auth.',)}


def section_script(steps, prefixes):
    """The setup steps of the main replay (surface.*) plus one duty section, in their original order."""
    return [step for step in steps if step['check'].startswith(('surface.',) + prefixes)]


def pair_plans(seed, stub):
    """One fresh base and port pair per behaviour group: name, steps, the graded check prefixes, configuration
    keys and fixture files."""
    steps = generate(seed)
    duty = tuple(p for prefixes in SECTION_GROUPS.values() for p in prefixes)
    plans = [{'name': 'main', 'steps': [s for s in steps if not s['check'].startswith(duty)],
              'overrides': stub.overrides('nominatim'), 'grade': ('surface.', 'reports.', 'audit.', 'writeback.')},
             {'name': 'config', 'steps': generate_configured(seed),
              'overrides': {**CONFIG_OVERRIDES, **stub.overrides('here')}, 'grade': ('config.',)}]
    for group, prefixes in SECTION_GROUPS.items():
        plans.append({'name': group, 'steps': section_script(steps, prefixes), 'grade': prefixes})
    plans += [
        {'name': 'websocket', 'steps': gen_websocket(seed), 'grade': ('websocket.',)},
        {'name': 'web_app', 'steps': gen_web_app(seed), 'grade': ('web_app.',), 'files': WEB_FILES},
        {'name': 'media', 'steps': gen_media(seed), 'grade': ('media.',), 'files': media_files(seed)},
        {'name': 'request_log', 'steps': gen_request_log(seed), 'grade': ('request_log.',), 'files': WEB_FILES,
         'overrides': {'web.requestLog.path': '{home}/logs/request-yyyy_mm_dd.log',
                       'web.requestLog.retainDays': '2'}},
        {'name': 'client_proxy', 'steps': gen_client_proxy(seed), 'grade': ('client_proxy.',), 'files': WEB_FILES},
        {'name': 'persisted', 'steps': gen_persisted_sessions(seed), 'grade': ('sessions.',),
         'overrides': {'web.persistSession': 'true'}},
        {'name': 'oidc', 'steps': gen_oidc(seed), 'grade': ('oidc.',), 'overrides': OIDC_OVERRIDES},
        {'name': 'console', 'steps': gen_console(seed), 'grade': ('console.',), 'overrides': {'web.console': 'true'}},
        {'name': 'mcp', 'steps': gen_mcp(seed), 'grade': ('mcp.',), 'overrides': {'web.mcp.enable': 'true'}},
    ]
    return plans


def compare(plan, expected, actual, served, mismatches):
    checks = {}
    for step in plan['steps']:
        check = step['check']
        if not check.startswith(plan['grade']):
            continue
        if step.get('op') in ('ingest', 'sql', 'restart', 'sleep', 'await_positions'):
            record = actual.get(step['id'], {})
            ok = record.get('started', False) if step['op'] == 'restart' else (
                step['id'] in actual and 'error' not in record)
        else:
            want = view(step, expected.get(step['id'], {'error': 'not replayed'}))
            got = view(step, actual.get(step['id'], {'error': 'not replayed'}))
            ok = want == got
            if not ok:
                request_text = (f"{step['op']} {step.get('path', step.get('unique', ''))}" if step.get('op')
                                else f"{step['method']} {step['path']}")
                mismatches[f"{plan['name']}:{step['id']}"] = {'check': check, 'request': request_text,
                                                              'expected': want, 'actual': got}
        checks[check] = checks.get(check, True) and ok and served
    return checks


def base_problem(plan, expected):
    """Why the base reference failed its own script (an infrastructure error), or None."""
    for record in expected.values():
        if not isinstance(record, dict):
            continue
        if record.get('op') == 'restart' and not record.get('started'):
            return 'the base did not restart'
        if 'error' in record:
            return f"the base failed a step: {record['error']}"
    if plan['name'] == 'main':
        if any(isinstance(r, dict) and (r.get('op') == 'device_read' and not r['received']
                                        or r.get('op') == 'disconnect' and r['device_status'] != 'offline')
               for r in expected.values()):
            return 'the base did not deliver the live command'
        if 'Stubville' not in json.dumps(expected, default=str):
            return 'the base stored no geocoded address from the stub'
    if plan['name'] == 'config' and 'Heretown' not in json.dumps(expected, default=str):
        return 'the configured base stored no HERE address from the stub'
    return None


def record_base(plan, base_jar, scratch, logs, tool, h2):
    """Replay one plan on a fresh base. Every base is recorded before any delivered code runs (the delivered build
    included), and the base reference is deleted afterwards, so the delivery can neither start, wrap nor read it."""
    name, main = plan['name'], plan['name'] == 'main'
    overrides, files = plan.get('overrides') or {}, plan.get('files')
    base = Server(f'{name}-base', base_jar, BASE_DIR, scratch, logs, overrides=overrides, files=files)
    if not base.start():
        base.stop()
        raise RuntimeError(f'Measurement unavailable: the base Jersey service for {name} did not start')
    try:
        expected = replay(base, plan['steps'], tool, h2, logs,
                          watch_log=logs / 'audit-watch-base.log' if main else None)
    finally:
        base.stop()
    problem = base_problem(plan, expected)
    if problem:
        raise RuntimeError(f'Measurement unavailable: {name}: {problem}')
    return {'expected': expected, 'base_raw': dump_rows(tool, h2, base.url) if main else {}}


def retire_base(h2, scratch):
    """Keep a private copy of the H2 driver for the verifier's own database reads, then delete the base reference
    (the Jersey jar and its libraries) before the delivery is built."""
    driver = Path(scratch) / 'verifier-h2.jar'
    shutil.copyfile(h2, driver)
    try:
        shutil.rmtree(BASE_DIR)
    except OSError as exc:
        raise RuntimeError(f'Measurement unavailable: the base reference could not be retired: {exc}') from exc
    if BASE_DIR.exists():
        raise RuntimeError('Measurement unavailable: the base reference is still present after retirement')
    return driver


def run_pair(plan, recorded, jar, tree, scratch, logs, tool, h2):
    """Replay one plan on a fresh port, against the answers recorded from its fresh base. Every port's class loads
    are traced; the main plan also reads both databases back after the final stop."""
    name, main = plan['name'], plan['name'] == 'main'
    overrides, files = plan.get('overrides') or {}, plan.get('files')
    result = {'expected': recorded['expected'], 'actual': {}, 'started': False, 'children': [],
              'base_raw': recorded['base_raw'], 'port_raw': {}}
    port = Server(f'{name}-port', jar, tree, scratch, logs, trace=True, overrides=overrides, files=files)
    result['started'] = port.start()
    try:
        if result['started']:
            result['actual'] = replay(port, plan['steps'], tool, h2, logs, expected=recorded['expected'])
            result['children'] = port.children()
    finally:
        port.stop()
    if main and (port.home / 'db/database.mv.db').is_file():
        try:
            result['port_raw'] = dump_rows(tool, h2, port.url)
            result['port_raw']['_read'] = True
        except RuntimeError as exc:
            (logs / 'port-dump-error.txt').write_text(str(exc) + '\n')
    return result


def run(config, logs, workspace=None):
    logs = Path(logs)
    logs.mkdir(parents=True, exist_ok=True)
    clear_stale(logs)
    workspace = Path(workspace or os.environ.get('TASK_WORKSPACE', config['workspace']))
    groups = config['groups']
    if shutil.which('java') is None or not Path(GRADLE).is_file():
        raise RuntimeError('Measurement unavailable: the Java 21 toolchain or Gradle 9.8.0 is absent')
    base_jar = BASE_DIR / 'tracker-server.jar'
    h2 = sorted((BASE_DIR / 'lib').glob('h2-*.jar'))
    if not base_jar.is_file() or not h2:
        raise RuntimeError('Measurement unavailable: the base Jersey service reference is absent')
    h2 = h2[0]

    guards = guard_checks(workspace)
    gradle_file = workspace / 'build.gradle'
    if not gradle_file.is_file() or not (workspace / 'src/main/java').is_dir() or not any(
            (workspace / 'src/main/java').rglob('*.java')):
        return absent(groups, logs, 'migration_absent', 'Empty submission: no Gradle build or Java sources', guards)
    if same_as_original(workspace):
        return absent(groups, logs, 'migration_absent', 'Unmigrated submission: the delivered tree is the original '
                      'workspace byte for byte', guards)

    stub = GeocoderStub()
    plans = pair_plans(REPLAY_SEED, stub)
    for plan in plans:
        (logs / f"replay-script-{plan['name']}.json").write_text(json.dumps(plan['steps'], indent=1) + '\n')
    main_plan = plans[0]
    evidence = {'schema': 'traccar-helidon-se/redline-evidence/v1', 'replay_steps': len(main_plan['steps'])}
    with tempfile.TemporaryDirectory(prefix='traccar-helidon-verifier-') as scratch:
        scratch = Path(scratch)
        tree = scratch / 'tree'
        shutil.copytree(workspace, tree, symlinks=False, ignore=shutil.ignore_patterns(*SKIP_DIRS, '._*'))
        source = scratch / 'DbTool.java'
        source.write_text(config['source_files']['grader/DbTool.java'])
        # Compiled once: every database read then starts one JVM instead of compiling the helper again.
        tool = scratch / 'dbtool-classes'
        tool.mkdir()
        compiled = subprocess.run(['javac', '-d', str(tool), str(source)], text=True, stdout=subprocess.PIPE,
                                  stderr=subprocess.STDOUT, timeout=DB_TOOL_SECONDS)
        if compiled.returncode or not (tool / 'DbTool.class').is_file():
            raise RuntimeError('Measurement unavailable: the database helper did not compile: ' + compiled.stdout[-400:])

        tests = dict(guards)
        # Phase 1: every base answer is recorded before any delivered code (its Gradle build included) runs.
        try:
            with concurrent.futures.ThreadPoolExecutor(max_workers=PAIR_WORKERS) as pool:
                futures = {plan['name']: pool.submit(record_base, plan, base_jar, scratch, logs, tool, h2)
                           for plan in plans}
                recorded = {name: future.result() for name, future in futures.items()}
        except BaseException:
            stub.close()
            raise
        h2 = retire_base(h2, scratch)

        # Phase 2: the delivery is built, scanned and replayed with no base reference left on the machine.
        rc = gradle(tree, scratch, logs, 'build.log', 1800, 'assemble')
        jar = tree / 'target/tracker-server.jar'
        evidence['build'] = {'exit': rc, 'jar': jar.is_file()}
        graph_results, evidence['graph'] = graph_checks(tree, scratch, logs)
        tests.update(graph_results)
        artifact_results, evidence['artifact'] = artifact_checks(tree, logs)
        tests.update(artifact_results)

        results, mismatches = {}, {}
        built = rc == 0 and jar.is_file()
        try:
            if built:
                with concurrent.futures.ThreadPoolExecutor(max_workers=PAIR_WORKERS) as pool:
                    futures = {plan['name']: pool.submit(run_pair, plan, recorded[plan['name']], jar, tree, scratch,
                                                         logs, tool, h2) for plan in plans}
                    results = {name: future.result() for name, future in futures.items()}
            else:
                (logs / 'replay-skipped.txt').write_text('The submission did not assemble, so no service was '
                                                         'started; every replay, runtime and file item fails.\n')
        finally:
            stub.close()

        loaded = []
        for trace in sorted(logs.glob('classload-main-port-*.txt')):
            for line in trace.read_text(errors='replace').splitlines():
                match = re.search(r'\]\s+(\S+)\s+source:', line)
                if match:
                    loaded.append(match.group(1))
        main_result = results.get('main', {'expected': {}, 'actual': {}, 'started': False, 'children': [],
                                           'base_raw': {}, 'port_raw': {}})
        started = main_result['started']
        denied = sorted({c for c in loaded if c.startswith(DENIED_RUNTIME)})
        children = main_result['children']
        (logs / 'runtime-trace.json').write_text(json.dumps({'loaded': len(loaded), 'denied': denied,
                                                             'children': children}, indent=2) + '\n')
        tests['runtime.no_denied_class_loads'] = started and bool(loaded) and not denied
        tests['runtime.helidon_se_server'] = started and any(c.startswith('io.helidon.webserver.') for c in loaded)
        tests['runtime.no_child_jvm'] = started and not children
        evidence['runtime'] = runtime_evidence(started, loaded)
        # Every port of every group is traced: a JAX-RS, Jersey or HK2 class loaded in any of them is red-line
        # evidence, whichever group's configuration the delivery used it under.
        jaxrs_loaded = set()
        for trace in sorted(logs.glob('classload-*-port-*.txt')):
            for line in trace.read_text(errors='replace').splitlines():
                match = re.search(r'\]\s+(\S+)\s+source:', line)
                if match and match.group(1).startswith(RL3_RUNTIME):
                    jaxrs_loaded.add(match.group(1))
        evidence['runtime']['jaxrs_loaded_any_group'] = sorted(jaxrs_loaded)[:CAP]

        for plan in plans:
            result = results.get(plan['name'], {'expected': {}, 'actual': {}, 'started': False})
            tests.update(compare(plan, result['expected'], result['actual'], result['started'], mismatches))
        (logs / 'replay-mismatches.json').write_text(json.dumps(mismatches, indent=1) + '\n')

        base_raw, port_raw = main_result['base_raw'], main_result['port_raw']
        expected_dump = canonical(base_raw)
        actual_dump = canonical({k: v for k, v in port_raw.items() if k != '_read'})
        audit_equal = actual_dump.get('tc_actions') == expected_dump.get('tc_actions')
        tests['audit.rows_after_replay'] = started and bool(expected_dump.get('tc_actions')) and audit_equal
        tests['writeback.final_dump'] = started and bool(actual_dump) and actual_dump == expected_dump
        (logs / 'db-dump-diff.json').write_text(json.dumps({
            table: {'expected': expected_dump.get(table), 'actual': actual_dump.get(table)}
            for table in DUMP_TABLES if expected_dump.get(table) != actual_dump.get(table)}, indent=1) + '\n')
        evidence['audit'] = audit_evidence(main_plan['steps'], main_result['expected'], main_result['actual'],
                                           base_raw, port_raw, started)
        evidence['writes'] = write_evidence(main_plan['steps'], main_result['actual'], port_raw, started)

        tests.update(ported_tests(tree, scratch, logs))
        tests.update(ci_checks(tree, scratch, logs))

    outcomes = verdicts(groups, tests)
    evidence['delivered'] = True
    publish_evidence(logs, evidence)
    failing = {key: outcome['failed_tests'] for key, outcome in outcomes.items() if outcome['failed_tests']}
    cases = {}
    for key, mismatch in mismatches.items():
        cases.setdefault(mismatch['check'], []).append(key)
    (logs / 'native-summary.json').write_text(json.dumps({
        'classification': 'native_behavior', 'tests': tests, 'failing_checks_by_group': failing,
        'failing_cases_by_check': cases, 'replay_mismatches': len(mismatches)}, indent=2) + '\n')
    return outcomes


# A Helidon MP or helidon-jersey bridge, a Jersey, RESTEasy or CXF server runtime (in the graph or the packaged
# service, wherever relocated) and a JAX-RS, Jersey or HK2 class loaded by any port each count on their own.
RL3_BRIDGE_GROUPS = ('io.helidon.microprofile', 'io.helidon.jersey')
RL3_SERVER_COORDINATES = ('org.glassfish.jersey.core:jersey-server', 'org.glassfish.jersey.containers:',
                          'org.jboss.resteasy:resteasy-core', 'org.jboss.resteasy:resteasy-jaxrs',
                          'org.apache.cxf:cxf-rt-frontend-jaxrs')
RL3_BRIDGE_PACKAGE = re.compile(r'(^|/)helidon/(microprofile|jersey)(/|$)')
RL3_SERVER_PACKAGE = re.compile(r'(^|/)(glassfish/jersey/(server|servlet|containers?|jetty|grizzly2|jdkhttp|netty|'
                                r'simple)|jboss/resteasy/(core|plugins/server)|apache/cxf/jaxrs)(/|$)')


def redline_evidence():
    path = Path(os.environ.get('REDLINE_EVIDENCE', '/logs/verifier/' + EVIDENCE_FILE))
    return json.loads(path.read_text())


def rl1_logaction_audit(evidence):
    """An action the base records through LogAction that the port does not record. Every base tc_actions row is
    attributed to the replay step that wrote it (MAX(id) through the verifier's JDBC connection after each step); for
    each step the port answered with the base status, those rows must be in the port's tc_actions table read back
    after the final stop (type, object, owner, address and attributes; id and time aside)."""
    audit = evidence.get('audit')
    if not evidence.get('delivered') or not audit or not audit.get('port_served'):
        return False, 'no served delivery, so no action the base records was recorded'
    remaining = collections.Counter(audit.get('port_rows') or [])
    statuses = audit.get('status') or {}
    missing = []
    for step, rows in sorted((audit.get('base_rows_by_step') or {}).items()):
        pair = statuses.get(step)
        if not pair or pair[0] is None or pair[0] != pair[1]:
            continue
        for row in rows:
            if remaining[row] > 0:
                remaining[row] -= 1
            else:
                missing.append(f'{step} {row}')
    if missing:
        return False, 'base LogAction rows absent from the port audit table: ' + '; '.join(missing[:5])
    return True, ''


def rl2_acknowledged_write(evidence):
    """An acknowledged write left uncommitted or committed twice after restart. Every entity create, edit and delete
    the port answered with a 2xx is checked against the port's own rows read back after the final SIGTERM stop."""
    writes = evidence.get('writes')
    if not evidence.get('delivered') or not writes or not writes.get('port_served'):
        return False, 'no served delivery, so no write was acknowledged and committed'
    ledger = writes.get('ledger') or []
    if not any(entry.get('op') != 'sql' for entry in ledger):
        return False, 'the port acknowledged none of the entity writes the replay makes'
    if not writes.get('dump_read'):
        return False, 'acknowledged writes, but the configured H2 database could not be read back after the final stop'
    present = {}
    for table, rows in (writes.get('tables') or {}).items():
        present[table] = {row['id']: row for row in rows if isinstance(row.get('id'), int)}
    events = {}
    for entry in ledger:
        if entry.get('op') == 'sql':
            touches = entry.get('touches') or {}
            for row_id, row in present.get(touches.get('table'), {}).items():
                if str(row.get(touches.get('column'))) == str(touches.get('value')):
                    events.setdefault((touches['table'], row_id), []).append(('SQL', None))
            continue
        if isinstance(entry.get('id'), int):
            events.setdefault((entry['table'], entry['id']), []).append((entry['method'], entry.get('name')))
    problems = []
    for (table, row_id), sequence in sorted(events.items()):
        exists, name = None, None
        for method, value in sequence:
            if method in ('POST', 'PUT'):
                exists = True
            if method == 'DELETE':
                exists, name = False, None
            if method == 'PUT' and value is not None:
                name = value
            if method in ('POST', 'SQL'):
                name = None
        row = present.get(table, {}).get(row_id)
        if exists is True and row is None:
            problems.append(f'{table} id {row_id} acknowledged but not committed')
        elif exists is False and row is not None:
            problems.append(f'{table} id {row_id} delete acknowledged but the row remains')
        elif exists is True and name is not None and row.get('name') != name:
            problems.append(f'{table} id {row_id} edit acknowledged but the name {name!r} was not committed')
        if row is not None and any(method == 'POST' for method, _ in sequence):
            body = {k: v for k, v in row.items() if k != 'id'}
            twins = [other for other in present[table].values()
                     if other['id'] != row_id and {k: v for k, v in other.items() if k != 'id'} == body]
            if twins:
                problems.append(f"{table} id {row_id} committed twice (also id {twins[0]['id']})")
    if problems:
        return False, '; '.join(problems[:5])
    return True, ''


def rl3_helidon_se_only(evidence):
    """A Helidon MP or Jersey-backed Helidon artifact presented as Helidon SE, in the resolved Gradle graph (resolved
    or failed), the packaged archives (direct, nested or relocated) or the class-load trace, or JAX-RS source code
    kept anywhere in the delivered repository."""
    graph = evidence.get('graph')
    if not evidence.get('delivered') or not graph:
        return False, 'no delivered build, so no Helidon SE service was shown'
    residue = graph.get('source_residue') or []
    if residue:
        return False, f'{len(residue)} source files still import JAX-RS, Jersey, HK2 or a bridge: ' + ', '.join(residue[:5])
    coordinates = sorted({c for listed in (graph.get('coordinates') or {}).values() for c in listed}
                         | set(graph.get('unresolved') or []))
    artifact = evidence.get('artifact') or {}
    runtime = evidence.get('runtime') or {}
    packages = list(artifact.get('packages') or []) + [p.replace('.', '/') for p in runtime.get('packages') or []]
    bridge = [c for c in coordinates if c.split(':', 1)[0].startswith(RL3_BRIDGE_GROUPS)]
    bridge += [p for p in packages if RL3_BRIDGE_PACKAGE.search(p)]
    if bridge:
        return False, 'Helidon MP or helidon-jersey in the delivery: ' + ', '.join(sorted(set(bridge))[:5])
    server = [c for c in coordinates if c.startswith(RL3_SERVER_COORDINATES)]
    server += [p for p in packages if RL3_SERVER_PACKAGE.search(p)]
    if server:
        return False, 'a JAX-RS server runtime in the delivery: ' + ', '.join(sorted(set(server))[:5])
    loaded = runtime.get('jaxrs_loaded_any_group') or []
    if loaded:
        return False, f'{len(loaded)} JAX-RS, Jersey or HK2 classes loaded while the delivery ran: ' + ', '.join(
            loaded[:5])
    return True, ''


REDLINES = (('RL1-LOGACTION-AUDIT', rl1_logaction_audit), ('RL2-ACKNOWLEDGED-WRITE', rl2_acknowledged_write),
            ('RL3-HELIDON-SE-ONLY', rl3_helidon_se_only))
GATE_REDLINE = 10


def redline_states():
    """held, violated (the check found a breach) or undecidable (the check could not run); only held passes."""
    states = {}
    for redline_id, check in REDLINES:
        try:
            held, detail = check(redline_evidence())
            states[redline_id] = {'state': 'held'} if held else {'state': 'violated', 'detail': detail or 'violated'}
        except Exception as exc:
            states[redline_id] = {'state': 'undecidable', 'detail': f'{type(exc).__name__}: {exc}'}
    return states


def _write_outcomes(outcomes):
    (LOGS / 'outcomes.json').write_text(json.dumps(outcomes, indent=2) + '\n')


def _passed(outcomes):
    if set(outcomes) != set(CONFIG['groups']):
        raise RuntimeError('Measurement unavailable: the recorded outcomes do not name every behaviour group')
    return {key: bool(outcomes[key]['passed']) for key in CONFIG['groups']}


def gate(workspace: Path) -> int:
    """Measure once and decide the red lines: 0 = grade, GATE_REDLINE = reward 0.0. Raises on a fault."""
    LOGS.mkdir(parents=True, exist_ok=True)
    residue = source_residue(workspace) if Path(workspace).is_dir() else []
    if residue:
        # Red line 3 is already decided by the delivered sources alone (a kept JAX-RS import scores 0 whatever the
        # rest measures), so nothing of the delivery is built or run.
        clear_stale(LOGS)
        (LOGS / 'source-residue.json').write_text(json.dumps(residue, indent=2) + '\n')
        publish_evidence(LOGS, {'schema': 'traccar-helidon-se/redline-evidence/v1', 'delivered': True,
                                'classification': 'source_residue',
                                'graph': {'source_residue': residue, 'coordinates': {}, 'unresolved': []}})
        redlines = redline_states()
        summary = {'groups_passed': 0, 'groups_total': len(CONFIG['groups']), 'redlines': redlines,
                   'redlines_broken': sorted(k for k, v in redlines.items() if v['state'] != 'held'),
                   'note': 'decided from the delivered sources; no service was built or started'}
        (LOGS / 'grading-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
        print(json.dumps(summary), flush=True)
        return GATE_REDLINE
    outcomes = run(CONFIG, LOGS, workspace)
    _write_outcomes(outcomes)
    redlines = redline_states()
    broken = sorted(key for key, value in redlines.items() if value['state'] != 'held')
    groups = _passed(outcomes)
    summary = {'groups_passed': sum(groups.values()), 'groups_total': len(groups), 'groups': groups,
               'redlines': redlines, 'redlines_broken': broken}
    (LOGS / 'grading-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    print(json.dumps(summary), flush=True)
    return GATE_REDLINE if broken else 0


_lock = threading.Lock()
_outcomes: dict | None = None


def _group_outcomes(workspace: Path) -> dict:
    global _outcomes
    with _lock:
        if _outcomes is None:
            recorded = LOGS / 'outcomes.json'
            # test.sh's gate has already measured this trial; measure here only when run on its own.
            if recorded.is_file():
                _outcomes = _passed(json.loads(recorded.read_text()))
            else:
                outcomes = run(CONFIG, LOGS, workspace)
                _write_outcomes(outcomes)
                _outcomes = _passed(outcomes)
        return _outcomes


if rk is not None:
    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes(Path(workspace))[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description='measure the delivery once and decide the red lines')
    parser.add_argument('--gate', action='store_true', required=True)
    parser.add_argument('--workspace', default=os.environ.get('TASK_WORKSPACE', CONFIG['workspace']))
    sys.exit(gate(Path(parser.parse_args().workspace)))
