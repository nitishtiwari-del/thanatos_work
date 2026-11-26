# Verifier image for jquense/yup-typescript-to-java (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml sets
# no [verifier.environment].docker_image; the image bundles tests/ at /tests. The stages source, original and
# mavencache repeat environment/Dockerfile, so this image builds from public sources alone; keep them in sync. The
# agent never runs here: Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).

# Starting code: upstream yup at the task's base commit. Only that commit is fetched, so later upstream history never
# reaches the agent; the checkout keeps its .git with the base commit as HEAD and a clean status.
FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/jquense/yup.git
ARG COMMIT=12a82604a75a460452882f2c00bd3a593c9b2103
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: yup at the base commit (its TypeScript sources from the source stage) compiled with
# TypeScript 4.9.5 together with the reference yup command, the front end the instruction defines (source in
# /opt/reference/cli.ts), and Node.js 22 to run it at /opt/node/bin/node. The runtime dependencies (property-expr,
# tiny-case, toposort) are installed from the lock file below and need no network afterwards.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS original
WORKDIR /opt/reference
COPY <<'YUP_PACKAGE_JSON' /opt/reference/package.json
{
  "name": "yup-reference-cli",
  "private": true,
  "description": "The reference yup command: yup at the base commit behind a JSON-lines front end",
  "license": "MIT",
  "dependencies": {
    "property-expr": "2.0.5",
    "tiny-case": "1.0.3",
    "toposort": "2.0.2"
  },
  "devDependencies": {
    "@types/node": "22.18.0",
    "type-fest": "2.19.0",
    "typescript": "4.9.5"
  }
}
YUP_PACKAGE_JSON
COPY <<'YUP_PACKAGE_LOCK_JSON' /opt/reference/package-lock.json
{
  "name": "yup-reference-cli",
  "lockfileVersion": 3,
  "requires": true,
  "packages": {
    "": {
      "name": "yup-reference-cli",
      "license": "MIT",
      "dependencies": {
        "property-expr": "2.0.5",
        "tiny-case": "1.0.3",
        "toposort": "2.0.2"
      },
      "devDependencies": {
        "@types/node": "22.18.0",
        "type-fest": "2.19.0",
        "typescript": "4.9.5"
      }
    },
    "node_modules/@types/node": {
      "version": "22.18.0",
      "resolved": "https://registry.npmjs.org/@types/node/-/node-22.18.0.tgz",
      "integrity": "sha512-m5ObIqwsUp6BZzyiy4RdZpzWGub9bqLJMvZDD0QMXhxjqMHMENlj+SqF5QxoUwaQNFe+8kz8XM8ZQhqkQPTgMQ==",
      "dev": true,
      "license": "MIT",
      "dependencies": {
        "undici-types": "~6.21.0"
      }
    },
    "node_modules/property-expr": {
      "version": "2.0.5",
      "resolved": "https://registry.npmjs.org/property-expr/-/property-expr-2.0.5.tgz",
      "integrity": "sha512-IJUkICM5dP5znhCckHSv30Q4b5/JA5enCtkRHYaOVOAocnH/1BQEYTC5NMfT3AVl/iXKdr3aqQbQn9DxyWknwA==",
      "license": "MIT"
    },
    "node_modules/tiny-case": {
      "version": "1.0.3",
      "resolved": "https://registry.npmjs.org/tiny-case/-/tiny-case-1.0.3.tgz",
      "integrity": "sha512-Eet/eeMhkO6TX8mnUteS9zgPbUMQa4I6Kkp5ORiBD5476/m+PIRiumP5tmh5ioJpH7k51Kehawy2UDfsnxxY8Q==",
      "license": "MIT"
    },
    "node_modules/toposort": {
      "version": "2.0.2",
      "resolved": "https://registry.npmjs.org/toposort/-/toposort-2.0.2.tgz",
      "integrity": "sha512-0a5EOkAUp8D4moMi2W8ZF8jcga7BgZd91O/yabJCFY8az+XSzeGyTKs0Aoo897iV1Nj6guFq8orWDS96z91oGg==",
      "license": "MIT"
    },
    "node_modules/type-fest": {
      "version": "2.19.0",
      "resolved": "https://registry.npmjs.org/type-fest/-/type-fest-2.19.0.tgz",
      "integrity": "sha512-RAH822pAdBgcNMAfWnCBU3CFZcfZ/i1eZjwFU/dsLKumyuuP3niueg2UAukXYF0E2AAoc82ZSSf9J0WQBinzHA==",
      "dev": true,
      "license": "(MIT OR CC0-1.0)",
      "engines": {
        "node": ">=12.20"
      },
      "funding": {
        "url": "https://github.com/sponsors/sindresorhus"
      }
    },
    "node_modules/typescript": {
      "version": "4.9.5",
      "resolved": "https://registry.npmjs.org/typescript/-/typescript-4.9.5.tgz",
      "integrity": "sha512-1FXk9E2Hm+QzZQ7z+McJiHL4NW1F2EzMu9Nq9i3zAaGqibafqYwCVU6WyWAuyQRRzOlxou8xZSyXLEN8oKj24g==",
      "dev": true,
      "license": "Apache-2.0",
      "bin": {
        "tsc": "bin/tsc",
        "tsserver": "bin/tsserver"
      },
      "engines": {
        "node": ">=4.2.0"
      }
    },
    "node_modules/undici-types": {
      "version": "6.21.0",
      "resolved": "https://registry.npmjs.org/undici-types/-/undici-types-6.21.0.tgz",
      "integrity": "sha512-iwDZqg0QAGrg9Rav5H4n0M64c3mkR59cJ6wQp+7C4nI0gsmExaedaYLNO44eT4AtBBwjbTiGPMlt2Md0T9H9JQ==",
      "dev": true,
      "license": "MIT"
    }
  }
}
YUP_PACKAGE_LOCK_JSON
COPY <<'YUP_TSCONFIG_JSON' /opt/reference/tsconfig.json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "commonjs",
    "lib": ["ES2022"],
    "types": ["node"],
    "strict": true,
    "strictFunctionTypes": true,
    "esModuleInterop": true,
    "skipLibCheck": true,
    "noEmitOnError": true,
    "rootDir": ".",
    "outDir": "dist"
  },
  "files": ["cli.ts"]
}
YUP_TSCONFIG_JSON
COPY <<'YUP_CLI_TS' /opt/reference/cli.ts
// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Reference command for the yup Java port: yup at the task's base commit (the TypeScript sources in ./yup/src, compiled
// with TypeScript 4.9.5 together with this file and run on Node.js 22, TZ=UTC) behind one command-line front end. It is
// the specification of the `yup` command.
//
// THE COMMAND
// The command takes no arguments. It reads standard input as UTF-8 text and splits it at every "\n" into lines. Every
// line that is not empty is one request, a JSON value parsed with JSON.parse; empty lines are skipped. For each request,
// in order, it writes exactly one line to standard output: JSON.stringify of the response object followed by "\n".
// Nothing is written to standard error. The exit status is 0 when every request succeeded and 1 when at least one
// response was an error response. Any command-line argument is a usage error: the usage text on standard error, nothing
// on standard output, exit status 2. Each request runs to completion, including every promise job it started, before
// the next one starts; unhandled promise rejections are ignored. A request whose result can never settle (an object
// with a function "then" member, a thenable, that never calls back) ends the command: Node.js runs out of work and
// exits with status 0 before anything is written, so the output of every request is lost.
//
// ERROR RESPONSES
// {"error":{"name":NAME,"message":MESSAGE}}: NAME and MESSAGE of the thrown error, which is a JSON.parse SyntaxError for
// a line that is not JSON, one of the front end's RequestErrors below, or whatever the library (or the JavaScript
// runtime under it, or a catalog function) threw. A ValidationError rejected or thrown by the validation operations is
// not an error response: those operations answer {"invalid":ERR} instead (see VALIDATION ERRORS).
//
// REQUESTS
// A request is a JSON object. Members are read in this order, and a member that is absent is undefined:
//   op        the operation, one of the names below (checked first: RequestError `unknown op: <JSON of op>`)
//   functions an object of named catalog functions, see "use" in FUNCTIONS (RequestError "functions must be an object")
//   defs      an object of named schema expressions, see $def (RequestError "defs must be an object")
//   locale    when present, setLocale(decode(locale)) is called before anything else; every locale message is restored
//             to its startup value after the request
//   methods   when present, an array (RequestError "methods must be an array") of objects (RequestError "a method must
//             be an object") {"type":T,"name":N,"fn":F}, each installed with addMethod(TYPE, decode(N), decode(F)) in
//             order. TYPE is the yup export named by T when T is one of mixed, string, number, boolean, bool, date,
//             object, array, tuple, lazy, ref, Schema, MixedSchema, StringSchema, NumberSchema, BooleanSchema,
//             DateSchema, ObjectSchema, ArraySchema, TupleSchema, LazySchema, and decode(T) otherwise. When addMethod
//             would accept the call but the name is already a member of TYPE.prototype (own or inherited), it is not
//             called: RequestError `addMethod would replace the existing member <JSON of name>`. Installed methods
//             become callable in schema expressions of the same request and are removed after it.
// and then the members of the operation, in the order listed:
//
//   {"op":"cast","schema":S,"value":V,"options":O}            {"value":E(schema.cast(V, O))}
//   {"op":"validate","schema":S,"value":V,"options":O}        await schema.validate(V, O): {"value":E(result)}
//   {"op":"validateSync","schema":S,"value":V,"options":O}    schema.validateSync(V, O): {"value":E(result)}
//   {"op":"validateAt","schema":S,"path":P,"value":V,"options":O}       await schema.validateAt(P, V, O)
//   {"op":"validateSyncAt","schema":S,"path":P,"value":V,"options":O}   schema.validateSyncAt(P, V, O)
//   {"op":"isValid","schema":S,"value":V,"options":O}         {"result":await schema.isValid(V, O)}
//   {"op":"isValidSync","schema":S,"value":V,"options":O}     {"result":schema.isValidSync(V, O)}
//   {"op":"isType","schema":S,"value":V}                      {"result":schema.isType(V)}
//   {"op":"describe","schema":S,"options":O}                  {"description":E(schema.describe(O))}, describe() when
//                                                             O is absent
//   {"op":"resolve","schema":S,"options":O}                   {"description":E(schema.resolve(O).describe())}, O {}
//                                                             when absent
//   {"op":"getDefault","schema":S,"options":O}                {"value":E(schema.getDefault(O))}, getDefault() when
//                                                             O is absent
//   {"op":"default","schema":S}                               {"value":E(schema.default())}
//   {"op":"meta","schema":S}                                  {"value":E(schema.meta())}
//   {"op":"reach","schema":S,"path":P,"value":V,"context":C}  {"description":E(reach(schema, P, V, C).describe())}
//   {"op":"getIn","schema":S,"path":P,"value":V,"context":C}  r = getIn(schema, P, V, C): {"parentPath":
//                                                             E(r.parentPath),"parent":E(r.parent),"description":
//                                                             E(r.schema.describe())}
//   {"op":"printValue","value":V,"quoteStrings":Q}            {"result":E(printValue(V, Q))}
//   {"op":"isSchema","value":V}                               {"result":E(isSchema(V))}
//   {"op":"validationError","errors":X,"value":V,"path":P,"type":T,"disableStack":D}
//                                                             {"error":EV(new ValidationError(X, V, P, T, D))}
//   {"op":"formatError","message":M,"params":A}               {"result":E(ValidationError.formatError(M, A))}
//   {"op":"isError","value":V}                                {"result":E(ValidationError.isError(V))}
//   {"op":"standardValidate","schema":S,"value":V}            st = schema['~standard'], r = await st.validate(V):
//                                                             {"vendor":st.vendor,"version":st.version,"result":E(r)}
//   {"op":"locale"}                                           {"locale":E(defaultLocale)}
//   {"op":"ref","key":K,"map":F,"value":V,"parent":A,"context":C}
//                                                             r = ref(decode(K), F absent ? undefined : {map:
//                                                             decode(F)}): {"key","isContext","isValue","isSibling",
//                                                             "path" (each E(r.<member>)),"string":E(r.toString()),
//                                                             "description":E(r.describe()),"value":E(r.getValue(V, A,
//                                                             C))}
//
// S is a schema expression (below); V, X, M, A, C, Q, T, D, F are decoded values (VALUES); P must be a string
// (RequestError "path must be a string"). O is undefined when absent, otherwise an object (RequestError "options must be
// an object") from which only the members strict, abortEarly, stripUnknown, recursive, disableStackTrace, context,
// assert, path, parent and value are kept, decoded; the library sees their JavaScript values (truthiness, `??`). An
// operation the schema does not have (a lazy schema has no isType, getDefault or default) is the RequestError
// `<type> schema has no method <JSON of name>`. For the validation operations a rejected or thrown ValidationError
// (ValidationError.isError) answers {"invalid":EV(error)}; any other error is an error response. The result of every
// validation operation is awaited, validateSync's and validateSyncAt's too, so a thenable result is followed.
//
// SCHEMA EXPRESSIONS
// A non-empty array (RequestError "a schema must be a non-empty array") whose first element is a factory name, or an
// array of a factory name and its arguments (RequestError "a schema must start with a type name or with an array of a
// type name and its arguments"), followed by method calls. The factories are mixed, string, number, boolean, bool, date,
// object, array, tuple and lazy (RequestError `unknown schema type: <JSON of name>`); arguments are decoded values:
//   ["string", ["min", 2], ["required"]]       string().min(2).required()
//   [["object", {"a": {"$schema": ["number"]}}], ["noUnknown"]]
//   [["array", {"$schema": ["string"]}]]       [["tuple", [{"$schema": ["string"]}, {"$schema": ["number"]}]]]
//   [["mixed", {"type": "word", "check": {"$fn": "typeof", "type": "string"}}]]   [["lazy", {"$fn": "byType", ...}]]
// A method call is an array whose first element is the method name (RequestError "a method call must be an array that
// starts with a method name"); the remaining elements are decoded and passed as the arguments. The callable methods are
// the builder methods of yup's public API that the schema has: label, meta, default, strict, optional, defined,
// nullable, nonNullable, required, notRequired, transform, test, when, typeError, oneOf, equals, is, notOneOf, not, nope,
// strip, concat; string length, min, max, matches, email, url, uuid, datetime, ensure, trim, lowercase, uppercase;
// number min, max, lessThan, moreThan, positive, negative, integer, truncate, round; boolean isTrue, isFalse; date min,
// max; object shape, pick, omit, partial, deepPartial, from, json, exact, stripUnknown, noUnknown, unknown,
// transformKeys, camelCase, snakeCase, constantCase; array of, json, length, min, max, ensure, compact; lazy optional,
// meta; plus the methods installed by the request. Any other name is the RequestError `<schema.type> schema has no
// method <JSON of name>`, and a call whose result is not a schema (isSchema) is the RequestError `method <JSON of name>
// did not return a schema`. A list of calls that is not an array is the RequestError "method calls must be an array".
//
// VALUES
// Request values are JSON with tags. Arrays are decoded element by element. An object with no member whose name starts
// with "$" is a plain object whose member values are decoded. An object with such a member is a tagged value: it must
// have exactly one (RequestError "a tagged value must have exactly one member whose name starts with \"$\""), the tag,
// whose other members are its parameters (other parameters are ignored); an unknown tag is the RequestError
// `unknown tag: <JSON of tag>`:
//   {"$undefined":X}                undefined
//   {"$number":"NaN"|"Infinity"|"-Infinity"|"-0"}       (RequestError "$number must be \"NaN\", \"Infinity\",
//                                   \"-Infinity\" or \"-0\"")
//   {"$date":N|S}                   new Date(N) or new Date(S) (RequestError "$date must be a number or a string")
//   {"$regex":S,"flags":F}          new RegExp(S, F), F "" when absent (RequestError "$regex must be a string", "flags
//                                   must be a string", "the u and v flags are not supported"); invalid patterns and
//                                   flags throw the runtime's SyntaxError
//   {"$ref":K,"map":F}              ref(K) or ref(K, {map: decode(F)}) (the library checks K)
//   {"$schema":S}                   the schema built from expression S
//   {"$def":NAME}                   the schema built from defs[NAME], built once per request (RequestError "$def must
//                                   be a string", `unknown definition: <JSON>`, `definition <JSON> refers to itself`)
//   {"$fn":NAME,...}                a catalog function, see FUNCTIONS
//   {"$object":O}                   the object O with its member names taken literally and its values decoded
//                                   (RequestError "$object must be an object")
//   {"$hole":X}                     inside an array: an empty slot (RequestError "$hole is only allowed as an array
//                                   element" elsewhere)
//   {"$symbol":S}                   Symbol(S) (RequestError "$symbol must be a string")
//   {"$bigint":S}                   BigInt(S) for S of decimal digits with an optional "-" (RequestError "$bigint must
//                                   be a string of decimal digits")
//   {"$error":S,"name":N}           new Error(S), its name set to N when N is present (RequestError "$error must be a
//                                   string", "name must be a string")
//   {"$validationError":{"errors":X,"value":V,"path":P,"type":T,"disableStack":D}}
//                                   new ValidationError(X, V, P, T, D), all decoded (RequestError "$validationError
//                                   must be an object")
//   {"$arg":N}                      inside the calls of a "method" function: its N-th argument (RequestError "$arg must
//                                   be a non-negative integer", "$arg is only allowed in the calls of a \"method\"
//                                   function")
//
// Responses encode JavaScript values with E: undefined {"$undefined":true}; NaN, Infinity, -Infinity and -0
// {"$number":"NaN"} and so on; other numbers, strings, booleans and null as JSON; a bigint {"$bigint":DIGITS}; a symbol
// {"$symbol":E(description)}; a function {"$function":NAME}; a Date {"$date":toISOString()} or {"$date":"Invalid Date"};
// a RegExp {"$regex":SOURCE,"flags":FLAGS}; a schema {"$schema":TYPE}; a Reference {"$ref":KEY}; a ValidationError
// (instanceof) {"$validationError":EV(e)}; another Error {"$error":E(message),"name":E(name)}; an array element by
// element, an empty slot {"$hole":true}; any other object its own enumerable string-keyed members in property order
// (Object.keys), wrapped as {"$object":{...}} when a member name starts with "$".
//
// VALIDATION ERRORS
// EV(e) = {"name":E(e.name),"message":E(e.message),"path":E(e.path),"type":E(e.type),"value":E(e.value),
// "errors":E(e.errors),"params":E(P),"inner":[EV(i),...],"native":e instanceof Error}, where P is e.params without its
// "spec" member when e.params is a plain object (e.params otherwise), and "inner" is E(e.inner) when e.inner is not an
// array. A non-object e encodes as E(e).
//
// FUNCTIONS
// {"$fn":NAME,...} makes a new JavaScript function each time it is decoded (its `name` is NAME); parameters are read
// when it is made. Wrong parameters are RequestErrors ("<param> must be a string", "<param> must be an integer from 0
// to 1000", "<param> must be an array of strings", "<param> must be an array of method calls", "<param> must be an
// object", "<param> must be a function", "cases must be an array of [value, result] pairs", `unknown function:
// <JSON of NAME>`, "$fn must be a string"). In the list, X is a decoded parameter and `this` the receiver:
//   const {value:X}                 () => X
//   truthy                          (v) => !!v
//   not {fn:F}                      function (...a) { return !F.apply(this, a) }
//   equals {value:X}                (v) => v === X
//   typeof {type:T}                 (v) => typeof v === T
//   isArray                         (v) => Array.isArray(v)
//   matches {regex:R}               (v) => R.test(v), R a decoded RegExp (RequestError "regex must be a RegExp")
//   compare {op:OP,to:X}            (v) => v OP X with OP one of < <= > >= == != === !== (RequestError "op must be one
//                                   of < <= > >= == != === !==")
//   compareRef {op:OP,ref:K}        function (v) { return v OP this.resolve(ref(K)) }
//   createError {path,message,params,type,disableStackTrace}
//                                   function () { return this.createError(OVERRIDES) }, OVERRIDES holding the decoded
//                                   parameters that are present
//   inspect                         function () { return this.createError({ params: { ctxPath: this.path, ctxParent:
//                                   this.parent, ctxOriginalValue: this.originalValue, ctxType: this.type, ctxFrom:
//                                   this.from && this.from.map((a) => a.value), ctxSchema: this.schema.type,
//                                   ctxContext: this.options.context, ctxIndex: this.options.index, ctxKey:
//                                   this.options.key } }) }
//                                   (compareRef, createError and inspect need a test context as `this`: RequestError
//                                   "<NAME> needs a test context")
//   and {fns:[F...]} / or {fns:[F...]}
//                                   function (...a) { return every / some F.apply(this, a) is truthy } (RequestError
//                                   "fns must be an array of functions")
//   argAt {index:I,fn:F}            function (...a) { return F.call(this, a[I]) }
//   throw {message:S,name:N}        () => { throw new C(S) } with C the global Error, TypeError, RangeError or
//                                   SyntaxError, or yup's ValidationError, named by N, Error when absent (RequestError
//                                   "name must be Error, TypeError, RangeError, SyntaxError or ValidationError")
//   async {ticks:N,fn:F}            function (...a) { let p = Promise.resolve(); N times: p = p.then(() => undefined);
//                                   return p.then(() => F.apply(this, a)) }
//   pick {keys:[K...]}              (p) => an object of p[K] for each K in order (undefined when p is null/undefined)
//   join {keys:[K...],separator:S}  (p) => keys.map((K) => String(p[K])).join(S), S "," when absent
//   chain {calls:[...]}             (s) => s with the calls applied (RequestError "chain needs a schema")
//   when {index:I,cases:[[X,calls]...],otherwise:calls}
//                                   (values, s) => the calls of the first case whose X === values[I] (I 0 when absent)
//                                   applied to s, else the otherwise calls applied to s, else undefined (RequestError
//                                   "when needs a schema")
//   select {arg:I,path:P,cases:[[X,R]...],otherwise:R}
//                                   (...a) => v = a[I] (I 0 when absent) followed along the "."-separated P through
//                                   own members of objects and arrays (undefined elsewhere); the R of the first case
//                                   whose X === v, else otherwise (all decoded once)
//   byType {cases:{TYPE:R...},otherwise:R}
//                                   (v) => R of TYPE "null", "array" or typeof v, else otherwise
//   schema {schema:S}               () => the schema built from S (built once)
//   def {name:NAME,calls:[...]}     () => defs[NAME] with the calls applied
//   contextKey {key:K}              (o) => own member K of o.context (undefined when missing)
//   original                        (v, original) => original
//   toNumber                        (v) => Number(v)
//   toString                        (v) => String(v)
//   double                          (v) => v * 2
//   nullToUndefined                 (v) => v === null ? undefined : v
//   emptyToNull                     (v) => v === '' ? null : v
//   wrap                            (v) => [v]
//   split {separator:S}             (v) => typeof v === 'string' ? v.split(S) : v
//   merge {props:O}                 (v) => plain object v ? { ...v, ...O } : v
//   length                          (v) => string or array v ? v.length : undefined
//   upper / lower                   (v) => string v ? v.toUpperCase() / v.toLowerCase() : v
//   prefix {prefix:S}               (v) => S + v
//   evenIndex                       (v, i) => i % 2 === 0
//   use {name:NAME}                 the function made from functions[NAME], made once per request, so that every use
//                                   is the same function (RequestError `unknown function name: <JSON>`, `function
//                                   <JSON> refers to itself`)
//   method {calls:[...]}            function (...a) { return this with the calls applied, $arg N being a[N] }
//                                   (RequestError "method needs a schema")
//
// NOT INCLUDED
// Nothing in the public API depends on time, randomness or the environment except what the front end pins (TZ=UTC),
// so every export is reachable; user-written functions are replaced by the catalog above.

