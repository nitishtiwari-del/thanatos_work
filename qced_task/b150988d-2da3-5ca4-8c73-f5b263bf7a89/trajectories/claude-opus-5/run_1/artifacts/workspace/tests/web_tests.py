"""Deterministic web-layer tests against the FastAPI app.

Runs the real ASGI application under Uvicorn on localhost and drives it with
requests, so the whole stack is exercised: session middleware, the login
dependency, gzip compression and the streaming exports. No test framework and
no network access required:

    python tests/web_tests.py

Each test pins down a contract the browser and the bundled JavaScript rely on:

  1. the login gate answers 401 JSON for /api/... and a 302 to /login for
     pages, and runs before a body or a path parameter is parsed
  2. sessions are signed cookies scoped to the whole site, and every session
     gets its own crawler and settings instance
  3. JSON bodies stay compact and large responses are still gzipped
  4. unknown paths and wrong methods answer with the framework's JSON errors,
     while integer query parameters stay lenient
  5. the status endpoint keeps both shapes (full snapshot and event feed) and
     the streaming exports keep one row per item
"""
import base64
import csv
import io
import json
import os
import socket
import sys
import threading
import time

import requests

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

# main parses the command line at import time; the test runner's argv is not
# meant for it.
sys.argv = sys.argv[:1]

import uvicorn  # noqa: E402

import main  # noqa: E402

# The app binds here. Override if this clashes locally.
PORT = int(os.environ.get('WEB_TEST_PORT', '8921'))
BASE = f'http://127.0.0.1:{PORT}'

PASSED, FAILED = [], []


def result(name, ok, detail=''):
    (PASSED if ok else FAILED).append(name)
    print(f"  {'PASS' if ok else 'FAIL'}  {name}{(' - ' + detail) if detail else ''}")


def check(name, condition, detail=''):
    result(name, bool(condition), '' if condition else detail)


def wait_for_port(timeout=15):
    deadline = time.time() + timeout
    while time.time() < deadline:
        with socket.socket() as probe:
            if probe.connect_ex(('127.0.0.1', PORT)) == 0:
                return True
        time.sleep(0.1)
    return False


def session_payload(http):
    """Decode the signed session cookie the middleware set."""
    data = http.cookies['session'].split('.')[0]
    return json.loads(base64.urlsafe_b64decode(data + '=' * (-len(data) % 4)))


def guest_session():
    """A requests session logged in as a guest."""
    http = requests.Session()
    reply = http.post(f'{BASE}/api/guest-login', timeout=10).json()
    if not reply.get('success'):
        raise RuntimeError(f'guest login failed: {reply}')
    return http


def admin_session(username='webtests'):
    """A requests session logged in with admin tier, through skip-auth."""
    http = requests.Session()
    main.SKIP_AUTH = True
    try:
        reply = http.post(f'{BASE}/api/login', json={'username': username}, timeout=10).json()
    finally:
        main.SKIP_AUTH = False
    if not reply.get('success'):
        raise RuntimeError(f'skip-auth login failed: {reply}')
    return http


def session_crawler(http):
    """The crawler instance belonging to this HTTP session, created on demand."""
    http.get(f'{BASE}/api/crawl_status?stats_only=1', timeout=10)
    return main.crawler_instances[session_payload(http)['session_id']]['crawler']


# A finished crawl, small enough to assert on row by row
FIXTURE_CRAWL = {'base_url': 'http://example.com/', 'base_domain': 'example.com'}
FIXTURE_URLS = [
    {'url': 'http://example.com/', 'status_code': 200, 'title': 'Home',
     'h2': ['a', 'b', 'c', 'd'], 'images': [1, 2], 'internal_links': 3},
    {'url': 'http://example.com/x', 'status_code': 404, 'title': 'Gone',
     'h2': [], 'images': [], 'internal_links': 0},
]
FIXTURE_LINKS = [
    {'source_url': 'http://example.com/', 'target_url': 'http://example.com/x',
     'anchor_text': 'x', 'is_internal': True, 'target_domain': 'example.com',
     'target_status': None, 'placement': 'body'},
    {'source_url': 'http://example.com/', 'target_url': 'http://elsewhere.test/',
     'anchor_text': 'out', 'is_internal': False, 'target_domain': 'elsewhere.test',
     'target_status': None, 'placement': 'footer'},
]
FIXTURE_ISSUES = [
    {'url': 'http://example.com/x', 'type': 'error', 'category': 'response',
     'issue': 'Broken internal link', 'details': 'returns 404'},
]


