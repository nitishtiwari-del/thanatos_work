"""Behaviour score: the delivered Go server answers HTTP exactly like the original Rust server.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one measurement:

1. The cases section below generated the seeded cases and tests/Dockerfile recorded the original's
   replies to them twice, as an unprivileged user, while building this image; replies that differed
   between the two recordings were dropped. The recording is readable by root only, and the original
   program is not in this image.
2. The delivery, built by test.sh as uid 1000, answers the same cases through this file's drive command as
   uid 1000: every session starts a fresh server, with its own copy of the fixtures, database and
   environment, so no group can inherit another group's state.
3. The compare section compares the replies after removing what differs between two runs of the
   same server. A group passes only when every one of its graded cases matches.

A delivery that is absent or does not build is scored 0 by test.sh before this file runs. Verifier
problems (recording missing, replay timeout) raise, so the trial is reported as a verifier error
rather than as a score.

The same file builds the recording while tests/Dockerfile builds this image (the recording stage runs it
without rewardkit, as a script):

    python3 test_outputs.py fixtures <frontend-dir> <out-dir>
    python3 test_outputs.py cases <out.json>
    python3 test_outputs.py drive <server-binary> <cases.json> <observed.json> --root <fixtures> [--logs DIR]
    python3 test_outputs.py stable <cases.json> <rec1.json> <rec2.json> <expected.json>
    python3 test_outputs.py compare <cases.json> <expected.json> <observed.json> [--show N]
"""
import base64
import collections
import gzip
import json
import os
import random
import re
import shutil
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import zlib
from pathlib import Path

# ==================================================================================================
# Fixtures: the site directory and the older-release databases every server runs against.
# Every file gets a fixed modification time, so Last-Modified and ETag values do not depend on when
# the fixtures were built.
# ==================================================================================================

MTIME_NS = 1_700_000_000_123_456_789
APPLICATION_ID = int.from_bytes(b'chht', 'big', signed=True)

LANDING_FILES = {
    'index.html': b'<!doctype html><title>Landing</title><h1>Welcome</h1>\n' * 20,
    'about.htm': b'<p>About us</p>\n' * 40,
    'style.css': b'body { color: #123; }\n' * 60,
    'app.js': b'console.log("landing");\n' * 50,
    'module.mjs': b'export const x = 1;\n' * 30,
    'data.json': b'{"items": [1, 2, 3], "name": "fixture"}\n' * 25,
    'feed.xml': b'<?xml version="1.0"?><feed></feed>\n' * 20,
    'notes.txt': b'plain text line\n' * 80,
    'table.csv': b'a,b,c\n1,2,3\n' * 40,
    'table.tsv': b'a\tb\tc\n1\t2\t3\n' * 40,
    'readme.md': b'# Title\n\nSome *markdown*.\n' * 30,
    'module.wasm': bytes(range(256)) * 4,
    'page.xhtml': b'<html xmlns="http://www.w3.org/1999/xhtml"><body/></html>\n' * 10,
    'doc.pdf': b'%PDF-1.4\n' + b'0' * 3000,
    'archive.zip': b'PK\x03\x04' + bytes(range(200)) * 5,
    'archive.tar': b'\x00' * 2048,
    'blob.gz': b'\x1f\x8b\x08\x00' + b'\x00' * 500,
    'image.png': b'\x89PNG\r\n\x1a\n' + bytes(range(256)) * 6,
    'photo.jpg': b'\xff\xd8\xff\xe0' + bytes(range(256)) * 6,
    'photo.JPEG': b'\xff\xd8\xff\xe0' + bytes(range(255, -1, -1)) * 6,
    'anim.gif': b'GIF89a' + bytes(range(256)) * 3,
    'pic.webp': b'RIFF\x00\x00\x00\x00WEBP' + bytes(256) * 3,
    'pic.avif': b'\x00\x00\x00\x20ftypavif' + bytes(500),
    'icon.ico': b'\x00\x00\x01\x00' + bytes(range(256)) * 2,
    'logo.svg': b'<svg xmlns="http://www.w3.org/2000/svg"><circle r="4"/></svg>\n' * 30,
    'font.woff': b'wOFF' + bytes(800),
    'font.woff2': b'wOF2' + bytes(800),
    'font.ttf': b'\x00\x01\x00\x00' + bytes(800),
    'song.mp3': b'ID3' + bytes(range(256)) * 4,
    'clip.mp4': b'\x00\x00\x00\x18ftypmp42' + bytes(range(256)) * 4,
    'clip.webm': b'\x1aE\xdf\xa3' + bytes(range(256)) * 4,
    'config.yaml': b'key: value\nlist: [1, 2]\n' * 30,
    'config.toml': b'[section]\nkey = "value"\n' * 30,
    'calendar.ics': b'BEGIN:VCALENDAR\nEND:VCALENDAR\n' * 20,
    'subs.vtt': b'WEBVTT\n\n00:00.000 --> 00:01.000\nHi\n' * 20,
    'manifest.webmanifest': b'{"name": "x"}\n' * 20,
    'noextension': b'no extension here\n' * 30,
    'unknown.qqq': b'unknown type\n' * 30,
    'UPPER.HTML': b'<p>upper</p>\n' * 30,
    'with space.txt': b'space in name\n' * 20,
    'empty.txt': b'',
    'tiny.txt': b'x',
    'dotted.name.json': b'{"dotted": true}\n' * 10,
    'sub/index.html': b'<p>sub index</p>\n' * 30,
    'sub/page.html': b'<p>sub page</p>\n' * 30,
    'sub/deeper/file.txt': b'deeper\n' * 30,
    'noindex/file.txt': b'directory without index\n' * 10,
    '.hidden': b'hidden file\n',
    'sub/.secret': b'secret\n',
}


def write_tree(root, files):
    for name, data in files.items():
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)


def fix_times(root):
    for dirpath, dirnames, filenames in os.walk(root):
        for name in filenames + dirnames:
            os.utime(Path(dirpath) / name, ns=(MTIME_NS, MTIME_NS))
    os.utime(root, ns=(MTIME_NS, MTIME_NS))


def legacy_rows(seed, count, with_expiry, with_notes):
    rng = random.Random(seed)
    rows = []
    for i in range(count):
        short = f'legacy{seed}-{i}'
        long = f'https://example.{rng.choice(["com", "org", "net"])}/{rng.randrange(10**6)}?q={i}'
        hits = rng.randrange(0, 5000)
        expiry = rng.choice([0, 0, 0, 4102444800, 4102444800 + i, 1000]) if with_expiry else None
        notes = rng.choice(['', '', 'a note', 'Note #' + str(i), 'x' * (i % 7)]) if with_notes else None
        rows.append((short, long, hits, expiry, notes))
    return rows


def make_db(path, version, seed, count=40, app_id=None, fts=False, extra=None):
    if path.exists():
        path.unlink()
    db = sqlite3.connect(path)
    cols = 'id INTEGER PRIMARY KEY AUTOINCREMENT, long_url TEXT NOT NULL, short_url TEXT NOT NULL, hits INTEGER NOT NULL'
    if version >= 1:
        cols += ', expiry_time INTEGER NOT NULL DEFAULT 0'
    if version >= 2:
        cols += ', notes TEXT'
    db.execute(f'CREATE TABLE urls ({cols})')
    rows = legacy_rows(seed, count, version >= 1, version >= 2)
    for short, long, hits, expiry, notes in rows:
        names, values = ['long_url', 'short_url', 'hits'], [long, short, hits]
        if version >= 1:
            names.append('expiry_time')
            values.append(expiry)
        if version >= 2:
            names.append('notes')
            values.append(notes)
        db.execute(f'INSERT INTO urls ({", ".join(names)}) VALUES ({", ".join("?" * len(values))})', values)
    if fts:
        db.execute("CREATE TABLE urls_fts (long_url, short_url, notes)")
    if version:
        db.execute(f'PRAGMA user_version = {version}')
    if app_id is not None:
        db.execute(f'PRAGMA application_id = {app_id}')
    if extra:
        db.executescript(extra)
    db.commit()
    db.close()


def fixtures_main():
    frontend, out = Path(sys.argv[1]), Path(sys.argv[2])
    if out.exists():
        shutil.rmtree(out)
    site = out / 'site'
    shutil.copytree(frontend, site / 'frontend')
    write_tree(site / 'landing', LANDING_FILES)
    write_tree(site / 'landing2', {'index.html': b'<p>second landing</p>\n' * 10, 'only.txt': b'only\n' * 5})
    fix_times(site)

    dbs = out / 'databases'
    dbs.mkdir(parents=True)
    make_db(dbs / 'v0.sqlite', 0, 1)
    make_db(dbs / 'v0-empty.sqlite', 0, 2, count=0)
    make_db(dbs / 'v1.sqlite', 1, 3)
    make_db(dbs / 'v1-big.sqlite', 1, 4, count=120)
    make_db(dbs / 'v2.sqlite', 2, 5)
    make_db(dbs / 'v3.sqlite', 3, 6)
    make_db(dbs / 'v3-appid.sqlite', 3, 7, app_id=APPLICATION_ID)
    make_db(dbs / 'v3-fts.sqlite', 3, 8, fts=True)
    make_db(dbs / 'v3-fts-appid.sqlite', 3, 9, fts=True, app_id=APPLICATION_ID)
    make_db(dbs / 'foreign-appid.sqlite', 3, 10, app_id=12345)
    make_db(dbs / 'foreign-appid-v0.sqlite', 0, 11, app_id=-7)
    make_db(dbs / 'v1-dupes.sqlite', 1, 12, extra="INSERT INTO urls (long_url, short_url, hits, expiry_time) "
            "VALUES ('https://dup.example/1', 'legacy12-0', 5, 0)")
    make_db(dbs / 'v3-weird.sqlite', 3, 13, extra="INSERT INTO urls (long_url, short_url, hits, expiry_time, notes) "
            "VALUES ('https://example.com/<tag>&\"q\"', 'weird-1', 1, 0, ''), "
            "('magnet:?xt=urn:btih:abc', 'weird-2', 2, 4102444800, 'n'), "
            "('https://example.com/été', 'weird-3', 3, 0, NULL)")
    make_db(dbs / 'other-tables.sqlite', 0, 14, count=0, extra='DROP TABLE urls; CREATE TABLE something (x);')
    fix_times(dbs)


# ==================================================================================================
# Cases: the seeded HTTP conformance cases, grouped into sessions; generation is deterministic.
# Every session belongs to one group, so a failure never leaks into another group.
# ==================================================================================================

API_KEY = 'Zq8LmN4vR2tY7wXc9bJ3kH6sD1fG5aP0eU8iO2qW4rT6yU1iO3pA5sD7fG9hJ2kL'
PASSWORD = 'correct horse battery staple'
WEAK_KEY = 'abc'

sessions = {}
cases = []


def b64(data):
    if isinstance(data, str):
        data = data.encode('utf-8', 'surrogatepass')
    return base64.b64encode(data).decode()


def step(method, target, headers=None, body=None, cookies=True):
    s = {'method': method, 'target': target, 'headers': [list(h) for h in (headers or [])]}
    if body is not None:
        s['body'] = b64(body)
    if not cookies:
        s['cookies'] = False
    return s


def sleep(seconds):
    return {'sleep': seconds}


def session(name, env=None, db=None):
    sessions[name] = {'env': env or {}}
    if db:
        sessions[name]['db'] = db
    return name


