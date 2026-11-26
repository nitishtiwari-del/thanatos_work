"""Behaviour score for the Java to JavaScript migration of the JWT authentication service.

RewardKit imports this file and registers one equally weighted criterion per group in config.json.
All groups share a single offline install of the delivered repository. The migrated service is
started as a fresh process for each group (and for each configuration case, so each gets a clean
in-memory store); the HTTP cases are replayed against it and every response is normalised and
compared with the answer the upstream Java service gives the same request, recorded in config.json.
Volatile values (access-token text, refresh-token text, timestamps) are reduced to their stable
shape. The ported_tests group runs the delivered test suite; the repository group inspects the tree.

A missing or broken delivery fails every group. Only a broken verifier (no Node runtime, no offline
package cache) raises, so the trial is reported as a verifier error rather than as a score.
"""
import base64
import hashlib
import hmac
import http.client
import json
import os
from pathlib import Path
import re
import shutil
import signal
import socket
import subprocess
import tempfile
import threading
import time
import zlib

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
NPM_CACHE = os.environ.get('JWT_NPM_CACHE', '/opt/npm-cache')
TIMEOUT = float(CONFIG.get('request_timeout', 20))
TRANSPORT = {'date', 'content-length', 'transfer-encoding', 'connection', 'keep-alive'}

_lock = threading.Lock()
_outcomes = None


def _http(port, method, path, headers, body):
    conn = http.client.HTTPConnection('127.0.0.1', port, timeout=TIMEOUT)
    try:
        conn.putrequest(method, path, skip_host=True, skip_accept_encoding=True)
        conn.putheader('Host', f'localhost:{port}')
        for name, value in headers.items():
            conn.putheader(name, value.encode('utf-8'))
        data = body.encode('utf-8') if body is not None else None
        if data is not None:
            conn.putheader('Content-Length', str(len(data)))
        conn.endheaders(data)
        resp = conn.getresponse()
        return {'status': resp.status, 'headers': resp.getheaders(), 'body': resp.read()}
    except (OSError, http.client.HTTPException, ValueError) as exc:
        return {'error': type(exc).__name__}
    finally:
        conn.close()


def _b64(data):
    return base64.urlsafe_b64encode(data).rstrip(b'=').decode()


def _b64d(text):
    return base64.urlsafe_b64decode(text + '=' * (-len(text) % 4))


def _time_value(value, now):
    if not isinstance(value, str):
        return value
    if value.startswith(':'):
        return json.loads(value[1:])
    m = re.fullmatch(r'\$now(s|f|ms)?([+-][0-9.]+)', value)
    if not m:
        return value
    kind, delta = m.group(1), m.group(2)
    if kind == 'f':
        return int(now) + float(delta)
    if kind == 'ms':
        return int(now * 1000) + int(delta)
    number = int(now) + int(delta)
    return str(number) if kind == 's' else number


def _mint(spec, now):
    header = spec.get('header_raw') or json.dumps(spec['header'], separators=(',', ':'))
    if 'payload_raw' in spec:
        payload = spec['payload_raw'].encode()
    else:
        claims = {k: _time_value(v, now) for k, v in spec['payload'].items()}
        payload = json.dumps(claims, separators=(',', ':')).encode()
    if spec.get('zip'):
        payload = zlib.compress(payload)[2:-4]
    enc = _b64
    if spec.get('std_b64'):
        enc = lambda d: base64.b64encode(d).rstrip(b'=').decode()
    h, p = enc(header.encode()), enc(payload)
    if spec.get('pad_header'):
        h += '=' * (-len(h) % 4) or '=='
    if spec.get('pad'):
        p += '=' * (-len(p) % 4) or '=='
    secret = spec.get('secret', 'secret-key').encode()
    key = secret if spec.get('raw_key') else hashlib.sha256(secret).digest()
    digest = {'HS256': hashlib.sha256, 'HS384': hashlib.sha384, 'HS512': hashlib.sha512}[spec.get('alg', 'HS256')]
    signature = hmac.new(key, f'{h}.{p}'.encode(), digest).digest()
    sig = spec.get('sig', 'ok')
    s = '' if sig == 'none' else enc(signature if sig == 'ok' else bytes(b ^ 1 for b in signature))
    if spec.get('pad_sig'):
        s += '=' * (-len(s) % 4) or '=='
    form = spec.get('form')
    token = f'{h}.{p}' if form == 'nosig' else f'{h}.{p}.{s}'
    if form == 'jwe':
        token = f'{h}.{p}.{s}.{s}.{s}'
    return spec.get('prefix', '') + token + spec.get('suffix', '')