import { readSync } from 'node:fs';
import * as yup from './yup/src';
import Reference from './yup/src/Reference';

const USAGE =
  'usage: yup < requests.jsonl\n' +
  '\n' +
  'Reads one JSON request per line on standard input and writes one JSON response per line.\n' +
  'Requests: {"op":"cast"|"validate"|"validateSync"|"isValid"|"isValidSync","schema":S,"value":V,"options":O},\n' +
  '          {"op":"validateAt"|"validateSyncAt","schema":S,"path":P,"value":V,"options":O},\n' +
  '          {"op":"isType","schema":S,"value":V}, {"op":"describe"|"resolve"|"getDefault","schema":S,"options":O},\n' +
  '          {"op":"default"|"meta","schema":S}, {"op":"reach"|"getIn","schema":S,"path":P,"value":V,"context":C},\n' +
  '          {"op":"printValue","value":V,"quoteStrings":Q}, {"op":"isSchema"|"isError","value":V},\n' +
  '          {"op":"validationError","errors":X,"value":V,"path":P,"type":T,"disableStack":D},\n' +
  '          {"op":"formatError","message":M,"params":A}, {"op":"standardValidate","schema":S,"value":V},\n' +
  '          {"op":"locale"}, {"op":"ref","key":K,"map":F,"value":V,"parent":A,"context":C}\n' +
  'with optional "functions", "defs", "locale" and "methods".\n';