def case(group, sess, steps, masks=None):
    c = {'id': f'{group}-{sum(1 for x in cases if x["group"] == group):04d}', 'group': group,
         'session': sess, 'steps': steps}
    if masks:
        c['masks'] = masks
    cases.append(c)


KEY = [('X-API-Key', API_KEY)]
JSON = [('Content-Type', 'application/json')]
EXPIRY_MASK = r'"expiry_time":[1-9][0-9]{8,}'
# A generated adjective-name short link, in a short URL or as a whole plain-text body.
PAIR_MASKS = [r'(?<=sho\.rt/)[a-z]+-[a-z]+(?:-[0-9]{4})?(?=")', r'^[a-z]+-[a-z]+(?:-[0-9]{4})?$']


def api_env(**extra):
    env = {'CHHOTO_API_KEY': API_KEY, 'CHHOTO_PASSWORD': PASSWORD, 'CHHOTO_SITE_URL': 'https://sho.rt'}
    env.update(extra)
    return env


def login_step():
    return step('POST', '/api/login', body=PASSWORD)


# ---------------------------------------------------------------------------------------------- config
def gen_config():
    g = 'config_environment'
    variants = [
        {},
        {'CHHOTO_SITE_URL': 'https://example.com'},
        {'CHHOTO_SITE_URL': '"https://quoted.example"'},
        {'CHHOTO_SITE_URL': "'https://single.example'"},
        {'CHHOTO_SITE_URL': "'https://half.example"},
        {'CHHOTO_SITE_URL': '"'},
        {'CHHOTO_SITE_URL': "'"},
        {'CHHOTO_SITE_URL': '   https://spaces.example   '},
        {'CHHOTO_SITE_URL': '\u00a0https://nbsp.example\u3000'},
        {'CHHOTO_SITE_URL': ''},
        {'CHHOTO_SITE_URL': '   '},
        {'site_url': 'https://legacy.example'},
        {'CHHOTO_SITE_URL': '', 'site_url': 'https://legacy-ignored.example'},
        {'CHHOTO_SITE_URL': '"ab"'},
        {'CHHOTO_SITE_URL': "'ab\""},
        {'CHHOTO_SITE_URL': '"\u00e9x\u00e9"'},
        {'CHHOTO_EXTRA_PROTOCOLS': 'mailto,tel'},
        {'CHHOTO_EXTRA_PROTOCOLS': 'mailto tel  ssh,,git'},
        {'CHHOTO_EXTRA_PROTOCOLS': 'git+ssh,svn,web-cal,x.y'},
        {'CHHOTO_EXTRA_PROTOCOLS': '\u00fcber,\u0661\u0662,\u2167,\u0345x'},
        {'CHHOTO_EXTRA_PROTOCOLS': 'HTTP,Ftp, magnet'},
        {'CHHOTO_EXTRA_PROTOCOLS': ''},
        {'CHHOTO_EXTRA_PROTOCOLS': ' , '},
        {'CHHOTO_EXTRA_PROTOCOLS': 'a\tb'},
        {'CHHOTO_SLUG_LENGTH': '4'},
        {'CHHOTO_SLUG_LENGTH': '3'},
        {'CHHOTO_SLUG_LENGTH': '+12'},
        {'CHHOTO_SLUG_LENGTH': ' 12'},
        {'CHHOTO_SLUG_LENGTH': '0x10'},
        {'CHHOTO_SLUG_LENGTH': '18446744073709551615'},
        {'CHHOTO_SLUG_LENGTH': '18446744073709551616'},
        {'CHHOTO_SLUG_LENGTH': '-5'},
        {'slug_length': '20'},
        {'CHHOTO_SLUG_STYLE': 'UID'},
        {'CHHOTO_SLUG_STYLE': ' UID\t'},
        {'CHHOTO_SLUG_STYLE': 'uid'},
        {'CHHOTO_SLUG_STYLE': 'UID', 'CHHOTO_TRY_LONGER_SLUG': 'True'},
        {'CHHOTO_TRY_LONGER_SLUG': ' True '},
        {'CHHOTO_TRY_LONGER_SLUG': 'true'},
        {'CHHOTO_ALLOW_CAPITAL_LETTERS': 'True'},
        {'CHHOTO_ALLOW_CAPITAL_LETTERS': 'TRUE'},
        {'allow_capital_letters': 'True'},
        {'CHHOTO_PUBLIC_MODE': 'Enable'},
        {'CHHOTO_PUBLIC_MODE': 'enable'},
        {'CHHOTO_PUBLIC_MODE': ' Enable'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '3600'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '+60'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '-60'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '0'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '9223372036854775807'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '9223372036854775808'},
        {'CHHOTO_PUBLIC_MODE': 'Enable', 'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': ' 60'},
        {'CHHOTO_PUBLIC_MODE_EXPIRY_DELAY': '600'},
        {'public_mode': 'Enable', 'public_mode_expiry_delay': '120'},
        {'CHHOTO_FRONTEND_PAGE_SIZE': '25'},
        {'CHHOTO_FRONTEND_PAGE_SIZE': '0'},
        {'CHHOTO_FRONTEND_PAGE_SIZE': '65535'},
        {'CHHOTO_FRONTEND_PAGE_SIZE': '65536'},
        {'CHHOTO_FRONTEND_PAGE_SIZE': '+7'},
        {'frontend_page_size': '30'},
        {'CHHOTO_REDIRECT_METHOD': 'TEMPORARY'},
        {'CHHOTO_REDIRECT_METHOD': 'temporary'},
        {'CHHOTO_HASH_ALGORITHM': 'Argon2', 'CHHOTO_PASSWORD': None},
        {'CHHOTO_PASSWORD': '   '},
        {'CHHOTO_PASSWORD': None},
        {'CHHOTO_API_KEY': None},
        {'CHHOTO_API_KEY': None, 'CHHOTO_PASSWORD': None},
        {'CHHOTO_API_KEY': WEAK_KEY},
        {'CHHOTO_DISABLE_FRONTEND': 'True'},
        {'CHHOTO_CACHE_CONTROL_HEADER': 'no-cache'},
        {'CHHOTO_CACHE_CONTROL_HEADER': '  max-age=60  '},
        {'CHHOTO_CACHE_CONTROL_HEADER': '   '},
        {'cache_control_header': 'private'},
        {'CHHOTO_SQLITE_USE_WAL_MODE': 'True'},
        {'CHHOTO_SQLITE_ENSURE_ACID': 'False'},
        {'CHHOTO_SQLITE_USE_WAL_MODE': 'True', 'CHHOTO_SQLITE_ENSURE_ACID': ' False '},
    ]
    for i, extra in enumerate(variants):
        env = api_env()
        env.pop('CHHOTO_SITE_URL')
        env.update(extra)
        s = session(f'config-{i:03d}', env)
        case(g, s, [step('GET', '/api/getconfig', KEY), step('GET', '/api/siteurl'), step('GET', '/api/version'),
                    step('GET', '/api/whoami'), step('GET', '/api/getconfig')])
        case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': f'cfg{i}', 'longlink': 'https://a.example/x'})),
                    step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': f'CfG{i}', 'longlink': 'mailto:a@b.c'})),
                    step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': f'tel{i}', 'longlink': 'tel:+123'}))])


# ------------------------------------------------------------------------------------ long link URLs
URL_SCHEMES = ['http', 'https', 'HTTP', 'HtTpS', 'ftp', 'magnet', 'ws', 'wss', 'file', 'mailto', 'tel', 'javascript',
               'data', 'h', 'h2', 'git+ssh', 'web-cal', 'x.y', '1http', '-ab', 'ht tp', 'htt\u00fc', '']
URL_HOSTS = ['example.com', 'EXAMPLE.com', 'ex-ample.com', 'a.b.c.d.e', 'localhost', '127.0.0.1', '0x7f.1', '0177.0.0.1',
             '127.1', '4294967295', '4294967296', '256.0.0.1', '1.2.3.4.5', '1.2.3.', '1.2.3..', '09.1.1.1', '0x', '0xg.1',
             '[::1]', '[::]', '[1:2:3:4:5:6:7:8]', '[1:2:3:4:5:6:7:8:9]', '[::ffff:1.2.3.4]', '[::1.2.3]', '[1::2::3]',
             '[::1', '::1]', '[fe80::1%25eth0]', '[0:0:0:0:0:0:0:0]', '[::1.2.3.4]', '[1:2:3:4:5:6:1.2.3.4]',
             'b\u00fccher.de', 'B\u00dcCHER.de', 'xn--bcher-kva.de', 'xn--a.com', 'xn--.com', 'xn--zz-zzz.com',
             '\u0441\u0430\u0439\u0442.\u0440\u0444', '\u4f8b\u3048.\u30c6\u30b9\u30c8', 'fa\u00df.de', '\u03c2.gr',
             'a\u200db.com', 'a\u200cb.com', '\u0661.com', 'a\u0661b.com', '\u05d0\u05d1.com', '\u05d0a.com',
             'ex%61mple.com', 'ex%2Eample.com', '%41.com', '%zz.com', '%ff.com', '%e4%bd%a0.com',
             'exa mple.com', 'exa<mple.com', 'exa>mple.com', 'exa^mple.com', 'exa|mple.com', 'exa%mple.com',
             'exa\\mple.com', 'exa_mple.com', 'exa*mple.com', 'exa~mple.com', 'exa{mple.com', '-lead.com',
             'trail-.com', 'a..b', '.lead.com', 'trail.com.', 'a' * 64 + '.com', 'x' * 300 + '.com', '',
             '\u00ad.com', 'a\u00adb.com', '\uff21\uff22.com', '\u2460.com', 'ex\u3002ample\uff0ecom',
             'user@example.com', 'user:pass@example.com', ':@example.com', '@example.com', 'a@b@example.com',
             'example.com:', 'example.com:80', 'example.com:0', 'example.com:65535', 'example.com:65536',
             'example.com:99999999999', 'example.com:8a', 'example.com:-1', 'example.com: 80', ':80',
             'example.com:+80', '\ufffd.com', '\U0001F600.com', 'xn--ls8h.la']
URL_TAILS = ['', '/', '/path', '/p?q=1', '/p#f', '?q', '#f', '/a b', '/<x>', '/%zz', '/\u00e9', '/\x01', '/\x7f',
             '\\back', '/..', '/a/../b', '?a=\u00e9', '#\x00']
URL_RAW = ['', ' ', 'https:', 'https:/', 'https://', 'https:///', 'https:////x', 'https:\\\\example.com', 'http:example.com',
           'https://example.com', ' https://example.com', 'https://example.com ', '\thttps://exa\nmple.com',
           '\x00https://example.com', 'https://example.com\x00', '\x1fhttps://a.com\x1f', 'https://exa\rmple.com',
           'magnet:?xt=urn:btih:abc', 'magnet:', 'magnet:abc', 'magnet://host', 'magnet://[::1]', 'magnet://exa mple',
           'magnet://ex%61', 'magnet://exa<mple', 'magnet://a:99999', 'magnet://a:12', 'magnet://@', 'magnet://u@',
           'ftp://', 'ftp://f', 'ftp:f', 'ftp://user@:21', 'file:///etc/passwd', 'file://host/x', 'file:c:/x',
           'file://[::1]/x', 'file://exa mple/x', 'file://localhost/x', 'file:', 'mailto:a@b.c', 'tel:+1',
           'http', 'example.com', '//example.com', '/relative', '?q', '#f', 'http//example.com', 'https:example',
           'h://', 'h:', 'a:b:c', 'ws://example.com', 'ws://', 'wss://[::1]:443/x', 'HTTP://EXAMPLE.COM',
           'https://\u00e9.com', 'https://%c3%a9.com', 'https://xn--9ca.com', 'https://\u3002.com']


