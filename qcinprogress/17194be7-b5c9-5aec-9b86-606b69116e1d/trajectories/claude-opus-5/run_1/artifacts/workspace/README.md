# Yup

Yup is a schema builder for runtime value parsing and validation. Define a schema, transform a
value to match, assert the shape of an existing value, or both. Yup schemas are expressive and
allow modeling complex, interdependent validations, or value transformation.

This is the Java port of [yup](https://github.com/jquense/yup) 1.7.0. It keeps the behaviour of
the JavaScript library, down to its error messages and the way JavaScript itself parses numbers,
dates and regular expressions, and it ships the `yup` command, which answers schema requests as
JSON lines.

**Features**

- Concise yet expressive schema interface, equipped to model simple to complex data models
- Built-in asynchronous validation support
- Extensible: add your own methods and schemas
- Rich error details, which make debugging a breeze
- Compatible with [Standard Schema](https://github.com/standard-schema/standard-schema)

## Building

The build needs JDK 21 and Maven:

```sh
mvn package          # builds target/yup.jar, the library and the command in one jar
mvn test             # runs the test suite
```

## Getting started

Schemas are made of parsing actions (transforms) as well as assertions (tests) about the input
value. Validating an input value parses it and runs the configured set of assertions. Chain
methods together to build a schema:

```java
import org.yup.*;
import org.yup.js.JSObject;

JSObject shape = new JSObject();
shape.put("name", Yup.string().required());
shape.put("age", Yup.number().required().positive().integer());
shape.put("email", Yup.string().email());
shape.put("website", Yup.string().url().nullable());
ObjectSchema userSchema = Yup.object(shape);

// Parse and assert validity; the result is the parsed value.
Object user = userSchema.validateSync(input, null);
```

Use a schema to coerce or "cast" an input value into the correct type, and optionally transform
that value into more concrete and specific values, without making further assertions:

```java
JSObject raw = new JSObject();
raw.put("name", "jimmy");
raw.put("age", "24");
Object parsed = userSchema.cast(raw, null);
// { "age": 24, "name": "jimmy" }
```

Know that your input value is already parsed? Validate it strictly and avoid the overhead of the
parsing logic:

```java
userSchema.validateSync(raw, Options.empty().with("strict", Boolean.TRUE));
```

## Values

The library works with JavaScript values, because that is what its behaviour is defined over.
The runtime in `org.yup.js` models them:

| JavaScript        | Java                                      |
| ----------------- | ----------------------------------------- |
| `undefined`       | `JSUndefined.VALUE`                       |
| `null`            | `null`                                    |
| boolean           | `java.lang.Boolean`                       |
| number            | `java.lang.Double`                        |
| string            | `java.lang.String` (UTF-16 code units)    |
| object            | `JSObject` (properties in JavaScript order) |
| array             | `JSArray` (which may have empty slots)    |
| function          | `JSFunction`                              |
| `Date`            | `JSDate`                                  |
| `RegExp`          | `JSRegExp`                                |
| `Symbol`          | `JSSymbol`                                |
| bigint            | `java.math.BigInteger`                    |
| `Error`           | `JSError`, a `RuntimeException`           |

`JS` holds the operators and conversions: `JS.truthy`, `JS.strictEq`, `JS.looseEq`, `JS.toStr`,
`JS.toNumber`, `JS.get`, `JS.keys`. Numbers print and parse by the ECMAScript rules
(`JSNumber.toString(1e21)` is `"1e+21"`), dates parse as the JavaScript runtime parses them
(`JSDate.parse("Dec 25 1995")`), regular expressions are the JavaScript dialect without the `u`
and `v` flags, and `Json` parses and writes JSON exactly as `JSON.parse` and `JSON.stringify` do.

Validation that may be asynchronous runs over a job queue, as promises do in JavaScript:

```java
JSPromise promise = userSchema.validate(raw, null);
Jobs.run();                       // runs every queued job
Object value = promise.value();   // the parsed value, once the promise is fulfilled
```

## Schema types

Every schema has the methods of the base class [`Schema`](src/main/java/org/yup/Schema.java):

| Method | What it does |
| ------ | ------------ |
| `cast(value, options)` | runs the transforms and asserts the type of the result |
| `validate(value, options)` | casts and runs the tests, answering a promise |
| `validateSync(value, options)` | the same, without asynchronous tests |
| `validateAt(path, value, options)` | validates the value at one path of the schema |
| `isValid` / `isValidSync` | whether a value validates |
| `isType(value)` | whether a value is of the type of the schema |
| `describe(options)` | a description of the schema, as data |
| `resolve(options)` | the schema the conditions resolve to |
| `getDefault(options)` / `defaultMethod(value)` | read or set the default |
| `label`, `meta`, `strict`, `strip` | settings of the schema |
| `optional`, `defined`, `nullable`, `nonNullable`, `required`, `notRequired` | presence |
| `oneOf` (`equals`, `is`), `notOneOf` (`not`, `nope`) | allowed and forbidden values |
| `transform(fn)` | adds a transform |
| `test(...)` | adds a test |
| `when(keys, options)` | makes the schema depend on other values |
| `typeError(message)` | the message of a wrong type |
| `concat(other)` | merges two schemas of the same type |

Schemas are immutable: every method answers a new schema.

### mixed

`Yup.mixed()` accepts any value. `Yup.mixed(options)` takes `{ type, check }` to name the type
and decide what belongs to it:

```java
MixedSchema word = Yup.mixed(JSObject.of(
    "type", "word",
    "check", JSFunction.of("", (self, args) -> JSFunction.arg(args, 0) instanceof String)));
```

### string

`Yup.string()` coerces with `toString()`, except for arrays and plain objects. Beside the shared
methods it has `length`, `min`, `max`, `matches`, `email`, `url`, `uuid`, `datetime`, `ensure`,
`trim`, `lowercase` and `uppercase`. `required` also refuses the empty string.

### number

`Yup.number()` coerces strings (white space removed) with the ECMAScript number conversion, and
anything else with `parseFloat`. It adds `min`, `max`, `lessThan`, `moreThan`, `positive`,
`negative`, `integer`, `truncate` and `round`.

### boolean

`Yup.bool()` coerces the strings `"true"`, `"1"`, `"false"` and `"0"`, whatever their case. It
adds `isTrue` and `isFalse`.

### date

`Yup.date()` coerces with the ISO 8601 parser of the library, falling back to the date parser of
the runtime. It adds `min` and `max`, which take a date, a value that casts to one, or a
reference.

### object

`Yup.object(shape)` validates the fields of a shape, in the order their references and
conditions require. It adds `shape`, `pick`, `omit`, `partial`, `deepPartial`, `from`, `json`,
`exact`, `stripUnknown`, `noUnknown`, `unknown`, `transformKeys`, `camelCase`, `snakeCase` and
`constantCase`.

### array

`Yup.array(elementSchema)` validates every element, and keeps the empty slots of a sparse array
empty. It adds `of`, `json`, `length`, `min`, `max`, `ensure` and `compact`.

### tuple

`Yup.tuple(schemas)` validates an array of a fixed length, one schema per position.

### lazy

`Yup.lazy(builder)` chooses a schema when the value is known:

```java
Lazy either = Yup.lazy(JSFunction.of("", (self, args) ->
    JSFunction.arg(args, 0) instanceof String ? Yup.string() : Yup.number()));
```

## References and conditions

A `Reference` points at a sibling field (`"a.b"`), at the value itself (`"."`) or at the
validation context (`"$key"`):

```java
JSObject shape = new JSObject();
shape.put("from", Yup.date());
shape.put("to", Yup.date().min(new Reference("from")));
```

`when` makes a schema depend on other values:

```java
Yup.string().when("$flag", JSObject.of(
    "is", Boolean.TRUE,
    "then", JSFunction.of("", (self, args) ->
        ((Schema) JSFunction.arg(args, 0)).required())));
```

## Errors and messages

A failed validation throws, or rejects with, a `ValidationError`. It carries `errors` (every
message), `inner` (one error per failure when `abortEarly` is false), `path`, `type`, `value` and
`params`. Messages are strings with `${...}` placeholders, or functions of the parameters:

```java
Yup.string().min(3.0, "${path} needs ${min} characters or more");
```

`Locale` holds the default messages, and `Locale.setLocale(custom)` replaces them:

```java
Locale.setLocale(JSObject.of("mixed", JSObject.of("required", "${path} is needed")));
```

## Extending

See [docs/extending.md](docs/extending.md) for reusable schemas, new methods through
`Yup.addMethod`, and schemas of your own.

## The `yup` command

`java -jar target/yup.jar` reads one JSON request per line on standard input and writes one JSON
response per line, in order. It is how the behaviour of this port is compared with the behaviour
of the JavaScript library.

```sh
$ echo '{"op":"validateSync","schema":["string",["min",3]],"value":"ab"}' | java -jar target/yup.jar
{"invalid":{"name":"ValidationError","message":"this must be at least 3 characters", ...}}
```

The exit status is 0 when every request succeeded, 1 when any response was an error, and 2, with
the usage text on standard error, when the command is given arguments.
[docs/command.md](docs/command.md) describes the requests, the schema expressions, the value tags
and the catalog of functions.

## Tests

`mvn test` runs the JUnit suite: the schema types, the utilities, the JavaScript semantics the
library stands on, and the protocol of the command.

## License

MIT, as the original: see [LICENSE.md](LICENSE.md). The port keeps the notices of the libraries
it brought along: property-expr and tiny-case (MIT, Copyright (c) 2014 Jason Quense) and
toposort (MIT, Copyright (c) 2012 by Marcel Klehr).
