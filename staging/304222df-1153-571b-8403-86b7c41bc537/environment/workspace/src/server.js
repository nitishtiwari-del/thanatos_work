// Express application front door for userapi.
//
// The verifier denies the network, so the app is driven from argv + stdin rather
// than bound to a socket; the status line, canonical headers, body, and the
// audit write-back are what a live Express request would produce under the
// Mocha-era wiring.
//
// Exit contract: 0 success, 2 usage, 3 malformed/empty descriptor.
'use strict';

const fs = require('fs');
const audit = require('./middleware/audit');
const users = require('./routes/users');

const USAGE = 'usage: run_userapi.sh <handle|dump>';

function readStdin() {
  try {
    return fs.readFileSync(0, 'utf8');
  } catch (err) {
    return '';
  }
}

function render(resp) {
  const lines = ['status ' + resp.status, 'header Content-Type text/plain'];
  if (resp.location !== null) {
    lines.push('header Location ' + resp.location);
  }
  if (resp.allow !== null) {
    lines.push('header Allow ' + resp.allow);
  }
  if (resp.status >= 400 && resp.status < 500) {
    lines.push('header X-Envelope-Version 1');
  }
  lines.push('body ' + resp.body);
  return lines.join('\n') + '\n';
}

function doHandle() {
  const data = readStdin();
  let req;
  try {
    req = JSON.parse(data);
  } catch (err) {
    process.stderr.write('error: malformed request\n');
    return 3;
  }
  if (req === null || typeof req !== 'object' || Array.isArray(req)
      || !Object.prototype.hasOwnProperty.call(req, 'method')
      || !Object.prototype.hasOwnProperty.call(req, 'path')) {
    process.stderr.write('error: malformed request\n');
    return 3;
  }
  const state = audit.load();
  const method = req.method;
  const path = req.path;
  const body = req.body === undefined ? null : req.body;
  const key = Object.prototype.hasOwnProperty.call(req, 'idempotencyKey') ? req.idempotencyKey : null;

  // Idempotency replay short-circuits before the handler: a known key returns the
  // stored response verbatim and writes no new record and no new audit entry.
  if (key !== null && Object.prototype.hasOwnProperty.call(state.seen, String(key))) {
    const stored = state.seen[String(key)];
    process.stdout.write(render(stored));
    return 0;
  }

  const out = users.dispatch(state, method, path, body);
  const resp = out[0];
  const audited = out[1];
  if (audited) {
    audit.addAudit(state, method, users.normalize(path), resp.status);
    if (key !== null) {
      state.seen[String(key)] = resp;
    }
    audit.commit(state);
  }
  process.stdout.write(render(resp));
  return 0;
}

function doDump() {
  const state = audit.load();
  const lines = ['users'];
  const ids = Object.keys(state.records).map(Number).sort(function (a, b) { return a - b; });
  for (let i = 0; i < ids.length; i++) {
    lines.push(users.renderRecord(ids[i], state.records[String(ids[i])]));
  }
  lines.push('audit');
  for (let i = 0; i < state.audit.length; i++) {
    const e = state.audit[i];
    lines.push('audit ' + (i + 1) + ' method=' + e.method + ' path=' + e.path
      + ' status=' + e.status + ' createdAt=' + e.createdAt);
  }
  process.stdout.write(lines.join('\n') + '\n');
  return 0;
}

function main() {
  const argv = process.argv.slice(2);
  if (argv.length === 0) {
    process.stderr.write(USAGE + '\n');
    return 2;
  }
  const command = argv[0];
  if (command === 'handle') {
    return doHandle();
  }
  if (command === 'dump') {
    return doDump();
  }
  process.stderr.write('unknown subcommand ' + command + '\n');
  process.stderr.write(USAGE + '\n');
  return 2;
}

process.exit(main());
