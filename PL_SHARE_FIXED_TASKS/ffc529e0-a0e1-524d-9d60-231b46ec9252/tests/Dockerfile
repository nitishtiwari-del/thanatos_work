# Verifier image for the fast-xml-parser port, JavaScript -> Java (Harbor 0.24 separate verifier). Harbor builds it from
# tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The first three stages repeat environment/Dockerfile byte for byte, so this image builds from public sources alone
# and shares their layers. Keep them in sync with environment/Dockerfile. The agent never runs here: Harbor uploads
# the agent's /workspace after the agent finishes ([[artifacts]]).

# Starting code: upstream at the task's base commit. Only that commit is fetched, so later upstream history never
# reaches the agent; the checkout keeps its .git with the base commit as HEAD.
FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/naturalintelligence/fast-xml-parser.git
ARG COMMIT=80e88a848b073fd630bc181291a24922c6d1e839
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the library at the base commit with its locked runtime dependencies, and the
# reference fast-xml-parser command, the front end the instruction defines (source under /opt/reference/).
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS original
COPY --from=source /src/ /build/original/
RUN set -eux; \
    mkdir -p /opt/node/bin /opt/reference/bin; \
    cp /usr/local/bin/node /opt/node/bin/node; \
    mkdir -p /opt/reference/fast-xml-parser; \
    cd /build/original; \
    cp -r src package.json package-lock.json LICENSE /opt/reference/fast-xml-parser/; \
    cd /opt/reference/fast-xml-parser; \
    npm ci --omit=dev --ignore-scripts --no-audit --no-fund; \
    rm -rf /root/.npm
