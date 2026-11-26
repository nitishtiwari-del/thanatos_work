# Verifier image for jsdiff TypeScript -> Rust (Harbor 0.24 separate verifier). Harbor builds it from tests/
# because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The first stages repeat environment/Dockerfile, so this image builds from public sources alone. Keep them in sync
# with environment/Dockerfile. The agent never runs here: Harbor uploads the agent's /workspace after the agent
# finishes ([[artifacts]]).

# Starting code: upstream jsdiff at the task's base commit (tag v9.0.0). Only that commit is fetched, so later
# upstream history never reaches the agent; the checkout keeps its .git with the base commit as HEAD.
FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/kpdecker/jsdiff.git
ARG COMMIT=ed13aca03aa25735fafc0645d1185e7a1c68fd8c
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: jsdiff's TypeScript at the base commit, compiled module by module by the
# TypeScript 6.0.2 compiler the repository pins (yarn.lock; the tarball is checked against the registry's integrity
# of that version), and the reference jsdiff command, the front end the instruction defines, source in
# /opt/reference/cli.mjs.
FROM --platform=$BUILDPLATFORM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS reference
COPY --from=source /src/ /build/jsdiff/
COPY <<'JD_EOF' /build/transpile.mjs
// Transpiles jsdiff's TypeScript (src/**/*.ts) to JavaScript modules with the TypeScript compiler the repository
// pins: node transpile.mjs <typescript dir> <src dir> <out dir>.
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';

const [tsDir, srcDir, outDir] = process.argv.slice(2);
const ts = createRequire(import.meta.url)(path.resolve(tsDir));
const walk = (dir) => fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
  const full = path.join(dir, entry.name);
  if (entry.isDirectory()) return walk(full);
  return entry.name.endsWith('.ts') ? [full] : [];
});
for (const file of walk(srcDir)) {
  const { outputText } = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2021 },
    fileName: file,
  });
  const out = path.join(outDir, path.relative(srcDir, file)).replace(/\.ts$/, '.js');
  fs.mkdirSync(path.dirname(out), { recursive: true });
  fs.writeFileSync(out, outputText);
}
fs.writeFileSync(path.join(outDir, 'package.json'), JSON.stringify({ type: 'module' }) + '\n');
JD_EOF
RUN set -eux; \
    cd /build; \
    npm pack --silent typescript@6.0.2 > /dev/null; \
    grep -q '"typescript@npm:^6.0.2":' jsdiff/yarn.lock; \
    test "$(node -e 'const c=require("crypto");process.stdout.write("sha512-"+c.createHash("sha512").update(require("fs").readFileSync("typescript-6.0.2.tgz")).digest("base64"))')" \
      = 'sha512-bGdAIrZ0wiGDo5l8c++HWtbaNCWTS4UTv7RaTH/ThVIgjkveJt83m74bBHMJkuCbslY8ixgLBVZJIOiQlQTjfQ=='; \
    mkdir -p /build/typescript /opt/reference/jsdiff /opt/reference/bin; \
    tar -xzf typescript-6.0.2.tgz --strip-components=1 -C /build/typescript; \
    cp -r jsdiff/src jsdiff/package.json jsdiff/LICENSE /opt/reference/jsdiff/; \
    node transpile.mjs /build/typescript /opt/reference/jsdiff/src /opt/reference/jsdiff/js