def load_fixture_crawl(http):
    """Inject the fixture crawl into this session's crawler, as a load would."""
    crawler = session_crawler(http)
    crawler.load_data(dict(FIXTURE_CRAWL), [dict(u) for u in FIXTURE_URLS],
                      [dict(l) for l in FIXTURE_LINKS], [dict(i) for i in FIXTURE_ISSUES])
    return crawler


def test_login_gate():
    """API calls answer 401 JSON, pages redirect to the login page."""
    http = requests.Session()
    api = http.get(f'{BASE}/api/get_settings', timeout=10)
    check('login gate: api status', api.status_code == 401, str(api.status_code))
    check('login gate: api body',
          api.json() == {'success': False, 'error': 'Authentication required'}, api.text)

    page = http.get(f'{BASE}/dashboard', timeout=10, allow_redirects=False)
    check('login gate: page redirect', page.status_code == 302, str(page.status_code))
    check('login gate: redirect target',
          page.headers.get('location', '').endswith('/login'),
          page.headers.get('location', ''))

    # the gate has to win over body parsing and path parsing
    body = http.post(f'{BASE}/api/save_settings', data='not json', timeout=10,
                     headers={'Content-Type': 'application/json'})
    check('login gate: runs before the body is read', body.status_code == 401,
          str(body.status_code))
    path = http.get(f'{BASE}/api/crawls/not-an-int', timeout=10)
    check('login gate: runs before the path is parsed', path.status_code == 401,
          str(path.status_code))


def test_login_pages_render():
    """The three unauthenticated pages render their templates."""
    for path, marker in (('/login', 'id="loginBtn"'),
                         ('/register', 'registrationDisabled'),
                         ('/verify', 'Invalid verification link')):
        page = requests.get(f'{BASE}{path}', timeout=10)
        check(f'renders {path}',
              page.status_code == 200 and marker in page.text,
              f'{page.status_code}, marker missing' if page.status_code == 200 else str(page.status_code))


def test_static_files_and_logged_in_redirects():
    """The static mount serves assets and a session skips the login page."""
    asset = requests.get(f'{BASE}/static/js/app.js', timeout=10)
    check('static assets are served',
          asset.status_code == 200 and asset.content, str(asset.status_code))
    check('static mount is named',
          main.app.url_path_for('static', path='js/app.js') == '/static/js/app.js',
          main.app.url_path_for('static', path='js/app.js'))

    anonymous = requests.get(f'{BASE}/', timeout=10, allow_redirects=False)
    check('/ redirects an anonymous visitor to the login page',
          anonymous.status_code == 302
          and anonymous.headers.get('location', '').endswith('/login'),
          f"{anonymous.status_code} {anonymous.headers.get('location')}")

    http = guest_session()
    for path in ('/login', '/register'):
        signed_in = http.get(f'{BASE}{path}', timeout=10, allow_redirects=False)
        check(f'{path} redirects a signed-in visitor to the app',
              signed_in.status_code == 302 and signed_in.headers.get('location') == '/',
              f"{signed_in.status_code} {signed_in.headers.get('location')}")

    app_page = http.get(f'{BASE}/', timeout=10)
    check('the app page renders for a session',
          app_page.status_code == 200 and '/static/js/app.js' in app_page.text,
          str(app_page.status_code))


def test_session_cookie_and_isolation():
    """Sessions are signed site-wide cookies, one crawler instance each."""
    first = guest_session()
    cookie = next(c for c in first.cookies if c.name == 'session')
    check('session cookie: path', cookie.path == '/', str(cookie.path))
    check('session cookie: httponly',
          'httponly' in {key.lower() for key in cookie._rest}, str(cookie._rest))
    check('session cookie: 31 day lifetime',
          abs((cookie.expires or 0) - (time.time() + 31 * 24 * 3600)) < 120,
          str(cookie.expires))

    payload = session_payload(first)
    check('guest session contents',
          payload.get('username') == 'Guest' and payload.get('tier') == 'guest'
          and payload.get('user_id') is None, str(payload))

    info = first.get(f'{BASE}/api/user/info', timeout=10).json()['user']
    check('guest crawl budget',
          info['tier'] == 'guest'
          and info['crawls_remaining'] == max(0, 3 - info['crawls_today']), str(info))

    second = guest_session()
    first.get(f'{BASE}/api/get_settings', timeout=10)
    second.get(f'{BASE}/api/get_settings', timeout=10)
    ids = {session_payload(first)['session_id'], session_payload(second)['session_id']}
    check('two sessions, two session ids', len(ids) == 2, str(ids))
    check('two sessions, two crawler instances',
          ids <= set(main.crawler_instances)
          and session_crawler(first) is not session_crawler(second),
          str(list(main.crawler_instances)))

    logged_out = first.post(f'{BASE}/api/logout', timeout=10)
    check('logout clears the session',
          logged_out.json().get('success')
          and first.get(f'{BASE}/api/get_settings', timeout=10).status_code == 401,
          logged_out.text)