COPY <<'SCAFFOLD_FILE_1' /opt/reference/cli.mjs
// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Reference command for the fast-xml-parser Java port: fast-xml-parser 5.11.2 at the task's base commit (the library
// in ./fast-xml-parser, with its locked runtime dependencies in ./fast-xml-parser/node_modules: @nodable/entities,
// anynum, fast-xml-builder, is-unsafe, path-expression-matcher, strnum and xml-naming) behind one command-line front
// end. It is the specification of the `fast-xml-parser` command.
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
//   options   the options object of the operation, revived as described under "Options" and then handed to the
//             library's constructor as it is (absent: the constructor is called with undefined)
//
//   {"op":"parse","xml":X,"bytes":[...],"validate":V,"entities":[[NAME,VALUE],...]}
//        parser = new XMLParser(options); parser.addEntity(NAME, VALUE) for each pair of "entities", in order (absent:
//        none; "entities" must then be an array of two-element arrays); then parser.parse(INPUT, V), where INPUT is X as
//        it is (any JSON value, normally a string) or, when "bytes" is present, a Uint8Array of those bytes ("bytes"
//        must be an array of integers from 0 to 255). V is passed as it is (true, an object of validator options, or
//        absent). Response: {"result":RESULT}, plus "calls" (see "Callbacks") when any callback logs.
//   {"op":"validate","xml":S}
//        XMLValidator.validate(S, options) for a string S: {"result":true} or {"result":{"err":{...}}}.
//   {"op":"build","data":D}
//        new XMLBuilder(options).build(D) for any JSON value D: {"result":STRING}, plus "calls" when any callback logs.
//   {"op":"cli","args":[...],"input":S}
//        what the repository's deprecated `fxparser` command (src/cli/cli.js) does when run with the arguments ARGS and
//        the string S on standard input: {"stdout":OUT,"stderr":ERR,"exitCode":N}. ARGS is an array of the flags "-ns",
//        "-a", "-c", "-v" and "-V" (absent: none); every other argument (a file name, -o, --help, -h, --version) needs a
//        file system or the package.json of the working directory and is rejected. ERR is the deprecation notice the
//        command writes with console.warn, OUT what it writes with console.log (util.format of its output plus "\n"),
//        and N the exit status it sets (0 when it sets none). This op takes no "options".
//
// Options. The options object, and every value inside it at any depth, is copied with these JSON shapes revived (an
// object is one of these shapes when it has the shape's first member; other objects and arrays are copied member by
// member, keeping their keys and key order, and every other value is kept as it is):
//   {"$fn":SPEC}                         a function, see "Callbacks"; its label is the key of the member holding it
//   {"$regex":SOURCE,"$flags":FLAGS}     new RegExp(SOURCE, FLAGS); FLAGS absent: ""
//   {"$expression":PATTERN,"$separator":SEP}
//                                        new Expression(PATTERN, {separator: SEP}) of path-expression-matcher (SEP
//                                        absent: undefined, the "." default)
//   {"$decoder":OPTIONS,"$external":MAP} new EntityDecoder(OPTIONS) of @nodable/entities, OPTIONS revived as well (its
//                                        onInputEntity, onExternalEntity and postCheck hooks are $fn shapes); then
//                                        decoder.setExternalEntities(MAP) when "$external" is present
// so that function-valued options (tagValueProcessor, attributeValueProcessor, isArray, updateTag, transformTagName,
// transformAttributeName, ignoreAttributes, onDangerousProperty, processEntities.allowedTags and .tagFilter, the
// builder's sanitizeName, ...), regular-expression values (ignoreAttributes entries, numberParseOptions.skipLike, the
// builder's entities[].regex), stopNodes Expressions and entityDecoder can be given. Any other value reaches the
// library as it is, so an option of the wrong type behaves (or fails) as it does in the library.
//
// Callbacks. SPEC is an object with these members, all optional:
//   log      when truthy, every call appends [LABEL, ARG0, ARG1, ...] to the response's "calls" list, in call order;
//            each argument is described as it is at the time of the call (see describe below)
//   pathArg  index of the argument byPath and byExpr look at (default 1)
//   byPath   {KEY: R}: R when that argument is a string, or a path matcher whose toString() is, equal to an own KEY
//   byExpr   [[PATTERN, R], ...]: R of the first PATTERN for which that argument is a path matcher (jPath: false) and
//            matcher.matches(new Expression(PATTERN)) is true
//   byName   {KEY: R}: R when String(first argument) is an own KEY
//   else     R otherwise (absent: the callback returns undefined)
// tried in this order: byPath, byExpr, byName, else. R is evaluated on every call:
//   {"$arg":N}                                the N-th argument itself
//   {"$undefined":...}                        undefined
//   {"$throw":MESSAGE}                        throws new Error(MESSAGE)
//   {"$concat":[R, ...]}                      "" + R0 + R1 + ... with JavaScript's + on strings
//   {"$lower":N} / {"$upper":N}               String(N-th argument).toLowerCase() / .toUpperCase()
//   {"$set":{KEY:R,...},"$delete":[KEY,...],"$on":N,"$return":R}
//                                             ARG[KEY] = R for each $set member in order, then delete ARG[KEY] for
//                                             each $delete key, on ARG the N-th argument (default 2: updateTag's
//                                             attrs), then the value of $return (absent: undefined)
//   any other object or array                 a new object or array of its evaluated members
//   any other value                           itself
//
// describe: undefined is {"$undefined":true}; a path matcher or its read-only view (the jPath argument when the
// jPath option is false, and the matcher inside sanitizeName's context) is {"$matcher":{"path":m.toString(),
// "tag":m.getCurrentTag(),"namespace":m.getCurrentNamespace(),"depth":m.getDepth(),"position":m.getPosition(),
// "counter":m.getCounter()}}; arrays and other objects are described member by member; other values are themselves.
//
// Results. Responses are written with JSON.stringify. When captureMetaData is on, every object of a parse result that
// carries XMLParser.getMetaDataSymbol() is written with one more member, "@@xmlMetadata" (the name the library itself
// uses where Symbol is missing), after its other members, holding that metadata object.
//
// Errors: {"error":{"name":NAME,"message":MESSAGE}}, NAME and MESSAGE of the thrown error, which is a JSON.parse
// SyntaxError for a line that is not JSON, a SyntaxError of new RegExp for a bad $regex, one of the front end's
// RequestErrors below, or whatever the library (or the JavaScript runtime under it) threw:
//   "a request must be a JSON object", "unknown op: OP" (OP as JSON.stringify writes it), "entities must be an array
//   of [name, value] pairs", "bytes must be an array of integers from 0 to 255", "xml must be a string" (validate),
//   "args must be an array of strings", "unsupported fxparser argument: ARG", "input must be a string" (cli),
//   "$fn must be an object", "$regex source must be a string", "$flags must be a string", "$expression must be a
//   string", "$decoder must be an object".
//
// Left out because they cannot be deterministic or need the environment: fxparser's file arguments, -o, --help and
// --version (they read the file system and the working directory's package.json). Nothing else of the public API is
// left out; XMLParser.getMetaDataSymbol() is reached through captureMetaData.

