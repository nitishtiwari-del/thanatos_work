# Working on this repository

This repository is the Java port of [yup](https://github.com/jquense/yup) 1.7.0, a schema
builder for runtime value parsing and validation. One Maven project at the root builds the
library and the `yup` command into `target/yup.jar`.

## Layout

| Package | What is in it |
| ------- | ------------- |
| `org.yup.js` | the JavaScript runtime the library needs: values, operators, numbers, JSON, dates, regular expressions, promises |
| `org.yup.js.regex` | the regular expression engine: parser, nodes and matcher |
| `org.yup.util` | the utilities of the library, and the ports of property-expr, tiny-case and toposort |
| `org.yup` | the library itself: `Schema` and its subclasses, `Lazy`, `Reference`, `Condition`, `ValidationError`, `Locale`, `Yup` |
| `org.yup.cli` | the command: requests, schema expressions, the value decoder, the function catalog and the response encoder |

## What the port has to keep

The behaviour of the JavaScript library, including its quirks, and the behaviour of the
JavaScript runtime under it:

- strings are UTF-16 code units, numbers are IEEE doubles printed and parsed by the ECMAScript
  rules, dates parse as the runtime parses them, and regular expressions are JavaScript's
  dialect without the `u` and `v` flags;
- objects keep JavaScript's property order: integer keys first, in ascending order;
- promises and asynchronous tests settle in JavaScript's job order, which `Jobs` and `JSPromise`
  reproduce;
- `JSON.parse` errors carry the messages of the runtime, and `JSON.stringify` writes what it
  writes.

Some of the quirks worth knowing, because they look like mistakes:

- a destructuring default (`let { strict = spec.strict } = options`) falls back only for
  `undefined`, while `??` also falls back for `null`; the port keeps the difference;
- `boolean().default()` with no argument sets the default to `undefined` rather than reading it,
  because the TypeScript class overrides `default` to narrow its type;
- `noUnknown()` also strips unknown keys while casting, so a non-strict validation of an object
  with unknown keys passes with them removed;
- `isSchema(value)` and `ValidationError.isError(value)` answer the value of `value && ...`, not
  a boolean, which the command reports as it is;
- a global regular expression keeps its `lastIndex` between calls of `test`, which the catalog's
  `matches` function shows.

## Building and checking

```sh
mvn -o -q -DskipTests package     # builds target/yup.jar
mvn -o test                       # runs the JUnit suite
echo '{"op":"locale"}' | java -jar target/yup.jar
```

The reference implementation of the command, yup at the base commit behind the same front end,
is at `/opt/reference/bin/yup`, with its sources in `/opt/reference/cli.ts` and
`/opt/reference/yup/src`. Comparing the two on a file of requests is the way to check a change:

```sh
/opt/reference/bin/yup < requests.jsonl > expected
java -jar target/yup.jar < requests.jsonl > actual
diff expected actual
```

Nothing in the port may call Node.js or the reference: every answer is computed in Java.