def _jwt_summary(token, ctx):
    try:
        parts = token.split('.')
        header = json.loads(_b64d(parts[0]))
        claims = json.loads(_b64d(parts[1]))
        key = hashlib.sha256(ctx['secret'].encode()).digest()
        signed = hmac.compare_digest(hmac.new(key, f'{parts[0]}.{parts[1]}'.encode(), hashlib.sha256).digest(),
                                     _b64d(parts[2]))
        ttl = claims.get('exp', 0) - claims.get('iat', 0)
        if ctx.get('ttl_ok') and ttl in ctx['ttl_ok']:
            ttl = 'in-range'
        return {'header': header, 'claims': sorted(claims), 'sub': claims.get('sub'), 'auth': claims.get('auth'),
                'ttl': ttl, 'fresh': abs(claims.get('iat', 0) - time.time()) <= 15, 'signed': signed,
                'segments': len(parts)}
    except (ValueError, IndexError, TypeError, AttributeError):
        return {'unreadable_token': True}


def _norm_json(value, ctx):
    if isinstance(value, dict):
        out = {}
        for k, v in value.items():
            if k == 'accessToken' and isinstance(v, str):
                out[k] = _jwt_summary(v, ctx)
            elif k == 'refreshToken' and isinstance(v, str):
                out[k] = '<refresh>' if re.fullmatch(r'[A-Za-z0-9_-]{43}', v) else v
            else:
                out[k] = _norm_json(v, ctx)
        return out
    if isinstance(value, list):
        return [_norm_json(v, ctx) for v in value]
    return value


def _media(headers):
    for name, value in headers:
        if name.lower() == 'content-type':
            return value.split(';')[0].strip().lower()
    return None


def _norm_ctype(value):
    parts = [p.strip() for p in value.split(';')]
    media = parts[0].lower()
    charset = None
    for p in parts[1:]:
        if p.lower().startswith('charset='):
            charset = p.split('=', 1)[1].strip().strip('"').lower()
    if media == 'application/json' or media.endswith('+json'):
        charset = None
    return media + (f'; charset={charset}' if charset else '')


def _norm_body(resp, step, ctx, port):
    media = _media(resp['headers'])
    text = resp['body'].decode('utf-8', errors='replace')
    if step.get('body') == 'ignore':
        return None
    if step.get('host_norm'):
        text = text.replace(f'http://localhost:{port}', 'http://HOST')
    if media == 'text/html':
        return {'html_mentions_swagger_ui': 'swagger-ui' in text}
    if media and (media == 'application/json' or media.endswith('+json')):
        try:
            return _norm_json(json.loads(text), ctx)
        except ValueError:
            return {'unparsable_json': text[:200]}
    return text


def _normalise(resp, step, mode, ctx, port):
    if 'error' in resp:
        return {'transport_error': True}
    status = resp['status']
    if mode == 'headers':
        merged = {}
        for name, value in resp['headers']:
            lname = name.lower()
            if lname in TRANSPORT:
                continue
            value = value.strip()
            if lname == 'content-type':
                value = _norm_ctype(value)
            merged.setdefault(lname, []).append(value)
        out = {}
        for lname, values in merged.items():
            if lname == 'allow':
                out[lname] = sorted({v.strip().upper() for x in values for v in x.split(',') if v.strip()})
            else:
                out[lname] = ', '.join(values)
        return {'status': status, 'headers': out}
    if mode == 'outcome' and status >= 400:
        return 'FAILED'
    result = {'status': status, 'type': _media(resp['headers']), 'body': _norm_body(resp, step, ctx, port)}
    for name, value in resp['headers']:
        if name.lower() == 'location':
            result['location'] = value
        if name.lower() == 'allow':
            result['allow'] = sorted({v.strip().upper() for v in value.split(',') if v.strip()})
    return result


