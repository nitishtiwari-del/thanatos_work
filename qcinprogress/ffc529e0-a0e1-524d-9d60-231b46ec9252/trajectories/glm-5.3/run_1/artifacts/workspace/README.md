# fast-xml-parser

Validate XML, parse XML to a Java object tree, or build XML from one, in pure Java with no
third-party dependency and no callback.

<img align="right" src="static/img/fxp_logo.png" width="180px" alt="FXP logo"/>

* Validate XML data syntactically.
* Parse XML to a JavaScript-like object tree and back.
* One Maven module, one executable command, Java 21 and nothing else.
* Handles big documents, XML and HTML entities, DOCTYPE entities, unpaired tags such as
  HTML's `<br>`, stop nodes such as HTML's `<script>`, and can preserve the order of tags.

This is the Java port of the [fast-xml-parser](https://github.com/NaturalIntelligence/fast-xml-parser)
JavaScript library (version 5.11.2), including the runtime dependencies it was built on:
`@nodable/entities`, `anynum`, `fast-xml-builder`, `is-unsafe`, `path-expression-matcher`,
`strnum` and `xml-naming`. The behaviour matches the JavaScript library value for value:
values are JavaScript values, strings are UTF-16 code unit strings, and options are read with
JavaScript's own truthiness and equality.

---

## Build

```
mvn -B -ntp package
```

The build produces the library classes in `target/classes` and the `fast-xml-parser` command
as the executable jar `target/fast-xml-parser.jar`. The tests run with:

```
mvn -B -ntp test
```

## The fast-xml-parser command

The jar is a command that speaks a small JSON-lines protocol. It reads standard input as
UTF-8, splits it at every `\n`, treats every non-empty line as one request (a JSON object)
and writes `JSON.stringify` of each response as one line, in order. Nothing goes to standard
error; the exit status is 0 when every request succeeded and 1 otherwise, and any argument
is a usage error.

```
java -jar target/fast-xml-parser.jar < requests.jsonl
```

The members of a request are:

| Member | Operation | Meaning |
| --- | --- | --- |
| `op` | all | One of `parse`, `validate`, `build` or `cli`. |
| `options` | all but `cli` | The library's options argument. |
| `xml` | `parse`, `validate` | The XML text, or `bytes` for `parse`. |
| `bytes` | `parse` | The XML as an array of bytes, decoded as UTF-8. |
| `validate` | `parse` | Passed to `parse` as it is. |
| `entities` | `parse` | Each `[name, value]` pair is added with `addEntity`. |
| `data` | `build` | The value to build XML from. |
| `args`, `input` | `cli` | The flags of the deprecated `fxparser` command and its input. |

A successful response is `{"result":...}`, `{"result":...,"calls":[...]}` when a request's
callbacks logged their calls, and `{"stdout":...,"stderr":...,"exitCode":...}` for `cli`.
A failed request is `{"error":{"name":...,"message":...}}` with the name and message of the
thrown error, and the command continues with the next request.

Options are copied as they are, with four JSON shapes revived at any depth: `{"$fn":SPEC}` a
function, `{"$regex":SOURCE,"$flags":FLAGS}` a `RegExp`,
`{"$expression":PATTERN,"$separator":SEP}` a path-expression-matcher `Expression`, and
`{"$decoder":OPTIONS,"$external":MAP}` an `EntityDecoder`. The callback language SPEC can
pick a result by the call's arguments (`byPath`, `byExpr`, `byName`, `else`), compute it
(`$arg`, `$concat`, `$throw`, `$set` and friends), and with `log` record each call's label
and arguments in the response's `calls` list.

## The library

The Java API mirrors the JavaScript one. A `JsValue` is a JavaScript value, and the options
are given as one:

```java
XMLParser parser = new XMLParser(JsValue.UNDEFINED);
JsValue result = parser.parse(JsValue.of("<a>1</a>"), JsValue.UNDEFINED);

JsValue report = XMLValidator.validate(JsValue.of("<a>1</a>"), JsValue.UNDEFINED);

JsValue xml = new XMLBuilder(JsValue.UNDEFINED).build(JsValue.of(Map.of("a", 1)));
```

* `io.github.naturalintelligence.fastxml.parser` — `XMLParser` and its ordered parser,
  options builder, node compressor, DOCTYPE reader and helpers.
* `io.github.naturalintelligence.fastxml.validator` — `XMLValidator`.
* `io.github.naturalintelligence.fastxml.builder` — `XMLBuilder` and its ordered builder.
* `io.github.naturalintelligence.fastxml.entities` — the `@nodable/entities` port:
  `EntityDecoder` and the entity maps.
* `io.github.naturalintelligence.fastxml.isunsafe` — the `is-unsafe` port.
* `io.github.naturalintelligence.fastxml.naming` — the `xml-naming` port.
* `io.github.naturalintelligence.fastxml.pathmatcher` — the `path-expression-matcher` port:
  `Expression`, `Matcher` and their read-only views.
* `io.github.naturalintelligence.fastxml.strnum` — the `strnum` and `anynum` ports.
* `io.github.naturalintelligence.fastxml.js` — the JavaScript value model: `JsValue` and
  its kinds, strings, numbers, sets, regular expressions and the runtime's errors.
* `io.github.naturalintelligence.fastxml.regex` — a JavaScript `RegExp` engine, Node.js 22's
  dialect without the `u` and `v` flags.
* `io.github.naturalintelligence.fastxml.json` — the `JSON.parse` and `JSON.stringify`
  implementations the command uses, with Node.js 22's messages.
* `io.github.naturalintelligence.fastxml.command` — the command: the front end that maps
  requests to library calls, and the entry point.

## Options

The options are the JavaScript library's options; see `docs/v4, v5` for the guide. The
defaults are the library's own: `attributeNamePrefix` is `@_`, `textNodeName` is `#text`,
attributes are ignored, entities are processed, numbers in text and attributes are parsed
as JavaScript parses them, and `preserveOrder` is off.

## Licence

[MIT](LICENSE) — Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser),
with the MIT notices of the ported dependencies: `@nodable/entities`, `anynum`,
`fast-xml-builder`, `is-unsafe`, `path-expression-matcher`, `strnum` and `xml-naming`.

## Support

<a href="https://github.com/sponsors/NaturalIntelligence">
  <img src="https://raw.githubusercontent.com/NaturalIntelligence/ThankYouBackers/main/github_sponsor.png" width="180" />
</a>
