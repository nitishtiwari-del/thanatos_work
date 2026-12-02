'use strict';
// Portable routekit: the recorded matching surface without the Go runtime.
// JavaScript numbers are IEEE doubles with no integer wrapping and its String
// length is UTF-16, so Go's truncating division, uint16 wrap and byte width are
// each recovered by hand below.
const fs = require('fs');

const BUCKET_OFFSET = 11;
const BUCKET_COUNT = 7;

// bucket folds a possibly negative remainder into [0, BUCKET_COUNT). JS % keeps
// the dividend's sign, so the fold adds BUCKET_COUNT once, exactly as Go does.
function bucket(hashSeed) {
  let r = (hashSeed - BUCKET_OFFSET) % BUCKET_COUNT;
  if (r < 0) {
    r += BUCKET_COUNT;
  }
  return r;
}

// priority reproduces Go integer division, which truncates toward zero. JS '/'
// is floating point, so Math.trunc (not Math.floor) matches a negative Go result.
function priority(weight, span, total) {
  if (total === 0) {
    return 0;
  }
  return Math.trunc((weight * span) / total);
}

// countParams accumulates the wildcard count in a uint16, masking with 0xffff at
// every increment so more than 65535 wildcards wrap modulo 65536 as Go's uint16.
function countParams(pattern) {
  let n = 0;
  for (let i = 0; i < pattern.length; i++) {
    const c = pattern[i];
    if (c === ':' || c === '*') {
      n = (n + 1) & 0xffff;
    }
  }
  return n;
}

// width reports the UTF-8 byte length, which is what Go's len(string) returns.
function width(path) {
  return Buffer.byteLength(path, 'utf8');
}

// segments splits a path on '/', keeping interior and trailing empties so a
// trailing slash is observable, matching the Go source exactly.
function segments(path) {
  if (path === '') {
    return [];
  }
  const parts = [];
  let current = '';
  let started = false;
  for (let i = 0; i < path.length; i++) {
    if (path[i] === '/') {
      if (started) {
        parts.push(current);
      }
      current = '';
      started = true;
      continue;
    }
    current += path[i];
    started = true;
  }
  if (started) {
    parts.push(current);
  }
  return parts;
}

function matchPattern(pattern, path) {
  const pp = segments(pattern);
  const rp = segments(path);
  const params = [];
  let i = 0;
  while (i < pp.length) {
    const seg = pp[i];
    if (seg.length > 0 && seg[0] === '*') {
      let rest = '';
      for (let j = i; j < rp.length; j++) {
        if (j > i) {
          rest += '/';
        }
        rest += rp[j];
      }
      params.push({ key: seg.slice(1), value: rest });
      return { params: params, ok: true };
    }
    if (i >= rp.length) {
      return { params: null, ok: false };
    }
    if (seg.length > 0 && seg[0] === ':') {
      if (rp[i] === '') {
        return { params: null, ok: false };
      }
      params.push({ key: seg.slice(1), value: rp[i] });
      i += 1;
      continue;
    }
    if (seg !== rp[i]) {
      return { params: null, ok: false };
    }
    i += 1;
  }
  if (i !== rp.length) {
    return { params: null, ok: false };
  }
  return { params: params, ok: true };
}

function validPattern(pattern) {
  for (const seg of segments(pattern)) {
    if (seg.length === 0) {
      continue;
    }
    if (seg[0] === ':' || seg[0] === '*') {
      if (seg.length === 1) {
        return false;
      }
      for (let k = 1; k < seg.length; k++) {
        if (seg[k] === ':' || seg[k] === '*') {
          return false;
        }
      }
    }
  }
  return true;
}

// Tree keeps patterns in a Map, which preserves insertion order, so the dumped
// route order is registration order without an auxiliary slice.
class Tree {
  constructor() {
    this.routes = new Map();
  }
  add(pattern) {
    if (!validPattern(pattern)) {
      return false;
    }
    if (this.routes.has(pattern)) {
      return false;
    }
    this.routes.set(pattern, true);
    return true;
  }
  order() {
    return [...this.routes.keys()];
  }
  lookup(path) {
    for (const pattern of this.routes.keys()) {
      const m = matchPattern(pattern, path);
      if (m.ok) {
        return { pattern: pattern, params: m.params, redirect: false, found: true };
      }
    }
    let alt;
    if (path.length > 1 && path[path.length - 1] === '/') {
      alt = path.slice(0, path.length - 1);
    } else {
      alt = path + '/';
    }
    for (const pattern of this.routes.keys()) {
      const m = matchPattern(pattern, alt);
      if (m.ok) {
        return { pattern: pattern, params: [], redirect: true, found: true };
      }
    }
    return { found: false };
  }
}