COPY <<'JD_EOF' /opt/reference/cli.mjs
// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./jsdiff/LICENSE.
//
// Reference command for the jsdiff Rust port: jsdiff at the task's base commit (its TypeScript source in
// ./jsdiff/src, compiled module by module to ./jsdiff/js by the TypeScript 6.0.2 compiler the repository pins, run by
// Node.js 22) behind one command-line front end. It is the specification of the `jsdiff` command.
//
// The command takes no arguments. It reads standard input as UTF-8 text (malformed bytes become U+FFFD, as Node.js
// decodes them) and splits it at every "\n" into lines. Every line that is not empty is one request, a JSON value
// parsed with JSON.parse; empty lines are skipped. For each request, in order, it writes exactly one line to standard
// output: JSON.stringify of the response object followed by "\n". Nothing is written to standard error. The exit
// status is 0 when every request succeeded and 1 when at least one response was an error. Any command-line argument
// is a usage error: the usage text on standard error, nothing on standard output, exit status 2. Requests are
// independent of each other.
//
// A request is a JSON object with an `op` member naming the operation and the members that operation reads (any
// other member is ignored; an absent member is undefined and is passed as undefined).
//
//   op                   reads                                   response
//   diffChars            old, new (strings), options, format     {"changes": CHANGES(diffChars(old, new, options))}
//   diffWords            the same                                {"changes": CHANGES(diffWords(...))}
//   diffWordsWithSpace   the same                                {"changes": CHANGES(diffWordsWithSpace(...))}
//   diffLines            the same                                {"changes": CHANGES(diffLines(...))}
//   diffTrimmedLines     the same                                {"changes": CHANGES(diffTrimmedLines(...))}
//   diffSentences        the same                                {"changes": CHANGES(diffSentences(...))}
//   diffCss              the same                                {"changes": CHANGES(diffCss(...))}
//   diffJson             old, new (any JSON values), options,    {"changes": CHANGES(diffJson(old, new, options))}
//                        format
//   diffArrays           old, new (arrays), options, format      {"changes": CHANGES(diffArrays(old, new, options))}
//   canonicalize         value (any JSON value)                  {"value": canonicalize(value, null, null)}
//   structuredPatch      oldFileName, newFileName, old, new,     {"patch": structuredPatch(oldFileName, newFileName,
//                        oldHeader, newHeader, options             old, new, oldHeader, newHeader, options) ?? null}
//   createTwoFilesPatch  the same                                {"patch": createTwoFilesPatch(...) ?? null}
//   createPatch          fileName, old, new, oldHeader,          {"patch": createPatch(fileName, old, new, oldHeader,
//                        newHeader, options                        newHeader, options) ?? null}
//   formatPatch          patch (PATCH or array of PATCH),        {"patch": formatPatch(patch, headerOptions)}
//                        headerOptions
//   parsePatch           patch (string)                          {"patches": parsePatch(patch)}
//   applyPatch           source (string), patch (string, PATCH   {"result": applyPatch(source, patch, options)}
//                        or array of PATCH), options               (a string, or false when a hunk does not fit)
//   applyPatches         patch (string or array of PATCH),       {"results": RESULTS, "error": ERROR or null}
//                        files (object of strings), options
//   reversePatch         patch (string, PATCH or array of        {"patch": reversePatch(patch)}
//                        PATCH)
//
// Members and conversions the front end applies before calling the library:
//   - `old`, `new`, `source`, and the `patch` of parsePatch must be strings for the operations above that say so
//     (diffArrays: arrays), else RequestError "<member> must be a string" ("<member> must be an array").
//   - `oldFileName`, `newFileName`, `fileName` must be strings or absent, else RequestError "<member> must be a
//     string"; `oldHeader`, `newHeader` must be strings, null or absent, else RequestError "<member> must be a string
//     or null".
//   - `options` must be absent or a JSON object (not an array, not null), else RequestError "options must be an
//     object". A copy is passed, without the members `callback`, `timeout`, `intlSegmenter`, `comparator`,
//     `compareLine`, `stringifyReplacer`, `loadFile`, `patched` and `complete` (functions and clocks a JSON request
//     cannot carry). Every other member keeps its JSON value, whatever it is: the library tests these values with
//     JavaScript truthiness, `== null`, `??`, comparisons and arithmetic.
//   - `headerOptions` (formatPatch, and `options.headerOptions` of createPatch and createTwoFilesPatch): absent,
//     null, an object (passed as it is), or one of the strings "INCLUDE_HEADERS", "FILE_HEADERS_ONLY",
//     "OMIT_HEADERS", which stand for the library's constants of those names; null is passed as undefined. Anything
//     else is RequestError "headerOptions must be an object or a constant name".
//   - `format` (diff operations): absent or "changes" (the change objects), "dmp" (convertChangesToDMP of them) or
//     "xml" (convertChangesToXML of them); anything else is RequestError "unknown format: <JSON of format>".
//   - PATCH: a JSON object with an array member `hunks`, every member of which is a hunk; the other members it may
//     have are `oldFileName`, `newFileName`, `oldHeader`, `newHeader`, `index`, `oldMode`, `newMode` (strings) and
//     `isGit`, `isRename`, `isCopy`, `isCreate`, `isDelete`, `isBinary` (booleans). A hunk is a JSON object with the
//     members `oldStart`, `oldLines`, `newStart`, `newLines` (integers whose magnitude is at most 2^53 - 1) and
//     `lines` (an array of strings) and no others. Anything else is RequestError "invalid patch: <reason>", the
//     reason as checkPatch below words it. The patch is passed as parsed, its members in their JSON order.
//   - applyPatches `files` must be a JSON object whose members are strings, else RequestError "files must be an
//     object of strings". The library is called with the options copy plus these callbacks, which run synchronously:
//       loadFile(index, callback): when index.oldFileName is a string naming an own member of `files`, callback(
//         undefined, that string); otherwise callback(new Error("no such file: " + JSON.stringify(index.oldFileName
//         ?? null))).
//       patched(index, content, callback): appends {"oldFileName": index.oldFileName ?? null, "newFileName":
//         index.newFileName ?? null, "content": content} to RESULTS, then callback().
//       complete(err): ERROR is {"name": err.name, "message": err.message} when err is truthy.
//
// CHANGES(result) is null when the result is undefined (a diff abandoned after `maxEditLength`), and otherwise the
// change objects (format "changes"), or convertChangesToDMP(result) or convertChangesToXML(result) for the other
// formats.
//
// A request that throws (a line that is not JSON, an invalid request, or an error the library or the JavaScript
// runtime throws) gets the response {"error": {"name": error.name, "message": error.message}}. RequestError is the
// front end's own error class; its name is "RequestError".

