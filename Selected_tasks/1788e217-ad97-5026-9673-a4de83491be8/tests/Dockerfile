# Verifier image for picomatch JavaScript -> Rust (Harbor 0.24 separate verifier). Harbor builds it from tests/
# because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The first stages repeat environment/Dockerfile, so this image builds from public sources alone. Keep them in sync
# with environment/Dockerfile. The agent never runs here: Harbor uploads the agent's /workspace after the agent
# finishes ([[artifacts]]).

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/micromatch/picomatch.git
ARG COMMIT=9fab7bf61913ea334c4203ed321c426cfde44a42
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the library at the base commit (it has no runtime dependencies and needs no build)
# and the reference picomatch command, the front end the instruction defines, source in /opt/reference/cli.js.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS original
COPY --from=source /src/ /build/picomatch/
RUN set -eux; \
    mkdir -p /opt/reference/picomatch /opt/reference/bin /opt/node/bin; \
    cd /build/picomatch; \
    cp -r lib index.js posix.js package.json LICENSE /opt/reference/picomatch/; \
    cp /usr/local/bin/node /opt/node/bin/node
COPY <<'PICO_SHIM' /opt/reference/cli.js
// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.
//
// Reference command for the picomatch Rust port: picomatch at the task's base commit (the library in ./picomatch)
// behind one command-line front end. It is the specification of the `picomatch` command.
//
// The command takes no arguments. It reads standard input as UTF-8 text and splits it at every "\n" into lines. Every
// line that is not empty is one request, a JSON value parsed with JSON.parse; empty lines are skipped. For each
// request, in order, it writes exactly one line to standard output: JSON.stringify of the response object followed by
// "\n". Nothing is written to standard error. The exit status is 0 when every request succeeded and 1 when at least
// one response was an error. Any command-line argument is a usage error: the usage text on standard error, nothing on
// standard output, exit status 2.
//
// A request is a JSON object with these members (any other member is ignored; an absent member is undefined):
//   op        one of the operations below
//   options   an object of picomatch options, see buildOptions
//   events    when truthy, the response of isMatch and match also carries "events", see buildOptions
//
//   {"op":"isMatch","patterns":P,"inputs":[...]}  one matcher, picomatch(P, options), called on each input in turn:
//                                                 {"results":[true|false,...]}
//   {"op":"match","patterns":P,"inputs":[...]}    the same matcher called with returnObject: "results" holds for each
//                                                 input what describe() below makes of the result object
//   {"op":"test","glob":G,"inputs":[...]}         one regex from picomatch.makeRe(G, options), then for each input
//                                                 picomatch.test(input, regex, options, { glob: G, posix: windows }):
//                                                 {"results":[{"isMatch":...,"output":...,"match":...},...]}
//   {"op":"matchBase","glob":G,"input":S}         {"result":picomatch.matchBase(S, G, options)}
//   {"op":"scan","input":S}                       the object picomatch.scan(S, options) returns, as it is
//   {"op":"parse","pattern":P}                    what publicState() below keeps of picomatch.parse(P, options)
//   {"op":"toRegex","source":S,"inputs":[...]}    one regex from picomatch.toRegex(S, options), then regex.exec(input)
//                                                 for each input: {"results":[EXEC,...]}, EXEC as in describe()
//
// Patterns may be strings or (nested) arrays of strings, exactly as the library takes them. What the regular
// expression source looks like is not part of the contract: no response carries it, only what it matches and captures.
//
// Errors: {"error":{"name":NAME,"message":MESSAGE}}, NAME and MESSAGE of the thrown error, which is a JSON.parse
// SyntaxError for a line that is not JSON, one of the front end's RequestErrors below, or whatever the library (or the
// JavaScript runtime under it) threw.

const { readSync } = require('node:fs');
const picomatch = require('./picomatch');