def gen_longlinks():
    g = 'longlink_validation'
    rng = random.Random(2)
    urls = list(URL_RAW)
    for scheme in URL_SCHEMES:
        for host in rng.sample(URL_HOSTS, 14):
            urls.append(f'{scheme}://{host}{rng.choice(URL_TAILS)}')
    for host in URL_HOSTS:
        urls.append(f'https://{host}/x')
        urls.append(f'magnet://{host}')
    for _ in range(200):
        urls.append(f'{rng.choice(URL_SCHEMES)}:{rng.choice(["", "/", "//", "///", "\\\\"])}{rng.choice(URL_HOSTS)}{rng.choice(URL_TAILS)}')
    seen = set()
    urls = [u for u in urls if not (u in seen or seen.add(u))]
    extras = ['', 'file', 'ws wss', 'mailto,tel,javascript', 'h,data']
    per = 60
    for e, extra in enumerate(extras):
        env = api_env()
        if extra:
            env['CHHOTO_EXTRA_PROTOCOLS'] = extra
        chunk = urls if e == 0 else rng.sample(urls, min(len(urls), 150))
        for i in range(0, len(chunk), per):
            s = session(f'longlink-{e}-{i // per:03d}', env)
            for j, url in enumerate(chunk[i:i + per]):
                short = f'l{e}-{i + j}'
                case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': short, 'longlink': url}))])
    # Edits apply the same rule.
    s = session('longlink-edit', api_env())
    case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': 'base', 'longlink': 'https://a.example'}))])
    for i, url in enumerate(rng.sample(urls, 120)):
        case(g, s, [step('PUT', '/api/edit', KEY + JSON, json.dumps(
            {'shortlink': 'base', 'longlink': url, 'reset_hits': False}))])


# ---------------------------------------------------------------------------------- request decoding
def gen_add_decoding():
    g = 'add_request_decoding'
    bodies = [
        '{"shortlink":"d1","longlink":"https://a.example"}',
        '{"longlink":"https://a.example","shortlink":"d2"}',
        '{"shortlink":"d3","longlink":"https://a.example","extra":1,"more":[1,{"x":null}]}',
        '{"shortlink":"d4","longlink":"https://a.example","shortlink":"d4b"}',
        '{"shortlink":"d5","longlink":"https://a.example","longlink":"https://b.example"}',
        '{"shortlink":"d6","longlink":"https://a.example","notes":"n","notes":"m"}',
        '{"shortlink":"d7","longlink":"https://a.example","extra":1,"extra":2}',
        '{"ShortLink":"d8","longlink":"https://a.example"}',
        '{"shortlink":"d9","LongLink":"https://a.example"}',
        '{"shortlink":"d10","longlink":"https://a.example","Expiry_Delay":5}',
        '{"shortlink":null,"longlink":"https://a.example"}',
        '{"longlink":"https://a.example"}',
        '{"shortlink":"d13","longlink":null}',
        '{"shortlink":"d14"}',
        '{"shortlink":"d15","longlink":"https://a.example","expiry_delay":null}',
        '{"shortlink":"d16","longlink":"https://a.example","expiry_delay":1.0}',
        '{"shortlink":"d17","longlink":"https://a.example","expiry_delay":1e3}',
        '{"shortlink":"d18","longlink":"https://a.example","expiry_delay":"60"}',
        '{"shortlink":"d19","longlink":"https://a.example","expiry_delay":-0}',
        '{"shortlink":"d20","longlink":"https://a.example","expiry_delay":9223372036854775807}',
        '{"shortlink":"d21","longlink":"https://a.example","expiry_delay":9223372036854775808}',
        '{"shortlink":"d22","longlink":"https://a.example","expiry_delay":-9223372036854775808}',
        '{"shortlink":"d23","longlink":"https://a.example","expiry_delay":-9223372036854775809}',
        '{"shortlink":"d24","longlink":"https://a.example","expiry_delay":true}',
        '{"shortlink":"d25","longlink":"https://a.example","notes":5}',
        '{"shortlink":"d26","longlink":"https://a.example","notes":null}',
        '{"shortlink":"d27","longlink":"https://a.example","notes":""}',
        '{"shortlink":5,"longlink":"https://a.example"}',
        '{"shortlink":"d29","longlink":["https://a.example"]}',
        '["d30","https://a.example",null,null]',
        '["d31","https://a.example"]',
        '["d32","https://a.example",60,"note"]',
        '["d33","https://a.example",null,null,null]',
        '[["d34","https://a.example",null,null]]',
        '[["d35","https://a.example",null,null],{"shortlink":"d35b","longlink":"https://b.example"}]',
        '[]', '[[]]', '{}', 'null', 'true', '"text"', '42', '', ' ', '{', '[', '{"shortlink":"d47",}',
        '[{"shortlink":"d48","longlink":"https://a.example"},]',
        '{"shortlink":"d49","longlink":"https://a.example"} ',
        '\n\t {"shortlink":"d50","longlink":"https://a.example"}\r\n',
        '{"shortlink":"d51","longlink":"https://a.example"}x',
        '{"shortlink":"d52","longlink":"https://a.example"}{}',
        '\ufeff{"shortlink":"d53","longlink":"https://a.example"}',
        '{"shortlink":"d54","longlink":"https://a.example\\u0041"}',
        '{"shortlink":"d55","longlink":"https://a.example/\\ud83d\\ude00"}',
        '{"shortlink":"d56","longlink":"https://a.example/\\ud83d"}',
        '{"shortlink":"d57","longlink":"https://a.example/\\ude00"}',
        '{"shortlink":"d58","longlink":"https://a.example/\\ud83dx"}',
        '{"shortlink":"d59","longlink":"https://a.example/\x01"}',
        '{"shortlink":"d60","longlink":"https://a.example/\\/"}',
        '{"shortlink":"d61","longlink":"https://a.example/\\x"}',
        '{"shortlink":"d62","longlink":"https://a.example/\\u00e9"}',
        '{"\\u0073hortlink":"d63","longlink":"https://a.example"}',
        "{'shortlink':'d64','longlink':'https://a.example'}",
        '{"shortlink":"d65","longlink":"https://a.example","expiry_delay":01}',
        '{"shortlink":"d66","longlink":"https://a.example","expiry_delay":+1}',
        '{"shortlink":"d67","longlink":"https://a.example","expiry_delay":.5}',
        '{"shortlink":"d68","longlink":"https://a.example","expiry_delay":1.}',
        '{"shortlink":"d69","longlink":"https://a.example","expiry_delay":0x10}',
        '{"shortlink":"d70","longlink":"https://a.example","expiry_delay":NaN}',
        '{"shortlink":"d71","longlink":"https://a.example","expiry_delay":-}',
        '{"shortlink":"d72","longlink":"https://a.example","nested":' + '[' * 126 + ']' * 126 + '}',
        '{"shortlink":"d73","longlink":"https://a.example","nested":' + '[' * 127 + ']' * 127 + '}',
        '{"shortlink":"d74","longlink":"https://a.example","nested":' + '{"a":' * 126 + '1' + '}' * 126 + '}',
        '{"shortlink":"d75","longlink":"https://a.example","nested":' + '{"a":' * 127 + '1' + '}' * 127 + '}',
        '[' * 127 + ']' * 127, '[' * 128 + ']' * 128,
        '{"shortlink":"d78","longlink":"https://a.example","big":123456789012345678901234567890}',
        '{"shortlink":"d79","longlink":"https://a.example","big":1e400}',
        '{"shortlink":"d80","longlink":"https://a.example","s":"\\uZZZZ"}',
        '{"shortlink":"d81","longlink":"https://a.example","s":"unterminated}',
        '{"shortlink":"d82","longlink":"https://a.example",  "notes"  :  "spaced"  }',
        '{"shortlink" : "d83" , "longlink" : "https://a.example"}',
        '[{"shortlink":"d84","longlink":"https://a.example"},null]',
        '[{"shortlink":"d85","longlink":"https://a.example"},{"shortlink":"d85","longlink":"https://a.example"}]',
        '{"shortlink":"d86","longlink":"https://a.example","expiry_delay":[]}',
        '{"shortlink":"d87","longlink":"https://a.example","notes":["a"]}',
        '{"shortlink":"d88","longlink":"https://a.example","notes":{"a":1}}',
        '{"shortlink":"d89","longlink":"https://a.example","expiry_delay":0}',
        '{"shortlink":"d90","longlink":"https://a.example","expiry_delay":-5}',
        '{"shortlink":"d91","longlink":"https://a.example","expiry_delay":157784761}',
        '{"shortlink":"d92","longlink":"https://a.example","\\"quoted\\"":1}',
        '{"shortlink":"d93","longlink":"https://a.example","":""}',
        '{"shortlink":"d94","longlink":"https://a.example"}\x00',
        '{"shortlink":"d95","longlink":"https://a.example"/*c*/}',
        '{"shortlink":"d96","longlink":"https://a.example","t":tru}',
        '{"shortlink":"d97","longlink":"https://a.example","t":nulll}',
        '{"shortlink":"d98","longlink":"https://a.example","t":-0.0e-0}',
        '{"shortlink":"d99","longlink":"https://a.example","t":1E+2}',
    ]
    modes = [('key', api_env(), KEY), ('session', api_env(), None), ('public', api_env(CHHOTO_PUBLIC_MODE='Enable'), [])]
    for mode, env, headers in modes:
        s = session(f'decode-{mode}', env)
        for body in bodies:
            steps = []
            if headers is None:
                steps.append(login_step())
                hdrs = JSON
            else:
                hdrs = headers + JSON
            steps.append(step('POST', '/api/new', hdrs, body))
            case(g, s, steps, masks=[EXPIRY_MASK] + PAIR_MASKS)


# ------------------------------------------------------------------------------- shortlinks, notes
def gen_shortlinks_notes():
    g = 'shortlink_and_notes_rules'
    shorts = ['abc', 'a-b_c', 'ABC', 'aBc', 'a b', 'a.b', 'a/b', 'a%20b', 'a+b', '\u00e9t\u00e9', '\u0661\u0662',
              'abc\u0301', '\uff41bc', 'a\tb', 'a\nb', '-', '_', '--', '0', '00', 'z' * 200, 'Z', 'api', 'static',
              'index.html', 'a~b', 'a*b', 'a\u00dfb', '\u212a', '\u0130', 'k\u0131', 'A-Z_09']
    notes = [None, '', 'plain', 'with space', ' lead', 'trail ', 'tab\there', 'new\nline', '\u00e9', '~!@#$%^&*()_+',
             '"quoted"', "back\\slash", '<b>', 'x' * 500, '\x7f', '\u00a0', 'emoji \U0001F600', '{json}', 'a\rb']
    for cap in ('False', 'True'):
        s = session(f'short-{cap}', api_env(CHHOTO_ALLOW_CAPITAL_LETTERS=cap))
        for i, short in enumerate(shorts):
            case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': short, 'longlink': 'https://a.example/' + str(i)})),
                        step('POST', '/api/expand', KEY, short)], masks=[EXPIRY_MASK])
        for i, note in enumerate(notes):
            body = {'shortlink': f'note{i}', 'longlink': 'https://n.example'}
            if note is not None:
                body['notes'] = note
            case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps(body)), step('POST', '/api/expand', KEY, f'note{i}'),
                        step('GET', '/api/all', KEY)], masks=[EXPIRY_MASK])
        for i, short in enumerate(shorts):
            case(g, s, [step('DELETE', '/api/del/' + short.replace('%', '%25').replace(' ', '%20').replace('/', '%2F')
                         .replace('\t', '%09').replace('\n', '%0A'), KEY)])