class RequestError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'RequestError';
  }
}

const isObject = (value: any): boolean => value !== null && typeof value === 'object' && !Array.isArray(value);
const isPlainObject = (value: any): boolean => Object.prototype.toString.call(value) === '[object Object]';
const quote = (value: any): string => `${JSON.stringify(value)}`;
const has = (object: any, key: string): boolean => Object.hasOwn(object, key);

type Context = {
  functionSpecs: any;
  functions: Map<string, any>;
  making: Set<string>;
  defSpecs: any;
  defs: Map<string, any>;
  building: Set<string>;
  added: Set<string>;
  installed: Array<[any, string]>;
};

const OPS = new Set([
  'cast', 'validate', 'validateSync', 'validateAt', 'validateSyncAt', 'isValid', 'isValidSync', 'isType', 'describe',
  'resolve', 'getDefault', 'default', 'meta', 'reach', 'getIn', 'printValue', 'isSchema', 'validationError',
  'formatError', 'isError', 'standardValidate', 'locale', 'ref',
]);

const METHODS = new Set([
  'label', 'meta', 'default', 'strict', 'optional', 'defined', 'nullable', 'nonNullable', 'required', 'notRequired',
  'transform', 'test', 'when', 'typeError', 'oneOf', 'equals', 'is', 'notOneOf', 'not', 'nope', 'strip', 'concat',
  'length', 'min', 'max', 'matches', 'email', 'url', 'uuid', 'datetime', 'ensure', 'trim', 'lowercase', 'uppercase',
  'lessThan', 'moreThan', 'positive', 'negative', 'integer', 'truncate', 'round', 'isTrue', 'isFalse', 'shape', 'pick',
  'omit', 'partial', 'deepPartial', 'from', 'json', 'exact', 'stripUnknown', 'noUnknown', 'unknown', 'transformKeys',
  'camelCase', 'snakeCase', 'constantCase', 'of', 'compact',
]);

