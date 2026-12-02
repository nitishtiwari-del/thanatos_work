// Command line front door for gotchain, standing in for the got v11.8.2 client
// carried across the Node 10 -> 14 -> 18 -> 20 runtime chain.
//
// It reads a request-plan stream (one JSON plan object per non-blank line),
// carries each plan through the full chain, and prints one observable line per
// plan followed by a final ledger line. The observable line is the terminal
// composed authority, the resolved address order, and the retry backoff; the
// ledger line is the composed terminal state after the FULL sequence.
//
// Exit contract:
//     0  the stream replayed (a deprecated option warns on stderr, still exits 0)
//     2  usage error (unknown flag, unknown subcommand) or a malformed plan line
//     3  a plan requests an option REMOVED at the terminal link; stderr names it
//     4  input path could not be read

'use strict';

const fs = require('fs');

const { applyChain } = require('../src/chain');
const { resolveAddresses, normalizeAuthority } = require('../src/resolve');
const { lowercaseHeaders } = require('../src/headers');
const { backoffString } = require('../src/retry');

// Options the terminal link (Node 20) no longer accepts. Requesting one is a
// REMOVAL, not a deprecation, and exits 3.
const REMOVED_AT_TERMINAL = { rejectUnauthorizedFalse: true };

function parseArgs(argv) {
  const opts = { format: 'line', command: '', paths: [] };
  let index = 0;
  while (index < argv.length) {
    const token = argv[index];
    if (token === '--format') {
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
  if (opts.command !== 'replay' && opts.command !== 'chain') {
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
        process.stderr.write('gotchain: cannot read ' + path + '\n');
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

function parsePlans(payload) {
  const plans = [];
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
        'gotchain: malformed plan at line ' + (offset + 1) + ': plan line is not valid json\n'
      );
      process.exit(2);
    }
    if (decoded === null || typeof decoded !== 'object' || Array.isArray(decoded)) {
      process.stderr.write(
        'gotchain: malformed plan at line ' + (offset + 1) + ': plan line is not an object\n'
      );
      process.exit(2);
    }
    plans.push(decoded);
  }
  return plans;
}

// Build the terminal observable for one plan. Returns the observable object or a
// removal marker when the plan requests an option removed at the terminal link.
function observe(plan) {
  const state = applyChain(plan);

  for (const key of Object.keys(plan)) {
    if (Object.prototype.hasOwnProperty.call(REMOVED_AT_TERMINAL, key)) {
      return { removed: key };
    }
  }

  const scheme = plan.scheme === undefined ? 'https:' : String(plan.scheme);
  const host = plan.host === undefined ? 'EXAMPLE.com' : String(plan.host);
  const port = plan.port === undefined ? DEFAULT_PORT_FOR(scheme) : Number(plan.port);
  const authority = normalizeAuthority(scheme, host, port, state.whatwg);

  const addresses = Array.isArray(plan.addresses) ? plan.addresses.map(String) : [];
  const resolved = resolveAddresses(addresses, state.verbatim);

  const headerPairs = Array.isArray(plan.headers) ? plan.headers : [];
  const headers = lowercaseHeaders(headerPairs);

  const attempt = plan.attempt === undefined ? 1 : Number(plan.attempt);
  const backoff = backoffString(attempt);

  return {
    authority,
    resolved,
    headers,
    backoff,
    verbatim: state.verbatim,
    deprecations: state.deprecations,
    ledger: state.ledger,
  };
}

function DEFAULT_PORT_FOR(scheme) {
  if (scheme === 'http:') {
    return 80;
  }
  return 443;
}

// Render the observable as the line format: the terminal authority, the resolved
// order joined by commas, the lowercased headers joined by commas as name=value,
// and the backoff. A deprecation is not part of the line; it goes to stderr.
function renderLine(obs) {
  const headerText = obs.headers.map((h) => h[0] + '=' + h[1]).join(',');
  return (
    'authority=' + obs.authority
    + ' resolved=' + obs.resolved.join(',')
    + ' headers=' + headerText
    + ' backoff=' + obs.backoff
  );
}

function main() {
  const argv = process.argv.slice(2);
  const opts = parseArgs(argv);

  if (opts.command === 'chain') {
    process.stdout.write('10,14,18,20\n');
    return;
  }

  const payload = readInput(opts.paths);
  const plans = parsePlans(payload);

  const out = [];
  let lastLedger = null;
  for (const plan of plans) {
    const obs = observe(plan);
    if (obs.removed !== undefined) {
      process.stderr.write('gotchain: option removed at terminal link: ' + obs.removed + '\n');
      process.exit(3);
    }
    for (const dep of obs.deprecations) {
      process.stderr.write('gotchain: deprecated option honoured: ' + dep + '\n');
    }
    if (opts.format === 'json') {
      out.push(JSON.stringify({
        authority: obs.authority,
        resolved: obs.resolved,
        headers: obs.headers,
        backoff: obs.backoff,
      }));
    } else {
      out.push(renderLine(obs));
    }
    lastLedger = obs.ledger;
  }

  const ledgerText = lastLedger === null ? 'none' : lastLedger.join('|');
  out.push('ledger=' + ledgerText);
  process.stdout.write(out.length > 0 ? out.join('\n') + '\n' : '');
}

main();