# ----------------------------------------------------------------------------- batches and conflicts
def gen_batches():
    g = 'batch_and_conflicts'
    rng = random.Random(5)
    for mode in ('key', 'session', 'public'):
        env = api_env(CHHOTO_PUBLIC_MODE='Enable', CHHOTO_PUBLIC_MODE_EXPIRY_DELAY='3600') if mode == 'public' else api_env()
        s = session(f'batch-{mode}', env)
        hdrs = KEY + JSON if mode == 'key' else ([] if mode == 'public' else JSON)
        pre = [login_step()] if mode == 'session' else []
        for i in range(40):
            items = []
            for j in range(rng.randrange(1, 6)):
                kind = rng.random()
                item = {'shortlink': f'b{mode}{i}-{j}', 'longlink': f'https://batch.example/{i}/{j}'}
                if kind < 0.15:
                    item['shortlink'] = f'b{mode}{max(0, i - 1)}-0'
                elif kind < 0.25:
                    item['shortlink'] = 'BAD SHORT'
                elif kind < 0.35:
                    item['longlink'] = 'nota url'
                elif kind < 0.45:
                    item['notes'] = '\u00e9'
                elif kind < 0.6:
                    item['expiry_delay'] = rng.choice([0, -1, 60, 157784760, 157784761, 10**12, 7200])
                elif kind < 0.7 and j:
                    item['shortlink'] = items[0]['shortlink']
                items.append(item)
            body = json.dumps(items if rng.random() < 0.8 else items[0])
            case(g, s, pre + [step('POST', '/api/new', hdrs, body), step('GET', '/api/all', KEY)], masks=[EXPIRY_MASK])
        # Expired links can be taken over by a new insertion.
        case(g, s, pre + [step('POST', '/api/new', hdrs, json.dumps({'shortlink': f'exp-{mode}', 'longlink': 'https://old.example', 'expiry_delay': 1})),
                          sleep(2.2),
                          step('POST', '/api/new', hdrs, json.dumps({'shortlink': f'exp-{mode}', 'longlink': 'https://new.example'})),
                          step('POST', '/api/expand', KEY, f'exp-{mode}'), step('GET', f'/exp-{mode}')], masks=[EXPIRY_MASK])
        case(g, s, pre + [step('POST', '/api/new', hdrs, '[]'), step('POST', '/api/new', hdrs, '[{}]')])


# ---------------------------------------------------------------------------------------------- edit
def gen_edits():
    g = 'edit_requests'
    s = session('edit', api_env())
    setup = [step('POST', '/api/new', KEY + JSON, json.dumps([
        {'shortlink': f'e{i}', 'longlink': f'https://edit.example/{i}', 'notes': f'note {i}', 'expiry_delay': 3600 if i % 3 == 0 else None}
        for i in range(30)]))]
    case(g, s, setup, masks=[EXPIRY_MASK])
    bodies = []
    for i in range(30):
        bodies += [
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': i % 2 == 0},
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': False, 'notes': ''},
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': False, 'notes': None},
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': False, 'expiry_time': 0},
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': False, 'expiry_time': -1},
            {'shortlink': f'e{i}', 'longlink': f'https://edited.example/{i}', 'reset_hits': False, 'expiry_time': 4102444800},
        ]
    raw = ['{"shortlink":"e1","longlink":"https://x.example","reset_hits":0}',
           '{"shortlink":"e1","longlink":"https://x.example","reset_hits":"false"}',
           '{"shortlink":"e1","longlink":"https://x.example"}',
           '["e1","https://x.example",true,null,null]', '["e1","https://x.example",true]',
           '["e1","https://x.example",true,null,null,null]', '{"shortlink":"e1","longlink":"https://x.example","reset_hits":true,"reset_hits":true}',
           '{"shortlink":"e1","longlink":"https://x.example","reset_hits":true,"other":' + '[' * 127 + ']' * 127 + '}',
           '{"shortlink":"e1","longlink":"https://x.example","reset_hits":true,"other":' + '[' * 130 + ']' * 130 + '}',
           '{"shortlink":"nope","longlink":"https://x.example","reset_hits":true}',
           '{"shortlink":"BAD","longlink":"https://x.example","reset_hits":true}',
           '{"shortlink":"e2","longlink":"bad","reset_hits":true}', '{"shortlink":"e2","longlink":"https://x.example","reset_hits":true,"notes":"\\u00e9"}',
           '{"shortlink":"e2","longlink":"https://x.example","reset_hits":true,"expiry_time":1.5}', '', 'null', '[]', '{}']
    for body in bodies:
        case(g, s, [step('PUT', '/api/edit', KEY + JSON, json.dumps(body)), step('POST', '/api/expand', KEY, body['shortlink'])],
             masks=[EXPIRY_MASK])
    for body in raw:
        case(g, s, [step('PUT', '/api/edit', KEY + JSON, body), step('POST', '/api/expand', KEY, 'e1')], masks=[EXPIRY_MASK])
    # Expired links are no longer editable; hits reset.
    case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': 'gone', 'longlink': 'https://g.example', 'expiry_delay': 1})),
                sleep(2.2), step('PUT', '/api/edit', KEY + JSON, json.dumps({'shortlink': 'gone', 'longlink': 'https://g2.example', 'reset_hits': True}))],
         masks=[EXPIRY_MASK])
    case(g, s, [step('GET', '/e5'), step('GET', '/e5'), step('GET', '/e5'), sleep(1.2), step('POST', '/api/expand', KEY, 'e5'),
                step('PUT', '/api/edit', KEY + JSON, json.dumps({'shortlink': 'e5', 'longlink': 'https://e5.example', 'reset_hits': True})),
                sleep(1.2), step('POST', '/api/expand', KEY, 'e5')], masks=[EXPIRY_MASK])
    s2 = session('edit-session', api_env())
    for i, body in enumerate(bodies[:40]):
        case(g, s2, [login_step(), step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': f'e{i // 6}', 'longlink': 'https://s.example'})),
                     step('PUT', '/api/edit', JSON, json.dumps(body))], masks=[EXPIRY_MASK])


# ------------------------------------------------------------------------------- listing and paging
def seed_links(prefix, n, rng):
    items = []
    words = ['alpha', 'beta', 'gamma', 'delta', 'caf\u00e9', 'Stra\u00dfe', 'na\u00efve', 'r\u00e9sum\u00e9', 'shop', 'news']
    for i in range(n):
        items.append({'shortlink': f'{prefix}{i:03d}', 'longlink': f'https://{rng.choice(words)}.example/{rng.choice(words)}/{i}',
                      'notes': rng.choice(['', 'important', 'Holiday plans', 'caf\u00e9 menu', 'ab', 'xyz 123', None])})
    for item in items:
        if item['notes'] is None:
            del item['notes']
    return items


def gen_listing():
    g = 'listing_queries'
    rng = random.Random(7)
    s = session('listing', api_env())
    case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps(seed_links('ls', 60, rng)))], masks=[EXPIRY_MASK])
    queries = ['', '?', '?page_no=1', '?page_no=2', '?page_no=7', '?page_no=0', '?page_no=-1', '?page_no=+2', '?page_no=1.0',
               '?page_no=', '?page_no', '?page_no=abc', '?page_no=9223372036854775807', '?page_no=9223372036854775808',
               '?page_no=-9223372036854775809', '?page_no=99999999999999999999x', '?page_no=1&page_no=2', '?page_size=5',
               '?page_size=0', '?page_size=-3', '?page_size=5&page_no=3', '?page_size=7&page_no=9', '?page_size=100&page_no=1',
               '?page_after=ls050', '?page_after=ls050&page_size=3', '?page_after=', '?page_after=missing',
               '?page_after=ls000', '?page_after=ls059&page_no=2', '?page_after=ls030&page_after=ls031', '?unknown=1',
               '?unknown=1&unknown=2', '?page_no=1&unknown', '?page%5Fno=2', '?page_no=%32', '?page_no=2%20', '?page_no=+',
               '?page_no=-', '?page_no=1;page_size=2', '?page_size=3&&page_no=2', '?page_size=3&page_size=4', '?=1', '?&&',
               '?page_after=ls040+x', '?page_after=ls040%2Bx', '?page_no=2#frag', '?page_size=1e1', '?page_size=0x10',
               '?page_size=\u0661', '?page_no=%ff', '?filter', '?filter=', '?page_size=2&page_no=31', '?page_size=2&page_no=30']
    for q in queries:
        case(g, s, [step('GET', '/api/all' + q.replace('\u0661', '%D9%A1'), KEY)])
        case(g, s, [step('GET', '/api/all' + q.replace('\u0661', '%D9%A1'))])
    s2 = session('listing-session', api_env())
    for q in queries[:30]:
        case(g, s2, [login_step(), step('GET', '/api/all' + q)])


def gen_search():
    g = 'search_filters'
    rng = random.Random(9)
    s = session('search', api_env())
    case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps(seed_links('sr', 80, rng)))], masks=[EXPIRY_MASK])
    filters = ['alpha', 'ALPHA', 'alp', 'al', 'a', '', '   ', 'caf', 'cafe', 'caf\u00e9', 'cafe menu', 'Stra', 'strasse', 'stra\u00dfe',
               'naive', 'resume', 'r\u00e9sum\u00e9', 'shop news', 'shop  news', 'shop-news', 'shop.news', '...shop', 'shop...',
               '!!!', 'a!b!c', 'ab', 'abc', 'xyz', 'xyz 123', '123', 'important', 'IMPORTANT', 'holiday', 'Holiday plans',
               'plans holiday', 'sr010', 'sr01', 'example', 'https', 'https://alpha', '/alpha/', 'NOT alpha', 'alpha NOT',
               'alpha OR beta', 'alpha AND beta', 'NEAR alpha', 'alpha NEAR beta', 'OR', 'AND', 'NOT', 'or alpha', '"alpha"',
               'alp*', '^alpha', 'alpha:beta', 'a_b', 'tab\there', 'line\nbreak', '\u00e9\u00e9\u00e9', 'na\u00efve',
               '~~~alpha~~~', 'x' * 300, '  delta  ', 'delta gamma beta', 'gamma%20beta']
    for f in filters:
        q = ''.join(c if c.isalnum() and c.isascii() else '%{:02X}'.format(b) if len(c.encode()) == 1 else
                    ''.join('%{:02X}'.format(x) for x in c.encode()) for c in f for b in [ord(c) if ord(c) < 256 else 0])
        case(g, s, [step('GET', '/api/all?filter=' + q, KEY)])
        case(g, s, [step('GET', '/api/all?page_size=3&filter=' + q, KEY)])
        case(g, s, [step('GET', '/api/all?page_after=sr040&filter=' + q, KEY)])


