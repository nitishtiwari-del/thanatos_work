# Migrate yup from TypeScript to Java

## Goal

`/workspace` is `jquense/yup` at `12a82604a75a460452882f2c00bd3a593c9b2103` (version 1.7.0), a TypeScript schema builder for runtime value parsing and validation, with its sources in `src/` and its tests in `test/`. Rewrite it as one Maven project at the repository root, a `pom.xml` for Java 21, so that `mvn -o -q -DskipTests package` builds the executable jar `target/yup.jar` and nobody running the `yup` command, `java -jar target/yup.jar`, can tell it from the reference command.

## The yup command

The command takes no arguments and answers JSON-lines requests: it reads standard input as UTF-8, decoding invalid bytes as Node.js does, treats every non-empty line as one request, and writes one JSON response line per request, in order. A request names one of 23 operations, `cast`, `validate`, `validateSync`, `validateAt`, `validateSyncAt`, `isValid`, `isValidSync`, `isType`, `describe`, `resolve`, `getDefault`, `default`, `meta`, `reach`, `getIn`, `printValue`, `isSchema`, `validationError`, `formatError`, `isError`, `standardValidate`, `locale` and `ref`, with that operation's members, and may also carry named `functions`, schema `defs`, a `locale` and `methods` that hold for that request only. Schemas are written as expressions, a factory followed by calls of its builder methods. Values are JSON with tags for what JSON cannot carry, user-written callbacks are chosen from a catalog of named functions, and responses encode values with the same tags. Requests run one at a time, and the responses are written when all are done. A request that fails gets an error response with the `name` and `message` of the error that was thrown; the validation operations answer a `ValidationError` with an `invalid` response instead. The exit status is 0 when every request succeeded, 1 when any response was an error, and 2, with the usage text on standard error, when the command is given arguments.

The reference command `/opt/reference/bin/yup` is yup at the base commit behind that front end. Its source, `/opt/reference/cli.ts`, defines every request member, operation, schema expression, value tag, catalog function, response shape, error, usage text and exit status; read it first. The TypeScript library it runs is in `/opt/reference/yup/src`, and Node.js 22 is at `/opt/node/bin/node`. The starting code is also kept at `/opt/original`, so probe the reference as much as you need. The grader runs `target/yup.jar` with plain `java -jar`, no other JVM options, in an empty directory with standard input from a pipe and an environment that holds only `PATH`, `LANG=C` and `TZ=UTC`; the jar must run on its own, without other files of the repository.

## Behaviour contract

The reference command is the specification. For every request, the Java command must write the same bytes on stdout and on stderr and exit with the same status as the reference: the same values, casts, validation results, error lists and their order, messages and descriptions, and for invalid requests the same error name and message after the same earlier responses. The behaviour of the library at the base commit, including its pre-existing defects, and of the JavaScript runtime under it is part of the contract, in particular:

- strings are JavaScript strings of UTF-16 code units (lengths and positions count code units, and lone surrogates survive), and the library's own string handling behaves as in JavaScript;
- numbers are IEEE doubles, parsed, converted, compared and printed by the ECMAScript rules;
- regular expressions are JavaScript's `RegExp` dialect without the `u` or `v` flag, with its syntax, errors and matching as in Node.js 22;
- dates are parsed and printed as Node.js 22 parses and prints them with `TZ=UTC`;
- objects keep JavaScript's property order;
- promises, thenables and asynchronous tests settle in JavaScript's job order;
- request lines are parsed as `JSON.parse` parses them, with Node.js 22's `SyntaxError` messages for lines that are not JSON, and responses are serialised exactly as `JSON.stringify` writes them;
- errors the library and the runtime throw keep their names and messages.

Not graded: speed within the grader's limits (60 seconds per run and about 4,480 seconds for all runs; a run past a limit fails, and so does its group), requests on which the original does not finish within seconds, member names that are `Object.prototype` members (such as `constructor` or `__proto__`; own `toString` and `valueOf` members are graded), printing schemas or references, printing functions other than with `printValue`, converting any of these to strings, and the depth at which deep recursion exhausts the call stack.