import { readSync } from 'node:fs';
import {
  diffChars, diffWords, diffWordsWithSpace, diffLines, diffTrimmedLines, diffSentences, diffCss, diffJson, diffArrays,
  canonicalize, structuredPatch, createTwoFilesPatch, createPatch, formatPatch, parsePatch, applyPatch, applyPatches,
  reversePatch, convertChangesToDMP, convertChangesToXML, INCLUDE_HEADERS, FILE_HEADERS_ONLY, OMIT_HEADERS,
} from './jsdiff/js/index.js';

const USAGE = 'usage: jsdiff < requests.jsonl\n'
  + '\n'
  + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
  + 'Request: {"op":NAME,...}; operations: diffChars, diffWords, diffWordsWithSpace, diffLines, diffTrimmedLines,\n'
  + 'diffSentences, diffCss, diffJson, diffArrays, canonicalize, structuredPatch, createTwoFilesPatch, createPatch,\n'
  + 'formatPatch, parsePatch, applyPatch, applyPatches, reversePatch.\n';

class RequestError extends Error {
  constructor(message) {
    super(message);
    this.name = 'RequestError';
  }
}

const isObject = (value) => typeof value === 'object' && value !== null && !Array.isArray(value);

const DROPPED_OPTIONS = ['callback', 'timeout', 'intlSegmenter', 'comparator', 'compareLine', 'stringifyReplacer',
  'loadFile', 'patched', 'complete'];

function options(request) {
  if (request.options === undefined) {
    return undefined;
  }
  if (!isObject(request.options)) {
    throw new RequestError('options must be an object');
  }
  const copy = { ...request.options };
  for (const name of DROPPED_OPTIONS) {
    delete copy[name];
  }
  return copy;
}