import { readSync } from 'node:fs';
import { format } from 'node:util';
import { XMLParser, XMLValidator, XMLBuilder } from './fast-xml-parser/src/fxp.js';
import { EntityDecoder } from './fast-xml-parser/node_modules/@nodable/entities/src/index.js';
import { Expression, Matcher } from './fast-xml-parser/node_modules/path-expression-matcher/src/index.js';

const USAGE = 'usage: fast-xml-parser < requests.jsonl\n'
  + '\n'
  + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
  + 'Requests: {"op":"parse","xml":X,...}, {"op":"validate","xml":S}, {"op":"build","data":D},\n'
  + '          {"op":"cli","args":[...],"input":S}\n'
  + 'with optional "options".\n';

const META = XMLParser.getMetaDataSymbol();
const MATCHER_VIEW = Object.getPrototypeOf(new Matcher().readOnly()).constructor;

const isObject = (value) => value !== null && typeof value === 'object' && !Array.isArray(value);
const hasOwn = (object, key) => Object.prototype.hasOwnProperty.call(object, key);

class RequestError extends Error {
  constructor(message) {
    super(message);
    this.name = 'RequestError';
  }
}

const isMatcher = (value) => value instanceof Matcher || value instanceof MATCHER_VIEW;

function describe(value) {
  if (value === undefined) {
    return { $undefined: true };
  }
  if (isMatcher(value)) {
    return {
      $matcher: {
        path: value.toString(),
        tag: value.getCurrentTag(),
        namespace: value.getCurrentNamespace(),
        depth: value.getDepth(),
        position: value.getPosition(),
        counter: value.getCounter()
      }
    };
  }
  if (Array.isArray(value)) {
    return value.map(describe);
  }
  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(Object.entries(value).map(([key, member]) => [key, describe(member)]));
  }
  return value;
}

// The value of a callback result R for one call with the arguments ARGS.
function evaluate(result, args) {
  if (Array.isArray(result)) {
    return result.map((member) => evaluate(member, args));
  }
  if (!isObject(result)) {
    return result;
  }
  if (hasOwn(result, '$arg')) {
    return args[result.$arg];
  }
  if (hasOwn(result, '$undefined')) {
    return undefined;
  }
  if (hasOwn(result, '$throw')) {
    throw new Error(result.$throw);
  }
  if (hasOwn(result, '$concat')) {
    let text = '';
    for (const part of result.$concat) {
      text = text + evaluate(part, args);
    }
    return text;
  }
  if (hasOwn(result, '$lower')) {
    return String(args[result.$lower]).toLowerCase();
  }
  if (hasOwn(result, '$upper')) {
    return String(args[result.$upper]).toUpperCase();
  }
  if (hasOwn(result, '$set') || hasOwn(result, '$delete')) {
    const target = args[hasOwn(result, '$on') ? result.$on : 2];
    for (const [key, member] of Object.entries(result.$set ?? {})) {
      target[key] = evaluate(member, args);
    }
    for (const key of result.$delete ?? []) {
      delete target[key];
    }
    return evaluate(hasOwn(result, '$return') ? result.$return : { $undefined: true }, args);
  }
  return Object.fromEntries(Object.entries(result).map(([key, member]) => [key, evaluate(member, args)]));
}