const USAGE = 'usage: picomatch < requests.jsonl\n'
  + '\n'
  + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
  + 'Requests: {"op":"isMatch","patterns":P,"inputs":[...]}, {"op":"match","patterns":P,"inputs":[...]},\n'
  + '          {"op":"test","glob":G,"inputs":[...]}, {"op":"matchBase","glob":G,"input":S},\n'
  + '          {"op":"scan","input":S}, {"op":"parse","pattern":P}, {"op":"toRegex","source":S,"inputs":[...]}\n'
  + 'with optional "options" and "events".\n';

const isObject = (value) => value !== null && typeof value === 'object' && !Array.isArray(value);

class RequestError extends Error {
  constructor(message) {
    super(message);
    this.name = 'RequestError';
  }
}

// The options handed to the library as they are, with the library's own JavaScript truthiness and comparisons.
const PLAIN_OPTIONS = [
  'basename', 'bash', 'capture', 'contains', 'dot', 'fastpaths', 'flags', 'ignore', 'keepQuotes', 'literalBrackets',
  'matchBase', 'maxExtglobRecursion', 'maxLength', 'nobrace', 'nobracket', 'nocase', 'noext', 'noextglob',
  'noglobstar', 'nonegate', 'noparen', 'parts', 'posix', 'prepend', 'regex', 'scanToEnd', 'strictBrackets',
  'strictSlashes', 'tokens', 'unescape', 'windows'
];