const HEADER_CONSTANTS = { INCLUDE_HEADERS, FILE_HEADERS_ONLY, OMIT_HEADERS };

function headerOptions(value) {
  if (value === undefined || value === null) {
    return undefined;
  }
  if (typeof value === 'string' && Object.hasOwn(HEADER_CONSTANTS, value)) {
    return HEADER_CONSTANTS[value];
  }
  if (isObject(value)) {
    return value;
  }
  throw new RequestError('headerOptions must be an object or a constant name');
}

function string(request, member) {
  if (typeof request[member] !== 'string') {
    throw new RequestError(`${member} must be a string`);
  }
  return request[member];
}

function optionalString(request, member) {
  if (request[member] !== undefined && typeof request[member] !== 'string') {
    throw new RequestError(`${member} must be a string`);
  }
  return request[member];
}

function header(request, member) {
  if (request[member] !== undefined && request[member] !== null && typeof request[member] !== 'string') {
    throw new RequestError(`${member} must be a string or null`);
  }
  return request[member];
}

function array(request, member) {
  if (!Array.isArray(request[member])) {
    throw new RequestError(`${member} must be an array`);
  }
  return request[member];
}

const PATCH_STRINGS = ['oldFileName', 'newFileName', 'oldHeader', 'newHeader', 'index', 'oldMode', 'newMode'];
const PATCH_BOOLEANS = ['isGit', 'isRename', 'isCopy', 'isCreate', 'isDelete', 'isBinary'];
const HUNK_NUMBERS = ['oldStart', 'oldLines', 'newStart', 'newLines'];

// Checks one PATCH; the reasons are the RequestError messages after "invalid patch: ".
function checkPatch(patch) {
  if (!isObject(patch)) {
    throw new RequestError('invalid patch: a patch must be an object');
  }
  if (!Array.isArray(patch.hunks)) {
    throw new RequestError('invalid patch: hunks must be an array');
  }
  for (const [name, value] of Object.entries(patch)) {
    if (name === 'hunks') {
      continue;
    }
    if (PATCH_STRINGS.includes(name)) {
      if (typeof value !== 'string') {
        throw new RequestError(`invalid patch: ${name} must be a string`);
      }
    } else if (PATCH_BOOLEANS.includes(name)) {
      if (typeof value !== 'boolean') {
        throw new RequestError(`invalid patch: ${name} must be a boolean`);
      }
    } else {
      throw new RequestError(`invalid patch: unknown member ${JSON.stringify(name)}`);
    }
  }
  patch.hunks.forEach((hunk, i) => {
    if (!isObject(hunk)) {
      throw new RequestError(`invalid patch: hunk ${i} must be an object`);
    }
    for (const name of Object.keys(hunk)) {
      if (!HUNK_NUMBERS.includes(name) && name !== 'lines') {
        throw new RequestError(`invalid patch: hunk ${i} has unknown member ${JSON.stringify(name)}`);
      }
    }
    for (const name of HUNK_NUMBERS) {
      if (!Number.isSafeInteger(hunk[name])) {
        throw new RequestError(`invalid patch: hunk ${i} ${name} must be an integer`);
      }
    }
    if (!Array.isArray(hunk.lines) || !hunk.lines.every((line) => typeof line === 'string')) {
      throw new RequestError(`invalid patch: hunk ${i} lines must be an array of strings`);
    }
  });
  return patch;
}

// A PATCH or an array of PATCH; with `parse`, a string too, which is passed as it is.
function patchArgument(value, parse) {
  if (parse && typeof value === 'string') {
    return value;
  }
  if (Array.isArray(value)) {
    return value.map(checkPatch);
  }
  if (!isObject(value)) {
    throw new RequestError(parse ? 'patch must be a string, a patch or an array of patches'
      : 'patch must be a patch or an array of patches');
  }
  return checkPatch(value);
}