const FACTORIES: any = {
  __proto__: null,
  mixed: yup.mixed,
  string: yup.string,
  number: yup.number,
  boolean: yup.boolean,
  bool: yup.bool,
  date: yup.date,
  object: yup.object,
  array: yup.array,
  tuple: yup.tuple,
  lazy: yup.lazy,
};

const SCHEMA_TYPES: any = {
  __proto__: null,
  mixed: yup.mixed,
  string: yup.string,
  number: yup.number,
  boolean: yup.boolean,
  bool: yup.bool,
  date: yup.date,
  object: yup.object,
  array: yup.array,
  tuple: yup.tuple,
  lazy: yup.lazy,
  ref: yup.ref,
  Schema: yup.Schema,
  MixedSchema: yup.MixedSchema,
  StringSchema: yup.StringSchema,
  NumberSchema: yup.NumberSchema,
  BooleanSchema: yup.BooleanSchema,
  DateSchema: yup.DateSchema,
  ObjectSchema: yup.ObjectSchema,
  ArraySchema: yup.ArraySchema,
  TupleSchema: yup.TupleSchema,
  LazySchema: yup.LazySchema,
};

const OPTION_KEYS = [
  'strict', 'abortEarly', 'stripUnknown', 'recursive', 'disableStackTrace', 'context', 'assert', 'path', 'parent',
  'value',
];

const COMPARE: any = {
  __proto__: null,
  '<': (a: any, b: any) => a < b,
  '<=': (a: any, b: any) => a <= b,
  '>': (a: any, b: any) => a > b,
  '>=': (a: any, b: any) => a >= b,
  // eslint-disable-next-line eqeqeq
  '==': (a: any, b: any) => a == b,
  // eslint-disable-next-line eqeqeq
  '!=': (a: any, b: any) => a != b,
  '===': (a: any, b: any) => a === b,
  '!==': (a: any, b: any) => a !== b,
};

const ERRORS: any = { __proto__: null, Error, TypeError, RangeError, SyntaxError, ValidationError: yup.ValidationError };

// ---------------------------------------------------------------------------------------------------------------------
// Decoding request values

function decode(raw: any, ctx: Context, args?: any[]): any {
  if (Array.isArray(raw)) {
    const out = new Array(raw.length);
    for (let i = 0; i < raw.length; i++) {
      const item = raw[i];
      if (isObject(item) && has(item, '$hole') && tagOf(item) === '$hole') continue;
      out[i] = decode(item, ctx, args);
    }
    return out;
  }
  if (!isObject(raw)) return raw;
  const tag = tagOf(raw);
  if (tag === undefined) {
    const out: any = {};
    for (const key of Object.keys(raw)) out[key] = decode(raw[key], ctx, args);
    return out;
  }
  const value = raw[tag];
  switch (tag) {
    case '$undefined':
      return undefined;
    case '$number':
      switch (value) {
        case 'NaN':
          return NaN;
        case 'Infinity':
          return Infinity;
        case '-Infinity':
          return -Infinity;
        case '-0':
          return -0;
        default:
          throw new RequestError('$number must be "NaN", "Infinity", "-Infinity" or "-0"');
      }
    case '$date':
      if (typeof value !== 'number' && typeof value !== 'string') {
        throw new RequestError('$date must be a number or a string');
      }
      return new Date(value);
    case '$regex': {
      if (typeof value !== 'string') throw new RequestError('$regex must be a string');
      const flags = raw.flags === undefined ? '' : raw.flags;
      if (typeof flags !== 'string') throw new RequestError('flags must be a string');
      if (flags.includes('u') || flags.includes('v')) throw new RequestError('the u and v flags are not supported');
      return new RegExp(value, flags);
    }
    case '$ref':
      return raw.map === undefined ? yup.ref(value) : yup.ref(value, { map: decode(raw.map, ctx, args) });
    case '$schema':
      return buildSchema(value, ctx, args);
    case '$def':
      if (typeof value !== 'string') throw new RequestError('$def must be a string');
      return getDef(ctx, value);
    case '$fn':
      return makeFunction(raw, ctx, args);
    case '$object': {
      if (!isObject(value)) throw new RequestError('$object must be an object');
      const out: any = {};
      for (const key of Object.keys(value)) out[key] = decode(value[key], ctx, args);
      return out;
    }
    case '$hole':
      throw new RequestError('$hole is only allowed as an array element');
    case '$symbol':
      if (typeof value !== 'string') throw new RequestError('$symbol must be a string');
      return Symbol(value);
    case '$bigint':
      if (typeof value !== 'string' || !/^-?[0-9]+$/.test(value)) {
        throw new RequestError('$bigint must be a string of decimal digits');
      }
      return BigInt(value);
    case '$error': {
      if (typeof value !== 'string') throw new RequestError('$error must be a string');
      const error = new Error(value);
      if (raw.name !== undefined) {
        if (typeof raw.name !== 'string') throw new RequestError('name must be a string');
        error.name = raw.name;
      }
      return error;
    }
    case '$validationError':
      if (!isObject(value)) throw new RequestError('$validationError must be an object');
      return new yup.ValidationError(
        decode(value.errors, ctx, args),
        decode(value.value, ctx, args),
        decode(value.path, ctx, args),
        decode(value.type, ctx, args),
        decode(value.disableStack, ctx, args),
      );
    case '$arg':
      if (!Number.isInteger(value) || value < 0) throw new RequestError('$arg must be a non-negative integer');
      if (args === undefined) throw new RequestError('$arg is only allowed in the calls of a "method" function');
      return args[value];
    default:
      throw new RequestError(`unknown tag: ${quote(tag)}`);
  }
}

// The tag of a tagged value, undefined for a plain object.
function tagOf(raw: any): string | undefined {
  let tag: string | undefined;
  for (const key of Object.keys(raw)) {
    if (!key.startsWith('$')) continue;
    if (tag !== undefined) {
      throw new RequestError('a tagged value must have exactly one member whose name starts with "$"');
    }
    tag = key;
  }
  return tag;
}

// ---------------------------------------------------------------------------------------------------------------------
// Schema expressions

function buildSchema(expr: any, ctx: Context, args?: any[]): any {
  if (!Array.isArray(expr) || expr.length === 0) throw new RequestError('a schema must be a non-empty array');
  const head = expr[0];
  let name: string;
  let rawArgs: any[];
  if (typeof head === 'string') {
    name = head;
    rawArgs = [];
  } else if (Array.isArray(head) && typeof head[0] === 'string') {
    name = head[0];
    rawArgs = head.slice(1);
  } else {
    throw new RequestError(
      'a schema must start with a type name or with an array of a type name and its arguments',
    );
  }
  const factory = FACTORIES[name];
  if (factory === undefined) throw new RequestError(`unknown schema type: ${quote(name)}`);
  const schema = factory(...rawArgs.map((raw) => decode(raw, ctx, args)));
  return applyCalls(schema, expr.slice(1), ctx, args);
}

function applyCalls(schema: any, calls: any, ctx: Context, args?: any[]): any {
  if (!Array.isArray(calls)) throw new RequestError('method calls must be an array');
  for (const call of calls) {
    if (!Array.isArray(call) || typeof call[0] !== 'string') {
      throw new RequestError('a method call must be an array that starts with a method name');
    }
    const name = call[0];
    if (!(METHODS.has(name) || ctx.added.has(name)) || typeof schema[name] !== 'function') {
      throw new RequestError(`${schema.type} schema has no method ${quote(name)}`);
    }
    const result = schema[name](...call.slice(1).map((raw: any) => decode(raw, ctx, args)));
    if (!yup.isSchema(result)) throw new RequestError(`method ${quote(name)} did not return a schema`);
    schema = result;
  }
  return schema;
}

function getDef(ctx: Context, name: string): any {
  if (ctx.defs.has(name)) return ctx.defs.get(name);
  if (ctx.defSpecs === undefined || !has(ctx.defSpecs, name)) {
    throw new RequestError(`unknown definition: ${quote(name)}`);
  }
  if (ctx.building.has(name)) throw new RequestError(`definition ${quote(name)} refers to itself`);
  ctx.building.add(name);
  const schema = buildSchema(ctx.defSpecs[name], ctx);
  ctx.building.delete(name);
  ctx.defs.set(name, schema);
  return schema;
}

function requireMethod(schema: any, name: string): void {
  if (typeof schema[name] !== 'function') {
    throw new RequestError(`${schema.type} schema has no method ${quote(name)}`);
  }
}

// ---------------------------------------------------------------------------------------------------------------------
// The function catalog

function stringParam(spec: any, key: string): string {
  if (typeof spec[key] !== 'string') throw new RequestError(`${key} must be a string`);
  return spec[key];
}

function intParam(spec: any, key: string): number {
  const value = spec[key];
  if (!Number.isInteger(value) || value < 0 || value > 1000) {
    throw new RequestError(`${key} must be an integer from 0 to 1000`);
  }
  return value;
}

function stringsParam(spec: any, key: string): string[] {
  const value = spec[key];
  if (!Array.isArray(value) || !value.every((item) => typeof item === 'string')) {
    throw new RequestError(`${key} must be an array of strings`);
  }
  return value;
}