function parseArgs(argv) {
  const opts = { table: '', command: '', rest: [] };
  let i = 0;
  while (i < argv.length) {
    const token = argv[i];
    if (token === '--table') {
      i += 1;
      if (i >= argv.length) {
        return null;
      }
      opts.table = argv[i];
    } else if (token.startsWith('--')) {
      return null;
    } else if (opts.command === '') {
      opts.command = token;
    } else {
      opts.rest.push(token);
    }
    i += 1;
  }
  const known = ['match', 'routes', 'bucket', 'priority', 'width', 'params'];
  if (!known.includes(opts.command)) {
    return null;
  }
  return opts;
}

function readPatterns(opts) {
  let payload;
  if (opts.table !== '') {
    try {
      payload = fs.readFileSync(opts.table, 'utf8');
    } catch (err) {
      process.stderr.write('routekit: cannot read ' + opts.table + '\n');
      return null;
    }
  } else {
    try {
      payload = fs.readFileSync(0, 'utf8');
    } catch (err) {
      payload = '';
    }
  }
  const patterns = [];
  for (const raw of payload.split('\n')) {
    const line = raw.trim();
    if (line === '') {
      continue;
    }
    patterns.push(line);
  }
  return patterns;
}

function buildTree(patterns) {
  const tree = new Tree();
  for (let idx = 0; idx < patterns.length; idx++) {
    if (!tree.add(patterns[idx])) {
      return { tree: null, bad: idx + 1 };
    }
  }
  return { tree: tree, bad: 0 };
}

function marshalMatch(m) {
  let out = '{"pattern":' + JSON.stringify(m.pattern) + ',"params":[';
  for (let i = 0; i < m.params.length; i++) {
    if (i > 0) {
      out += ',';
    }
    out += '{"key":' + JSON.stringify(m.params[i].key)
      + ',"value":' + JSON.stringify(m.params[i].value) + '}';
  }
  out += '],"redirect":' + (m.redirect ? 'true' : 'false') + '}';
  return out;
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  if (opts === null) {
    return 2;
  }

  if (opts.command === 'bucket') {
    if (opts.rest.length < 1) {
      return 2;
    }
    const seed = Number.parseInt(opts.rest[0], 10);
    if (!Number.isFinite(seed)) {
      return 2;
    }
    process.stdout.write(String(bucket(seed)) + '\n');
    return 0;
  }
  if (opts.command === 'priority') {
    if (opts.rest.length < 3) {
      return 2;
    }
    const weight = Number.parseInt(opts.rest[0], 10);
    const span = Number.parseInt(opts.rest[1], 10);
    const total = Number.parseInt(opts.rest[2], 10);
    if (!Number.isFinite(weight) || !Number.isFinite(span) || !Number.isFinite(total)) {
      return 2;
    }
    process.stdout.write(String(priority(weight, span, total)) + '\n');
    return 0;
  }
  if (opts.command === 'width') {
    if (opts.rest.length < 1) {
      return 2;
    }
    process.stdout.write(String(width(opts.rest[0])) + '\n');
    return 0;
  }
  if (opts.command === 'params') {
    if (opts.rest.length < 1) {
      return 2;
    }
    process.stdout.write(String(countParams(opts.rest[0])) + '\n');
    return 0;
  }

  const patterns = readPatterns(opts);
  if (patterns === null) {
    return 4;
  }
  const built = buildTree(patterns);
  if (built.bad !== 0) {
    process.stderr.write('routekit: malformed route table at pattern ' + built.bad + '\n');
    return 3;
  }

  if (opts.command === 'routes') {
    process.stdout.write(JSON.stringify(built.tree.order()) + '\n');
    return 0;
  }

  if (opts.rest.length < 1) {
    return 2;
  }
  const match = built.tree.lookup(opts.rest[0]);
  if (!match.found) {
    process.stdout.write('null\n');
    return 0;
  }
  process.stdout.write(marshalMatch(match) + '\n');
  return 0;
}

process.exit(main());