def test_feature_flags_are_read_per_request():
    """Flipping a flag changes behaviour without re-importing the module."""
    main.DISABLE_GUEST = True
    try:
        refused = requests.post(f'{BASE}/api/guest-login', timeout=10).json()
        check('guest login refused while disabled',
              refused == {'success': False, 'message': 'Guest login is disabled'}, str(refused))
    finally:
        main.DISABLE_GUEST = False

    main.DISABLE_REGISTER = True
    try:
        refused = requests.post(f'{BASE}/api/register', timeout=10,
                                json={'username': 'x', 'email': 'x@y.z', 'password': 'abcd1234'})
        check('registration refused while disabled',
              refused.status_code == 200
              and refused.json() == {'success': False,
                                     'message': 'Registration is currently disabled'},
              refused.text)
    finally:
        main.DISABLE_REGISTER = False

    invalid = requests.post(f'{BASE}/api/register', timeout=10, json={})
    body = invalid.json()
    check('registration validation answers 200',
          invalid.status_code == 200 and body.get('success') is False and body.get('message'),
          invalid.text)


def test_framework_errors():
    """Unknown paths, wrong methods and unparsable ids keep their own bodies."""
    missing = requests.get(f'{BASE}/api/no-such-endpoint', timeout=10)
    check('unknown path',
          missing.status_code == 404 and missing.json() == {'detail': 'Not Found'}, missing.text)

    wrong_method = requests.get(f'{BASE}/api/logout', timeout=10)
    check('wrong method',
          wrong_method.status_code == 405
          and wrong_method.json() == {'detail': 'Method Not Allowed'}, wrong_method.text)

    http = guest_session()
    unparsable = http.get(f'{BASE}/api/crawls/not-an-int', timeout=10)
    detail = unparsable.json().get('detail', [{}])[0]
    check('unparsable crawl id',
          unparsable.status_code == 422 and detail.get('type') == 'int_parsing'
          and detail.get('loc') == ['path', 'crawl_id'], unparsable.text)

    absent = http.get(f'{BASE}/api/crawls/987654321', timeout=10)
    check('missing crawl',
          absent.status_code == 404
          and absent.json() == {'success': False, 'error': 'Crawl not found'}, absent.text)


def test_lenient_int_parameters():
    """Empty or unparsable integer parameters fall back to their default."""
    http = guest_session()
    for query in ('', '?limit=&offset=', '?limit=nope&offset=nope', '?limit=1&offset=0'):
        listing = http.get(f'{BASE}/api/crawls/list{query}', timeout=10)
        body = listing.json()
        ok = (listing.status_code == 200 and body.get('success') is True
              and isinstance(body.get('crawls'), list) and 'total' in body)
        check(f'crawls/list accepts "{query}"', ok, listing.text)

    stats = http.get(f'{BASE}/api/crawls/stats', timeout=10).json()
    check('crawls/stats envelope',
          stats.get('success') is True and 'total_crawls' in stats
          and 'by_status' in stats and 'database_size_mb' in stats, str(stats))


def test_json_is_compact_and_gzipped():
    """Bodies stay compact, and anything over 500 bytes compresses."""
    http = guest_session()
    plain = http.get(f'{BASE}/api/get_settings', timeout=10,
                     headers={'Accept-Encoding': 'identity'})
    raw = plain.content
    check('settings body is compact',
          b', "' not in raw and b'": ' not in raw and not raw.endswith(b'\n'), raw[:120].decode())
    check('settings body is large enough to compress', len(raw) > 500, str(len(raw)))

    zipped = http.get(f'{BASE}/api/get_settings', timeout=10,
                      headers={'Accept-Encoding': 'gzip'})
    check('large responses are gzipped',
          zipped.headers.get('content-encoding') == 'gzip'
          and zipped.json() == plain.json(), str(zipped.headers))