function callsParam(spec: any, key: string): any[] {
  const value = spec[key];
  if (!Array.isArray(value)) throw new RequestError(`${key} must be an array of method calls`);
  return value;
}

function fnParam(spec: any, key: string, ctx: Context, args?: any[]): any {
  const value = decode(spec[key], ctx, args);
  if (typeof value !== 'function') throw new RequestError(`${key} must be a function`);
  return value;
}

function fnsParam(spec: any, ctx: Context, args?: any[]): any[] {
  const value = spec.fns;
  if (!Array.isArray(value)) throw new RequestError('fns must be an array of functions');
  const fns = value.map((raw) => decode(raw, ctx, args));
  if (!fns.every((f) => typeof f === 'function')) throw new RequestError('fns must be an array of functions');
  return fns;
}

function casesParam(spec: any): any[] {
  const value = spec.cases;
  if (!Array.isArray(value) || !value.every((item) => Array.isArray(item) && item.length === 2)) {
    throw new RequestError('cases must be an array of [value, result] pairs');
  }
  return value;
}

function compareParam(spec: any): (a: any, b: any) => boolean {
  const op = COMPARE[spec.op];
  if (typeof spec.op !== 'string' || op === undefined) {
    throw new RequestError('op must be one of < <= > >= == != === !==');
  }
  return op;
}

function requireTestContext(self: any, name: string): void {
  if (self === null || typeof self !== 'object' || typeof self.createError !== 'function') {
    throw new RequestError(`${name} needs a test context`);
  }
}

function requireSchema(value: any, name: string): void {
  if (!yup.isSchema(value)) throw new RequestError(`${name} needs a schema`);
}

// Own member `key` of an object or array, undefined for anything else.
function ownMember(value: any, key: string): any {
  return value !== null && typeof value === 'object' && has(value, key) ? value[key] : undefined;
}

const CATALOG: any = {
  __proto__: null,
  const(spec: any, ctx: Context, args?: any[]) {
    const value = decode(spec.value, ctx, args);
    return () => value;
  },
  truthy: () => (value: any) => !!value,
  not(spec: any, ctx: Context, args?: any[]) {
    const inner = fnParam(spec, 'fn', ctx, args);
    return function (this: any, ...a: any[]) {
      return !inner.apply(this, a);
    };
  },
  equals(spec: any, ctx: Context, args?: any[]) {
    const expected = decode(spec.value, ctx, args);
    return (value: any) => value === expected;
  },
  typeof(spec: any) {
    const type = stringParam(spec, 'type');
    return (value: any) => typeof value === type;
  },
  isArray: () => (value: any) => Array.isArray(value),
  and(spec: any, ctx: Context, args?: any[]) {
    const fns = fnsParam(spec, ctx, args);
    return function (this: any, ...a: any[]) {
      return fns.every((f) => f.apply(this, a));
    };
  },
  or(spec: any, ctx: Context, args?: any[]) {
    const fns = fnsParam(spec, ctx, args);
    return function (this: any, ...a: any[]) {
      return fns.some((f) => f.apply(this, a));
    };
  },
  argAt(spec: any, ctx: Context, args?: any[]) {
    const index = intParam(spec, 'index');
    const inner = fnParam(spec, 'fn', ctx, args);
    return function (this: any, ...a: any[]) {
      return inner.call(this, a[index]);
    };
  },
  matches(spec: any, ctx: Context, args?: any[]) {
    const regex = decode(spec.regex, ctx, args);
    if (!(regex instanceof RegExp)) throw new RequestError('regex must be a RegExp');
    return (value: any) => regex.test(value);
  },
  compare(spec: any, ctx: Context, args?: any[]) {
    const op = compareParam(spec);
    const to = decode(spec.to, ctx, args);
    return (value: any) => op(value, to);
  },
  compareRef(spec: any) {
    const op = compareParam(spec);
    const reference = yup.ref(stringParam(spec, 'ref'));
    return function (this: any, value: any) {
      requireTestContext(this, 'compareRef');
      return op(value, this.resolve(reference));
    };
  },
  createError(spec: any, ctx: Context, args?: any[]) {
    const overrides: any = {};
    for (const key of ['path', 'message', 'params', 'type', 'disableStackTrace']) {
      if (has(spec, key)) overrides[key] = decode(spec[key], ctx, args);
    }
    return function (this: any) {
      requireTestContext(this, 'createError');
      return this.createError(overrides);
    };
  },
  inspect: () =>
    function (this: any) {
      requireTestContext(this, 'inspect');
      return this.createError({
        params: {
          ctxPath: this.path,
          ctxParent: this.parent,
          ctxOriginalValue: this.originalValue,
          ctxType: this.type,
          ctxFrom: this.from && this.from.map((ancestor: any) => ancestor.value),
          ctxSchema: this.schema.type,
          ctxContext: this.options.context,
          ctxIndex: this.options.index,
          ctxKey: this.options.key,
        },
      });
    },
  throw(spec: any) {
    const message = stringParam(spec, 'message');
    const Ctor = spec.name === undefined ? Error : ERRORS[spec.name];
    if (Ctor === undefined || (spec.name !== undefined && typeof spec.name !== 'string')) {
      throw new RequestError('name must be Error, TypeError, RangeError, SyntaxError or ValidationError');
    }
    return () => {
      throw new Ctor(message);
    };
  },
  async(spec: any, ctx: Context, args?: any[]) {
    const ticks = intParam(spec, 'ticks');
    const inner = fnParam(spec, 'fn', ctx, args);
    return function (this: any, ...a: any[]) {
      let promise = Promise.resolve();
      for (let i = 0; i < ticks; i++) promise = promise.then(() => undefined);
      return promise.then(() => inner.apply(this, a));
    };
  },
  pick(spec: any) {
    const keys = stringsParam(spec, 'keys');
    return (params: any) => {
      const out: any = {};
      for (const key of keys) out[key] = params == null ? undefined : params[key];
      return out;
    };
  },
  join(spec: any) {
    const keys = stringsParam(spec, 'keys');
    const separator = spec.separator === undefined ? ',' : stringParam(spec, 'separator');
    return (params: any) => keys.map((key) => String(params == null ? undefined : params[key])).join(separator);
  },
  chain(spec: any, ctx: Context, args?: any[]) {
    const calls = callsParam(spec, 'calls');
    return (schema: any) => {
      requireSchema(schema, 'chain');
      return applyCalls(schema, calls, ctx, args);
    };
  },
  when(spec: any, ctx: Context, args?: any[]) {
    const index = spec.index === undefined ? 0 : intParam(spec, 'index');
    const cases = casesParam(spec).map(([value, calls]) => [decode(value, ctx, args), calls]);
    for (const [, calls] of cases) {
      if (!Array.isArray(calls)) throw new RequestError('cases must be an array of [value, result] pairs');
    }
    const otherwise = spec.otherwise === undefined ? undefined : callsParam(spec, 'otherwise');
    return (values: any, schema: any) => {
      requireSchema(schema, 'when');
      const value = Array.isArray(values) ? values[index] : undefined;
      for (const [expected, calls] of cases) {
        if (value === expected) return applyCalls(schema, calls, ctx, args);
      }
      return otherwise === undefined ? undefined : applyCalls(schema, otherwise, ctx, args);
    };
  },
  select(spec: any, ctx: Context, args?: any[]) {
    const arg = spec.arg === undefined ? 0 : intParam(spec, 'arg');
    const path = spec.path === undefined ? [] : stringParam(spec, 'path').split('.');
    const cases = casesParam(spec).map(([value, result]) => [decode(value, ctx, args), decode(result, ctx, args)]);
    const otherwise = decode(spec.otherwise, ctx, args);
    return (...a: any[]) => {
      let value = a[arg];
      for (const part of path) value = ownMember(value, part);
      for (const [expected, result] of cases) {
        if (value === expected) return result;
      }
      return otherwise;
    };
  },
  byType(spec: any, ctx: Context, args?: any[]) {
    if (!isObject(spec.cases)) throw new RequestError('cases must be an object');
    const cases: any = Object.create(null);
    for (const key of Object.keys(spec.cases)) cases[key] = decode(spec.cases[key], ctx, args);
    const otherwise = decode(spec.otherwise, ctx, args);
    return (value: any) => {
      const type = value === null ? 'null' : Array.isArray(value) ? 'array' : typeof value;
      return type in cases ? cases[type] : otherwise;
    };
  },
  schema(spec: any, ctx: Context, args?: any[]) {
    const schema = buildSchema(spec.schema, ctx, args);
    return () => schema;
  },
  def(spec: any, ctx: Context, args?: any[]) {
    const name = stringParam(spec, 'name');
    if (ctx.defSpecs === undefined || !has(ctx.defSpecs, name)) {
      throw new RequestError(`unknown definition: ${quote(name)}`);
    }
    const calls = spec.calls === undefined ? [] : callsParam(spec, 'calls');
    return () => applyCalls(getDef(ctx, name), calls, ctx, args);
  },
  contextKey(spec: any) {
    const key = stringParam(spec, 'key');
    return (options: any) => ownMember(options == null ? undefined : options.context, key);
  },
  original: () => (value: any, originalValue: any) => originalValue,
  toNumber: () => (value: any) => Number(value),
  toString: () => (value: any) => String(value),
  double: () => (value: any) => value * 2,
  nullToUndefined: () => (value: any) => (value === null ? undefined : value),
  emptyToNull: () => (value: any) => (value === '' ? null : value),
  wrap: () => (value: any) => [value],
  split(spec: any) {
    const separator = stringParam(spec, 'separator');
    return (value: any) => (typeof value === 'string' ? value.split(separator) : value);
  },
  merge(spec: any, ctx: Context, args?: any[]) {
    const props = decode(spec.props, ctx, args);
    if (!isObject(props)) throw new RequestError('props must be an object');
    return (value: any) => (isPlainObject(value) ? { ...value, ...props } : value);
  },
  length: () => (value: any) => (typeof value === 'string' || Array.isArray(value) ? value.length : undefined),
  upper: () => (value: any) => (typeof value === 'string' ? value.toUpperCase() : value),
  lower: () => (value: any) => (typeof value === 'string' ? value.toLowerCase() : value),
  prefix(spec: any) {
    const prefix = stringParam(spec, 'prefix');
    return (value: any) => prefix + value;
  },
  evenIndex: () => (value: any, index: any) => index % 2 === 0,
  method(spec: any, ctx: Context) {
    const calls = callsParam(spec, 'calls');
    return function (this: any, ...methodArgs: any[]) {
      requireSchema(this, 'method');
      return applyCalls(this, calls, ctx, methodArgs);
    };
  },
};

