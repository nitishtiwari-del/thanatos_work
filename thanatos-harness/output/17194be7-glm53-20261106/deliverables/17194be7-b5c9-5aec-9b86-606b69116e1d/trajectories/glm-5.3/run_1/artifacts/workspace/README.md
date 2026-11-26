# Yup

Yup is a schema builder for runtime value parsing and validation. Define a schema, transform a value
to match, assert the shape of an existing value, or both. Yup schemas are extremely expressive and
allow modeling complex, interdependent validations, or value transformations.

This is the Java port of yup: a single Maven project that builds the library, a JSON-lines command
named `yup`, and the JUnit tests that cover both.

```sh
mvn -o -q -DskipTests package   # builds target/yup.jar
mvn -o test                     # runs the JUnit tests
java -jar target/yup.jar        # the yup command
```

The project needs Java 21 and Maven. The build works offline with the plugins and the two libraries
the `pom.xml` names; the jar bundles nothing and runs on its own.

**Killer features**:

- Concise yet expressive schema interface, equipped to model simple to complex data models
- Values that behave exactly as JavaScript's, so casts, tests and messages match the original's
- Built-in asynchronous validation support; model server-side and client-side validation equally well
- Extensible: install your own methods on any schema type
- Rich error details, make debugging a breeze
- Compatible with [Standard Schema](https://github.com/standard-schema/standard-schema)

## The yup command

`java -jar target/yup.jar` reads JSON request lines on standard input and writes one JSON response
line per request, in order. It takes no arguments and exits 0 when every request succeeded, 1 when
any response was an error and 2 with the usage text on standard error when given arguments.

A request names one of the operations `cast`, `validate`, `validateSync`, `validateAt`,
`validateSyncAt`, `isValid`, `isValidSync`, `isType`, `describe`, `resolve`, `getDefault`,
`default`, `meta`, `reach`, `getIn`, `printValue`, `isSchema`, `validationError`, `formatError`,
`isError`, `standardValidate`, `locale` and `ref`, with that operation's members. Values are JSON
with tags for what JSON cannot carry, so the protocol can express `undefined`, `NaN`, `Date`
values, regular expressions, references, schemas and functions:

```sh
$ echo '{"op":"validate","schema":[["object",{"age":{"$schema":["number"]}}]],"value":{"age":"24"}}' | java -jar target/yup.jar
{"value":{"age":24}}
```

A schema is written as an expression: a factory call followed by calls of its builder methods.

```json
["object", {"age": {"$schema": ["number"]}}], ["required"]
```

The `js` package rebuilds the JavaScript runtime behaviour the library depends on: strings of
UTF-16 code units, IEEE double numbers with ECMAScript's parsing, comparison and printing rules,
JavaScript's `RegExp` dialect, `Date` parsing and printing, property order, and the job order of
promises. The library's own behaviour — including its pre-existing defects — is that of the
original, so the command's answers match the TypeScript original's byte for byte.

## Getting started

Schemas are comprised of parsing actions (transforms) as well as assertions (tests) about the input
value. Validate an input value to parse it and run the configured set of assertions. Chain builder
methods together to build a schema. The factory methods live on `Yup`:

```java
import com.jquense.yup.Yup;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsObject;

ObjectSchema userSchema =
    Yup.object(null)
        .shape(
            JsObject.of(
                "name", Yup.string().required(null),
                "age", Yup.number().required(null).positive(null).integer(null),
                "email", Yup.string().email(null, null),
                "website", ((Schema) Yup.string().url(null, null)).nullable(),
                "createdOn", Yup.date().default_(new Object[] {new Date()})),
            null);
```

Schemas are immutable: every builder method returns a copy, so a schema can be configured further
without changing the original.

Use a schema to coerce or "cast" an input value into the correct type, and optionally transform
that value into more concrete and specific values, without making further assertions:

```java
// Attempts to coerce values to the correct type
Object parsedUser =
    userSchema.cast(
        JsObject.of(
            "name", "jimmy",
            "age", "24",
            "createdOn", "2014-09-23T19:25:25Z"),
        null);
// { name: "jimmy", age: 24, createdOn: Date }
```

Know that your input value is already parsed? You can "strictly" validate an input, and avoid the
overhead of running parsing logic:

```java
// ValidationError "age is not a number"
Object parsedUser =
    userSchema.validate(
        JsObject.of(
            "name", "jimmy",
            "age", "24"),
        JsObject.of("strict", Boolean.TRUE));
```

## Table of contents

- [Schema basics](#schema-basics)
  - [Parsing: transforms](#parsing-transforms)
  - [Validation: tests](#validation-tests)
  - [Customizing errors](#customizing-errors)
- [Composition and reuse](#composition-and-reuse)
- [Error message customization](#error-message-customization)
- [Standard schema support](#standard-schema-support)
- [API](#api)
- [Tests](#tests)
- [License](#license)

## Schema basics

### Parsing: transforms

Each schema has a cast, which is the value the schema turns an input into. A cast runs the
schema's transforms in order. Transforms are functions of the current value and the original one
that return the next value. The `js` package's values model JavaScript's, so a transform sees what
the original's would.

```java
Schema schema =
    Yup.string()
        .transform(
            (Schema.Transform)
                (schema, value, originalValue) ->
                    value instanceof Double ? JsNumber.toString((Double) value) : value);
```

The type casts that a schema's own cast does run before the transforms: `number` parses strings,
`date` parses strings into dates, `string` turns primitives into strings, and so on. A transform
may return the port's `INVALID_DATE` for a value it cannot make sense of.

### Validation: tests

Tests assert things about the cast value. They run after the transforms, in the order they were
added. Each test has a name, a message and a function of the value's test context, and may be
exclusive, which replaces the earlier tests of the same name:

```java
Schema schema =
    Yup.number()
        .test(
            new Object[] {
              "positive",
              "${path} must be positive",
              (CreateValidation.TestFunction) (context, value) -> ((Double) value) > 0
            });
```

A test function may return a promise, in which case the validation waits for it: `validate`
resolves once every test has settled, while `validateSync` refuses a test that returns a promise.

#### Customizing errors

Messages are strings with `${param}` placeholders, or functions of the parameters. The locale
carries the defaults:

```java
Yup.setLocale(
    JsObject.of("number", JsObject.of("min", "${path} is below ${min}")));
```

The parameters a message sees are the test's own, the `value`, the `originalValue`, the `label`,
the `path`, the `spec` and the `disableStackTrace`.

### Composition and reuse

Schemas compose: `object`'s `shape` holds the schemas of its fields, `array`'s `of` the schema of
its elements, `tuple`'s `types` the schemas of its positions, and `lazy` builds a schema when it is
needed. References (`ref`) name values elsewhere in the value or in the context, and conditions
(`when`) swap in other schemas based on them:

```java
Schema schema =
    Yup.object(null)
        .shape(
            JsObject.of(
                "name", Yup.string().required(null),
                "age",
                    Yup.number()
                        .when(
                            new Object[] {
                              "name",
                              JsObject.of(
                                  "is", "senior",
                                  "then", branch(s -> ((Schema) s).min(65.0, null)))
                            })),
            null);
```

`concat` merges two schemas of the same type into a new one, carrying the second's own settings and
tests. `withMutation` temporarily turns off the copying, for the rare case where a builder needs
more than one step.

## Error message customization

Every test's message comes from the locale, its own message, or the options. A `ValidationError`
carries the message, the path, the value, and the inner errors of a failed object validation:

```java
try {
  await(userSchema.validate(user, null));
} catch (ValidationError err) {
  err.getMessage();   // "name is a required field"
  err.path();         // "name"
  err.inner();        // the nested errors, flattened when abortEarly is false
  err.errors();      // the messages of every error, itself included
  err.type();         // "required"
}
```

`ValidationError.formatError(message, params)` expands a message's placeholders, and
`Yup.setLocale` replaces the library's messages, section by section. A locale request holds for the
requests that follow it in the same run of the command.

## Standard schema support

Every schema implements the [Standard Schema](https://standardschema.dev/) interface, so a schema
can be used wherever a standard schema is expected. `standardValidate` runs it and answers the
issues it finds:

```java
StandardSchema standard = StandardSchema.of(userSchema);
Object value = await(standard.validate(input));
```

## API

### `Yup`

- `mixed()` — the schema every other schema builds on.
- `string()`, `number()`, `bool()` (also `booleanSchema()`), `date()` — the scalar schemas.
- `object(shape)`, `array(type)`, `tuple(types)` — the composite schemas.
- `lazy(builder)` — a schema built when it is resolved.
- `ref(key, options)` — a reference to a value elsewhere.
- `isSchema(value)` — whether a value is a schema.
- `addMethod(schemaType, name, fn)` — installs a method on a schema type.
- `setLocale(custom)` — replaces the library's messages.
- `defaultLocale()` — the locale's own sections.

### `Schema`

The base schema's builder methods: `label`, `meta`, `default_`, `strict`, `optional`, `defined`,
`nullable`, `nonNullable`, `required`, `notRequired`, `strip`, `transform`, `test`, `when`,
`typeError`, `oneOf`, `notOneOf`, `concat`; and its operations: `cast`, `validate`, `validateSync`,
`validateAt`, `validateSyncAt`, `isValid`, `isValidSync`, `isType`, `describe`, `resolve`,
`getDefault`, `withMutation`, `clone`.

The typed schemas add their own:

| Schema | Builder methods |
| --- | --- |
| `StringSchema` | `length`, `min`, `max`, `matches`, `email`, `url`, `uuid`, `datetime`, `ensure`, `trim`, `lowercase`, `uppercase` |
| `NumberSchema` | `min`, `max`, `lessThan`, `moreThan`, `positive`, `negative`, `integer`, `truncate`, `round` |
| `BooleanSchema` | `isTrue`, `isFalse` |
| `DateSchema` | `min`, `max` |
| `ObjectSchema` | `shape`, `pick`, `omit`, `partial`, `deepPartial`, `from`, `camelCase`, `constantCase`, `snakeCase`, `transformKeys`, `json`, `exact`, `stripUnknown`, `noUnknown`, `unknown` |
| `ArraySchema` | `of`, `json`, `length`, `min`, `max`, `ensure`, `compact` |
| `TupleSchema` | the schemas of its positions |

#### `Yup.reach(schema, path, value, context)`

Walks a path into a schema and returns the schema it names, following implicit array indices.
`Yup.getIn` returns the schema, its parent and the key the named one sits under. The context
defaults to the value.

#### `Yup.addMethod(schemaType, name, fn)`

Installs a method on a schema type, as the library does on its prototypes. A method installed on
the base `Schema` class is there for every schema type, exactly as the original's own prototype
methods are. See [extending](docs/extending.md).

### Values

The `com.jquense.yup.js` package models JavaScript's values: `JsObject` and `JsArray` keep
property order, `JsNull` is `null` and a Java `null` is `undefined`, numbers are `Double`, strings
are `String` of UTF-16 code units, `JsDate` a date, `JsRegExp` a regular expression, `JsFunction`
a function, and `Promise` a promise. `Js`, `JsNumber`, `JsString` and `JsJson` hold the runtime's
own conversions, so printing, comparing and parsing behave as in JavaScript.

## Tests

`mvn -o test` runs the JUnit tests. They port the original's jest suite: the schemas (`MixedTest`,
`StringTest`, `NumberTest`, `BooleanTest`, `DateTest`, `ObjectTest`, `ArrayTest`, `TupleTest`,
`LazyTest`), the validation flow (`ValidationErrorTest`, `SetLocaleTest`, `StandardSchemaTest`), the
library's entry points (`YupTest`, `ParseIsoDateTest`) and the JavaScript runtime semantics
(`JsRuntimeTest`).

## License

The MIT licence, see [LICENSE.md](LICENSE.md): Copyright (c) 2014 Jason Quense