def test_skip_auth_login():
    """Skip-auth accepts any username of 1 to 50 characters, with no password."""
    main.SKIP_AUTH = True
    try:
        empty = requests.post(f'{BASE}/api/login', json={'username': '  '}, timeout=10).json()
        check('skip-auth rejects an empty username',
              empty == {'success': False, 'message': 'Username required'}, str(empty))
        long_name = requests.post(f'{BASE}/api/login', json={'username': 'n' * 51},
                                  timeout=10).json()
        check('skip-auth rejects an overlong username',
              long_name == {'success': False,
                            'message': 'Username must be 50 characters or less'}, str(long_name))
    finally:
        main.SKIP_AUTH = False

    http = admin_session()
    payload = session_payload(http)
    check('skip-auth session contents',
          payload.get('username') == 'webtests' and payload.get('tier') == 'admin'
          and isinstance(payload.get('user_id'), int), str(payload))


def test_settings_round_trip():
    """Settings survive a save, come back on reset, and respect the tier."""
    http = admin_session()
    settings = http.get(f'{BASE}/api/get_settings', timeout=10).json()['settings']
    default_patterns = settings['issueExclusionPatterns']
    saved = http.post(f'{BASE}/api/save_settings', timeout=10,
                      json={**settings, 'issueExclusionPatterns': '/private/*\n# comment\n'}).json()
    check('save_settings envelope', saved.get('success') and 'message' in saved, str(saved))

    stored = http.get(f'{BASE}/api/get_settings', timeout=10).json()['settings']
    check('saved settings are returned',
          stored.get('issueExclusionPatterns') == '/private/*\n# comment\n',
          str(stored.get('issueExclusionPatterns')))

    issues = [{'url': 'http://example.com/private/a', 'issue': 'excluded'},
              {'url': 'http://example.com/public/b', 'issue': 'kept'}]
    filtered = http.post(f'{BASE}/api/filter_issues', json={'issues': issues}, timeout=10).json()
    check('stored exclusion patterns are applied',
          filtered.get('success') and [i['issue'] for i in filtered['issues']] == ['kept'],
          str(filtered))

    reset = http.post(f'{BASE}/api/reset_settings', timeout=10).json()
    check('reset_settings envelope', reset.get('success') and 'message' in reset, str(reset))
    after = http.get(f'{BASE}/api/get_settings', timeout=10).json()['settings']
    check('reset restores the defaults',
          after.get('issueExclusionPatterns') == default_patterns,
          str(after.get('issueExclusionPatterns'))[:80])

    # a guest may crawl but owns no settings, so the write is filtered away
    guest = guest_session()
    guest_settings = guest.get(f'{BASE}/api/get_settings', timeout=10).json()['settings']
    guest.post(f'{BASE}/api/save_settings', timeout=10,
               json={**guest_settings, 'maxUrls': 12345})
    kept = guest.get(f'{BASE}/api/get_settings', timeout=10).json()['settings']
    check('a guest write is filtered by tier',
          kept['maxUrls'] == guest_settings['maxUrls'] != 12345, str(kept['maxUrls']))


def test_crawl_status_shapes():
    """The snapshot, the light probe and the event feed keep their shapes."""
    http = guest_session()
    snapshot = http.get(f'{BASE}/api/crawl_status', timeout=10).json()
    check('snapshot carries data arrays',
          all(key in snapshot for key in ('status', 'stats', 'urls', 'links', 'issues')),
          str(sorted(snapshot)))

    light = http.get(f'{BASE}/api/crawl_status?stats_only=1', timeout=10).json()
    check('stats_only drops the data arrays',
          'stats' in light and not any(key in light for key in ('urls', 'links', 'issues')),
          str(sorted(light)))

    events = http.get(f'{BASE}/api/crawl_status?since_seq=0&epoch=stale', timeout=10).json()
    check('since_seq switches to the event feed',
          all(key in events for key in ('reset', 'epoch', 'latest_seq', 'events'))
          and events['reset'] is True, str(sorted(events)))

    unparsable = http.get(f'{BASE}/api/crawl_status?since_seq=abc', timeout=10).json()
    check('an unparsable since_seq falls back to the snapshot',
          'urls' in unparsable and 'events' not in unparsable, str(sorted(unparsable)))