function makeFunction(spec: any, ctx: Context, args?: any[]): any {
  const name = spec.$fn;
  if (typeof name !== 'string') throw new RequestError('$fn must be a string');
  if (name === 'use') return getFunction(ctx, stringParam(spec, 'name'));
  const make = CATALOG[name];
  if (make === undefined) throw new RequestError(`unknown function: ${quote(name)}`);
  const fn = make(spec, ctx, args);
  Object.defineProperty(fn, 'name', { value: name });
  return fn;
}

function getFunction(ctx: Context, name: string): any {
  if (ctx.functions.has(name)) return ctx.functions.get(name);
  if (ctx.functionSpecs === undefined || !has(ctx.functionSpecs, name)) {
    throw new RequestError(`unknown function name: ${quote(name)}`);
  }
  if (ctx.making.has(name)) throw new RequestError(`function ${quote(name)} refers to itself`);
  ctx.making.add(name);
  const fn = decode(ctx.functionSpecs[name], ctx);
  ctx.making.delete(name);
  if (typeof fn !== 'function') throw new RequestError(`function ${quote(name)} is not a function`);
  ctx.functions.set(name, fn);
  return fn;
}

// ---------------------------------------------------------------------------------------------------------------------
// Encoding responses

function E(value: any): any {
  if (value === undefined) return { $undefined: true };
  if (value === null || typeof value === 'boolean' || typeof value === 'string') return value;
  if (typeof value === 'number') {
    if (Number.isNaN(value)) return { $number: 'NaN' };
    if (value === Infinity) return { $number: 'Infinity' };
    if (value === -Infinity) return { $number: '-Infinity' };
    if (Object.is(value, -0)) return { $number: '-0' };
    return value;
  }
  if (typeof value === 'bigint') return { $bigint: value.toString() };
  if (typeof value === 'symbol') return { $symbol: E(value.description) };
  if (typeof value === 'function') return { $function: value.name };
  if (value instanceof Date) {
    return { $date: Number.isNaN(value.getTime()) ? 'Invalid Date' : value.toISOString() };
  }
  if (value instanceof RegExp) return { $regex: value.source, flags: value.flags };
  if (yup.isSchema(value)) return { $schema: (value as any).type };
  if (Reference.isRef(value)) return { $ref: value.key };
  if (value instanceof yup.ValidationError) return { $validationError: EV(value) };
  if (value instanceof Error) return { $error: E(value.message), name: E(value.name) };
  if (Array.isArray(value)) {
    const out = [];
    for (let i = 0; i < value.length; i++) out.push(i in value ? E(value[i]) : { $hole: true });
    return out;
  }
  const out: any = {};
  let tagged = false;
  for (const key of Object.keys(value)) {
    if (key.startsWith('$')) tagged = true;
    out[key] = E(value[key]);
  }
  return tagged ? { $object: out } : out;
}

function EV(error: any): any {
  if (error === null || typeof error !== 'object') return E(error);
  let params = error.params;
  if (isPlainObject(params)) {
    params = { ...params };
    delete params.spec;
  }
  return {
    name: E(error.name),
    message: E(error.message),
    path: E(error.path),
    type: E(error.type),
    value: E(error.value),
    errors: E(error.errors),
    params: E(params),
    inner: Array.isArray(error.inner) ? error.inner.map(EV) : E(error.inner),
    native: error instanceof Error,
  };
}

// ---------------------------------------------------------------------------------------------------------------------
// Requests

function makeContext(request: any): Context {
  if (request.functions !== undefined && !isObject(request.functions)) {
    throw new RequestError('functions must be an object');
  }
  if (request.defs !== undefined && !isObject(request.defs)) throw new RequestError('defs must be an object');
  return {
    functionSpecs: request.functions,
    functions: new Map(),
    making: new Set(),
    defSpecs: request.defs,
    defs: new Map(),
    building: new Set(),
    added: new Set(),
    installed: [],
  };
}

function installMethods(raw: any, ctx: Context): void {
  if (!Array.isArray(raw)) throw new RequestError('methods must be an array');
  for (const entry of raw) {
    if (!isObject(entry)) throw new RequestError('a method must be an object');
    const schemaType =
      typeof entry.type === 'string' && SCHEMA_TYPES[entry.type] !== undefined
        ? SCHEMA_TYPES[entry.type]
        : decode(entry.type, ctx);
    const name = decode(entry.name, ctx);
    const fn = decode(entry.fn, ctx);
    const proto = schemaType ? schemaType.prototype : undefined;
    if (yup.isSchema(proto) && typeof name === 'string' && typeof fn === 'function' && name in proto) {
      throw new RequestError(`addMethod would replace the existing member ${quote(name)}`);
    }
    yup.addMethod(schemaType, name, fn);
    ctx.installed.push([proto, name]);
    ctx.added.add(name);
  }
}

function buildOptions(raw: any, ctx: Context): any {
  if (raw === undefined) return undefined;
  if (!isObject(raw)) throw new RequestError('options must be an object');
  const options: any = {};
  for (const key of OPTION_KEYS) {
    if (has(raw, key)) options[key] = decode(raw[key], ctx);
  }
  return options;
}

function pathMember(request: any): string {
  if (typeof request.path !== 'string') throw new RequestError('path must be a string');
  return request.path;
}

async function validation(run: () => any): Promise<any> {
  try {
    return { value: E(await run()) };
  } catch (error) {
    if (yup.ValidationError.isError(error)) return { invalid: EV(error) };
    throw error;
  }
}