class Service:
    def __init__(self, argv, cwd, env, log_name):
        self.log = open(LOGS / log_name, 'ab')
        self.proc = subprocess.Popen(argv, cwd=cwd, env=env, stdout=self.log, stderr=subprocess.STDOUT,
                                     stdin=subprocess.DEVNULL, start_new_session=True)

    def wait_ready(self, port, budget):
        deadline = time.monotonic() + budget
        while time.monotonic() < deadline:
            if self.proc.poll() is not None:
                return False
            if _http(port, 'POST', '/users/signin?username=client&password=client123456', {}, None).get('status') == 200:
                return True
            time.sleep(0.3)
        return False

    def wait_exit(self, port, budget):
        deadline = time.monotonic() + budget
        while time.monotonic() < deadline:
            code = self.proc.poll()
            if code is not None:
                return {'startup': 'refused' if code != 0 else 'exited'}
            if _http(port, 'POST', '/users/signin?username=client&password=client123456', {}, None).get('status') == 200:
                return {'startup': 'served'}
            time.sleep(0.3)
        return {'startup': 'hung'}

    def stop(self, port):
        if self.proc.poll() is None:
            for sig in (signal.SIGTERM, signal.SIGKILL):
                try:
                    os.killpg(self.proc.pid, sig)
                    self.proc.wait(timeout=5)
                    break
                except (ProcessLookupError, subprocess.TimeoutExpired):
                    continue
        self.log.close()
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            with socket.socket() as s:
                if s.connect_ex(('127.0.0.1', port)) != 0:
                    return
            time.sleep(0.2)


def _substitute(text, vars_, svc_tokens, now):
    def repl(m):
        key = m.group(1)
        if key.startswith('mint:'):
            return _mint(CONFIG['tokens'][key[5:]], now)
        if key in ('admin', 'client'):
            return svc_tokens(key)
        return vars_.get(key, 'missing-' + key)
    return re.sub(r'\{\{([^}]+)\}\}', repl, text)


def _run_case(case, port, svc_tokens):
    vars_ = {}
    ctx = {'secret': case.get('secret', 'secret-key'), 'ttl_ok': case.get('ttl_ok')}
    mode = case.get('mode', 'outcome')
    out = []
    for step in case['steps']:
        if step.get('sleep'):
            time.sleep(step['sleep'])
        now = time.time()
        path = _substitute(step['p'], vars_, svc_tokens, now)
        headers = {k: _substitute(v, vars_, svc_tokens, now) for k, v in step.get('h', {}).items()}
        body = _substitute(step['b'], vars_, svc_tokens, now) if 'b' in step else None
        resp = _http(port, step['m'], path, headers, body)
        if step.get('save') and resp.get('status') == 200:
            try:
                data = json.loads(resp['body'])
                for var, field in step['save'].items():
                    vars_[var] = data[field]
            except (ValueError, KeyError, TypeError):
                pass
        if step.get('rec', True):
            out.append(_normalise(resp, step, mode, ctx, port))
    return out


def _require(condition, message):
    if not condition:
        raise RuntimeError(f'Measurement unavailable: {message}')


def _install(workspace):
    if shutil.which('node') is None or shutil.which('npm') is None:
        raise RuntimeError('Measurement unavailable: the Node.js toolchain is absent')
    tree = Path(tempfile.mkdtemp(prefix='jwt-verifier-')) / 'app'
    shutil.copytree(workspace, tree, ignore=shutil.ignore_patterns('.git', 'node_modules', '._*'))
    env = dict(os.environ, npm_config_cache=NPM_CACHE, npm_config_offline='true', npm_config_audit='false',
               npm_config_fund='false', CI='1')
    lock = tree / 'package-lock.json'
    argv = ['npm', 'ci'] if lock.is_file() else ['npm', 'install']
    result = subprocess.run(argv + ['--offline', '--no-audit', '--no-fund'], cwd=tree, env=env,
                            text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=600)
    (LOGS / 'npm-install.log').write_text(result.stdout)
    if result.returncode != 0:
        raise RuntimeError('Measurement unavailable: offline dependency install failed; see npm-install.log')
    return tree