def test_event_feed_replays_a_loaded_crawl():
    """A stale epoch replays every row, an up-to-date client gets nothing."""
    http = guest_session()
    load_fixture_crawl(http)

    feed = http.get(f'{BASE}/api/crawl_status?since_seq=0&epoch=stale', timeout=10).json()
    kinds = [event['kind'] for event in feed['events']]
    check('a stale epoch replays from zero',
          feed['reset'] is True and feed['epoch']
          and feed['latest_seq'] == len(feed['events'])
          and kinds == ['url', 'url', 'link', 'link', 'issue'], str(kinds))
    check('replayed rows carry their data',
          [e['data']['url'] for e in feed['events'] if e['kind'] == 'url']
          == [u['url'] for u in FIXTURE_URLS], str(feed['events'])[:200])

    # Polling backfills link statuses from the crawled rows, so the next poll
    # may only carry updates to rows the client already holds
    tail = http.get(f'{BASE}/api/crawl_status'
                    f'?since_seq={feed["latest_seq"]}&epoch={feed["epoch"]}', timeout=10).json()
    check('updates never precede the row they refer to',
          tail['reset'] is False
          and all(event['kind'].endswith('_update') for event in tail['events']),
          str(tail['events'])[:200])
    check('the link status backfill reaches the client',
          [event['data']['target_status'] for event in tail['events']
           if event['kind'] == 'link_update'] == [404], str(tail['events'])[:200])

    drained = http.get(f'{BASE}/api/crawl_status'
                       f'?since_seq={tail["latest_seq"]}&epoch={tail["epoch"]}',
                       timeout=10).json()
    check('an up-to-date client is handed nothing',
          drained['reset'] is False and drained['events'] == [], str(drained['events'])[:200])

    snapshot = http.get(f'{BASE}/api/crawl_status', timeout=10).json()
    check('the snapshot agrees with the replay',
          len(snapshot['urls']) == len(FIXTURE_URLS)
          and len(snapshot['links']) == len(FIXTURE_LINKS)
          and len(snapshot['issues']) == len(FIXTURE_ISSUES)
          and snapshot['stats']['baseUrl'] == FIXTURE_CRAWL['base_url'],
          str(snapshot['stats'])[:200])


def test_crawler_actions_report_their_own_result():
    """Stop, pause and resume pass the crawler's own flag and message through."""
    http = guest_session()
    for path in ('/api/stop_crawl', '/api/pause_crawl', '/api/resume_crawl',
                 '/api/update_crawler_settings'):
        reply = http.post(f'{BASE}{path}', timeout=10)
        body = reply.json()
        check(f'{path} answers success and message',
              reply.status_code == 200 and isinstance(body.get('success'), bool)
              and isinstance(body.get('message'), str), reply.text)

    missing_url = http.post(f'{BASE}/api/start_crawl', json={}, timeout=10).json()
    check('start_crawl requires a url',
          missing_url == {'success': False, 'error': 'URL is required'}, str(missing_url))


