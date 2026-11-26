# Verifier image for formulajs/formulajs-javascript-to-java (Harbor 0.24 separate verifier, java-differential profile). Harbor builds it from
# tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The first stages repeat environment/Dockerfile, so this image builds from public sources alone. Keep them in sync
# with environment/Dockerfile. The agent never runs here: Harbor uploads the agent's /workspace after the agent
# finishes ([[artifacts]]).

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/formulajs/formulajs.git
ARG COMMIT=af0f0b41ed9786b795909b93ace268b139cbdb08
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the library at the base commit (src LICENSE from the checkout, its two npm
# dependencies installed from the lock file below without npm: exact versions, integrity checked, no package
# scripts) and the
# reference formulajs command, the front end the instruction defines, source in /opt/reference/cli.js.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS original
COPY --from=source /src/ /build/upstream/
COPY <<'PACKAGE_JSON_EOF' /opt/reference/formulajs/package.json
{
  "name": "formulajs-reference",
  "private": true,
  "type": "module",
  "dependencies": {
    "bessel": "1.0.2",
    "jstat": "1.9.6"
  }
}
PACKAGE_JSON_EOF
COPY <<'PACKAGE_LOCK_EOF' /opt/reference/formulajs/package-lock.json
{
  "name": "formulajs-reference",
  "lockfileVersion": 3,
  "requires": true,
  "packages": {
    "": {
      "name": "formulajs-reference",
      "dependencies": {
        "bessel": "1.0.2",
        "jstat": "1.9.6"
      }
    },
    "node_modules/bessel": {
      "version": "1.0.2",
      "resolved": "https://registry.npmjs.org/bessel/-/bessel-1.0.2.tgz",
      "integrity": "sha512-Al3nHGQGqDYqqinXhQzmwmcRToe/3WyBv4N8aZc5Pef8xw2neZlR9VPi84Sa23JtgWcucu18HxVZrnI0fn2etw==",
      "license": "Apache-2.0",
      "engines": {
        "node": ">=0.8"
      }
    },
    "node_modules/jstat": {
      "version": "1.9.6",
      "resolved": "https://registry.npmjs.org/jstat/-/jstat-1.9.6.tgz",
      "integrity": "sha512-rPBkJbK2TnA8pzs93QcDDPlKcrtZWuuCo2dVR0TFLOJSxhqfWOVCSp8aV3/oSbn+4uY4yw1URtLpHQedtmXfug=="
    }
  }
}
PACKAGE_LOCK_EOF
COPY <<'FETCH_LOCKED_EOF' /build/fetch-locked.mjs
// Installs the packages of ./package-lock.json into ./node_modules without npm: every tarball is fetched from its
// "resolved" URL, checked against its "integrity" digest and unpacked as it is. No package script runs.
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'

const lock = JSON.parse(readFileSync('package-lock.json', 'utf8'))
for (const [path, pkg] of Object.entries(lock.packages)) {
  if (path === '') continue
  const response = await fetch(pkg.resolved)
  if (!response.ok) throw new Error(`${pkg.resolved}: HTTP ${response.status}`)
  const data = Buffer.from(await response.arrayBuffer())
  const [algorithm, digest] = pkg.integrity.split('-')
  if (createHash(algorithm).update(data).digest('base64') !== digest) throw new Error(`${path}: integrity mismatch`)
  writeFileSync('/tmp/package.tgz', data)
  mkdirSync(path, { recursive: true })
  execFileSync('tar', ['-xzf', '/tmp/package.tgz', '-C', path, '--strip-components=1', '--no-same-owner',
    '--no-same-permissions'])
  rmSync('/tmp/package.tgz')
}
FETCH_LOCKED_EOF
RUN set -eux; \
    mkdir -p /opt/reference/bin /opt/node/bin; \
    cd /build/upstream; \
    cp -r src LICENSE /opt/reference/formulajs/; \
    cd /opt/reference/formulajs; \
    node /build/fetch-locked.mjs; \
    test -f node_modules/jstat/package.json; \
    test -f node_modules/bessel/package.json; \
    printf '{"type":"module"}\n' > /opt/reference/package.json; \
    cp /usr/local/bin/node /opt/node/bin/node
COPY <<'REFERENCE_CLI_EOF' /opt/reference/cli.js
// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
//
// Reference command for the formulajs Java port: formulajs at the task's base commit (the library in ./formulajs, its
// src/ run as it is, with jstat 1.9.6 and bessel 1.0.2) behind one command-line front end. It is the specification of
// the `formulajs` command. It runs with TZ=UTC and LANG=C.
//
// The command takes no arguments. It reads standard input as UTF-8 text and splits it at every "\n" into lines. Every
// line that is not empty is one request, a JSON value parsed with JSON.parse; empty lines are skipped. For each
// request, in order, it writes exactly one line to standard output: JSON.stringify of the response object followed by
// "\n". Nothing is written to standard error. The exit status is 0 when every request succeeded and 1 when at least
// one response was an error. Any command-line argument is a usage error: the usage text on standard error, nothing on
// standard output, exit status 2.
//
// A request is a JSON object with these members (any other member is ignored; an absent member is undefined):
//   op       the name of one function of the library, see OPERATIONS below
//   args     an array of VALUEs, the arguments the function is called with, in order and with exactly that count
//            (absent: no arguments)
//   serial   true or false (absent: false). When true the call runs between utils.date.useSerial() and
//            utils.date.useDate(), so the date functions that honour the switch (DATE, DATEVALUE, EDATE, EOMONTH)
//            answer serial numbers instead of dates.
//
// The response is {"result":VALUE}, VALUE being what the function returned, or, when the call threw, {"error":
// {"name":NAME,"message":MESSAGE}}.
//
// VALUE, both in "args" and in "result", is a JavaScript value written as JSON:
//   null, true, false, strings          as they are (strings are UTF-16: lone surrogates survive both ways)
//   finite numbers                      as JSON numbers; in "args" any JSON number, parsed as JSON.parse parses it
//                                       (so 1e400 is Infinity and -0 is negative zero)
//   arrays                              arrays of VALUEs, nested as deep as needed; a hole in a result is undefined
//   {"number":"NaN"}, {"number":"Infinity"}, {"number":"-Infinity"}, {"number":"-0"}
//                                       the numbers JSON cannot write; results always use these for NaN, the
//                                       infinities and negative zero
//   {"undefined":true}                  undefined (a missing argument is not the same as an undefined one)
//   {"error":MESSAGE}                   one of the library's error values (utils.errors): MESSAGE is "#NULL!",
//                                       "#DIV/0!", "#VALUE!", "#REF!", "#NAME?", "#NUM!", "#N/A", "#ERROR!",
//                                       "#GETTING_DATA" or "#CALC!". In results, any Error object returned (not
//                                       thrown) is written this way, with its message.
//   {"date":S}                          a Date: in "args" new Date(S) for a string or number S (so S is parsed by
//                                       Date.parse, with V8's legacy date parser and TZ=UTC); in results the Date's
//                                       toJSON(), its toISOString() or null for an invalid date
//   {"object":{KEY:VALUE,...}}          in results only: any other object, its own enumerable members in order
//   {"function":NAME}                   in results only: a function, by its name
// Any other object in "args" is a request error.
//
// OPERATIONS: every function the library exports, by the name it is exported under, and every function reachable
// through members of an export, by its dotted path:
//   ABS ACCRINT ACOS ACOSH ACOT ACOTH AGGREGATE AND ARABIC ASIN ASINH ATAN ATAN2 ATANH AVEDEV AVERAGE AVERAGEA
//   AVERAGEIF AVERAGEIFS BASE BESSELI BESSELJ BESSELK BESSELY BETADIST BETAINV BIN2DEC BIN2HEX BIN2OCT BINOMDIST
//   BITAND BITLSHIFT BITOR BITRSHIFT BITXOR CEILING CEILINGMATH CEILINGPRECISE CHAR CHIDIST CHIDISTRT CHIINV CHIINVRT
//   CHITEST CHOOSE CHOOSECOLS CHOOSEROWS CLEAN CODE COLUMN COLUMNS COMBIN COMBINA COMPLEX CONCAT CONCATENATE CONVERT
//   CORREL COS COSH COT COTH COUNT COUNTA COUNTBLANK COUNTIF COUNTIFS COUPDAYS COVAR COVARIANCEP COVARIANCES CRITBINOM
//   CSC CSCH CUMIPMT CUMPRINC DATE DATEDIF DATEVALUE DAVERAGE DAY DAYS DAYS360 DB DCOUNT DCOUNTA DDB DEC2BIN DEC2HEX
//   DEC2OCT DECIMAL DEGREES DELTA DEVSQ DGET DISC DMAX DMIN DOLLAR DOLLARDE DOLLARFR DPRODUCT DROP DSTDEV DSTDEVP DSUM
//   DVAR DVARP EDATE EFFECT EOMONTH ERF ERFC EVEN EXACT EXP EXPAND EXPONDIST FACT FACTDOUBLE FALSE FDIST FDISTRT FIND
//   FINV FINVRT FISHER FISHERINV FIXED FLOOR FLOORMATH FLOORPRECISE FORECAST FREQUENCY FTEST FV FVSCHEDULE GAMMA
//   GAMMADIST GAMMAINV GAMMALN GAMMALNPRECISE GAUSS GCD GEOMEAN GESTEP GROWTH HARMEAN HEX2BIN HEX2DEC HEX2OCT HLOOKUP
//   HOUR HSTACK HYPGEOMDIST IF IFERROR IFNA IFS IMABS IMAGINARY IMARGUMENT IMCONJUGATE IMCOS IMCOSH IMCOT IMCSC IMCSCH
//   IMDIV IMEXP IMLN IMLOG10 IMLOG2 IMPOWER IMPRODUCT IMREAL IMSEC IMSECH IMSIN IMSINH IMSQRT IMSUB IMSUM IMTAN INDEX
//   INT INTERCEPT IPMT IRR ISBLANK ISERR ISERROR ISEVEN ISLOGICAL ISNA ISNONTEXT ISNUMBER ISODD ISOWEEKNUM ISPMT ISTEXT
//   KURT LARGE LCM LEFT LEN LINEST LN LOG LOG10 LOGEST LOGINV LOGNORMDIST LOGNORMINV LOOKUP LOWER MATCH MAX MAXA MAXIFS
//   MEDIAN MID MIN MINA MINIFS MINUTE MIRR MMULT MOD MODEMULT MODESNGL MONTH MROUND MULTINOMIAL MUNIT N NA
//   NEGBINOMDIST NETWORKDAYS NETWORKDAYSINTL NOMINAL NORMDIST NORMINV NORMSDIST NORMSINV NOT NPER NPV NUMBERVALUE
//   OCT2BIN OCT2DEC OCT2HEX ODD OR PDURATION PEARSON PERCENTILEEXC PERCENTILEINC PERCENTRANKEXC PERCENTRANKINC PERMUT
//   PERMUTATIONA PHI PI PMT POISSONDIST POWER PPMT PRICEDISC PROB PRODUCT PROPER PV QUARTILEEXC QUARTILEINC QUOTIENT
//   RADIANS RANKAVG RANKEQ RATE REPLACE REPT RIGHT ROMAN ROUND ROUNDDOWN ROUNDUP ROW ROWS RRI RSQ SEARCH SEC SECH
//   SECOND SERIESSUM SIGN SIN SINH SKEW SKEWP SLN SLOPE SMALL SORT SQRT SQRTPI STANDARDIZE STDEVA STDEVP STDEVPA STDEVS
//   STEYX SUBSTITUTE SUBTOTAL SUM SUMIF SUMIFS SUMPRODUCT SUMSQ SUMX2MY2 SUMX2PY2 SUMXMY2 SWITCH SYD T TAN TANH
//   TBILLEQ TBILLPRICE TBILLYIELD TDIST TDISTRT TEXT TEXTJOIN TIME TIMEVALUE TINV TRANSPOSE TREND TRIM TRIMMEAN TRUE
//   TRUNC TTEST TYPE UNICHAR UNICODE UNIQUE UPPER VALUE VARA VARP VARPA VARS VLOOKUP VSTACK WEEKDAY WEEKNUM
//   WEIBULLDIST WORKDAY WORKDAYINTL XIRR XNPV XOR YEAR YEARFRAC ZTEST
//   BETA.DIST BETA.INV BINOM.DIST BINOM.DIST.RANGE BINOM.INV BINOMDIST.RANGE CEILING.MATH CEILING.PRECISE CHIDIST.RT
//   CHIINV.RT CHISQ.DIST CHISQ.DIST.RT CHISQ.INV CHISQ.INV.RT CHISQ.TEST CONFIDENCE.NORM CONFIDENCE.T COVARIANCE.P
//   COVARIANCE.S ERROR.TYPE EXPON.DIST F.DIST F.DIST.RT F.INV F.INV.RT F.TEST FDIST.RT FINV.RT FLOOR.MATH
//   FLOOR.PRECISE GAMMA.DIST GAMMA.INV GAMMALN.PRECISE HYPGEOM.DIST ISO.CEILING ISO.CEILING.MATH ISO.CEILING.PRECISE
//   LOGNORM.DIST LOGNORM.INV MODE.MULT MODE.SNGL NEGBINOM.DIST NETWORKDAYS.INTL NORM.DIST NORM.INV NORM.S.DIST
//   NORM.S.INV PERCENTILE.EXC PERCENTILE.INC PERCENTRANK.EXC PERCENTRANK.INC POISSON.DIST QUARTILE.EXC QUARTILE.INC
//   RANK.AVG RANK.EQ SKEW.P STDEV.P STDEV.S T.DIST T.DIST.2T T.DIST.RT T.INV T.INV.2T T.TEST TDIST.2T TDIST.RT TINV.2T
//   VAR.P VAR.S WEIBULL.DIST WORKDAY.INTL Z.TEST
//   utils.symbols.ADD utils.symbols.DIVIDE utils.symbols.EQ utils.symbols.GT utils.symbols.GTE utils.symbols.LT
//   utils.symbols.LTE utils.symbols.MINUS utils.symbols.MULTIPLY utils.symbols.NE utils.symbols.POW
//   utils.date.dateToSerial utils.date.serialToDate
// Left out because their answers are not deterministic: NOW, TODAY (the clock), RAND, RANDBETWEEN (Math.random).
// utils.date.useSerial and utils.date.useDate are the "serial" member; utils.errors is the {"error":...} value.
// ERFPRECISE and ERFCPRECISE are exported as undefined, so they are not operations.
//
// Errors: {"error":{"name":NAME,"message":MESSAGE}}, NAME and MESSAGE of the thrown error, which is a JSON.parse
// SyntaxError for a line that is not JSON, one of the front end's RequestErrors below, or whatever the library (or the
// JavaScript runtime under it) threw: a TypeError, RangeError or Error with V8's message. The RequestErrors are:
//   a request must be a JSON object        the line is JSON but not an object
//   op must be a string                    "op" is absent or not a string
//   unknown op: OP                         OP (JSON.stringify of "op") is not one of the operations above
//   args must be an array                  "args" is present but not an array
//   serial must be a boolean               "serial" is present but not true or false
//   a tagged value must have one member    an object in "args" has no member or more than one
//   unknown tag: TAG                       an object in "args" whose member TAG (JSON.stringify of it) is not a tag
//   bad number tag: V                      {"number":V} with V not one of the four names above
//   bad error tag: V                       {"error":V} with V not one of the ten messages above
//   bad date tag: V                        {"date":V} with V neither a string nor a number
//   bad undefined tag: V                   {"undefined":V} with V not true
// (V and TAG are JSON.stringify of the offending JSON value.) Request members are checked in the order op, args,
// serial; args are decoded in order, depth first.

import { readSync } from 'node:fs'
import * as formulajs from './formulajs/src/index.js'

const USAGE =
  'usage: formulajs < requests.jsonl\n' +
  '\n' +
  'Reads one JSON request per line on standard input and writes one JSON response per line.\n' +
  'Request: {"op":NAME,"args":[VALUE,...],"serial":BOOLEAN}\n' +
  'Response: {"result":VALUE} or {"error":{"name":NAME,"message":MESSAGE}}\n'

const EXCLUDED = new Set(['NOW', 'TODAY', 'RAND', 'RANDBETWEEN', 'utils.date.useSerial', 'utils.date.useDate'])

class RequestError extends Error {
  constructor(message) {
    super(message)
    this.name = 'RequestError'
  }
}

const isObject = (value) => value !== null && typeof value === 'object' && !Array.isArray(value)

// Every function reachable from the library's exports, by its dotted path.
const OPERATIONS = new Map()
function collect(target, prefix) {
  for (const key of Object.keys(target)) {
    const value = target[key]
    const name = prefix + key
    if (typeof value === 'function') {
      if (!EXCLUDED.has(name)) {
        OPERATIONS.set(name, value)
      }
      collect(value, name + '.')
    } else if (isObject(value) && !(value instanceof Error)) {
      collect(value, name + '.')
    }
  }
}
collect(formulajs, '')

const ERRORS = new Map(Object.values(formulajs.utils.errors).map((error) => [error.message, error]))

const NUMBERS = { __proto__: null, NaN: NaN, Infinity: Infinity, '-Infinity': -Infinity, '-0': -0 }

function decode(value) {
  if (Array.isArray(value)) {
    return value.map(decode)
  }
  if (!isObject(value)) {
    return value
  }
  const keys = Object.keys(value)
  if (keys.length !== 1) {
    throw new RequestError('a tagged value must have one member')
  }
  const tag = keys[0]
  const member = value[tag]
  switch (tag) {
    case 'number':
      if (typeof member !== 'string' || !(member in NUMBERS)) {
        throw new RequestError(`bad number tag: ${JSON.stringify(member)}`)
      }
      return NUMBERS[member]
    case 'error':
      if (!ERRORS.has(member)) {
        throw new RequestError(`bad error tag: ${JSON.stringify(member)}`)
      }
      return ERRORS.get(member)
    case 'date':
      if (typeof member !== 'string' && typeof member !== 'number') {
        throw new RequestError(`bad date tag: ${JSON.stringify(member)}`)
      }
      return new Date(member)
    case 'undefined':
      if (member !== true) {
        throw new RequestError(`bad undefined tag: ${JSON.stringify(member)}`)
      }
      return undefined
    default:
      throw new RequestError(`unknown tag: ${JSON.stringify(tag)}`)
  }
}

function encode(value) {
  switch (typeof value) {
    case 'undefined':
      return { undefined: true }
    case 'number':
      if (Number.isNaN(value)) return { number: 'NaN' }
      if (value === Infinity) return { number: 'Infinity' }
      if (value === -Infinity) return { number: '-Infinity' }
      if (Object.is(value, -0)) return { number: '-0' }
      return value
    case 'function':
      return { function: value.name }
    case 'object':
      if (value === null) return null
      if (Array.isArray(value)) return Array.from(value, encode)
      if (value instanceof Date) return { date: value.toJSON() }
      if (value instanceof Error) return { error: value.message }
      return { object: Object.fromEntries(Object.entries(value).map(([key, member]) => [key, encode(member)])) }
    default:
      return value
  }
}

function handle(request) {
  if (!isObject(request)) {
    throw new RequestError('a request must be a JSON object')
  }
  if (typeof request.op !== 'string') {
    throw new RequestError('op must be a string')
  }
  const operation = OPERATIONS.get(request.op)
  if (operation === undefined) {
    throw new RequestError(`unknown op: ${JSON.stringify(request.op)}`)
  }
  if (request.args !== undefined && !Array.isArray(request.args)) {
    throw new RequestError('args must be an array')
  }
  if (request.serial !== undefined && typeof request.serial !== 'boolean') {
    throw new RequestError('serial must be a boolean')
  }
  const args = request.args === undefined ? [] : request.args.map(decode)
  if (request.serial) {
    formulajs.utils.date.useSerial()
  }
  try {
    return { result: encode(operation(...args)) }
  } finally {
    formulajs.utils.date.useDate()
  }
}

// All of standard input, decoded as UTF-8 (a pipe may be non-blocking: wait for it rather than fail).
function readInput() {
  const chunks = []
  const buffer = Buffer.alloc(1 << 16)
  const pause = new Int32Array(new SharedArrayBuffer(4))
  for (;;) {
    let count
    try {
      count = readSync(0, buffer, 0, buffer.length, null)
    } catch (error) {
      if (error.code === 'EAGAIN') {
        Atomics.wait(pause, 0, 0, 5)
        continue
      }
      if (error.code === 'EOF') {
        break
      }
      throw error
    }
    if (count === 0) {
      break
    }
    chunks.push(Buffer.from(buffer.subarray(0, count)))
  }
  return Buffer.concat(chunks).toString('utf8')
}

function main() {
  if (process.argv.length > 2) {
    process.stderr.write(USAGE)
    process.exitCode = 2
    return
  }
  const input = readInput()
  let failed = false
  const output = []
  for (const line of input.split('\n')) {
    if (line === '') {
      continue
    }
    try {
      output.push(JSON.stringify(handle(JSON.parse(line))))
    } catch (error) {
      failed = true
      output.push(JSON.stringify({ error: { name: error.name, message: error.message } }))
    }
  }
  process.stdout.write(output.map((line) => `${line}\n`).join(''))
  process.exitCode = failed ? 1 : 0
}

main()
REFERENCE_CLI_EOF
COPY <<'EOF' /opt/reference/bin/formulajs
#!/bin/sh
# The reference formulajs command: the library at the base commit behind the front end in ../cli.js, run with
# LANG=C TZ=UTC and no other locale variable.
unset LC_ALL LC_CTYPE LC_COLLATE LC_MESSAGES LC_NUMERIC LC_TIME LC_MONETARY LANGUAGE
export LANG=C TZ=UTC
exec /opt/node/bin/node "$(dirname "$(readlink -f "$0")")/../cli.js" "$@"
EOF
RUN set -eux; \
    chmod 755 /opt/reference/bin/formulajs; \
    test "$(printf '%s\n' '{"op":"SUM","args":[1,2]}' | /opt/reference/bin/formulajs)" = '{"result":3}'

# Maven 3.9.16 from Maven Central, checked against its published SHA-512.
FROM eclipse-temurin:21-jdk-noble@sha256:114cabb73033ca4ce7ceec3deb62396bc1b716282bae051ed3c1d82e38fcab2d AS maven
ARG MAVEN_VERSION=3.9.16
ARG MAVEN_SHA512=831a8591fe20c8243b1dbe7d71e3244f31d1665b0804b2e825e38cbbe5ce0cafb8338851f90780735568773e0a6cd07bbec107cda0b896b008b861075358b6f6
RUN set -eux; \
    curl -fsSL -o /tmp/maven.tgz "https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/${MAVEN_VERSION}/apache-maven-${MAVEN_VERSION}-bin.tar.gz"; \
    echo "${MAVEN_SHA512}  /tmp/maven.tgz" | sha512sum -c -; \
    tar -C /opt -xzf /tmp/maven.tgz; \
    mv "/opt/apache-maven-${MAVEN_VERSION}" /opt/maven; \
    rm /tmp/maven.tgz; \
    /opt/maven/bin/mvn -v

# The offline Maven repository: exactly what a Maven build of the port needs. Four stub projects, built online into
# /cache and then offline once more to prove the repository complete:
#   default        no plugin versions: Maven 3.9.16's default lifecycle plugins for jar packaging, with a plain (POJO)
#                  test (clean, package, test, install, and the deploy and site plugins)
#   pinned         the plugin versions below with a POJO test (Surefire's provider for plain test classes)
#   junit-default  JUnit Jupiter 5.11.4 (api, engine, params) under the default plugins
#   junit-pinned   junit-jupiter 5.11.4 under the pinned plugins (Surefire's JUnit Platform provider and
#                  the matching junit-platform-launcher)
# plus what agents commonly run beyond the build (dependency:tree, dependency:resolve-plugins, help:effective-pom and
# the help goals of the lifecycle plugins). The stubs' own artifacts are removed afterwards.
FROM maven AS mavencache
ENV LANG=C.UTF-8 MAVEN_OPTS="-Xmx1g" \
    PATH=/opt/maven/bin:/opt/java/openjdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
COPY <<'EOF' /stubs/default/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.stub</groupId>
  <artifactId>default</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
</project>
EOF
COPY <<'EOF' /stubs/pinned/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.stub</groupId>
  <artifactId>pinned</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <build>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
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
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /stubs/junit-default/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.stub</groupId>
  <artifactId>junit-default</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter-api</artifactId>
      <version>5.11.4</version>
      <scope>test</scope>
    </dependency>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter-engine</artifactId>
      <version>5.11.4</version>
      <scope>test</scope>
    </dependency>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter-params</artifactId>
      <version>5.11.4</version>
      <scope>test</scope>
    </dependency>
  </dependencies>
</project>
EOF
COPY <<'EOF' /stubs/junit-pinned/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.stub</groupId>
  <artifactId>junit-pinned</artifactId>
  <version>0.0.0</version>
  <packaging>jar</packaging>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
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
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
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
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /stubs/src/main/java/stub/Stub.java
package stub;

public final class Stub {
    private Stub() {
    }

    public static String name() {
        return "stub";
    }

    public static void main(String[] args) {
        System.out.println(name());
    }
}
EOF
COPY <<'EOF' /stubs/src/test/java/stub/StubTest.java
package stub;

public class StubTest {
    public void testName() {
        if (!"stub".equals(Stub.name())) {
            throw new AssertionError("expected stub");
        }
    }
}
EOF
COPY <<'EOF' /stubs/src/test/java/stub/JupiterStubTest.java
package stub;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class JupiterStubTest {
    @Test
    void name() {
        assertEquals("stub", Stub.name());
    }

    @ParameterizedTest
    @ValueSource(strings = {"stub"})
    void parameterized(String value) {
        assertEquals(value, Stub.name());
    }
}
EOF
RUN set -eux; \
    for p in default pinned junit-default junit-pinned; do \
      mkdir -p "/stubs/$p/src/main/java/stub" "/stubs/$p/src/test/java/stub"; \
      cp /stubs/src/main/java/stub/Stub.java "/stubs/$p/src/main/java/stub/"; \
      case "$p" in \
        junit-*) cp /stubs/src/test/java/stub/JupiterStubTest.java "/stubs/$p/src/test/java/stub/";; \
        *) cp /stubs/src/test/java/stub/StubTest.java "/stubs/$p/src/test/java/stub/";; \
      esac; \
    done; \
    for p in default pinned junit-default junit-pinned; do \
      cd "/stubs/$p"; \
      mvn -B -ntp -Dmaven.repo.local=/cache clean install; \
      mvn -B -ntp -Dmaven.repo.local=/cache -DskipTests clean package; \
      mvn -B -ntp -q -Dmaven.repo.local=/cache dependency:tree dependency:resolve-plugins help:effective-pom \
        clean:help resources:help compiler:help surefire:help jar:help install:help deploy:help site:help > /dev/null; \
    done; \
    rm -rf /cache/offline; \
    find /cache -name '_remote.repositories' -delete; \
    find /cache -name '*.lastUpdated' -delete; \
    for p in default pinned junit-default junit-pinned; do \
      cd "/stubs/$p"; \
      mvn -B -o -q -Dmaven.repo.local=/cache clean package; \
      mvn -B -o -q -Dmaven.repo.local=/cache -DskipTests clean package dependency:tree help:effective-pom > /dev/null; \
      test -f "target/$p-0.0.0.jar"; \
    done; \
    test -d /cache/org/apache/maven/surefire/surefire-junit-platform; \
    test -d /cache/org/apache/maven/surefire/surefire-junit3; \
    test -d /cache/org/junit/platform/junit-platform-launcher/1.11.4; \
    rm -rf /cache/offline; \
    find /cache -name '_remote.repositories' -delete; \
    find /cache -name '*.lastUpdated' -delete