function makeCallback(spec, label, calls) {
  if (!isObject(spec)) {
    throw new RequestError('$fn must be an object');
  }
  const pathArg = hasOwn(spec, 'pathArg') ? spec.pathArg : 1;
  return function (...args) {
    if (spec.log) {
      calls.log.push([label, ...args.map(describe)]);
    }
    const path = args[pathArg];
    const pathKey = typeof path === 'string' ? path : isMatcher(path) ? path.toString() : undefined;
    if (pathKey !== undefined && isObject(spec.byPath) && hasOwn(spec.byPath, pathKey)) {
      return evaluate(spec.byPath[pathKey], args);
    }
    if (isMatcher(path) && Array.isArray(spec.byExpr)) {
      for (const [pattern, result] of spec.byExpr) {
        if (path.matches(new Expression(pattern))) {
          return evaluate(result, args);
        }
      }
    }
    if (isObject(spec.byName) && hasOwn(spec.byName, String(args[0]))) {
      return evaluate(spec.byName[String(args[0])], args);
    }
    return hasOwn(spec, 'else') ? evaluate(spec.else, args) : undefined;
  };
}

// The options value with its special shapes revived; LABEL is the key of the member holding VALUE.
function revive(value, label, calls) {
  if (Array.isArray(value)) {
    return value.map((member) => revive(member, label, calls));
  }
  if (!isObject(value)) {
    return value;
  }
  if (hasOwn(value, '$fn')) {
    const callback = makeCallback(value.$fn, label, calls);
    if (value.$fn.log) {
      calls.enabled = true;
    }
    return callback;
  }
  if (hasOwn(value, '$regex')) {
    if (typeof value.$regex !== 'string') {
      throw new RequestError('$regex source must be a string');
    }
    const flags = hasOwn(value, '$flags') ? value.$flags : '';
    if (typeof flags !== 'string') {
      throw new RequestError('$flags must be a string');
    }
    return new RegExp(value.$regex, flags);
  }
  if (hasOwn(value, '$expression')) {
    if (typeof value.$expression !== 'string') {
      throw new RequestError('$expression must be a string');
    }
    return new Expression(value.$expression, { separator: value.$separator });
  }
  if (hasOwn(value, '$decoder')) {
    if (!isObject(value.$decoder)) {
      throw new RequestError('$decoder must be an object');
    }
    const decoder = new EntityDecoder(revive(value.$decoder, label, calls));
    if (hasOwn(value, '$external')) {
      decoder.setExternalEntities(revive(value.$external, label, calls));
    }
    return decoder;
  }
  return Object.fromEntries(Object.entries(value).map(([key, member]) => [key, revive(member, key, calls)]));
}

// JSON.stringify replacer that writes the metadata symbol of a parse result as one more member.
function withMetadata(key, value) {
  if (value !== null && typeof value === 'object' && !Array.isArray(value) && value[META] !== undefined) {
    return { ...value, '@@xmlMetadata': value[META] };
  }
  return value;
}

function withCalls(response, calls) {
  return calls.enabled ? { ...response, calls: calls.log } : response;
}

function parseInput(request) {
  if (request.bytes === undefined) {
    return request.xml;
  }
  const valid = Array.isArray(request.bytes)
    && request.bytes.every((byte) => Number.isInteger(byte) && byte >= 0 && byte <= 255);
  if (!valid) {
    throw new RequestError('bytes must be an array of integers from 0 to 255');
  }
  return Uint8Array.from(request.bytes);
}

function entityList(request) {
  if (request.entities === undefined) {
    return [];
  }
  const valid = Array.isArray(request.entities)
    && request.entities.every((pair) => Array.isArray(pair) && pair.length === 2);
  if (!valid) {
    throw new RequestError('entities must be an array of [name, value] pairs');
  }
  return request.entities;
}