# --------------------------------------------------------------------------------------------- auth
def gen_auth():
    g = 'auth_matrix'
    envs = {
        'full': api_env(),
        'nopass': api_env(CHHOTO_PASSWORD=None),
        'nokey': api_env(CHHOTO_API_KEY=None),
        'none': api_env(CHHOTO_API_KEY=None, CHHOTO_PASSWORD=None),
        'public': api_env(CHHOTO_PUBLIC_MODE='Enable'),
        'public-nopass': api_env(CHHOTO_PUBLIC_MODE='Enable', CHHOTO_PASSWORD=None),
        'weak': api_env(CHHOTO_API_KEY=WEAK_KEY),
    }
    headersets = [[], KEY, [('X-API-Key', 'wrong')], [('X-API-Key', '')], [('x-api-key', API_KEY)],
                  [('X-API-Key', WEAK_KEY)], [('X-API-Key', API_KEY + ' ')], [('X-Api-Key', '\u00e9')]]
    requests = [('GET', '/api/all', None), ('GET', '/api/getconfig', None), ('GET', '/api/whoami', None),
                ('POST', '/api/new', '{"shortlink":"au{n}","longlink":"https://auth.example"}'),
                ('POST', '/api/expand', 'au0'), ('PUT', '/api/edit', '{"shortlink":"au0","longlink":"https://e.example","reset_hits":false}'),
                ('DELETE', '/api/del/au1', None), ('DELETE', '/api/logout', None), ('GET', '/api/siteurl', None),
                ('GET', '/api/version', None)]
    n = 0
    for name, env in envs.items():
        s = session(f'auth-{name}', env)
        case(g, s, [step('POST', '/api/new', KEY + JSON, '[{"shortlink":"au0","longlink":"https://a0.example"},{"shortlink":"au1","longlink":"https://a1.example"}]')])
        for hs in headersets:
            for login in (False, True):
                steps = [login_step()] if login else []
                for method, target, body in requests:
                    n += 1
                    hdrs = [tuple(h) for h in hs]
                    b = body.replace('{n}', str(n)) if body else None
                    steps.append(step(method, target, hdrs + (JSON if b and b.startswith('{') else []), b))
                case(g, s, steps, masks=[EXPIRY_MASK, r'au[0-9]+'])


ARGON2 = {}  # filled from config.json's argon2_vectors at generation time


def gen_argon2():
    g = 'hashed_credentials'
    for i, (label, entry) in enumerate(sorted(ARGON2.items())):
        phc, password = entry['phc'], entry['password']
        env = api_env(CHHOTO_HASH_ALGORITHM='Argon2', CHHOTO_PASSWORD=phc, CHHOTO_API_KEY=phc)
        s = session(f'argon2-{i:03d}', env)
        attempts = [password, password + 'x', password.upper(), '', password[:-1] if password else 'x', ' ' + password]
        for attempt in attempts:
            case(g, s, [step('POST', '/api/login', body=attempt), step('GET', '/api/whoami'),
                        step('GET', '/api/whoami', [('X-API-Key', attempt)]),
                        step('GET', '/api/getconfig', [('X-API-Key', attempt)])])
    s = session('argon2-plain', api_env(CHHOTO_HASH_ALGORITHM='argon2'))
    for attempt in [PASSWORD, PASSWORD.upper()]:
        case(g, s, [step('POST', '/api/login', body=attempt), step('GET', '/api/whoami')])


# ------------------------------------------------------------------------------------------ sessions
def gen_sessions():
    g = 'login_sessions'
    variants = {'both': api_env(), 'pass-only': api_env(CHHOTO_API_KEY=None), 'no-pass': api_env(CHHOTO_PASSWORD=None),
                'none': api_env(CHHOTO_API_KEY=None, CHHOTO_PASSWORD=None), 'public': api_env(CHHOTO_PUBLIC_MODE='Enable')}
    flows = [
        [login_step(), step('GET', '/api/whoami'), step('DELETE', '/api/logout'), step('GET', '/api/whoami'), step('DELETE', '/api/logout')],
        [step('POST', '/api/login', body='wrong'), step('GET', '/api/whoami'), login_step(), login_step(), step('GET', '/api/all')],
        [step('DELETE', '/api/logout'), login_step(), step('POST', '/api/login', body='wrong'), step('GET', '/api/whoami')],
        [login_step(), step('GET', '/api/whoami', [('Cookie', 'id=garbage')], cookies=False), step('GET', '/api/whoami')],
        [login_step(), step('DELETE', '/api/logout'), login_step(), step('GET', '/api/getconfig')],
        [step('POST', '/api/login', body=PASSWORD + '\n'), step('POST', '/api/login', body=' ' + PASSWORD), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Type', 'text/plain; charset=utf-16le')], PASSWORD.encode('utf-16-le')), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Type', 'text/plain; charset=latin1')], PASSWORD.encode('latin-1')), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Type', 'text/plain; charset=bogus')], PASSWORD), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Type', 'nonsense')], PASSWORD), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Encoding', 'gzip')], gzip.compress(PASSWORD.encode(), mtime=0)), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Encoding', 'deflate')], zlib.compress(PASSWORD.encode())), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Encoding', 'gzip')], b'not gzip'), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Encoding', 'identity')], PASSWORD), step('GET', '/api/whoami')],
        [step('POST', '/api/login', [('Content-Encoding', 'compress')], PASSWORD), step('GET', '/api/whoami')],
        [login_step(), step('POST', '/api/new', JSON, '{"shortlink":"sess1","longlink":"https://s.example"}'),
         step('POST', '/api/new', JSON, '[{"shortlink":"sess2","longlink":"bad"},{"shortlink":"sess3","longlink":"https://s.example"}]'),
         step('DELETE', '/api/del/sess1'), step('DELETE', '/api/del/sess1'), step('DELETE', '/api/del/BAD'), step('POST', '/api/expand', body='sess3')],
    ]
    for name, env in variants.items():
        s = session(f'sessions-{name}', env)
        for flow in flows:
            case(g, s, flow, masks=[EXPIRY_MASK])


# ------------------------------------------------------------------------------- redirects and hits
def gen_redirects():
    g = 'redirects_and_hits'
    for mode in ('permanent', 'temporary'):
        env = api_env(CHHOTO_REDIRECT_METHOD='TEMPORARY') if mode == 'temporary' else api_env()
        s = session(f'redirect-{mode}', env)
        longs = ['https://r.example/plain', 'https://r.example/sp ace', 'https://r.example/\u00e9', 'https://r.example/<x>',
                 'https://r.example/\x01ctl', 'https://r.example/\x7f', 'https://r.example/tab\there', 'magnet:?xt=urn:x',
                 'https://r.example/"q"', 'https://r.example/%20', 'HTTPS://R.EXAMPLE', 'https://r.example/' + 'z' * 2000,
                 'https://user:pw@r.example/', 'ftp://r.example/f']
        items = [{'shortlink': f'r{i}', 'longlink': u} for i, u in enumerate(longs)]
        items += [{'shortlink': 'a-b', 'longlink': 'https://dash.example'}, {'shortlink': 'a_b', 'longlink': 'https://us.example'},
                  {'shortlink': 'sp', 'longlink': 'https://sp.example'}]
        case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps(items))], masks=[EXPIRY_MASK])
        for i in range(len(longs)):
            case(g, s, [step('GET', f'/r{i}'), step('HEAD', f'/r{i}'), step('POST', f'/r{i}')])
        paths = ['/r0', '/r0/', '/R0', '/%72%30', '/%72%300', '/r%30', '/a%2Db', '/a%5Fb', '/a%252Db', '/a%2Fb', '/sp%20', '/%20sp',
                 '/r0?x=1', '/r0#f', '/r0;x', '//r0', '///r0', '/r0//', '/missing', '/%ff', '/%', '/%2', '/r0%00', '/.r0',
                 '/index.html', '/static', '/assets', '/api', '/favicon.ico', '/r0%2F', '/%2e%2e', '/..']
        for p in paths:
            case(g, s, [step('GET', p), step('HEAD', p)])
        case(g, s, [step('GET', '/r1'), step('GET', '/r1'), step('GET', '/r2'), sleep(1.3), step('POST', '/api/expand', KEY, 'r1'),
                    step('POST', '/api/expand', KEY, 'r2'), step('GET', '/api/all', KEY)], masks=[EXPIRY_MASK])
        case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': 'shortlived', 'longlink': 'https://sl.example', 'expiry_delay': 1})),
                    step('GET', '/shortlived'), sleep(2.2), step('GET', '/shortlived'), step('POST', '/api/expand', KEY, 'shortlived')],
             masks=[EXPIRY_MASK])


# ------------------------------------------------------------------------------------- static files
def gen_static():
    g = 'static_files'
    s = session('static', api_env())
    files = ['/', '/index.html', '/static/styles.css', '/static/script.js', '/static/404.html', '/assets/favicon.ico',
             '/assets/favicon.svg', '/assets/favicon-32.png', '/assets/favicon-196.png']
    for f in files:
        for method in ('GET', 'HEAD'):
            case(g, s, [step(method, f)])
        case(g, s, [step('GET', f), step('GET', f, [('If-None-Match', '{etag}')]), step('GET', f, [('If-Match', '{etag}')]),
                    step('GET', f, [('If-None-Match', 'W/{etag}')]), step('GET', f, [('If-Match', 'W/{etag}')]),
                    step('GET', f, [('If-None-Match', '"x", {etag}')]), step('GET', f, [('If-None-Match', '*')]),
                    step('GET', f, [('If-Match', '*')]), step('GET', f, [('If-Match', 'garbage')]),
                    step('GET', f, [('If-None-Match', 'garbage')]), step('GET', f, [('If-None-Match', 'garbage'), ('If-Modified-Since', 'Wed, 21 Oct 2099 07:28:00 GMT')])])
        for h in [('If-Modified-Since', 'Tue, 14 Nov 2023 22:13:20 GMT'), ('If-Modified-Since', 'Tue, 14 Nov 2023 22:13:19 GMT'),
                  ('If-Modified-Since', 'Tuesday, 14-Nov-23 22:13:20 GMT'), ('If-Modified-Since', 'Tue Nov 14 22:13:20 2023'),
                  ('If-Modified-Since', 'garbage'), ('If-Modified-Since', ''), ('If-Unmodified-Since', 'Tue, 14 Nov 2023 22:13:19 GMT'),
                  ('If-Unmodified-Since', 'Tue, 14 Nov 2023 22:13:20 GMT'), ('If-Unmodified-Since', 'Mon, 01 Jan 1990 00:00:00 GMT'),
                  ('If-Modified-Since', 'Wed, 14 Nov 2023 22:13:20 GMT')]:
            case(g, s, [step('GET', f, [h])])
        for r in ['bytes=0-9', 'bytes=10-', 'bytes=-10', 'bytes=0-0', 'bytes=5-2', 'bytes=0-9,20-29', 'bytes=99999-', 'bytes=-0',
                  'bytes=', '', 'bytes=abc', 'items=0-1', 'bytes= 0 - 3 ', 'bytes=0-99999999', 'bytes=,0-1', 'bytes=-99999999',
                  'bytes=+1-2', 'bytes=1--2', 'BYTES=0-1']:
            case(g, s, [step('GET', f, [('Range', r)]), step('GET', f, [('Range', r), ('Accept-Encoding', 'gzip')]),
                        step('HEAD', f, [('Range', r)])])
    paths = ['/static', '/static/', '/assets/', '/static/nope.css', '/static/.hidden', '/static/..%2F..%2Findex.html',
             '/static/../index.html', '/static/%2e%2e/index.html', '/a/b/../../index.html', '/static/*x', '/static/x:', '/static/x>',
             '/static/x<', '/static/%ff', '/static/%C3%A9', '/index.html/x', '/static/styles.css/', '/static//styles.css',
             '/static/styles.css?v=1', '/static/STYLES.css', '/static/styles%2Ecss', '/static/styles.css%00', '/x/y/z',
             '/static/%2Fetc', '/assets/favicon.ico%3F', '/static/a%2Bb', '/static/%252e']
    for p in paths:
        for method in ('GET', 'HEAD', 'POST', 'PUT', 'DELETE', 'OPTIONS', 'PATCH'):
            case(g, s, [step(method, p)])
    landing = session('static-landing', api_env(CHHOTO_CUSTOM_LANDING_DIRECTORY='./landing/'))
    names = ['/', '/index.html', '/about.htm', '/style.css', '/app.js', '/module.mjs', '/data.json', '/feed.xml', '/notes.txt',
             '/table.csv', '/table.tsv', '/readme.md', '/module.wasm', '/page.xhtml', '/doc.pdf', '/archive.zip', '/archive.tar',
             '/blob.gz', '/image.png', '/photo.jpg', '/photo.JPEG', '/anim.gif', '/pic.webp', '/pic.avif', '/icon.ico', '/logo.svg',
             '/font.woff', '/font.woff2', '/font.ttf', '/song.mp3', '/clip.mp4', '/clip.webm', '/config.yaml', '/config.toml',
             '/calendar.ics', '/subs.vtt', '/manifest.webmanifest', '/noextension', '/unknown.qqq', '/UPPER.HTML',
             '/with%20space.txt', '/empty.txt', '/tiny.txt', '/dotted.name.json', '/sub', '/sub/', '/sub/page.html',
             '/sub/deeper/file.txt', '/noindex', '/noindex/', '/.hidden', '/sub/.secret', '/admin/manage', '/admin/manage/',
             '/admin/manage/index.html', '/admin/manage/static/styles.css', '/admin/manage/x', '/admin/managex', '/admin',
             '/admin/', '/admin/manage//', '/ADMIN/manage/', '/admin/manage/../index.html']
    for p in names:
        case(g, landing, [step('GET', p), step('HEAD', p), step('GET', p, [('Range', 'bytes=2-5')])])
        case(g, landing, [step('POST', p), step('DELETE', p)])
    for d in ('landing2', 'landing2/', '   ./landing2   ', 'missing-dir'):
        s2 = session(f'static-landing-{d.strip().strip("./").replace("/", "")}', api_env(CHHOTO_CUSTOM_LANDING_DIRECTORY=d))
        for p in ['/', '/only.txt', '/index.html', '/admin/manage/', '/admin/manage', '/nope']:
            case(g, s2, [step('GET', p)])
    off = session('static-disabled', api_env(CHHOTO_DISABLE_FRONTEND='True', CHHOTO_CUSTOM_LANDING_DIRECTORY='./landing/'))
    for p in ['/', '/index.html', '/static/styles.css', '/admin/manage/', '/nope', '/nope/deeper']:
        for method in ('GET', 'HEAD', 'POST', 'PUT', 'DELETE'):
            case(g, off, [step(method, p)])


