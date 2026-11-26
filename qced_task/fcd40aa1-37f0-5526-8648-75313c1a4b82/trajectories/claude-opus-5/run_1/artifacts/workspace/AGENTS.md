# Contributor guide

This repository holds the OWASP HTML sanitizer as one Go module.  It is a port
of the OWASP Java HTML Sanitizer and sanitizes documents exactly as that
library does, so a change that alters the output of any document is a change
in behaviour, however small it looks.

## Checks

From the repository root, with Go 1.23 or newer and no network access:

```sh
gofmt -l .        # must print nothing
go vet ./...
go build ./...
go test ./...
```

`go generate ./...` regenerates `elementtables_canned.go` from
`empiricism/canned-data.json`; it must leave the file unchanged unless the
probe data changed.

## Layout

The root package, `sanitizer`, is the library.  Its files follow the pipeline
a document travels through:

* `strings.go`, `support.go`, `token.go` small helpers: locale independent
  case folding, an int vector, a bit set, a text buffer and the token type.
* `entities.go`, `entities_data.go` the HTML named character references and
  the decoder for named and numeric ones.
* `encoding.go` decoding character references, stripping the characters that
  neither HTML nor XML allows, and escaping text and attribute values.
* `lexer.go` the HTML lexer, which turns a document into tokens, including
  the raw-text and RCDATA modes.
* `textescapingmode.go` the content model of each element: raw text, RCDATA,
  void or ordinary.
* `elementtables.go`, `elementtables_canned.go` the element metadata that
  says which elements can contain which, which end tags close which and which
  elements a browser implies; the canned file is generated.
* `sanitizer.go` the driver: it lexes a document, tracks the
  tree-construction context that decides self-closing flags in foreign
  content, and sends events to a policy.
* `tagbalancer.go` the tag balancer, which closes the elements that cannot
  hold what follows, opens the ones a browser implies and resumes formatting
  elements.
* `policy.go`, `urlpolicy.go`, `elementandattributepolicies.go` element and
  attribute policies, how they combine, and the URL, protocol and srcset
  policies.
* `csstokens.go`, `cssgrammar.go`, `cssschema.go`, `cssschema_data.go`,
  `stylingpolicy.go` the CSS lexer, the property-group grammar, the schema
  of the properties a style attribute may hold, and the policy that applies
  it.
* `policybuilder.go`, `policyfactory.go`, `sanitizers.go` the policy builder,
  the immutable factory it produces, how two factories combine, and the
  prepackaged policies.
* `sanitizerpolicy.go` the policy that applies the element and attribute
  policies and writes what it keeps.
* `renderer.go`, `streamevents.go`, `changereporter.go` the output renderer,
  the event interfaces and the reporter that tells a listener what was
  dropped.

`cmd/html-sanitize` is the command line, `examples` holds example policies and
`empiricism` holds the browser probe data and the table generator.

## Conventions

* The port follows the structure of the Java original closely, including the
  order of the checks inside a function, because the output of every document
  must not change.  Keep a ported comment where it explains why the code is
  the way it is.
* Write gofmt-formatted Go with a doc comment on every exported name and on
  anything whose purpose is not plain.
* Every file keeps the licence header of the Java file it was ported from.
* A policy decides with a `(value, bool)` pair, where false means "drop
  this", in place of the `null` the Java library returns.
* Errors are values that carry their message: the builder and the CSS schema
  return the message the Java library put in its exception, because the
  command line reports it verbatim.
* The library holds no state between sanitizations: a factory is immutable
  and safe for concurrent use, while a policy, a balancer and a renderer
  serve one document.
* The library uses only the standard library, and the tests must pass with no
  network access.

## Adding a test

Table tests live next to the code they cover: `encoding_test.go`,
`lexer_test.go`, `sanitizer_test.go` and so on.  A test that checks the
sanitized form of a document states the document and the exact output,
because the output is the specification.