def test_exports():
    """Exports keep their rows, their filenames and their refusals."""
    http = guest_session()
    empty = http.get(f'{BASE}/api/export_stream?type=urls', timeout=30)
    check('empty url export',
          empty.status_code == 404
          and empty.json() == {'success': False, 'error': 'No data to export'}, empty.text)

    nothing = http.post(f'{BASE}/api/export_data', json={'format': 'csv'}, timeout=30)
    check('export_data with nothing to export',
          nothing.status_code == 200
          and nothing.json() == {'success': False, 'error': 'No data to export'}, nothing.text)

    load_fixture_crawl(http)

    no_fields = http.get(f'{BASE}/api/export_stream?type=urls&fields=1bad,!worse', timeout=30)
    check('export with no usable fields',
          no_fields.status_code == 400
          and no_fields.json() == {'success': False, 'error': 'No fields selected'},
          no_fields.text)

    stream = http.get(f'{BASE}/api/export_stream?type=urls&fields=url,status_code,h2',
                      timeout=30)
    rows = list(csv.reader(io.StringIO(stream.text)))
    check('streamed csv download headers',
          'attachment; filename=librecrawl_export_'
          in stream.headers.get('content-disposition', ''),
          str(stream.headers.get('content-disposition')))
    check('streamed csv rows',
          stream.text.count('\r\n') == 3 and len(rows) == 3
          and rows[0] == ['url', 'status_code', 'h2'] and rows[1][2] == 'a, b, c...',
          str(rows))

    xml = http.get(f'{BASE}/api/export_stream?type=urls&format=xml&fields=status_code',
                   timeout=30).text
    check('streamed xml document',
          xml.startswith('<?xml version="1.0" encoding="UTF-8"?>')
          and xml.count('<url>') == 2 and xml.count('<status_code>404</status_code>') == 1
          and xml.rstrip().endswith('</librecrawl_export>'),
          xml.replace('\n', ' ')[:200])

    links = list(csv.reader(io.StringIO(
        http.get(f'{BASE}/api/export_stream?type=links', timeout=30).text)))
    check('streamed link export rows',
          links[0] == ['source_url', 'target_url', 'anchor_text', 'is_internal',
                       'target_domain', 'target_status', 'placement']
          and [row[3] for row in links[1:]] == ['Yes', 'No']
          and [row[5] for row in links[1:]] == ['404', 'Not crawled'], str(links))

    issues = json.loads(
        http.get(f'{BASE}/api/export_stream?type=issues&format=json', timeout=30).text)
    check('streamed issue export document',
          issues['total_issues'] == 1
          and issues['data'][0]['issue'] == 'Broken internal link', str(issues)[:200])

    body = http.post(f'{BASE}/api/export_data', timeout=30, json={
        'format': 'csv',
        'fields': ['url', 'status_code', 'issues_detected', 'links_detailed'],
    }).json()
    check('export_data returns a file per selection',
          body.get('success') and body.get('multiple_files')
          and [f['filename'].split('_')[1] for f in body['files']]
          == ['issues', 'links', 'export'], str(body)[:200])
    check('export_data csv rows end with CRLF',
          all(f['content'].endswith('\r\n') for f in body['files']), str(body)[:200])


def test_visualization_and_memory():
    """The graph and memory endpoints keep the shapes the UI reads."""
    http = guest_session()
    load_fixture_crawl(http)

    graph = http.get(f'{BASE}/api/visualization_data', timeout=30).json()
    check('graph nodes and edges',
          graph.get('success')
          and [n['data']['id'] for n in graph['nodes']] == ['node-0', 'node-1']
          and [e['data']['id'] for e in graph['edges']] == ['edge-node-0-node-1']
          and graph['total_pages'] == 2 and graph['truncated'] is False, str(graph)[:300])

    memory = http.get(f'{BASE}/api/debug/memory', timeout=30).json()
    check('memory stats truncate session ids',
          memory['total_instances'] == len(memory['instances'])
          and all(len(i['session_id']) == 11 and i['session_id'].endswith('...')
                  for i in memory['instances']), str(memory)[:200])

    profile = http.get(f'{BASE}/api/debug/memory/profile', timeout=30).json()
    check('memory profile truncates session ids',
          profile['total_instances'] == len(profile['profiles'])
          and all(p['session_id'].endswith('...') for p in profile['profiles']),
          str(profile)[:200])


TESTS = [
    test_login_gate,
    test_login_pages_render,
    test_static_files_and_logged_in_redirects,
    test_session_cookie_and_isolation,
    test_feature_flags_are_read_per_request,
    test_framework_errors,
    test_lenient_int_parameters,
    test_json_is_compact_and_gzipped,
    test_skip_auth_login,
    test_settings_round_trip,
    test_crawl_status_shapes,
    test_event_feed_replays_a_loaded_crawl,
    test_crawler_actions_report_their_own_result,
    test_exports,
    test_visualization_and_memory,
]


def run():
    # Authentication has to be on for the login gate to mean anything
    main.LOCAL_MODE = False
    main.SKIP_AUTH = False
    main.DISABLE_GUEST = False
    main.DISABLE_REGISTER = False

    server = uvicorn.Server(uvicorn.Config(main.app, host='127.0.0.1', port=PORT,
                                           log_level='warning'))
    thread = threading.Thread(target=server.run, daemon=True)
    thread.start()
    try:
        if not wait_for_port():
            print(f'  FAIL  server did not start on port {PORT}')
            return 2
        for test in TESTS:
            print(f'\n{test.__name__}: {test.__doc__.splitlines()[0]}')
            test()
    finally:
        server.should_exit = True
        thread.join(timeout=10)

    print(f'\n{len(PASSED)} passed, {len(FAILED)} failed')
    for name in FAILED:
        print(f'  failed: {name}')
    return 1 if FAILED else 0


if __name__ == '__main__':
    sys.exit(run())