# -------------------------------------------------------------------------------------- compression
def gen_compression():
    g = 'response_compression'
    s = session('compress', api_env())
    targets = [('GET', '/api/version', []), ('GET', '/api/getconfig', KEY), ('GET', '/api/all', KEY), ('GET', '/', []),
               ('GET', '/static/styles.css', []), ('GET', '/assets/favicon.ico', []), ('GET', '/assets/favicon.svg', []),
               ('GET', '/assets/favicon-32.png', []), ('GET', '/missing-link', []), ('GET', '/cz0', []),
               ('POST', '/api/expand', KEY), ('GET', '/api/whoami', [])]
    encodings = ['gzip', 'deflate', 'br', 'zstd', 'identity', '*', 'compress', 'GZIP', 'gzip, br', 'br, gzip', 'gzip;q=0.5, br;q=0.4',
                 'gzip;q=0.5, deflate;q=0.5', 'deflate, gzip', 'zstd, gzip', 'gzip;q=0', 'identity;q=0', '*;q=0', 'gzip, *;q=0',
                 'identity;q=0, *;q=0', 'compress, *;q=0', 'br;q=1.0, gzip;q=1', 'gzip;q=1.001', 'gzip;q=0.0001', 'gzip;q=0.007',
                 'gzip;q=.5, br;q=.4', 'gzip;q=1e-1, br;q=0.2', 'gzip;q=nan', 'gzip;q=-0', 'gzip;q=inf', 'gzip; q=0.5', 'gzip ;q=0.5',
                 'gzip;Q=0.5, br;q=0.4', 'gzip;level=1', 'gzip;q=0.5;x=1', 'gzip;x=1;q=0.5', ',,gzip,,', ' ', '', 'gzip, \u00e9',
                 'x-gzip', 'gzip;q=0.5, identity;q=0.6', 'identity;q=0.4, gzip;q=0.5', '*;q=0.5, gzip;q=0.4', 'br;q=0, *',
                 'zstd;q=0.9, br;q=0.9, gzip;q=0.9, deflate;q=0.9', 'deflate;q=0.9, gzip;q=0.9', 'unknown;q=0.9, gzip;q=0.1',
                 'identity, gzip', 'gzip;', 'gzip;q', 'gzip;q=', 'gzip;q=0.12345', 'gzip;q=1.00', 'Br']
    case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': 'cz0', 'longlink': 'https://cz.example/' + 'a' * 50}))])
    for enc in encodings:
        for method, target, hdrs in targets:
            body = 'cz0' if method == 'POST' else None
            case(g, s, [step(method, target, hdrs + [('Accept-Encoding', enc)], body)])
    for enc in ['gzip', 'br']:
        case(g, s, [step('GET', '/api/version', [('Accept-Encoding', enc), ('Accept-Encoding', 'zstd')])])
        case(g, s, [step('HEAD', '/static/styles.css', [('Accept-Encoding', enc)])])
    cc = session('compress-cache', api_env(CHHOTO_CACHE_CONTROL_HEADER='max-age=600'))
    for enc in ['gzip', '*;q=0', 'identity;q=0, br;q=0']:
        for method, target, hdrs in targets[:6]:
            case(g, cc, [step(method, target, hdrs + [('Accept-Encoding', enc)])])


# ----------------------------------------------------------------------------------- routing paths
def gen_routing():
    g = 'routing_and_methods'
    for name, env in (('frontend', api_env()), ('nofrontend', api_env(CHHOTO_DISABLE_FRONTEND='True'))):
        s = session(f'routing-{name}', env)
        paths = ['/api/version', '//api/version', '/api//version', '/api/version/', '/api/version//', '/%61pi/version',
                 '/api/%76ersion', '/api%2Fversion', '/API/version', '/api/version?x', '/api/whoami', '/api/siteurl', '/api/all',
                 '/api/getconfig', '/api/new', '/api/expand', '/api/login', '/api/logout', '/api/edit', '/api/del', '/api/del/',
                 '/api/del/x', '/api/del/x/y', '/api/del//x', '/api', '/api/', '/api/nope', '/', '//', '///', '/x', '/x/', '/x/y',
                 '/%7E', '/~', '/a%2fb', '/api/del/%61', '/api/del/a%252f']
        for p in paths:
            for method in ('GET', 'HEAD', 'POST', 'PUT', 'DELETE', 'OPTIONS', 'PATCH', 'TRACE', 'BREW'):
                body = 'x' if method in ('POST', 'PUT') else None
                case(g, s, [step(method, p, KEY, body)])


# ----------------------------------------------------------------------------------- body transport
def gen_bodies():
    g = 'request_body_handling'
    s = session('bodies', api_env())
    payload = json.dumps({'shortlink': 'bd{n}', 'longlink': 'https://b.example/caf\u00e9', 'notes': 'n'}, ensure_ascii=False)
    variants = [
        ([], lambda p: p.encode()),
        ([('Content-Type', 'application/json')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=utf-8')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=UTF-8')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset="utf-8"')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=latin1')], lambda p: p.encode('latin-1')),
        ([('Content-Type', 'text/plain; charset=iso-8859-1')], lambda p: p.encode('latin-1')),
        ([('Content-Type', 'text/plain; charset=windows-1252')], lambda p: p.encode('cp1252')),
        ([('Content-Type', 'text/plain; charset=ascii')], lambda p: p.encode('latin-1')),
        ([('Content-Type', 'text/plain; charset=utf-16')], lambda p: p.encode('utf-16-le')),
        ([('Content-Type', 'text/plain; charset=utf-16le')], lambda p: p.encode('utf-16-le')),
        ([('Content-Type', 'text/plain; charset=utf-16be')], lambda p: p.encode('utf-16-be')),
        ([('Content-Type', 'text/plain; charset=shift_jis')], lambda p: p.encode('shift_jis', 'replace')),
        ([('Content-Type', 'text/plain; charset=gbk')], lambda p: p.encode('gbk', 'replace')),
        ([('Content-Type', 'text/plain; charset=koi8-r')], lambda p: p.encode('koi8-r', 'replace')),
        ([('Content-Type', 'text/plain; charset=replacement')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=bogus')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain;charset=utf-8')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain ; charset=utf-8')], lambda p: p.encode()),
        ([('Content-Type', 'text')], lambda p: p.encode()),
        ([('Content-Type', '')], lambda p: p.encode()),
        ([('Content-Type', '*/*')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=utf-8; charset=latin1')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; foo')], lambda p: p.encode()),
        ([('Content-Type', 'text/plain; charset=utf-8')], lambda p: p.encode('latin-1')),
        ([], lambda p: p.encode('latin-1')),
        ([], lambda p: p.encode() + b'\xff'),
        ([], lambda p: b'\xef\xbb\xbf' + p.encode()),
        ([('Content-Encoding', 'gzip')], lambda p: gzip.compress(p.encode(), mtime=0)),
        ([('Content-Encoding', 'GZIP')], lambda p: gzip.compress(p.encode(), mtime=0)),
        ([('Content-Encoding', 'deflate')], lambda p: zlib.compress(p.encode())),
        ([('Content-Encoding', 'deflate')], lambda p: zlib.compress(p.encode())[2:-4]),
        ([('Content-Encoding', 'gzip')], lambda p: p.encode()),
        ([('Content-Encoding', 'identity')], lambda p: p.encode()),
        ([('Content-Encoding', 'x-unknown')], lambda p: p.encode()),
        ([('Content-Encoding', 'gzip, identity')], lambda p: gzip.compress(p.encode(), mtime=0)),
        ([('Content-Length', '262145')], lambda p: p.encode()),
        ([('Content-Length', 'abc')], lambda p: p.encode()),
        ([('Content-Length', '+5')], lambda p: p.encode()[:5]),
    ]
    n = 0
    for target, auth in (('/api/new', KEY), ('/api/expand', KEY), ('/api/login', []), ('/api/edit', KEY)):
        for hdrs, enc in variants:
            n += 1
            if target == '/api/expand':
                text = 'bd1'
            elif target == '/api/login':
                text = PASSWORD
            elif target == '/api/edit':
                text = json.dumps({'shortlink': 'bd1', 'longlink': 'https://e.example/\u00e9', 'reset_hits': False}, ensure_ascii=False)
            else:
                text = payload.replace('{n}', str(n))
            method = 'PUT' if target == '/api/edit' else 'POST'
            try:
                body = enc(text)
            except Exception:
                continue
            case(g, s, [step(method, target, auth + hdrs, body)], masks=[EXPIRY_MASK])
    big = json.dumps({'shortlink': 'huge', 'longlink': 'https://h.example/' + 'a' * 262200})
    case(g, s, [step('POST', '/api/new', KEY + JSON, big)])
    fit = json.dumps({'shortlink': 'fits', 'longlink': 'https://h.example/' + 'a' * 200000})
    case(g, s, [step('POST', '/api/new', KEY + JSON, fit), step('POST', '/api/expand', KEY, 'fits')], masks=[EXPIRY_MASK])
    case(g, s, [step('POST', '/api/new', KEY + JSON + [('Content-Encoding', 'gzip')], gzip.compress(big.encode(), mtime=0))])