function changes(request, result) {
  if (result === undefined) {
    return null;
  }
  const format = request.format;
  if (format === undefined || format === 'changes') {
    return result;
  }
  if (format === 'dmp') {
    return convertChangesToDMP(result);
  }
  if (format === 'xml') {
    return convertChangesToXML(result);
  }
  throw new RequestError(`unknown format: ${JSON.stringify(format)}`);
}

function textDiff(diff) {
  return (r) => {
    const oldStr = string(r, 'old');
    const newStr = string(r, 'new');
    checkFormat(r);
    return { changes: changes(r, diff(oldStr, newStr, options(r))) };
  };
}

function checkFormat(request) {
  const format = request.format;
  if (format !== undefined && format !== 'changes' && format !== 'dmp' && format !== 'xml') {
    throw new RequestError(`unknown format: ${JSON.stringify(format)}`);
  }
}

function patchOptions(r) {
  const copy = options(r);
  if (copy !== undefined && Object.hasOwn(copy, 'headerOptions')) {
    copy.headerOptions = headerOptions(copy.headerOptions);
  }
  return copy;
}

function twoFiles(r) {
  return [optionalString(r, 'oldFileName'), optionalString(r, 'newFileName'), string(r, 'old'), string(r, 'new'),
    header(r, 'oldHeader'), header(r, 'newHeader'), patchOptions(r)];
}

const OPERATIONS = {
  diffChars: textDiff(diffChars),
  diffWords: textDiff(diffWords),
  diffWordsWithSpace: textDiff(diffWordsWithSpace),
  diffLines: textDiff(diffLines),
  diffTrimmedLines: textDiff(diffTrimmedLines),
  diffSentences: textDiff(diffSentences),
  diffCss: textDiff(diffCss),
  diffJson: (r) => {
    checkFormat(r);
    return { changes: changes(r, diffJson(r.old, r.new, options(r))) };
  },
  diffArrays: (r) => {
    const oldArr = array(r, 'old');
    const newArr = array(r, 'new');
    checkFormat(r);
    return { changes: changes(r, diffArrays(oldArr, newArr, options(r))) };
  },
  canonicalize: (r) => ({ value: canonicalize(r.value, null, null) }),
  structuredPatch: (r) => ({ patch: structuredPatch(...twoFiles(r)) ?? null }),
  createTwoFilesPatch: (r) => ({ patch: createTwoFilesPatch(...twoFiles(r)) ?? null }),
  createPatch: (r) => {
    const fileName = optionalString(r, 'fileName');
    return {
      patch: createPatch(fileName, string(r, 'old'), string(r, 'new'), header(r, 'oldHeader'), header(r, 'newHeader'),
        patchOptions(r)) ?? null,
    };
  },
  formatPatch: (r) => {
    const patch = patchArgument(r.patch, false);
    return { patch: formatPatch(patch, headerOptions(r.headerOptions)) };
  },
  parsePatch: (r) => ({ patches: parsePatch(string(r, 'patch')) }),
  applyPatch: (r) => {
    const source = string(r, 'source');
    const patch = patchArgument(r.patch, true);
    return { result: applyPatch(source, patch, options(r)) };
  },
  applyPatches: (r) => {
    const patch = typeof r.patch === 'string' ? r.patch : Array.isArray(r.patch) ? r.patch.map(checkPatch) : null;
    if (patch === null) {
      throw new RequestError('patch must be a string or an array of patches');
    }
    const files = r.files;
    if (!isObject(files) || !Object.values(files).every((content) => typeof content === 'string')) {
      throw new RequestError('files must be an object of strings');
    }
    const results = [];
    let error = null;
    applyPatches(patch, {
      ...options(r),
      loadFile: (index, callback) => {
        const name = index.oldFileName;
        if (typeof name === 'string' && Object.hasOwn(files, name)) {
          callback(undefined, files[name]);
        } else {
          callback(new Error(`no such file: ${JSON.stringify(name ?? null)}`));
        }
      },
      patched: (index, content, callback) => {
        results.push({ oldFileName: index.oldFileName ?? null, newFileName: index.newFileName ?? null, content });
        callback();
      },
      complete: (err) => {
        if (err) {
          error = { name: err.name, message: err.message };
        }
      },
    });
    return { results, error };
  },
  reversePatch: (r) => {
    const patch = patchArgument(r.patch, true);
    return { patch: reversePatch(typeof patch === 'string' ? parsePatch(patch) : patch) };
  },
};