def _start(tree, env_overrides, log_name):
    env = dict(os.environ, npm_config_cache=NPM_CACHE, NODE_ENV='production')
    env.update(env_overrides)
    return Service(CONFIG['service_command'], str(tree), env, log_name)


def _run_http_groups(tree, groups, results, failed):
    cases = CONFIG['cases']
    for group in groups:
        ids = [c for c in CONFIG['groups'][group]['tests'] if c in cases]
        shared = {}
        for c in ids:
            if 'env' not in cases[c]:
                shared.setdefault(cases[c].get('batch', group), []).append(c)
        own = [c for c in ids if 'env' in cases[c]]
        batches = [(None if label == group else label, batch) for label, batch in shared.items()] + [(c, [c]) for c in own]
        answers = {}
        for label, batch in batches:
            first = cases[batch[0]]
            port = first.get('port', 8080)
            svc = _start(tree, first.get('env', {}), f'service-{group}{"-" + label if label else ""}.log')
            try:
                if first.get('startup'):
                    answers[batch[0]] = [svc.wait_exit(port, 45)]
                    continue
                if not svc.wait_ready(port, CONFIG.get('startup_seconds', 150)):
                    for c in batch:
                        answers[c] = 'service did not start'
                    continue
                cache = {}

                def svc_tokens(who, port=port, cache=cache):
                    pw = 'admin123456' if who == 'admin' else 'client123456'
                    for _ in range(3):
                        if who in cache:
                            break
                        resp = _http(port, 'POST', f'/users/signin?username={who}&password={pw}', {}, None)
                        try:
                            cache[who] = json.loads(resp['body'])['accessToken']
                        except (KeyError, ValueError, TypeError):
                            time.sleep(1)
                    return cache.get(who, 'unavailable')
                for c in batch:
                    answers[c] = _run_case(cases[c], port, svc_tokens)
            finally:
                svc.stop(port)
        mismatches = [c for c in ids
                      if json.dumps(answers.get(c), sort_keys=True) != json.dumps(CONFIG['reference'][c], sort_keys=True)]
        results[group] = not mismatches
        failed[group] = mismatches


def _run_ported(tree, results, failed):
    env = dict(os.environ, npm_config_cache=NPM_CACHE, CI='1', NODE_OPTIONS='--test-reporter=tap')
    try:
        proc = subprocess.run(CONFIG['test_command'], cwd=tree, env=env, text=True,
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=600)
    except subprocess.TimeoutExpired as exc:
        (LOGS / 'ported.log').write_text(exc.stdout or '')
        results['ported_tests'] = False
        failed['ported_tests'] = ['timeout']
        return
    output = proc.stdout
    (LOGS / 'ported.log').write_text(output)
    # Subtests of a describe() block are indented in TAP; a SKIP or TODO directive is not a pass.
    passed = set(re.findall(r'^\s*ok \d+ - (\S+)[ \t]*$', output, re.M))
    not_ok = set(re.findall(r'^\s*not ok \d+ - (\S+)', output, re.M))
    missing = [m for m in CONFIG['ported_methods'] if m not in passed or m in not_ok]
    results['ported_tests'] = not missing and proc.returncode == 0
    failed['ported_tests'] = missing or ([] if proc.returncode == 0 else ['suite-nonzero-exit'])