# ---------------------------------------------------------------------------------- legacy databases
def gen_legacy():
    g = 'database_upgrade'
    for db in ['v0.sqlite', 'v0-empty.sqlite', 'v1.sqlite', 'v1-big.sqlite', 'v2.sqlite', 'v3.sqlite', 'v3-appid.sqlite',
               'v3-fts.sqlite', 'v3-fts-appid.sqlite', 'foreign-appid.sqlite', 'foreign-appid-v0.sqlite', 'v1-dupes.sqlite',
               'v3-weird.sqlite', 'other-tables.sqlite']:
        s = session('legacy-' + db.replace('.sqlite', ''), api_env(), db=db)
        name = db.replace('.sqlite', '')
        seed = {'v0': 1, 'v0-empty': 2, 'v1': 3, 'v1-big': 4, 'v2': 5, 'v3': 6, 'v3-appid': 7, 'v3-fts': 8, 'v3-fts-appid': 9,
                'foreign-appid': 10, 'foreign-appid-v0': 11, 'v1-dupes': 12, 'v3-weird': 13, 'other-tables': 14}[name]
        case(g, s, [step('GET', '/api/all', KEY)])
        case(g, s, [step('GET', '/api/all?page_size=7&page_no=2', KEY), step('GET', '/api/all?filter=example', KEY)])
        for i in (0, 1, 5, 17, 39):
            case(g, s, [step('POST', '/api/expand', KEY, f'legacy{seed}-{i}'), step('GET', f'/legacy{seed}-{i}')])
        case(g, s, [step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': f'legacy{seed}-0', 'longlink': 'https://taken.example'})),
                    step('POST', '/api/new', KEY + JSON, json.dumps({'shortlink': 'fresh', 'longlink': 'https://fresh.example', 'notes': 'n'})),
                    step('GET', '/api/all?page_size=3', KEY), step('GET', '/api/all?filter=fresh', KEY)], masks=[EXPIRY_MASK])
        for w in ('weird-1', 'weird-2', 'weird-3'):
            case(g, s, [step('POST', '/api/expand', KEY, w), step('GET', '/' + w)])


def cases_main():
    out = sys.argv[1]
    ARGON2.update(CONFIG['argon2_vectors'])
    for gen in (gen_config, gen_longlinks, gen_add_decoding, gen_shortlinks_notes, gen_batches, gen_edits, gen_listing,
                gen_search, gen_auth, gen_argon2, gen_sessions, gen_redirects, gen_static, gen_compression, gen_routing,
                gen_bodies, gen_legacy):
        gen()
    with open(out, 'w') as f:
        json.dump({'sessions': sessions, 'cases': cases}, f)
    groups = {}
    for c in cases:
        groups[c['group']] = groups.get(c['group'], 0) + 1
    for k, v in sorted(groups.items()):
        print(f'{k}: {v} cases', file=sys.stderr)
    print(f'{len(cases)} cases in {len(sessions)} sessions', file=sys.stderr)


# ==================================================================================================
# Drive: one server binary over raw HTTP, recording every reply.
# Each session starts a fresh server in its own copy of the fixtures, with a fresh or fixture database,
# on a free port and with the session's env; each case uses its own cookie jar.
# ==================================================================================================

DROPPED_ENV = ('OPENAI', 'ANTHROPIC', 'CHHOTO', 'RUST_LOG')
SERVER_ENV_KEYS = ('PATH', 'HOME', 'LANG', 'TZ')


def free_port():
    with socket.socket() as s:
        s.bind(('127.0.0.1', 0))
        return s.getsockname()[1]


def dechunk(data):
    out = b''
    while data:
        size_line, _, data = data.partition(b'\r\n')
        try:
            size = int(size_line.split(b';')[0], 16)
        except ValueError:
            return out + b'<bad-chunk>'
        if size == 0:
            break
        out += data[:size]
        data = data[size + 2:]
    return out


def parse(raw, method):
    head, sep, rest = raw.partition(b'\r\n\r\n')
    if not sep:
        return {'status': 'no-response', 'headers': [], 'body': base64.b64encode(raw).decode()}
    lines = head.decode('latin-1').split('\r\n')
    parts = lines[0].split(' ', 2)
    headers = []
    for line in lines[1:]:
        name, _, value = line.partition(':')
        headers.append([name.strip().lower(), value.strip()])
    body = rest
    if any(n == 'transfer-encoding' and 'chunked' in v.lower() for n, v in headers):
        body = dechunk(rest)
    if method == 'HEAD':
        body = b''
    return {'status': int(parts[1]), 'reason': parts[2] if len(parts) > 2 else '', 'headers': headers,
            'body': base64.b64encode(body).decode()}


def send(port, step, jar, etag, timeout=30):
    method, target = step['method'], step['target']
    lines = [f'{method} {target} HTTP/1.1', f'Host: 127.0.0.1:{port}']
    headers = []
    for name, value in step.get('headers', []):
        headers.append([name, value.replace('{etag}', etag or '')])
    if jar and step.get('cookies', True):
        headers.append(['Cookie', '; '.join(f'{k}={v}' for k, v in jar.items())])
    body = base64.b64decode(step.get('body', ''))
    names = {k.lower() for k, _ in headers}
    lines += [f'{k}: {v}' for k, v in headers]
    if (body or method in ('POST', 'PUT', 'PATCH', 'DELETE')) and 'content-length' not in names \
            and 'transfer-encoding' not in names:
        lines.append(f'Content-Length: {len(body)}')
    lines.append('Connection: close')
    payload = ('\r\n'.join(lines) + '\r\n\r\n').encode('utf-8', 'surrogatepass') + body
    try:
        sock = socket.create_connection(('127.0.0.1', port), timeout=timeout)
    except ConnectionRefusedError:
        return {'status': 'connection-refused', 'headers': [], 'body': ''}
    with sock:
        sock.sendall(payload)
        chunks = []
        while True:
            try:
                data = sock.recv(65536)
            except (socket.timeout, ConnectionResetError):
                break
            if not data:
                break
            chunks.append(data)
    return parse(b''.join(chunks), method)


class Server:
    def __init__(self, binary, session, root, log):
        self.port = free_port()
        self.dir = Path(tempfile.mkdtemp(prefix='chhoto-session-'))
        work = self.dir / 'work'
        shutil.copytree(root / 'site', work, symlinks=True)
        db = self.dir / 'data' / 'urls.sqlite'
        db.parent.mkdir()
        if session.get('db'):
            shutil.copy(root / 'databases' / session['db'], db)
        full = {k: v for k, v in os.environ.items() if k in SERVER_ENV_KEYS}
        full.update({'CHHOTO_LISTEN_ADDRESS': '127.0.0.1', 'CHHOTO_LISTEN_PORT': str(self.port),
                     'CHHOTO_DB_URL': str(db)})
        for key, value in session.get('env', {}).items():
            if value is None:
                full.pop(key, None)
            else:
                full[key] = value
        self.proc = subprocess.Popen([binary], env=full, cwd=work, stdout=log, stderr=subprocess.STDOUT)
        deadline = time.monotonic() + 60
        while time.monotonic() < deadline:
            if self.proc.poll() is not None:
                self.failed = True
                return
            try:
                socket.create_connection(('127.0.0.1', self.port), timeout=1).close()
                self.failed = False
                time.sleep(0.05)
                return
            except OSError:
                time.sleep(0.05)
        self.stop()
        raise RuntimeError('server did not start listening within 60s')

    def stop(self):
        if self.proc.poll() is None:
            self.proc.terminate()
            try:
                self.proc.wait(10)
            except subprocess.TimeoutExpired:
                self.proc.kill()
                self.proc.wait()
        shutil.rmtree(self.dir, ignore_errors=True)


def run_case(port, case):
    jar = {}
    etag = None
    replies = []
    for step in case['steps']:
        if 'sleep' in step:
            time.sleep(step['sleep'])
            continue
        reply = send(port, step, jar, etag)
        for name, value in reply.get('headers', []):
            if name == 'set-cookie':
                pair = value.split(';', 1)[0]
                key, _, val = pair.partition('=')
                if val:
                    jar[key.strip()] = val.strip()
                else:
                    jar.pop(key.strip(), None)
            if name == 'etag':
                etag = value
        replies.append(reply)
    return replies


def drive_main():
    args = sys.argv[1:]
    binary, cases_path, out_path = args[:3]
    root = Path(args[args.index('--root') + 1])
    logdir = Path(args[args.index('--logs') + 1]) if '--logs' in args else None
    data = json.loads(Path(cases_path).read_text())
    sessions = data['sessions']
    by_session = {}
    for case in data['cases']:
        by_session.setdefault(case['session'], []).append(case)
    observed = {}
    for name in sorted(by_session):
        group = by_session[name]
        log = open(logdir / f'server-{name}.log', 'wb') if logdir else subprocess.DEVNULL
        try:
            server = Server(binary, sessions[name], root, log)
        except Exception as exc:
            for case in group:
                observed[case['id']] = {'error': f'server: {exc}'[:300]}
            continue
        try:
            for case in group:
                if server.failed:
                    observed[case['id']] = {'startup': 'failed'}
                    continue
                try:
                    observed[case['id']] = {'port': server.port, 'replies': run_case(server.port, case)}
                except Exception as exc:
                    observed[case['id']] = {'error': f'{type(exc).__name__}: {exc}'[:300]}
        finally:
            server.stop()
            if logdir:
                log.close()
    Path(out_path).write_text(json.dumps(observed, sort_keys=True))


# ==================================================================================================
# Compare: a reply matches when status, header set and body are identical after normalisation.
# Normalisation removes only what changes between two runs of the same server: the Date header, session
# cookie values and expiry dates, the inode part of file ETags, the listening port, timestamps a case
# marks as time-dependent, and the compressed bytes of an encoded body (the decoded bytes are compared).
# ==================================================================================================

COOKIE_VALUE = re.compile(r'^([^=;]+)=([^;]*)')
EXPIRES = re.compile(r'(?i)(;\s*expires=)[^;]*')
ETAG_INODE = re.compile(r'^(W/)?"[0-9a-f]+:')


def decode_body(body, encoding):
    try:
        if encoding == 'gzip':
            return gzip.decompress(body)
        if encoding == 'deflate':
            return zlib.decompress(body)
        if encoding == 'br':
            import brotli
            return brotli.decompress(body)
        if encoding == 'zstd':
            import zstandard
            return zstandard.ZstdDecompressor().decompressobj().decompress(body)
    except Exception as exc:  # an undecodable body never matches a decodable one
        return b'<undecodable ' + encoding.encode() + b': ' + type(exc).__name__.encode() + b'>'
    return body