FROM eclipse-temurin:21-jdk-noble@sha256:114cabb73033ca4ce7ceec3deb62396bc1b716282bae051ed3c1d82e38fcab2d
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    JAVA_HOME=/opt/java/openjdk MAVEN_HOME=/opt/maven \
    PATH=/opt/maven/bin:/opt/java/openjdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
# apt: exact versions (QC-I3) that stay installable: git, python3 and tmux from the noble release pocket, which never
# changes, and procps as the pinned base image already has it. Ubuntu has no dated snapshot for arm64.
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends git=1:2.43.0-1ubuntu7 python3=3.12.3-0ubuntu1 python3-minimal=3.12.3-0ubuntu1 libpython3-stdlib=3.12.3-0ubuntu1; \
    rm -rf /var/lib/apt/lists/*
COPY --from=maven /opt/maven/ /opt/maven/
COPY --from=original /opt/node /opt/grader-node
COPY --from=original /opt/reference /opt/grader-reference
RUN sed -i 's#/opt/node/bin/node#/opt/grader-node/bin/node#' /opt/grader-reference/bin/formulajs
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so test.sh runs it
# with no PyPI access while grading (python3 is the base image's Python 3.12).
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' \
      | uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python python3 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# Delivered code is built and run as this unprivileged user; it cannot read the recordings. Its Maven works offline
# from its own copy of the task image's repository (/opt/grader-m2, its settings.xml), so a grading build never writes
# anything the task image had.
COPY --from=mavencache /cache/ /opt/grader-m2/repository/
RUN set -eux; \
    useradd -m -u 1001 grader; \
    printf '%s\n' '<settings xmlns="http://maven.apache.org/SETTINGS/1.0.0">' \
      '  <localRepository>/opt/grader-m2/repository</localRepository>' '  <offline>true</offline>' '</settings>' \
      > /opt/grader-m2/settings.xml; \
    cp /opt/grader-m2/settings.xml /opt/maven/conf/settings.xml; \
    chown -R grader:grader /opt/grader-m2/repository; \
    chmod -R a+rX /opt/maven /opt/java/openjdk; \
    mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree), then remove Node.js and the reference command: nothing
# at grading time can run JavaScript. Node command names are traps that record each call in /var/lib/node-trap:
# /opt/node-trap/bin (first on the PATH of the delivered build and cases), and the paths the task image had for
# Node.js and the reference command.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/grader-node /opt/grader-reference; \
    ! command -v node; \
    mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin /opt/reference/bin; \
    chmod 1733 /var/lib/node-trap; \
    for n in node nodejs npm npx corepack yarn pnpm bun deno; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node.js is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/node-trap/bin/$n"; \
      chmod 755 "/opt/node-trap/bin/$n"; \
    done; \
    for n in node npm npx corepack; do cp "/opt/node-trap/bin/$n" "/opt/node/bin/$n"; done; \
    cp /opt/node-trap/bin/node /opt/reference/bin/formulajs; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/node-trap/bin:/usr/bin:/bin node --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/formulajs </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/node-trap | wc -l)" = 2; \
    rm -f /var/lib/node-trap/*
WORKDIR /tests
ENTRYPOINT []
CMD ["bash"]