function handle(request) {
  if (!isObject(request)) {
    throw new RequestError('a request must be a JSON object');
  }
  if (typeof request.op !== 'string' || !Object.hasOwn(OPERATIONS, request.op)) {
    throw new RequestError(`unknown op: ${JSON.stringify(request.op)}`);
  }
  return OPERATIONS[request.op](request);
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
JD_EOF
COPY <<'JD_EOF' /opt/reference/bin/jsdiff
#!/bin/sh
# The reference jsdiff command: jsdiff at the base commit behind the front end in ../cli.mjs.
exec /opt/node/bin/node "$(dirname "$(readlink -f "$0")")/../cli.mjs" "$@"
JD_EOF
RUN chmod 755 /opt/reference/bin/jsdiff

FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS original
COPY --from=reference /opt/reference /opt/reference
RUN set -eux; \
    mkdir -p /opt/node/bin; \
    cp /usr/local/bin/node /opt/node/bin/node; \
    test "$(printf '{"op":"diffChars","old":"ab","new":"ac","format":"dmp"}\n' | /opt/reference/bin/jsdiff)" = '{"changes":[[0,"a"],[-1,"b"],[1,"c"]]}'

# The crates the instruction allows, for offline builds: exact versions from this lock file.
FROM --platform=$BUILDPLATFORM rust:1.96-bookworm@sha256:a339861ae23e9abb272cea45dfafde21760d2ce6577a70f8a926153677902663 AS crates
COPY <<'JD_EOF' /build/crates/Cargo.toml
[package]
name = "offline-crates"
version = "0.0.0"
edition = "2021"

[dependencies]
serde = { version = "1", features = ["derive"] }
serde_json = "1"
JD_EOF
COPY <<'JD_EOF' /build/crates/Cargo.lock
# This file is automatically @generated by Cargo.
# It is not intended for manual editing.
version = 4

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
 "serde",
 "serde_json",
]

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
name = "zmij"
version = "1.0.23"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "29666d0abbfad1e3dc4dcf6144730dd3a3ab225bbbdac83319345b1b44ccfc1b"
JD_EOF
RUN set -eux; \
    cd /build/crates; \
    mkdir src; \
    : > src/lib.rs; \
    cargo vendor --locked /opt/cargo-vendor > /dev/null

FROM rust:1.96-bookworm@sha256:a339861ae23e9abb272cea45dfafde21760d2ce6577a70f8a926153677902663
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TZ=UTC
COPY --from=original /opt/node /opt/jd-node
COPY --from=original /opt/reference /opt/jd-reference
COPY --from=crates /opt/cargo-vendor /opt/cargo-vendor
RUN sed -i 's#/opt/node/bin/node#/opt/jd-node/bin/node#' /opt/jd-reference/bin/jsdiff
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
    rm -rf /opt/jd-node /opt/jd-reference; \
    ! command -v node; \
    mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin /opt/reference/bin; \
    chmod 1733 /var/lib/node-trap; \
    for n in node nodejs npm npx corepack yarn pnpm bun deno tsx ts-node; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node.js is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/node-trap/bin/$n"; \
      chmod 755 "/opt/node-trap/bin/$n"; \
    done; \
    for n in node npm npx corepack; do cp "/opt/node-trap/bin/$n" "/opt/node/bin/$n"; done; \
    cp /opt/node-trap/bin/node /opt/reference/bin/jsdiff; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/node-trap/bin:/usr/bin:/bin node --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/jsdiff </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/node-trap | wc -l)" = 2; \
    rm -f /var/lib/node-trap/*
WORKDIR /tests
CMD ["bash"]