def normalise(reply, port, masks):
    if 'error' in reply or reply.get('status') in ('no-response', 'connection-refused'):
        return {'status': reply.get('status'), 'body': reply.get('body', '')}
    body = base64.b64decode(reply['body'])
    headers = []
    encoding = None
    for name, value in reply['headers']:
        if name == 'date':
            continue
        if name == 'set-cookie':
            m = COOKIE_VALUE.match(value)
            if m:
                value = f'{m.group(1)}={"<session>" if m.group(2) else ""}' + value[m.end():]
            value = EXPIRES.sub(r'\1<expires>', value)
        if name == 'etag':
            value = ETAG_INODE.sub(lambda m: (m.group(1) or '') + '"<ino>:', value)
        if name == 'content-encoding':
            encoding = value.strip().lower()
        if port:
            value = value.replace(f':{port}', ':<port>')
        headers.append([name, value])
    if encoding and encoding != 'identity':
        body = decode_body(body, encoding)
    if port:
        body = body.replace(f':{port}'.encode(), b':<port>')
    masked = body
    for pattern in masks:
        masked = re.sub(pattern.encode(), b'<masked>', masked)
    if masked != body:
        # A masked value (a timestamp, a generated short link) may change the length.
        headers = [[n, '<masked-length>' if n == 'content-length' else v] for n, v in headers]
        body = masked
    return {'status': reply['status'], 'reason': reply.get('reason', ''), 'headers': sorted(headers),
            'body': body}


def compare_case(case, expected, observed):
    """None when the case matches, otherwise a short description of the first difference."""
    if 'error' in expected:
        return f'recording failed: {expected["error"]}'
    if 'error' in observed:
        return observed['error']
    if 'startup' in expected or 'startup' in observed:
        if expected.get('startup') == observed.get('startup'):
            return None
        return f'startup {observed.get("startup", "ok")}, expected {expected.get("startup", "ok")}'
    exp, obs = expected['replies'], observed['replies']
    if len(exp) != len(obs):
        return f'{len(obs)} replies, expected {len(exp)}'
    masks = case.get('masks', [])
    for i, (e, o) in enumerate(zip(exp, obs)):
        e, o = normalise(e, expected.get('port'), masks), normalise(o, observed.get('port'), masks)
        if e != o:
            if e.get('status') != o.get('status'):
                return f'step {i}: status {o.get("status")}, expected {e.get("status")}'
            if e.get('reason') != o.get('reason'):
                return f'step {i}: reason phrase {o.get("reason")!r}, expected {e.get("reason")!r}'
            if e.get('headers') != o.get('headers'):
                missing = [h for h in e['headers'] if h not in o['headers']]
                extra = [h for h in o['headers'] if h not in e['headers']]
                return f'step {i}: headers differ: missing {missing} extra {extra}'
            eb, ob = e['body'], o['body']
            at = next((j for j in range(min(len(eb), len(ob))) if eb[j] != ob[j]), min(len(eb), len(ob)))
            return (f'step {i}: body differs at byte {at}: got {ob[max(0, at - 30):at + 50]!r}, '
                    f'expected {eb[max(0, at - 30):at + 50]!r}')
    return None


def compare_main():
    data = json.loads(Path(sys.argv[1]).read_text())
    expected = json.loads(Path(sys.argv[2]).read_text())
    observed = json.loads(Path(sys.argv[3]).read_text())
    show = int(sys.argv[sys.argv.index('--show') + 1]) if '--show' in sys.argv else 3
    groups = {}
    for case in data['cases']:
        diff = compare_case(case, expected.get(case['id'], {'error': 'not recorded'}),
                            observed.get(case['id'], {'error': 'not run'}))
        groups.setdefault(case['group'], []).append((case, diff))
    passed = 0
    for group, results in sorted(groups.items()):
        bad = [(c, d) for c, d in results if d]
        passed += not bad
        print(f'{"PASS" if not bad else "FAIL"} {group}: {len(results) - len(bad)}/{len(results)}')
        for case, diff in bad[:show]:
            steps = [s for s in case['steps'] if 'sleep' not in s]
            idx = int(diff.split(':')[0].split()[-1]) if diff.startswith('step') else 0
            last = steps[min(len(steps) - 1, idx)]
            print(f'    {case["id"]} [{last["method"]} {last["target"][:80]}] {diff[:400]}')
    print(f'groups passed: {passed}/{len(groups)}')


# ==================================================================================================
# Stable: keep the replies the original gave identically in two recordings.
# A case whose two recordings differ after normalisation is stored as unstable and is not graded.
# ==================================================================================================

def stable_main():
    data = json.loads(Path(sys.argv[1]).read_text())
    rec1 = json.loads(Path(sys.argv[2]).read_text())
    rec2 = json.loads(Path(sys.argv[3]).read_text())
    expected = {}
    unstable = []
    for case in data['cases']:
        first = rec1.get(case['id'], {'error': 'not recorded'})
        second = rec2.get(case['id'], {'error': 'not recorded'})
        if 'error' in first or compare_case(case, first, second) is not None:
            expected[case['id']] = {'error': 'unstable'}
            unstable.append(case['id'])
        else:
            expected[case['id']] = first
    Path(sys.argv[4]).write_text(json.dumps(expected, sort_keys=True))
    print(f'{len(data["cases"]) - len(unstable)} stable cases, {len(unstable)} unstable: {unstable[:20]}')

# ==================================================================================================
# Scoring: replay the cases against the delivery and grade every behaviour group.
# ==================================================================================================

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
GRADER = Path(os.environ.get('CHHOTO_GRADER_DIR', '/tests'))

LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
DATA = Path(CONFIG.get('recording', '/opt/chhoto-grader'))
DELIVERY_BIN = Path(os.environ.get('CHHOTO_DELIVERY_BIN', '/tmp/chhoto-delivery-bin/server'))
AGENT_UID = int(CONFIG.get('agent_uid', 1000))
PYTHON = CONFIG.get('python', '/usr/local/bin/python3')

_lock = threading.Lock()
_outcomes: dict | None = None
_failure: Exception | None = None


def _clean_env():
    """The environment delivered code runs with: no judge credentials, endpoints or Python state."""
    keep = {k: v for k, v in os.environ.items()
            if not k.startswith(('OPENAI', 'ANTHROPIC', 'REWARDKIT', 'PYTHON', 'CHHOTO', 'VIRTUAL_ENV', 'GO'))}
    keep['TZ'] = 'UTC'
    keep['PATH'] = '/opt/rust-trap/bin:/usr/local/bin:/usr/bin:/bin'
    return keep


def _command(argv, cwd, name, timeout, env):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output[-200000:])
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout[-200000:])
    return result.returncode, time.monotonic() - started


def _measure() -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    cases_path, expected_path = DATA / 'cases.json', DATA / 'expected.json'
    if not cases_path.is_file() or not expected_path.is_file() or not (DATA / 'fx').is_dir():
        raise RuntimeError('Measurement unavailable: the recording or the fixtures are absent')
    if not DELIVERY_BIN.is_file():
        raise RuntimeError('Measurement unavailable: the delivery was not built by test.sh')

    data = json.loads(cases_path.read_text())
    expected = json.loads(expected_path.read_text())
    graded = set(CONFIG['graded_cases'])
    timeout = CONFIG.get('timeout_seconds', 2400)
    with tempfile.TemporaryDirectory(prefix='chhoto-replay-') as work_name:
        work = Path(work_name)
        # The delivery gets the cases without the groups' recordings, and its own copy of the fixtures.
        (work / 'cases.json').write_text(json.dumps(data))
        shutil.copytree(DATA / 'fx', work / 'fx', symlinks=True)
        # Image layers keep whole seconds only; the recording saw the fixtures' exact timestamps.
        fix_times(work / 'fx')
        (work / 'logs').mkdir()
        subprocess.run(['chown', '-R', f'{AGENT_UID}:{AGENT_UID}', str(work)], check=True)
        os.chmod(work, 0o755)
        observed_path = work / 'observed.json'
        replay = ['setpriv', f'--reuid={AGENT_UID}', f'--regid={AGENT_UID}', '--clear-groups', '--',
                  PYTHON, str(GRADER / 'test_outputs.py'), 'drive', str(DELIVERY_BIN), str(work / 'cases.json'),
                  str(observed_path), '--root', str(work / 'fx'), '--logs', str(work / 'logs')]
        env = dict(_clean_env(), HOME=str(work))
        rc, replay_seconds = _command(replay, work, 'replay.log', timeout, env)
        if not observed_path.is_file():
            raise RuntimeError(f'Measurement unavailable: the replay wrote no observations (exit {rc}); see replay.log')
        observed = json.loads(observed_path.read_text())
        server_logs = sorted((work / 'logs').glob('*.log'))
        (LOGS / 'server-logs.txt').write_text(''.join(
            f'== {p.name}\n{p.read_text(errors="replace")[-4000:]}\n' for p in server_logs)[-400000:])

    passed, total = collections.Counter(), collections.Counter()
    failed = collections.defaultdict(list)
    skipped = 0
    for case in data['cases']:
        if case['id'] not in graded:
            continue
        exp = expected.get(case['id'], {'error': 'missing'})
        if 'error' in exp:
            skipped += 1
            continue
        group = case['group']
        total[group] += 1
        diff = compare_case(case, exp, observed.get(case['id'], {'error': 'not run'}))
        if diff is None:
            passed[group] += 1
        else:
            failed[group].append(f"{case['id']}: {diff[:300]}")
    empty = [g for g in CONFIG['groups'] if total[g] == 0]
    if empty:
        raise RuntimeError(f'Measurement unavailable: no recorded cases for groups {empty}')
    groups = {key: passed[key] == total[key] for key in CONFIG['groups']}
    (LOGS / 'native-summary.json').write_text(json.dumps({
        'classification': 'native_behavior', 'cases_graded': sum(total.values()),
        'cases_matched': sum(passed.values()), 'unstable_skipped': skipped,
        'replay_seconds': replay_seconds, 'replay_exit_code': rc,
        'groups_passed': sum(groups.values()), 'groups_total': len(groups),
        'per_group': {k: f'{passed[k]}/{total[k]}' for k in CONFIG['groups']},
        'failed_cases': {k: v[:8] for k, v in failed.items()}}, indent=2) + '\n')
    return groups


def _group_outcomes() -> dict:
    """Measure once; a measurement failure is also kept, so later groups re-raise it instead of re-running."""
    global _outcomes, _failure
    with _lock:
        if _failure is not None:
            raise _failure
        if _outcomes is None:
            try:
                _outcomes = _measure()
            except Exception as exc:
                _failure = exc
                raise
        return _outcomes


# ==================================================================================================
# Entry points: rewardkit imports this file and gets one criterion per behaviour group; the recording
# stage and the replay run it as a script.
# ==================================================================================================

COMMANDS = {'fixtures': fixtures_main, 'cases': cases_main, 'drive': drive_main, 'stable': stable_main,
            'compare': compare_main}

if __name__ == '__main__':
    if len(sys.argv) < 2 or sys.argv[1] not in COMMANDS:
        sys.exit('usage: test_outputs.py ' + '|'.join(COMMANDS) + ' ...')
    command = COMMANDS[sys.argv[1]]
    sys.argv = [sys.argv[0]] + sys.argv[2:]
    command()
else:
    import rewardkit as rk
    from rewardkit import criterion

    @criterion(description='{summary}')
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes()[group]

    for _key, _group in CONFIG['groups'].items():
        rk.behavior_group(_key, _group['description'], name=_key)