// The two function-valued options are chosen by name.
const FORMATS = {
  __proto__: null,
  slashes: (str) => str.replace(/\\/g, '/').replace(/^\.\//, ''),
  lower: (str) => str.toLowerCase()
};

const EXPAND_RANGES = {
  __proto__: null,
  group: (a, b) => `([${a}-${b}])`,
  alternate: (a, b) => `(${a}|${b})`
};

// picomatch options from the request's "options" member; undefined when it is absent. Any other member is ignored
// ("debug", which puts regular expression source into error messages, among them). With "events", onResult, onIgnore
// and onMatch each append [KIND, INPUT, ISMATCH, OUTPUT] to the list, with KIND "result", "ignore" or "match".
function buildOptions(spec, events) {
  if (spec === undefined && events === undefined) {
    return undefined;
  }
  if (spec !== undefined && !isObject(spec)) {
    throw new RequestError('options must be an object');
  }
  const options = {};
  if (spec !== undefined) {
    for (const key of PLAIN_OPTIONS) {
      if (Object.hasOwn(spec, key)) {
        options[key] = spec[key];
      }
    }
    if (Object.hasOwn(spec, 'format')) {
      options.format = FORMATS[spec.format];
      if (options.format === undefined) {
        throw new RequestError('format must be "slashes" or "lower"');
      }
    }
    if (Object.hasOwn(spec, 'expandRange')) {
      options.expandRange = EXPAND_RANGES[spec.expandRange];
      if (options.expandRange === undefined) {
        throw new RequestError('expandRange must be "group" or "alternate"');
      }
    }
  }
  if (events !== undefined) {
    const log = (kind) => (result) => events.push([kind, result.input, result.isMatch, result.output]);
    options.onResult = log('result');
    options.onIgnore = log('ignore');
    options.onMatch = log('match');
  }
  return options;
}

// RegExp.prototype.exec's array as {"captures":[...],"index":N} plus "groups" when the pattern has named groups; a
// capture that took no part is null. Anything else (null, true, false) stays as it is.
function describeMatch(match) {
  if (!Array.isArray(match)) {
    return match;
  }
  const out = { captures: Array.from(match), index: match.index };
  if (match.groups !== undefined) {
    out.groups = { ...match.groups };
  }
  return out;
}

// One result of a matcher called with returnObject: the three members of the result object that do not expose the
// compiled regular expression. A matcher built from an array of patterns ignores returnObject and answers a boolean.
function describe(result) {
  if (!isObject(result)) {
    return result;
  }
  return { isMatch: result.isMatch, output: result.output, match: describeMatch(result.match) };
}

// The picomatch.parse state without the regular expression source: every token's type and value (not its output), and
// a bracket token's type alone, since the value of a closed bracket is regular expression source too.
function publicState(state) {
  const out = {};
  for (const [key, value] of Object.entries(state)) {
    if (key === 'output' || typeof value === 'function') {
      continue;
    }
    out[key] = key === 'tokens'
      ? value.map((token) => (token.type === 'bracket' ? { type: token.type } : { type: token.type, value: token.value }))
      : value;
  }
  return out;
}

function inputList(request) {
  if (!Array.isArray(request.inputs)) {
    throw new RequestError('inputs must be an array');
  }
  return request.inputs;
}

function stringMember(request, name) {
  if (typeof request[name] !== 'string') {
    throw new RequestError(`${name} must be a string`);
  }
  return request[name];
}

function withEvents(response, events) {
  return events === undefined ? response : { ...response, events };
}

function handle(request) {
  if (!isObject(request)) {
    throw new RequestError('a request must be a JSON object');
  }
  const events = request.events ? [] : undefined;
  const options = buildOptions(request.options, events);
  switch (request.op) {
    case 'isMatch': {
      const inputs = inputList(request);
      const matcher = picomatch(request.patterns, options);
      return withEvents({ results: inputs.map((input) => matcher(input)) }, events);
    }
    case 'match': {
      const inputs = inputList(request);
      const matcher = picomatch(request.patterns, options);
      return withEvents({ results: inputs.map((input) => describe(matcher(input, true))) }, events);
    }
    case 'test': {
      const inputs = inputList(request);
      const regex = picomatch.makeRe(request.glob, options);
      const context = { glob: request.glob, posix: options === undefined ? undefined : options.windows };
      return {
        results: inputs.map((input) => {
          const { isMatch, output, match } = picomatch.test(input, regex, options, context);
          return { isMatch, output, match: describeMatch(match) };
        })
      };
    }
    case 'matchBase':
      return { result: picomatch.matchBase(stringMember(request, 'input'), request.glob, options) };
    case 'scan':
      return picomatch.scan(stringMember(request, 'input'), options);
    case 'parse': {
      const state = picomatch.parse(request.pattern, options);
      return Array.isArray(state) ? { states: state.map(publicState) } : publicState(state);
    }
    case 'toRegex': {
      const inputs = inputList(request);
      const regex = picomatch.toRegex(stringMember(request, 'source'), options);
      return { results: inputs.map((input) => describeMatch(regex.exec(stringMember({ input }, 'input')))) };
    }
    default:
      throw new RequestError(`unknown op: ${JSON.stringify(request.op)}`);
  }
}

// All of standard input, decoded as UTF-8 (a pipe may be non-blocking: wait for it rather than fail).
function readInput() {
  const chunks = [];
  const buffer = Buffer.alloc(1 << 16);
  const pause = new Int32Array(new SharedArrayBuffer(4));
  for (;;) {
    let count;
    try {
      count = readSync(0, buffer, 0, buffer.length, null);
    } catch (error) {
      if (error.code === 'EAGAIN') {
        Atomics.wait(pause, 0, 0, 5);
        continue;
      }
      if (error.code === 'EOF') {
        break;
      }
      throw error;
    }
    if (count === 0) {
      break;
    }
    chunks.push(Buffer.from(buffer.subarray(0, count)));
  }
  return Buffer.concat(chunks).toString('utf8');
}

function main() {
  if (process.argv.length > 2) {
    process.stderr.write(USAGE);
    process.exitCode = 2;
    return;
  }
  const input = readInput();
  let failed = false;
  const output = [];
  for (const line of input.split('\n')) {
    if (line === '') {
      continue;
    }
    try {
      output.push(JSON.stringify(handle(JSON.parse(line))));
    } catch (error) {
      failed = true;
      output.push(JSON.stringify({ error: { name: error.name, message: error.message } }));
    }
  }
  process.stdout.write(output.map((line) => `${line}\n`).join(''));
  process.exitCode = failed ? 1 : 0;
}

main();
PICO_SHIM
COPY <<'EOF' /opt/reference/bin/picomatch
#!/bin/sh
# The reference picomatch command: picomatch at the base commit behind the front end in ../cli.js.
exec /opt/node/bin/node "$(dirname "$(readlink -f "$0")")/../cli.js" "$@"
EOF
RUN set -eux; \
    chmod 755 /opt/reference/bin/picomatch; \
    test "$(printf '{"op":"isMatch","patterns":"*.js","inputs":["a.js"]}\n' | /opt/reference/bin/picomatch)" = '{"results":[true]}'

# The crates the instruction allows, for offline builds: exact versions from this lock file.
FROM rust:1.96-bookworm@sha256:a339861ae23e9abb272cea45dfafde21760d2ce6577a70f8a926153677902663 AS crates
COPY <<'EOF' /build/crates/Cargo.toml
[package]
name = "offline-crates"
version = "0.0.0"
edition = "2021"

[dependencies]
clap = { version = "4", features = ["derive"] }
fancy-regex = "0.20"
serde = { version = "1", features = ["derive"] }
serde_json = "1"
EOF
COPY <<'EOF' /build/crates/Cargo.lock
# This file is automatically @generated by Cargo.
# It is not intended for manual editing.
version = 4

[[package]]
name = "aho-corasick"
version = "1.1.5"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "c982642fa9e8606056828ee9a8505737230110bb1099153c79efe865c59d12ba"
dependencies = [
 "memchr",
]

[[package]]
name = "anstream"
version = "1.0.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "824a212faf96e9acacdbd09febd34438f8f711fb84e09a8916013cd7815ca28d"
dependencies = [
 "anstyle",
 "anstyle-parse",
 "anstyle-query",
 "anstyle-wincon",
 "colorchoice",
 "is_terminal_polyfill",
 "utf8parse",
]

[[package]]
name = "anstyle"
version = "1.0.14"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "940b3a0ca603d1eade50a4846a2afffd5ef57a9feac2c0e2ec2e14f9ead76000"

[[package]]
name = "anstyle-parse"
version = "1.0.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "52ce7f38b242319f7cabaa6813055467063ecdc9d355bbb4ce0c68908cd8130e"
dependencies = [
 "utf8parse",
]

[[package]]
name = "anstyle-query"
version = "1.1.5"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "40c48f72fd53cd289104fc64099abca73db4166ad86ea0b4341abe65af83dadc"
dependencies = [
 "windows-sys",
]

[[package]]
name = "anstyle-wincon"
version = "3.0.11"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "291e6a250ff86cd4a820112fb8898808a366d8f9f58ce16d1f538353ad55747d"
dependencies = [
 "anstyle",
 "once_cell_polyfill",
 "windows-sys",
]

[[package]]
name = "bit-set"
version = "0.8.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "08807e080ed7f9d5433fa9b275196cfc35414f66a0c79d864dc51a0d825231a3"
dependencies = [
 "bit-vec",
]

[[package]]
name = "bit-vec"
version = "0.8.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "5e764a1d40d510daf35e07be9eb06e75770908c27d411ee6c92109c9840eaaf7"

[[package]]
name = "clap"
version = "4.6.7"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "aa8876b300ab35ba921adea3dfd70157a46249b33f95c9084ae5709785478946"
dependencies = [
 "clap_builder",
 "clap_derive",
]

[[package]]
name = "clap_builder"
version = "4.6.7"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "ec0797fb7aeb1406c84efac526901f7ec3ead2124f946b494e72879d4b54704d"
dependencies = [
 "anstream",
 "anstyle",
 "clap_lex",
 "strsim",
]

[[package]]
name = "clap_derive"
version = "4.6.7"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "f9c751b79415d4e559e3d1fcf128e09e720eb673a06d26cf6f392d37d75b66e0"
dependencies = [
 "heck",
 "proc-macro2",
 "quote",
 "syn",
]

[[package]]
name = "clap_lex"
version = "1.1.1"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "1c133bc6a41be0d194c306b5506d15e6feeea7b1d6604bd3f8310dfb2ca96486"

[[package]]
name = "colorchoice"
version = "1.0.5"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "1d07550c9036bf2ae0c684c4297d503f838287c83c53686d05370d0e139ae570"

[[package]]
name = "fancy-regex"
version = "0.20.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "20ed7f62ce0ae0da1a8b93c3c7104ab7e0760a74491e097c701fff966e945390"
dependencies = [
 "bit-set",
 "regex-automata",
 "regex-syntax",
]

[[package]]
name = "heck"
version = "0.5.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "2304e00983f87ffb38b55b444b5e3b60a884b5d30c0fca7d82fe33449bbe55ea"

[[package]]
name = "is_terminal_polyfill"
version = "1.70.2"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "a6cb138bb79a146c1bd460005623e142ef0181e3d0219cb493e02f7d08a35695"

[[package]]
name = "itoa"
version = "1.0.18"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "8f42a60cbdf9a97f5d2305f08a87dc4e09308d1276d28c869c684d7777685682"

[[package]]
name = "memchr"
version = "2.8.3"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "cf8baf1c55e62ffcace7a9f06f4bd9cd3f0c4beb022d3b367256b91b87513d98"

[[package]]
name = "offline-crates"
version = "0.0.0"
dependencies = [
 "clap",
 "fancy-regex",
 "serde",
 "serde_json",
]

[[package]]
name = "once_cell_polyfill"
version = "1.70.2"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "384b8ab6d37215f3c5301a95a4accb5d64aa607f1fcb26a11b5303878451b4fe"

[[package]]
name = "proc-macro2"
version = "1.0.107"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "985e7ec9bb745e6ce6535b544d84d6cd6f7ad8bd711c398938ae983b91a766d9"
dependencies = [
 "unicode-ident",
]

[[package]]
name = "quote"
version = "1.0.47"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "1fbf4db142a473a8d80c26bbf18454ed458bf8d26c8219c331daecfdbd079001"
dependencies = [
 "proc-macro2",
]

[[package]]
name = "regex-automata"
version = "0.4.18"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "ad8553b9b26413251cbf30e620595c7a41b3887f03da04579c0e6b0d6a06b4b2"
dependencies = [
 "aho-corasick",
 "memchr",
 "regex-syntax",
]

[[package]]
name = "regex-syntax"
version = "0.8.11"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "d6f6ff9a378485b298a5286656da665ba74413d36db0979633275d2e708145d4"

[[package]]
name = "serde"
version = "1.0.229"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "4148590afebada386688f18773da617792bf2ef03ffc1e4cbd2b1d45b023e0ba"
dependencies = [
 "serde_core",
 "serde_derive",
]

[[package]]
name = "serde_core"
version = "1.0.229"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "67dca2c9c51e58a4791a4b1ed58308b39c64224d349a935ab5039aa360942a48"
dependencies = [
 "serde_derive",
]

[[package]]
name = "serde_derive"
version = "1.0.229"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "e7a5d71263a5a7d47b41f6b3f06ba276f10cc18b0931f1799f710578e2309348"
dependencies = [
 "proc-macro2",
 "quote",
 "syn",
]

[[package]]
name = "serde_json"
version = "1.0.154"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "e7e9cc8b1b85264074fbcc02a88680c4096b1e47df8f739dceb03bf482f04bd6"
dependencies = [
 "itoa",
 "memchr",
 "serde",
 "serde_core",
 "zmij",
]

[[package]]
name = "strsim"
version = "0.11.1"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "7da8b5736845d9f2fcb837ea5d9e2628564b3b043a70948a3f0b778838c5fb4f"

[[package]]
name = "syn"
version = "3.0.9"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "d78c8dee4c7bf0e14673097256fed6142ce9d3b85a408189d07482442145823b"
dependencies = [
 "proc-macro2",
 "quote",
 "unicode-ident",
]

[[package]]
name = "unicode-ident"
version = "1.0.27"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "a2c754d6c33795a1c324727428e5a7dedb5b06195f9890bdbcba760d3e246563"

[[package]]
name = "utf8parse"
version = "0.2.2"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "06abde3611657adf66d383f00b093d7faecc7fa57071cce2578660c9f1010821"

[[package]]
name = "windows-link"
version = "0.2.1"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "f0805222e57f7521d6a62e36fa9163bc891acd422f971defe97d64e70d0a4fe5"

[[package]]
name = "windows-sys"
version = "0.61.2"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "ae137229bcbd6cdf0f7b80a31df61766145077ddf49416a728b02cb3921ff3fc"
dependencies = [
 "windows-link",
]

[[package]]
name = "zmij"
version = "1.0.23"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "29666d0abbfad1e3dc4dcf6144730dd3a3ab225bbbdac83319345b1b44ccfc1b"
EOF
RUN set -eux; \
    cd /build/crates; \
    mkdir src; \
    : > src/lib.rs; \
    cargo vendor --locked /opt/cargo-vendor > /dev/null

FROM rust:1.96-bookworm@sha256:a339861ae23e9abb272cea45dfafde21760d2ce6577a70f8a926153677902663
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY --from=original /opt/node /opt/pico-node
COPY --from=original /opt/reference /opt/pico-reference
COPY --from=crates /opt/cargo-vendor /opt/cargo-vendor
RUN sed -i 's#/opt/node/bin/node#/opt/pico-node/bin/node#' /opt/pico-reference/bin/picomatch
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# RewardKit needs Python 3.12; the base image has 3.11, so uv installs a pinned 3.12 once, at build time.
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install 3.12.12; \
    UV_PYTHON=3.12.12 uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-cache /opt/uv-python
ENV UV_PYTHON_DOWNLOADS=never UV_PYTHON=3.12.12
# Delivered code is built and run as this unprivileged user; it cannot read the recordings. cargo works offline with
# the standard library and the vendored crates.
RUN set -eux; \
    useradd -m -u 1001 grader; \
    mkdir -p /opt/grader-cargo; \
    printf '[net]\noffline = true\n\n[source.crates-io]\nreplace-with = "vendored-sources"\n\n[source.vendored-sources]\ndirectory = "/opt/cargo-vendor"\n' > /opt/grader-cargo/config.toml; \
    chown -R grader:grader /opt/grader-cargo; \
    chmod -R a+rX /usr/local/rustup /usr/local/cargo /opt/cargo-vendor; \
    mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree), then remove Node.js and the reference command: nothing
# at grading time can run JavaScript. Node command names are traps that record each call in /var/lib/node-trap:
# /opt/node-trap/bin (first on the PATH of the delivered build and cases), and the paths the task image had for
# Node.js and the reference command.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/pico-node /opt/pico-reference; \
    ! command -v node; \
    mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin /opt/reference/bin; \
    chmod 1733 /var/lib/node-trap; \
    for n in node nodejs npm npx corepack yarn pnpm bun deno; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node.js is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/node-trap/bin/$n"; \
      chmod 755 "/opt/node-trap/bin/$n"; \
    done; \
    for n in node npm npx corepack; do cp "/opt/node-trap/bin/$n" "/opt/node/bin/$n"; done; \
    cp /opt/node-trap/bin/node /opt/reference/bin/picomatch; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/node-trap/bin:/usr/bin:/bin node --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/picomatch </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/node-trap | wc -l)" = 2; \
    rm -f /var/lib/node-trap/*
WORKDIR /tests
CMD ["bash"]
