// Command line front door for apireplay, standing in for the Express 4 server.
//
// It reads a request stream (one JSON request object per non-blank line),
// replays each against a single shared store, and prints one response line per
// request followed by a final persisted-state line. The response line is the
// status, a space, and the compact-JSON body; a 405 would also carry its Allow
// set, but Express 4 never emits one here.
//
// Exit contract:
//     0  the stream replayed (individual requests may carry 4xx responses)
//     2  usage error (unknown flag, unknown subcommand)
//     3  a request line is not a JSON object; stderr names the one-based line
//     4  input path could not be read

'use strict';

const fs = require('fs');

const application = require('../src/app');

function parseArgs(argv) {
  const opts = { base: '', format: 'line', command: '', paths: [] };
  let index = 0;
  while (index < argv.length) {
    const token = argv[index];
    if (token === '--base') {
      index += 1;
      if (index >= argv.length) {
        process.exit(2);
      }
      opts.base = argv[index];
    } else if (token === '--format') {
      index += 1;
      if (index >= argv.length || (argv[index] !== 'line' && argv[index] !== 'json')) {
        process.exit(2);
      }
      opts.format = argv[index];
    } else if (token.indexOf('-') === 0) {
      process.exit(2);
    } else if (opts.command === '') {
      opts.command = token;
    } else {
      opts.paths.push(token);
    }
    index += 1;
  }
  if (opts.command !== 'replay' && opts.command !== 'routes') {
    process.exit(2);
  }
  return opts;
}

function readInput(paths) {
  if (paths.length > 0) {
    const chunks = [];
    for (const path of paths) {
      try {
        chunks.push(fs.readFileSync(path, 'utf8'));
      } catch (err) {
        process.stderr.write('apireplay: cannot read ' + path + '\n');
        process.exit(4);
      }
    }
    return chunks.join('');
  }
  try {
    return fs.readFileSync(0, 'utf8');
  } catch (err) {
    return '';
  }
}

function parseRequests(payload, base) {
  const requests = [];
  const lines = payload.split('\n');
  for (let offset = 0; offset < lines.length; offset += 1) {
    const raw = lines[offset];
    if (raw.trim().length === 0) {
      continue;
    }
    let decoded;
    try {
      decoded = JSON.parse(raw);
    } catch (err) {
      process.stderr.write(
        'apireplay: malformed request at line ' + (offset + 1) + ': request line is not valid json\n'
      );
      process.exit(3);
    }
    if (decoded === null || typeof decoded !== 'object' || Array.isArray(decoded)) {
      process.stderr.write(
        'apireplay: malformed request at line ' + (offset + 1) + ': request line is not an object\n'
      );
      process.exit(3);
    }
    const method = String(decoded.method === undefined ? 'GET' : decoded.method);
    const path = base + String(decoded.path === undefined ? '/' : decoded.path);
    const query = decoded.query === undefined ? {} : decoded.query;
    const body = decoded.body === undefined ? {} : decoded.body;
    requests.push({ method, path, query, body });
  }
  return requests;
}

function render(response, fmt) {
  const body = JSON.stringify(response.body);
  if (fmt === 'json') {
    const envelope = { status: response.status, body: response.body };
    if (response.allow !== null) {
      envelope.allow = response.allow;
    }
    return JSON.stringify(envelope);
  }
  let line = String(response.status) + ' ' + body;
  if (response.allow !== null) {
    line += ' allow=' + response.allow;
  }
  return line;
}

function main() {
  const argv = process.argv.slice(2);
  const opts = parseArgs(argv);

  if (opts.command === 'routes') {
    const names = Object.keys(application.ROUTES).sort();
    process.stdout.write(names.length > 0 ? names.join('\n') + '\n' : '');
    return;
  }

  const payload = readInput(opts.paths);
  const requests = parseRequests(payload, opts.base);

  const store = new application.Store();
  const out = [];
  for (const request of requests) {
    const query = request.query && typeof request.query === 'object' && !Array.isArray(request.query)
      ? request.query
      : {};
    if (request.body === null || typeof request.body !== 'object' || Array.isArray(request.body)) {
      out.push(render(new application.Response(400, { code: 400, message: 'JSON parse error.' }), opts.format));
      continue;
    }
    const response = application.dispatch(store, request.method, request.path, query, request.body);
    out.push(render(response, opts.format));
  }

  out.push('persisted=' + String(store.count()));
  process.stdout.write(out.length > 0 ? out.join('\n') + '\n' : '');
}

main();
