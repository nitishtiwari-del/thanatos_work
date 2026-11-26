# Repository notes

This repository is the Java port of fast-xml-parser 5.11.2. The JavaScript original, its runtime
dependencies and its npm tooling were removed; one Maven module at the root builds the library and
the `fast-xml-parser` command.

## Build and test

```sh
mvn -o -B -q -Dmaven.test.skip=true package   # writes target/fast-xml-parser.jar
mvn -o -B test                                # 127 JUnit tests, offline
echo '{"op":"parse","xml":"<a/>"}' | java -jar target/fast-xml-parser.jar
```

Maven runs offline against `/opt/m2/repository`; only the plugins listed there and JUnit Jupiter
5.11.4 are available. The jar depends on nothing but the JDK.

## What the port must match

The command is specified by the reference command at `/opt/reference/bin/fast-xml-parser`
(`/opt/reference/cli.mjs` plus the library in `/opt/reference/fast-xml-parser`). For every request
the Java command must write the same bytes on stdout and stderr and exit with the same status.
That makes the behaviour of the JavaScript runtime part of the contract, which is why
`src/main/java/fxp/js` exists:

* `JSObject` keeps JavaScript's property order (array indices first, ascending) and the
  `Object.prototype` members an ordinary object inherits; Java `null` is `undefined` and
  `JSNull.NULL` is `null`.
* `JSNumber` prints and reads numbers exactly as JavaScript does (`Double.toString` is not the
  shortest form for subnormals, so those are searched with `BigDecimal`).
* `JSJson` reproduces V8's `JSON.parse` syntax errors, including the quoted window of ten code
  units either side of the offending position.
* `fxp.js.regexp` is a JavaScript regular expression engine: Annex B syntax without the `u` flag,
  V8's syntax error messages, and the `lastIndex` behaviour of `g` and `y`.
* `Utf8` decodes as the web platform does, where `ED A0 80` is three replacement characters.
* `JSInspect` is the part of `util.inspect` the deprecated `fxparser` command needs, with a break
  length of 80.
* Error messages of the JavaScript runtime are part of the contract too: `JS.notAFunction`,
  `JS.cannotRead` and the "not iterable" messages carry the source text of the call site, which is
  why many call sites pass a string such as `"options.tagValueProcessor"`.

Quirks of the original are deliberately kept, for example that `DocTypeReader` always validates
names against XML 1.0 (its version argument never reaches `xml-naming` as a string), that
`getIgnoreAttributesFn` returns `undefined` rather than `false` for an array that matches nothing,
and that the builder's entity list is applied with `String.prototype.replace` semantics.

## Differential testing

The quickest way to check a change is to generate request files and compare both commands, for
example:

```sh
printf '%s\n' '{"op":"parse","xml":"<a b=\"1\">x</a>","options":{"ignoreAttributes":false}}' \
  > /tmp/r.jsonl
/opt/reference/bin/fast-xml-parser < /tmp/r.jsonl > /tmp/ref.out
java -jar target/fast-xml-parser.jar < /tmp/r.jsonl > /tmp/mine.out
diff /tmp/ref.out /tmp/mine.out
```

Fuzzing documents, options, callbacks, builder values, entities and byte arrays this way found
every divergence that the hand-written tests missed. Never call Node.js from the port itself.