def _run_repository(workspace, results, failed):
    files = [p for p in workspace.rglob('*') if p.is_file() and '.git/' not in str(p) and 'node_modules/' not in str(p)]
    rel = [str(p.relative_to(workspace)) for p in files]
    text = {}
    for p, r in zip(files, rel):
        if p.stat().st_size < 400_000 and p.suffix in {'.js', '.json', '.yml', '.yaml', '.md', '', '.ts'} or p.name in {'Dockerfile', 'LICENSE'}:
            try:
                text[r] = p.read_text(errors='replace')
            except OSError:
                text[r] = ''
    joined_names = '\n'.join(rel)
    dockerfile = next((text[r] for r in rel if r == 'Dockerfile'), '')
    ci = '\n'.join(text[r] for r in rel if r.startswith('.github/workflows/'))
    dependabot = next((text[r] for r in rel if r.endswith('dependabot.yml')), '')
    readme = next((text[r] for r in rel if r.lower() == 'readme.md'), '')
    pkg = text.get('package.json', '')
    checks = {
        'no_java_sources': not any(r.endswith('.java') for r in rel),
        'no_maven_build': not any(r.endswith('pom.xml') or r.endswith('mvnw') or r.endswith('mvnw.cmd') or '/.mvn/' in ('/' + r) or r.startswith('.mvn/') for r in rel),
        'no_jvm_tooling': not any(r.endswith('.gradle') or r.endswith('.kts') or r.endswith('.jar') for r in rel),
        'node_package': bool(pkg) and '"dependencies"' in pkg,
        'node_dockerfile': ('node' in dockerfile.lower()) and ('maven' not in dockerfile.lower()) and ('temurin' not in dockerfile.lower()),
        'node_ci': bool(ci) and ('node' in ci.lower()) and ('mvnw' not in ci) and ('setup-java' not in ci),
        'node_dependabot': ('npm' in dependabot) and ('maven' not in dependabot),
        'readme_describes_node': bool(readme) and ('npm' in readme.lower() or 'node' in readme.lower()) and not re.search(r'\bmvnw?\b|spring-boot:run|java -jar', readme.lower()),
        'license_kept': 'LICENSE' in rel and 'MIT' in text.get('LICENSE', ''),
        'package_lock_present': any(r in ('package-lock.json', 'npm-shrinkwrap.json') for r in rel),
        'no_task_artifacts': not any(r in ('fix.patch', 'golden.patch', 'test.patch', 'truth.md', 'TRUTH.md', 'instruction.md') for r in rel),
    }
    results['repository'] = all(checks.values())
    failed['repository'] = [k for k, v in checks.items() if not v]


def _measure(workspace):
    LOGS.mkdir(parents=True, exist_ok=True)
    workspace = Path(workspace)
    sources = (p for p in workspace.rglob('*.js') if 'node_modules' not in p.parts
               and 'src' in p.relative_to(workspace).parts[:-1])
    if not (workspace / 'package.json').is_file() or not any(sources):
        _write_summary({'classification': 'migration_absent'}, {g: False for g in CONFIG['groups']}, {})
        return {g: False for g in CONFIG['groups']}
    tree = _install(workspace)
    results, failed = {}, {}
    http = [g for g, spec in CONFIG['groups'].items() if spec['kind'] == 'http']
    _run_http_groups(tree, http, results, failed)
    _run_ported(tree, results, failed)
    _run_repository(workspace, results, failed)
    for group, spec in CONFIG['groups'].items():
        for part in spec.get('includes', []):
            results[group] = results[group] and results.pop(part)
            failed[group] = failed.get(group, []) + [f'{part}:{case}' for case in failed.pop(part)]
    _write_summary({'classification': 'native_behavior'}, results, failed)
    return results


def _write_summary(meta, results, failed):
    meta.update({'groups_passed': sum(1 for v in results.values() if v), 'groups_total': len(CONFIG['groups']),
                 'passed': {g: bool(v) for g, v in results.items()}, 'failed_cases': failed})
    (LOGS / 'native-summary.json').write_text(json.dumps(meta, indent=2) + '\n')
    for group, cases in failed.items():
        if cases:
            (LOGS / f'{group}.failures.txt').write_text('\n'.join(map(str, cases)) + '\n')


def _group_outcomes(workspace):
    global _outcomes
    with _lock:
        if _outcomes is None:
            _outcomes = _measure(workspace)
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace, group, summary) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