const DEPRECATION = format('\x1b[33m%s\x1b[0m', '⚠️  Warning: The built-in CLI interface is now deprecated.') + '\n'
  + 'Please install the dedicated CLI package instead:\n'
  + '  npm install -g fxp-cli\n';

// src/cli/cli.js without its file system: the same option handling, output and exit status.
function runCli(request) {
  const args = request.args === undefined ? [] : request.args;
  if (!Array.isArray(args) || !args.every((arg) => typeof arg === 'string')) {
    throw new RequestError('args must be an array of strings');
  }
  if (typeof request.input !== 'string') {
    throw new RequestError('input must be a string');
  }
  const options = {
    removeNSPrefix: true,
    ignoreAttributes: false,
    parseTagValue: true,
    parseAttributeValue: true
  };
  let validate = false;
  let validateOnly = false;
  for (const arg of args) {
    if (arg === '-ns') {
      options.removeNSPrefix = false;
    } else if (arg === '-a') {
      options.ignoreAttributes = true;
    } else if (arg === '-c') {
      options.parseTagValue = false;
      options.parseAttributeValue = false;
    } else if (arg === '-v') {
      validate = true;
    } else if (arg === '-V') {
      validateOnly = true;
    } else {
      throw new RequestError(`unsupported fxparser argument: ${arg}`);
    }
  }
  let output;
  let exitCode = 0;
  if (validateOnly) {
    output = XMLValidator.validate(request.input);
    exitCode = output === true ? 0 : 1;
  } else {
    const parser = new XMLParser(options);
    output = JSON.stringify(parser.parse(request.input, validate), null, 4);
  }
  return { stdout: format(output) + '\n', stderr: DEPRECATION, exitCode };
}

function handle(request) {
  if (!isObject(request)) {
    throw new RequestError('a request must be a JSON object');
  }
  const calls = { enabled: false, log: [] };
  switch (request.op) {
    case 'parse': {
      const options = revive(request.options, 'options', calls);
      const input = parseInput(request);
      const entities = entityList(request);
      const parser = new XMLParser(options);
      for (const [name, value] of entities) {
        parser.addEntity(name, value);
      }
      return withCalls({ result: parser.parse(input, request.validate) }, calls);
    }
    case 'validate': {
      if (typeof request.xml !== 'string') {
        throw new RequestError('xml must be a string');
      }
      return { result: XMLValidator.validate(request.xml, revive(request.options, 'options', calls)) };
    }
    case 'build': {
      const builder = new XMLBuilder(revive(request.options, 'options', calls));
      return withCalls({ result: builder.build(request.data) }, calls);
    }
    case 'cli':
      return runCli(request);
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
      output.push(JSON.stringify(handle(JSON.parse(line)), withMetadata));
    } catch (error) {
      failed = true;
      output.push(JSON.stringify({ error: { name: error.name, message: error.message } }));
    }
  }
  process.stdout.write(output.map((line) => `${line}\n`).join(''));
  process.exitCode = failed ? 1 : 0;
}

main();
SCAFFOLD_FILE_1
COPY <<'SCAFFOLD_FILE_2' /opt/reference/bin/fast-xml-parser
#!/bin/sh
# The reference fast-xml-parser command: fast-xml-parser at the base commit behind the front end in ../cli.mjs.
exec /opt/node/bin/node "$(dirname "$(readlink -f "$0")")/../cli.mjs" "$@"
SCAFFOLD_FILE_2
RUN set -eux; \
    chmod 755 /opt/reference/bin/fast-xml-parser; \
    test "$(printf '%s\n' '{"op":"parse","xml":"<a>1</a>"}' | /opt/reference/bin/fast-xml-parser)" = '{"result":{"a":1}}'