async function handle(request: any, ctx: Context): Promise<any> {
  switch (request.op) {
    case 'cast': {
      const schema = buildSchema(request.schema, ctx);
      const value = decode(request.value, ctx);
      const options = buildOptions(request.options, ctx);
      return { value: E(schema.cast(value, options)) };
    }
    case 'validate':
    case 'validateSync':
    case 'isValid':
    case 'isValidSync': {
      const schema = buildSchema(request.schema, ctx);
      const value = decode(request.value, ctx);
      const options = buildOptions(request.options, ctx);
      switch (request.op) {
        case 'validate':
          return validation(() => schema.validate(value, options));
        case 'validateSync':
          return validation(() => schema.validateSync(value, options));
        case 'isValid':
          return { result: E(await schema.isValid(value, options)) };
        default:
          return { result: E(schema.isValidSync(value, options)) };
      }
    }
    case 'validateAt':
    case 'validateSyncAt': {
      const schema = buildSchema(request.schema, ctx);
      const path = pathMember(request);
      const value = decode(request.value, ctx);
      const options = buildOptions(request.options, ctx);
      return request.op === 'validateAt'
        ? validation(() => schema.validateAt(path, value, options))
        : validation(() => schema.validateSyncAt(path, value, options));
    }
    case 'isType': {
      const schema = buildSchema(request.schema, ctx);
      const value = decode(request.value, ctx);
      requireMethod(schema, 'isType');
      return { result: E(schema.isType(value)) };
    }
    case 'describe': {
      const schema = buildSchema(request.schema, ctx);
      const options = buildOptions(request.options, ctx);
      return { description: E(options === undefined ? schema.describe() : schema.describe(options)) };
    }
    case 'resolve': {
      const schema = buildSchema(request.schema, ctx);
      const options = buildOptions(request.options, ctx);
      return { description: E(schema.resolve(options === undefined ? {} : options).describe()) };
    }
    case 'getDefault': {
      const schema = buildSchema(request.schema, ctx);
      const options = buildOptions(request.options, ctx);
      requireMethod(schema, 'getDefault');
      return { value: E(options === undefined ? schema.getDefault() : schema.getDefault(options)) };
    }
    case 'default': {
      const schema = buildSchema(request.schema, ctx);
      requireMethod(schema, 'default');
      return { value: E(schema.default()) };
    }
    case 'meta': {
      const schema = buildSchema(request.schema, ctx);
      return { value: E(schema.meta()) };
    }
    case 'reach':
    case 'getIn': {
      const schema = buildSchema(request.schema, ctx);
      const path = pathMember(request);
      const value = decode(request.value, ctx);
      const context = decode(request.context, ctx);
      if (request.op === 'reach') return { description: E(yup.reach(schema, path, value, context).describe()) };
      const result = yup.getIn(schema, path, value, context);
      return {
        parentPath: E(result.parentPath),
        parent: E(result.parent),
        description: E(result.schema.describe()),
      };
    }
    case 'printValue': {
      const value = decode(request.value, ctx);
      const quoteStrings = decode(request.quoteStrings, ctx);
      return { result: E(yup.printValue(value, quoteStrings)) };
    }
    case 'isSchema':
      return { result: E(yup.isSchema(decode(request.value, ctx))) };
    case 'validationError': {
      const errors = decode(request.errors, ctx);
      const value = decode(request.value, ctx);
      const path = decode(request.path, ctx);
      const type = decode(request.type, ctx);
      const disableStack = decode(request.disableStack, ctx);
      return { error: EV(new yup.ValidationError(errors, value, path, type, disableStack)) };
    }
    case 'formatError': {
      const message = decode(request.message, ctx);
      const params = decode(request.params, ctx);
      return { result: E(yup.ValidationError.formatError(message, params)) };
    }
    case 'isError':
      return { result: E(yup.ValidationError.isError(decode(request.value, ctx))) };
    case 'standardValidate': {
      const schema = buildSchema(request.schema, ctx);
      const value = decode(request.value, ctx);
      const standard = schema['~standard'];
      const result = await standard.validate(value);
      return { vendor: standard.vendor, version: standard.version, result: E(result) };
    }
    case 'locale':
      return { locale: E(yup.defaultLocale) };
    default: {
      const key = decode(request.key, ctx);
      const options = request.map === undefined ? undefined : { map: decode(request.map, ctx) };
      const value = decode(request.value, ctx);
      const parent = decode(request.parent, ctx);
      const context = decode(request.context, ctx);
      const reference = yup.ref(key, options);
      return {
        key: E(reference.key),
        isContext: E(reference.isContext),
        isValue: E(reference.isValue),
        isSibling: E(reference.isSibling),
        path: E(reference.path),
        string: E(reference.toString()),
        description: E(reference.describe()),
        value: E(reference.getValue(value, parent, context)),
      };
    }
  }
}

// Every locale message as it was at startup, restored after each request.
const LOCALE: any = yup.defaultLocale;
const LOCALE_SNAPSHOT = Object.keys(LOCALE).map((section) => [section, { ...LOCALE[section] }]);

function restoreLocale(): void {
  for (const [section, saved] of LOCALE_SNAPSHOT) {
    const target = LOCALE[section];
    for (const key of Object.keys(target)) {
      if (!has(saved, key)) delete target[key];
    }
    Object.assign(target, saved);
  }
}

async function respond(line: string): Promise<any> {
  const request = JSON.parse(line);
  if (!isObject(request)) throw new RequestError('a request must be a JSON object');
  if (typeof request.op !== 'string' || !OPS.has(request.op)) {
    throw new RequestError(`unknown op: ${quote(request.op)}`);
  }
  const ctx = makeContext(request);
  try {
    if (request.locale !== undefined) yup.setLocale(decode(request.locale, ctx));
    if (request.methods !== undefined) installMethods(request.methods, ctx);
    return await handle(request, ctx);
  } finally {
    // Let every promise job the request started finish before its methods and locale go away.
    await new Promise((resolve) => setImmediate(resolve));
    for (const [proto, name] of ctx.installed) delete proto[name];
    restoreLocale();
  }
}

// All of standard input, decoded as UTF-8 (a pipe may be non-blocking: wait for it rather than fail).
function readInput(): string {
  const chunks: Buffer[] = [];
  const buffer = Buffer.alloc(1 << 16);
  const pause = new Int32Array(new SharedArrayBuffer(4));
  for (;;) {
    let count: number;
    try {
      count = readSync(0, buffer, 0, buffer.length, null);
    } catch (error: any) {
      if (error.code === 'EAGAIN') {
        Atomics.wait(pause, 0, 0, 5);
        continue;
      }
      if (error.code === 'EOF') break;
      throw error;
    }
    if (count === 0) break;
    chunks.push(Buffer.from(buffer.subarray(0, count)));
  }
  return Buffer.concat(chunks).toString('utf8');
}

async function main(): Promise<void> {
  if (process.argv.length > 2) {
    process.stderr.write(USAGE);
    process.exitCode = 2;
    return;
  }
  process.on('unhandledRejection', () => undefined);
  const input = readInput();
  let failed = false;
  const output: string[] = [];
  for (const line of input.split('\n')) {
    if (line === '') continue;
    let response: any;
    try {
      response = await respond(line);
    } catch (error: any) {
      failed = true;
      response = { error: { name: error.name, message: error.message } };
    }
    output.push(JSON.stringify(response));
  }
  process.stdout.write(output.map((line) => `${line}\n`).join(''));
  process.exitCode = failed ? 1 : 0;
}

main();
YUP_CLI_TS
COPY --from=source /src/src /opt/reference/yup/src
COPY --from=source /src/LICENSE.md /opt/reference/yup/LICENSE.md
RUN set -eux; \
    npm ci --ignore-scripts --no-audit --no-fund; \
    ./node_modules/.bin/tsc -p tsconfig.json; \
    npm prune --omit=dev --no-audit --no-fund; \
    mkdir -p /opt/node/bin bin; \
    cp /usr/local/bin/node /opt/node/bin/node
COPY <<'EOF' /opt/reference/bin/yup
#!/bin/sh
# The reference yup command: yup at the base commit behind the front end in ../cli.ts (compiled to ../dist/cli.js).
export TZ=UTC LANG=C
exec /opt/node/bin/node "$(dirname "$(readlink -f "$0")")/../dist/cli.js" "$@"
EOF
RUN set -eux; \
    chmod 755 /opt/reference/bin/yup; \
    test "$(printf '{"op":"isValid","schema":["string",["min",2]],"value":"ab"}\n' | /opt/reference/bin/yup)" = '{"result":true}'