## Scope

The whole repository: the library, the command, the tests, the CI workflow and the documentation. Port the library's tests to Java tests that `mvn -o test` runs offline, covering the schemas and the command; JUnit 5 tests and plain test classes that Maven Surefire runs both count. Rewrite `README.md` and `docs/` for the Java project and update the workflow under `.github/workflows` to build and test it with Maven. Delete the TypeScript and its tooling: the TypeScript sources in `src/`, `test/`, `package.json`, `yarn.lock`, `.yarnrc.yml`, `.yarn/`, `tsconfig.json`, `.babelrc.js`, `.eslintrc`, `.eslintignore`, `rollup.config.js`, `jest-sync.config.json`, `.nvmrc`, `renovate.json`, `runkit-example.js` and `test-setup.js`. Keep `LICENSE.md` unchanged and keep `CHANGELOG.md`.

## Constraints

- JDK 21 (Temurin) and Maven 3.9.16 are installed, and there is no network. Maven is configured offline with a local repository, `/opt/m2/repository`, that holds the build plugins, JUnit Jupiter 5.11.4 and Jackson Databind 2.18.2; these are the only libraries you may add, and you need none of them (the shade and assembly plugins are there for a jar that bundles a library). Do not add a JavaScript engine (Nashorn, GraalJS, Rhino or similar) or write a wrapper around one.
- Compute every answer in Java. Never run, embed, wrap or call Node.js, the TypeScript library, the reference command or a recording of its output, and do not special-case particular inputs.
- The project must build with `mvn -o -q -DskipTests package` from a clean copy of the repository that has no `.mvn` directory or Maven wrapper scripts.
- Keep the MIT licence and copyright notice of the original (`Copyright (c) 2014 Jason Quense`) on the Java code ported from it, and the notice of any of its dependencies you port.
- Write idiomatic, consistently formatted Java with Javadoc comments in the spirit of the original's, using classes, interfaces, records or enums, with schema objects that builder methods copy instead of mutating and no global mutable state beyond what the original and its runtime keep globally, that follows the original's structure where it helps (the schema classes, the utilities, the JavaScript runtime behaviour you rebuild, and the command as its own package), with every shared piece written once and reused: errors as exceptions of proper types that reach the command's error responses, no error swallowed without a reason, and no debugging output, unfinished-work markers or commented-out code.

Read the original code, the reference command's source and this instruction before large changes. Build and run the tests and compare the command with the reference while you work and again after your last significant change, and fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchain, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once and take notes as you go, and write each file of the port once, in full, after you have planned its contents, instead of rewriting it in many small edits. Compare with the reference through scripts that print only the differences, and keep build and test commands quiet.

## Scoring

Independent immutable fixtures grade 14 equally weighted behaviour groups of at least 150 runs of the `yup` command each; every run in a group must match the reference. The groups cover mixed schemas and the methods every schema shares; object schemas, unknown keys and field order; array and tuple schemas with element errors; string schemas and their built-in tests; number schemas, coercion and rounding; dates and booleans in every accepted form; regular expressions and their flags; Unicode text in UTF-16 code units; conditions, references and lazy schemas; the validation flow with asynchronous tests; messages, labels, locales and errors; introspection with describe and resolve; composed chains of builder methods; and the protocol with request errors, tagged values and exit statuses. Every group except the first three (mixed schemas, objects, arrays and tuples) also mixes in runs that start with two requests on JavaScript runtime semantics: number printing and parsing, `Date` parsing, the regular expression dialect, Unicode case mapping, JSON syntax errors, property order and the printing of edge values. The behaviour score is passed groups / 14. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no `pom.xml` at the repository root, no Java source, a `target/yup.jar` that does not build, or a command that hands the work to Node.js (the `node` command or the reference command). Infrastructure failures are verifier errors, not scores.