# JDK 21 and Maven, and the offline Maven repository: every plugin, provider and dependency the goals an agent and the
# grader run need (tests run, so Surefire's JUnit Platform provider resolves too), for the plugin versions the
# instruction pins (pinned/) and for Maven's own defaults (defaults/, no plugin versions). Only /opt/m2 leaves this
# stage, without the remote-origin markers, so offline builds take every artifact from it; it is writable for every
# user (the agent and the grader build as unprivileged users).
FROM public.ecr.aws/docker/library/maven:3.9-eclipse-temurin-21@sha256:99e61abcff91a9b1333463bd8451fb18495d6eba9250ac66a338b518f8278320 AS jdk
COPY <<'SCAFFOLD_FILE_1' /build/prime/defaults/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<!-- Primes the offline repository with the plugin versions Maven itself defaults to (no plugin versions here). -->
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>

  <groupId>prime</groupId>
  <artifactId>defaults</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>

  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <project.reporting.outputEncoding>UTF-8</project.reporting.outputEncoding>
  </properties>

  <dependencies>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter</artifactId>
      <version>5.11.4</version>
      <scope>test</scope>
    </dependency>
  </dependencies>
</project>
SCAFFOLD_FILE_1
COPY <<'SCAFFOLD_FILE_2' /build/prime/defaults/src/main/java/prime/Main.java
package prime;

/** Echoes its arguments, one per line. */
public final class Main {
    private Main() {
    }

    /** The line printed for one argument. */
    public static String line(String argument) {
        return "[" + argument + "]";
    }