# The offline Maven repository: stub projects resolve it with network, then build once more against it offline (-o),
# which proves it complete. Two sets of plugin versions:
#   gold     the reference solution's pom: maven-resources-plugin 3.3.1, maven-compiler-plugin 3.13.0,
#            maven-surefire-plugin 3.5.2, maven-jar-plugin 3.4.2 (its tests are plain POJO classes);
#   default  no plugin versions: what Maven 3.9.16 binds by default (clean, resources, compiler, surefire, jar, install,
#            deploy, site).
# Each set is built through install twice: with a POJO test class and no libraries (surefire's POJO provider), and with
# the libraries the instruction allows (org.junit.jupiter:junit-jupiter:5.11.4 com.fasterxml.jackson.core:jackson-databind:2.18.2), code that uses Jackson and a JUnit 5 test (surefire's JUnit
# Platform provider and the launcher that matches JUnit's version; both libraries must stay in that list). Two more
# stubs package that code as an executable jar with the libraries inside, the two common ways: a shaded jar
# (maven-shade-plugin 3.6.0) and a jar-with-dependencies (maven-assembly-plugin 3.7.1); each jar must run. Every stub
# also runs what agents commonly run beyond the build (dependency:tree, dependency:resolve-plugins, help:effective-pom,
# install:help, deploy:help, site:help), and every allowed library is fetched with its whole closure (dependency:get).
# The resolver's record of where each artifact came from (_remote.repositories, *.lastUpdated) is then deleted, so an
# offline build accepts every cached artifact whatever repository it names, and so are the stubs' own artifacts. The
# repository is made writable for every user here, so the final stage's copy needs no second, re-permissioned layer.
FROM public.ecr.aws/docker/library/maven@sha256:99e61abcff91a9b1333463bd8451fb18495d6eba9250ac66a338b518f8278320 AS mavencache
COPY <<'EOF' /build/poms/gold.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.cache</groupId>
  <artifactId>stub</artifactId>
  <version>0</version>
  <packaging>jar</packaging>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <project.reporting.outputEncoding>UTF-8</project.reporting.outputEncoding>
  </properties>
  <dependencies>
    <!-- allowed libraries -->
  </dependencies>
  <build>
    <finalName>stub</finalName>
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
        <configuration>
          <compilerArgs>
            <arg>-Xlint:all,-this-escape</arg>
          </compilerArgs>
        </configuration>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.5.2</version>
        <configuration>
          <includes>
            <include>**/*Test.java</include>
          </includes>
          <trimStackTrace>false</trimStackTrace>
        </configuration>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
        <version>3.4.2</version>
        <configuration>
          <archive>
            <manifest>
              <mainClass>offline.cache.Stub</mainClass>
            </manifest>
          </archive>
        </configuration>
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /build/poms/default.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.cache</groupId>
  <artifactId>stub</artifactId>
  <version>0</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <!-- allowed libraries -->
  </dependencies>
</project>
EOF
COPY <<'EOF' /build/poms/shade.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.cache</groupId>
  <artifactId>stub</artifactId>
  <version>0</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <!-- allowed libraries -->
  </dependencies>
  <build>
    <finalName>stub</finalName>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-shade-plugin</artifactId>
        <version>3.6.0</version>
        <executions>
          <execution>
            <phase>package</phase>
            <goals>
              <goal>shade</goal>
            </goals>
            <configuration>
              <transformers>
                <transformer implementation="org.apache.maven.plugins.shade.resource.ManifestResourceTransformer">
                  <mainClass>offline.cache.Stub</mainClass>
                </transformer>
                <transformer implementation="org.apache.maven.plugins.shade.resource.ServicesResourceTransformer"/>
              </transformers>
            </configuration>
          </execution>
        </executions>
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /build/poms/assembly.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>offline.cache</groupId>
  <artifactId>stub</artifactId>
  <version>0</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <!-- allowed libraries -->
  </dependencies>
  <build>
    <finalName>stub</finalName>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-assembly-plugin</artifactId>
        <version>3.7.1</version>
        <configuration>
          <descriptorRefs>
            <descriptorRef>jar-with-dependencies</descriptorRef>
          </descriptorRefs>
          <appendAssemblyId>false</appendAssemblyId>
          <archive>
            <manifest>
              <mainClass>offline.cache.Stub</mainClass>
            </manifest>
          </archive>
        </configuration>
        <executions>
          <execution>
            <phase>package</phase>
            <goals>
              <goal>single</goal>
            </goals>
          </execution>
        </executions>
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /build/pojo/src/main/java/offline/cache/Stub.java
package offline.cache;

public final class Stub {
    private Stub() {
    }

    public static String greeting() {
        return "ok";
    }

    public static void main(String[] args) {
        System.out.println(greeting());
    }
}
EOF
COPY <<'EOF' /build/pojo/src/test/java/offline/cache/StubTest.java
package offline.cache;

public class StubTest {
    public void testGreeting() {
        if (!"ok".equals(Stub.greeting())) {
            throw new AssertionError("greeting");
        }
    }
}
EOF
COPY <<'EOF' /build/junit/src/main/java/offline/cache/Stub.java
package offline.cache;

import com.fasterxml.jackson.databind.ObjectMapper;

public final class Stub {
    private Stub() {
    }

    public static String greeting() throws Exception {
        return new ObjectMapper().readTree("{\"greeting\":\"ok\"}").get("greeting").asText();
    }

    public static void main(String[] args) throws Exception {
        System.out.println(greeting());
    }
}
EOF
COPY <<'EOF' /build/junit/src/test/java/offline/cache/StubTest.java
package offline.cache;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class StubTest {
    @Test
    void greeting() throws Exception {
        assertEquals("ok", Stub.greeting());
    }
}
EOF
RUN set -eux; \
    deps=; \
    for pin in org.junit.jupiter:junit-jupiter:5.11.4 com.fasterxml.jackson.core:jackson-databind:2.18.2; do \
      g=${pin%%:*}; a=${pin#*:}; a=${a%%:*}; v=${pin##*:}; \
      deps="$deps<dependency><groupId>$g</groupId><artifactId>$a</artifactId><version>$v</version></dependency>"; \
    done; \
    for plugins in gold default; do \
      mkdir -p "/build/$plugins-pojo" "/build/$plugins-junit"; \
      sed 's|<!-- allowed libraries -->||' "/build/poms/$plugins.xml" > "/build/$plugins-pojo/pom.xml"; \
      sed "s|<!-- allowed libraries -->|$deps|" "/build/poms/$plugins.xml" > "/build/$plugins-junit/pom.xml"; \
      cp -r /build/pojo/src "/build/$plugins-pojo/"; \
      cp -r /build/junit/src "/build/$plugins-junit/"; \
    done; \
    for packer in shade assembly; do \
      mkdir -p "/build/$packer"; \
      sed "s|<!-- allowed libraries -->|$deps|" "/build/poms/$packer.xml" > "/build/$packer/pom.xml"; \
      cp -r /build/junit/src "/build/$packer/"; \
    done; \
    stubs='gold-pojo gold-junit default-pojo default-junit shade assembly'; \
    opts='-B -ntp -Dmaven.repo.local=/cache'; \
    goals='dependency:tree dependency:resolve-plugins help:effective-pom install:help deploy:help site:help'; \
    for p in $stubs; do \
      mvn $opts -f "/build/$p/pom.xml" clean install; \
      mvn $opts -q -f "/build/$p/pom.xml" $goals; \
    done; \
    cd /build; \
    for pin in org.junit.jupiter:junit-jupiter:5.11.4 com.fasterxml.jackson.core:jackson-databind:2.18.2; do \
      mvn $opts dependency:get -Dartifact="$pin"; \
    done; \
    find /cache -name '_remote.repositories' -delete; \
    find /cache -name '*.lastUpdated' -delete; \
    for p in $stubs; do \
      mvn $opts -o -q -f "/build/$p/pom.xml" clean install $goals; \
    done; \
    for packer in shade assembly; do \
      test "$(java -jar "/build/$packer/target/stub.jar")" = ok; \
    done; \
    rm -rf /cache/offline; \
    find /cache -name '_remote.repositories' -delete; \
    chmod -R a+rwX /cache

# The grader: Temurin JDK 21 (/opt/java/openjdk/bin/java) and Maven 3.9.16 with python3 and git.
FROM public.ecr.aws/docker/library/maven@sha256:99e61abcff91a9b1333463bd8451fb18495d6eba9250ac66a338b518f8278320
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
# apt: exact versions (QC-I3) that stay installable: git and ca-certificates as the pinned base image already has them, python3 from the noble release pocket, which never changes. Ubuntu has no dated snapshot for arm64.
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3=3.12.3-0ubuntu1 python3-minimal=3.12.3-0ubuntu1 libpython3-stdlib=3.12.3-0ubuntu1 git=1:2.43.0-1ubuntu7.3 ca-certificates=20260601~24.04.1; \
    rm -rf /var/lib/apt/lists/*
# The reference command and its Node.js under paths of their own, for the recording below only.
COPY --from=original /opt/node /opt/yup-node
COPY --from=original /opt/reference /opt/yup-reference
RUN sed -i 's#/opt/node/bin/node#/opt/yup-node/bin/node#' /opt/yup-reference/bin/yup
# Harbor RewardKit in its own venv: exact pin, its whole dependency closure hash-locked at build time, so test.sh runs
# it without PyPI access at grading time. RewardKit needs Python 3.12; uv installs a pinned 3.12.12 once, at build
# time, independent of the system python3.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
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
# Delivered code is built and run as this unprivileged user; it cannot read the recordings. Its Maven works offline
# from its own copy of the offline repository (what one build adds there stays the grader's) with its own settings,
# which test_outputs.py passes with -s.
COPY --from=mavencache --chown=1001:1001 /cache/ /opt/grader-m2/repository/
RUN set -eux; \
    useradd -m -u 1001 -U grader; \
    test "$(id -u grader):$(id -g grader)" = 1001:1001; \
    printf '%s\n' '<settings xmlns="http://maven.apache.org/SETTINGS/1.0.0">' \
      '  <localRepository>/opt/grader-m2/repository</localRepository>' '  <offline>true</offline>' '</settings>' \
      > /opt/grader-m2/settings.xml; \
    chown grader:grader /opt/grader-m2 /opt/grader-m2/repository /opt/grader-m2/settings.xml; \
    test -z "$(find /opt/grader-m2 ! -user grader | head -n 1)"; \
    mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree; root-only results in /opt/yup-recordings), then remove
# Node.js and the reference command: nothing at grading time can run JavaScript. Node command names are traps that
# record each call in /var/lib/node-trap (writable, not listable, by everyone): /opt/node-trap/bin (first on the PATH
# of the delivered build and cases), and the paths the task image had for Node.js and the reference command. Two trap
# calls as the grader prove the traps fire and record, then the record is cleared.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/yup-node /opt/yup-reference; \
    if command -v node; then exit 1; fi; \
    mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin /opt/reference/bin; \
    chmod 1733 /var/lib/node-trap; \
    for n in node nodejs npm npx corepack yarn pnpm bun deno tsc tsx ts-node; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node.js is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/node-trap/bin/$n"; \
      chmod 755 "/opt/node-trap/bin/$n"; \
    done; \
    for n in node npm npx corepack; do cp "/opt/node-trap/bin/$n" "/opt/node/bin/$n"; done; \
    cp /opt/node-trap/bin/node /opt/reference/bin/yup; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/node-trap/bin:/usr/bin:/bin node --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/yup </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/node-trap | wc -l)" = 2; \
    test "$(ls /var/lib/node-trap | grep -c '^1001\.')" = 2; \
    rm -f /var/lib/node-trap/*
WORKDIR /tests
ENTRYPOINT []
CMD ["bash"]
