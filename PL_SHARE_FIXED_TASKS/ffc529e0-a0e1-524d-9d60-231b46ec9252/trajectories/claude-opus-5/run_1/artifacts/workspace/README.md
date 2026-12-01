# fast-xml-parser

Validate XML, parse XML into Java values, or build XML from Java values, with nothing but the JDK.

<img align="right" src="static/img/fxp_logo.png" width="180px" alt="FXP logo"/>

This is the Java port of [fast-xml-parser](https://github.com/NaturalIntelligence/fast-xml-parser)
5.11.2. It is a faithful translation: the parser, the validator, the builder and the runtime
dependencies the library relies on (`@nodable/entities`, `anynum`, `fast-xml-builder`,
`is-unsafe`, `path-expression-matcher`, `strnum` and `xml-naming`) were all ported, together with
the pieces of the JavaScript runtime their behaviour depends on, so that the same document and the
same options give the same answer as the original.

* Validate XML syntactically, with the code, message, line and column of the first error.
* Parse XML into Java values, optionally keeping the order of mixed content.
* Build XML from Java values, from either the plain or the ordered form.
* XML, HTML and DOCTYPE entities, unpaired tags, stop nodes and callbacks on tags, attributes and
  values.

## Building

JDK 21 and Maven are all that is needed:

```sh
mvn package
```

This writes `target/fast-xml-parser.jar`, an executable jar holding the library and the
`fast-xml-parser` command. `mvn test` runs the test suite, which needs no network.

## The library

```java
import fxp.builder.XMLBuilder;
import fxp.js.JSJson;
import fxp.js.JSObject;
import fxp.parser.XMLParser;
import fxp.validator.XMLValidator;

// Validate: true, or an object holding err.code, err.msg, err.line and err.col
Object report = XMLValidator.validate("<root><a>1</a></root>", null);

// Parse: options are JavaScript values, so JSON text is the shortest way to write them
Object options = JSJson.parse("{\"ignoreAttributes\": false}");
Object parsed = new XMLParser(options).parse("<root a=\"1\">text</root>", null);
System.out.println(JSJson.stringify(parsed, null, 2));

// Build
JSObject data = new JSObject();
data.put("root", "text");
String xml = (String) new XMLBuilder(null).build(data);
```

Values follow the JavaScript model of the original, because the options and the callbacks of the
library are defined in terms of it:

| JavaScript | Java |
| --- | --- |
| `undefined` | `null` |
| `null` | `fxp.js.JSNull.NULL` |
| boolean | `java.lang.Boolean` |
| number | `java.lang.Double` |
| string | `java.lang.String` |
| object | `fxp.js.JSObject` |
| array | `fxp.js.JSArray` |
| function | `fxp.js.JSFunction` |
| `RegExp` | `fxp.js.regexp.JSRegExp` |

`fxp.js.JSJson` reads and writes this model as JSON text, and `fxp.js.JSNumber` converts numbers
exactly as JavaScript does, which is what the parser's number options are specified against.

The options of the parser, the validator and the builder are the ones the original documents
under [`docs/v4, v5`](docs/v4,%20v5); a callback option takes a `JSFunction`, a pattern option a
`JSRegExp`, and a stop node a `fxp.deps.pathexpr.Expression`.

## The command

```sh
java -jar target/fast-xml-parser.jar < requests.jsonl
```

The command reads one JSON request per line on standard input and writes one JSON response per
line, in order. It takes no arguments; the exit status is 0 when every request succeeded, 1 when
one of them failed and 2 for a usage error.

| Request | Response |
| --- | --- |
| `{"op":"parse","xml":X,"bytes":[...],"validate":V,"entities":[[NAME,VALUE],...],"options":O}` | `{"result":...}` |
| `{"op":"validate","xml":S,"options":O}` | `{"result":true}` or `{"result":{"err":{...}}}` |
| `{"op":"build","data":D,"options":O}` | `{"result":STRING}` |
| `{"op":"cli","args":[...],"input":S}` | `{"stdout":...,"stderr":...,"exitCode":N}` |

A request that fails is answered with `{"error":{"name":NAME,"message":MESSAGE}}`.

Inside `options`, four JSON shapes stand for values JSON cannot hold, at any depth:

| Shape | Value |
| --- | --- |
| `{"$fn":SPEC}` | a callback, see below |
| `{"$regex":SOURCE,"$flags":FLAGS}` | a regular expression |
| `{"$expression":PATTERN,"$separator":SEP}` | a path expression, for `stopNodes` |
| `{"$decoder":OPTIONS,"$external":MAP}` | an entity decoder, for `entityDecoder` |

A callback specification says how the callback picks its result from the arguments of the call:
`byPath`, `byExpr` and `byName` choose a result by the path, the matched expression or the name,
and `else` is the fallback. A result is `{"$arg":N}`, `{"$undefined":true}`, `{"$throw":MESSAGE}`,
`{"$concat":[...]}`, `{"$lower":N}`, `{"$upper":N}`, `{"$set":{...},"$delete":[...],"$on":N,
"$return":R}`, or any other value, which stands for itself. With `"log":true`, every call is
added to the response's `calls` list.

```sh
$ echo '{"op":"parse","xml":"<a b=\"1\">text</a>","options":{"ignoreAttributes":false}}' \
    | java -jar target/fast-xml-parser.jar
{"result":{"a":{"#text":"text","@_b":"1"}}}
```

The `cli` operation runs the deprecated `fxparser` command of the original with the flags `-ns`,
`-a`, `-c`, `-v` and `-V` and the given input; its file arguments, `-o`, `--help` and `--version`
are not supported.

## Layout

| Path | What it holds |
| --- | --- |
| `src/main/java/fxp/js` | the JavaScript runtime pieces: values, JSON, numbers, strings, UTF-8, `util.inspect` |
| `src/main/java/fxp/js/regexp` | the JavaScript regular expression engine |
| `src/main/java/fxp/parser` | the parser, ported from `src/xmlparser` |
| `src/main/java/fxp/validator` | the validator, ported from `src/validator.js` |
| `src/main/java/fxp/builder` | the builder the library exports |
| `src/main/java/fxp/deps` | the ported runtime dependencies |
| `src/main/java/fxp/cli` | the `fast-xml-parser` command |
| `src/test/java/fxp` | the test suite, ported from `spec` |
| `spec/assets` | the documents the tests read |
| `docs` | the documentation of the options |

## Licence

MIT, as the original. See [LICENSE](LICENSE); the ported dependencies keep their own MIT notices
in the files ported from them.