    public static void main(String[] args) {
        for (String argument : args) {
            System.out.println(line(argument));
        }
    }
}
SCAFFOLD_FILE_2
COPY <<'SCAFFOLD_FILE_3' /build/prime/defaults/src/test/java/prime/MainTest.java
package prime;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class MainTest {
    @Test
    void wrapsInBrackets() {
        assertEquals("[a]", Main.line("a"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"", "x", "two words"})
    void keepsTheArgument(String argument) {
        assertEquals(argument.length() + 2, Main.line(argument).length());
    }
}
SCAFFOLD_FILE_3
COPY <<'SCAFFOLD_FILE_4' /build/prime/pinned/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<!-- Primes the offline repository with the plugin and JUnit versions the instruction pins. -->
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>

  <groupId>prime</groupId>
  <artifactId>pinned</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>

  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <project.reporting.outputEncoding>UTF-8</project.reporting.outputEncoding>
  </properties>

  <dependencies>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter</artifactId>
      <version>5.11.4</version>
      <scope>test</scope>
    </dependency>
  </dependencies>

  <build>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
        <configuration>
          <compilerArgs>
            <arg>-Xlint:all</arg>
            <arg>-Werror</arg>
          </compilerArgs>
        </configuration>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
        <version>3.4.2</version>
        <configuration>
          <archive>
            <manifest>
              <mainClass>prime.Main</mainClass>
            </manifest>
          </archive>
        </configuration>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-clean-plugin</artifactId>
        <version>3.4.0</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-install-plugin</artifactId>
        <version>3.1.3</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-deploy-plugin</artifactId>
        <version>3.1.3</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-site-plugin</artifactId>
        <version>3.21.0</version>
      </plugin>
    </plugins>
  </build>
</project>
SCAFFOLD_FILE_4
COPY <<'SCAFFOLD_FILE_5' /build/prime/pinned/src/main/java/prime/Main.java
package prime;

/** Echoes its arguments, one per line. */
public final class Main {
    private Main() {
    }

    /** The line printed for one argument. */
    public static String line(String argument) {
        return "[" + argument + "]";
    }

    public static void main(String[] args) {
        for (String argument : args) {
            System.out.println(line(argument));
        }
    }
}
SCAFFOLD_FILE_5
COPY <<'SCAFFOLD_FILE_6' /build/prime/pinned/src/test/java/prime/MainTest.java
package prime;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class MainTest {
    @Test
    void wrapsInBrackets() {
        assertEquals("[a]", Main.line("a"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"", "x", "two words"})
    void keepsTheArgument(String argument) {
        assertEquals(argument.length() + 2, Main.line(argument).length());
    }
}
SCAFFOLD_FILE_6
RUN set -eux; \
    for project in /build/prime/*/; do \
      mvn -B -ntp -Dmaven.repo.local=/opt/m2/repository -f "${project}pom.xml" \
        clean verify install:help deploy:help site:help dependency:tree help:effective-pom; \
    done; \
    find /opt/m2 \( -name '_remote.repositories' -o -name '*.lastUpdated' \) -delete; \
    chmod -R a+rwX /opt/m2

FROM public.ecr.aws/docker/library/buildpack-deps:bookworm@sha256:db73e309a26ddb362c11c0ee35b3d957c3a8fd2ef6a9d6c2cc76438fae2c0988
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 LANG=C.UTF-8 TZ=UTC \
    JAVA_HOME=/opt/java/openjdk MAVEN_HOME=/opt/maven \
    PATH=/opt/java/openjdk/bin:/opt/maven/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
COPY --from=jdk /opt/java/openjdk /opt/java/openjdk
COPY --from=jdk /usr/share/maven /opt/maven
COPY --from=jdk /opt/m2 /opt/m2
# The original for recording only, under paths that exist in no image the delivery runs in; removed after recording.
COPY --from=original /opt/node /opt/recording/node
COPY --from=original /opt/reference /opt/recording/reference
# Delivered code is built and run as grader, an unprivileged user that cannot read the recordings. Maven works
# offline from /opt/m2 with the task image's global settings; the repository is writable for grader.
RUN set -eux; \
    sed -i 's#/opt/node/bin/node#/opt/recording/node/bin/node#' /opt/recording/reference/bin/fast-xml-parser; \
    test "$(printf '%s\n' '{"op":"parse","xml":"<a>1</a>"}' | /opt/recording/reference/bin/fast-xml-parser)" = '{"result":{"a":1}}'; \
    useradd -m -u 1001 -s /bin/bash grader; \
    printf '%s\n' '<settings><localRepository>/opt/m2/repository</localRepository><offline>true</offline></settings>' \
      > /opt/maven/conf/settings.xml; \
    chmod a+rwx /opt/m2 /opt/m2/repository; \
    ln -s /opt/maven/bin/mvn /usr/local/bin/mvn; \
    mkdir /workspace; \
    python3 --version; \
    mvn -v; \
    mvn -v | grep -q '^Apache Maven 3\.9\.16 '; \
    mvn -v | grep -q '^Java version: 21\.'; \
    for tool in git runuser setpriv; do command -v "$tool"; done
# Harbor RewardKit in its own venv: exact pin, its whole dependency closure hash-locked at build time, so test.sh runs
# it without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# RewardKit needs Python 3.12; the base image has 3.11, so uv installs a pinned 3.12 once, at build time.
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install 3.12.12; \
    mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' \
      | uv pip compile --no-cache --python 3.12.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python 3.12.12 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-python /opt/rewardkit
ENV UV_PYTHON_DOWNLOADS=never
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree), then remove Node.js and the reference command: nothing
# at grading time can run JavaScript. Node command names are traps that record each call in /var/lib/node-trap:
# /opt/node-trap/bin (first on the PATH of the delivered build and cases), and the paths the task image had for
# Node.js and the reference command.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/recording; \
    ! command -v node; \
    mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin /opt/reference/bin; \
    chmod 1733 /var/lib/node-trap; \
    for n in node nodejs npm npx corepack yarn pnpm bun deno; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node.js is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/node-trap/bin/$n"; \
      chmod 755 "/opt/node-trap/bin/$n"; \
    done; \
    for n in node npm npx corepack; do cp "/opt/node-trap/bin/$n" "/opt/node/bin/$n"; done; \
    cp /opt/node-trap/bin/node /opt/reference/bin/fast-xml-parser; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/node-trap/bin:/usr/bin:/bin node --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/fast-xml-parser </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/node-trap | wc -l)" = 2; \
    rm -f /var/lib/node-trap/*
WORKDIR /tests
CMD ["bash"]
