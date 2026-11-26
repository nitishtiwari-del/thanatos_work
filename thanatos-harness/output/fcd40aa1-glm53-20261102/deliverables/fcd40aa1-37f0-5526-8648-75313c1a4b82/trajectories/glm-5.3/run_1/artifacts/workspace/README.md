# OWASP HTML Sanitizer (Go)

[![Build](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml/badge.svg)](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml) [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/2602/badge)](https://www.bestpractices.dev/projects/2602)

A fast and easy to configure HTML sanitizer written in Go which lets
you include HTML authored by third-parties in your web application while
protecting against XSS.

This is the Go port of the OWASP Java HTML Sanitizer: every document
sanitizes exactly as the original library does, including its tag
balancing, its handling of malformed markup, foreign content and raw-text
elements, and its CSS filtering.

The module has no dependencies: it requires nothing beyond the Go
standard library.

This code was written with security best practices in mind, has an
extensive test suite, and has undergone
[adversarial security review](docs/attack_review_ground_rules.md).

## Table Of Contents

*  [Getting Started](#getting-started)
*  [Repository Layout](#repository-layout)
*  [The html-sanitize command](#the-html-sanitize-command)
*  [Prepackaged Policies](#prepackaged-policies)
*  [Crafting a policy](#crafting-a-policy)
*  [Custom policies](#custom-policies)
*  [Preprocessors](#preprocessors)
*  [Telemetry](#telemetry)
*  [Questions\?](#questions)
*  [Contributing](#contributing)
*  [License](#license)
*  [Credits](#credits)

## Getting Started

[Getting Started](docs/getting_started.md) includes instructions on
how to get started.

## Repository Layout

Building requires Go 1.23 or newer.  From the repository root, build the
module and run its tests with:

```sh
go vet ./...
go test ./...
```

The library is the package `htmlsanitizer` at the repository root.  The
command `html-sanitize` is in [cmd/html-sanitize/](cmd/html-sanitize/) and
builds with `go build ./cmd/html-sanitize`.

* [empiricism/](empiricism/README.md) contains the browser experiments used
  to generate the sanitizer's HTML element tables.
* [docs/](docs/README.md) contains user, security, and historical documentation.

## The html-sanitize command

`html-sanitize` sanitizes one document with a named policy or with a policy
described by a JSON policy file:

```sh
# A prepackaged policy, reading standard input.
html-sanitize -p formatting < input.html

# Two policies combined, plus a change report on standard error.
html-sanitize -p blocks -p images --report input.html

# A policy built from a JSON policy file.
html-sanitize -f policy.json input.html
```

It writes the sanitized HTML to standard output and exits 0.  A policy that
the builder or a CSS schema rejects exits 1, and a usage error exits 2.

## Prepackaged Policies

You can use prepackaged policies from the `Sanitizers` variable:

```Go
policy := htmlsanitizer.Sanitizers.FORMATTING.And(htmlsanitizer.Sanitizers.LINKS)
safeHTML := policy.Sanitize(untrustedHTML)
```

## Crafting a policy

The [tests](sanitizer_test.go) show how to configure your own policy:

```Go
policy := htmlsanitizer.NewHtmlPolicyBuilder().
	AllowElements("a").
	AllowUrlProtocols("https").
	AllowAttributes("href").OnElements("a").
	RequireRelNofollowOnLinks().
	ToFactory()
safeHTML := policy.Sanitize(untrustedHTML)
```

## Custom Policies

You can write custom policies to do things like changing `h1`s to `div`s
with a certain class:

```Go
policy := htmlsanitizer.NewHtmlPolicyBuilder().
	AllowElements("p").
	AllowElementsWithPolicy(
		htmlsanitizer.FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				// Add a class attribute.
				attrs = append(attrs, "class", "header-"+elementName)
				// Return the element name to include it, or false to drop it.
				return "div", attrs, true
			}),
		"h1", "h2", "h3", "h4", "h5", "h6").
	ToFactory()
safeHTML := policy.Sanitize(untrustedHTML)
```

Please note that the elements "a", "font", "img", "input" and "span"
need to be explicitly whitelisted using the `AllowWithoutAttributes()`
method if you want them to be allowed through the filter when these
elements do not include any attributes.

[Attribute policies](api.go) allow running custom code too.  Adding an
attribute policy will not water down any default policy like `style` or URL
attribute checks.

```Go
myPolicy := htmlsanitizer.NewHtmlPolicyBuilder().
	AllowElements("div", "span").
	AllowAttributes("data-foo").
	Matching(htmlsanitizer.FuncAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			// Return the value to keep it, or false to drop it.
			return value, true
		})).
	OnElements("div", "span").
	ToFactory()
```

The example policies the original shipped are ported as
`EbayPolicyDefinition`, `SlashdotPolicyDefinition` and
`UrlTextPolicyDefinition` in [examples.go](examples.go).

## Preprocessors

Preprocessors allow inserting text and large scale structural changes.

```Go
myPolicy := htmlsanitizer.NewHtmlPolicyBuilder().
	WithPreprocessor(htmlsanitizer.HtmlStreamEventProcessorFunc(
		func(sink htmlsanitizer.HtmlStreamEventReceiver) htmlsanitizer.HtmlStreamEventReceiver {
			// Provide the user with info about links before they click.
			// Before:                       <a href="https://example.com/...">
			// After:  (https://example.com) <a href="https://example.com/...">
			return &annotatingLinkReceiver{inner: sink}
		})).
	AllowElements("a").
	AllowAttributes("href").OnElements("a").
	AllowStandardUrlProtocols().
	ToFactory()
```

Preprocessing happens before a policy is applied, so cannot affect the
security of the output.

## Telemetry

When a policy rejects an element or attribute it notifies an
`HtmlChangeListener`.

You can use this to keep track of policy violation trends and find out when
someone is making an effort to breach your security.

```Go
myPolicyFactory := ...
// If you need to associate reports with some context, you can do so.
var myContext interface{} = ...

sanitizedHtml := myPolicyFactory.SanitizeWithListener(
	unsanitizedHtml,
	myListener,
	myContext)
```

`DiscardedAttributes` also fires for attributes rejected from an element
that was then dropped for having none left, such as a link whose only
`href` was rejected.  `DiscardedAttribute` receives each rejected
attribute's value, and `DiscardedText` receives tag-like content the
policy removed from a kept literal-content element, and content the
renderer could not emit from one.

**Note**: If a string sanitizes with no change notifications, it is not
the case that the input string is necessarily safe to use. Only use the
output of the sanitizer.

The sanitizer ensures that the output is in a sub-set of HTML that commonly
used HTML parsers will agree on the meaning of, but the absence of
notifications does not mean that the input is in such a sub-set,
only that it does not contain structural content that was removed.

See ["Why sanitize when you can validate"](docs/html-validation.md) for
more on this topic.

## Questions?

If you wish to report a vulnerability, please see the
[security policy](SECURITY.md) and the
[attack review ground rules](docs/attack_review_ground_rules.md).

Subscribe to the
[mailing list](https://groups.google.com/g/owasp-java-html-sanitizer-support)
or watch this repository's
[releases](https://github.com/OWASP/java-html-sanitizer/releases) and
[security advisories](https://github.com/OWASP/java-html-sanitizer/security/advisories)
to be notified of known [Vulnerabilities](docs/vulnerabilities.md) and important updates.

## Contributing

The project is led by [Jim Manico](https://github.com/jmanico).  Release
management and maintenance are shared with
[Abhishek](https://github.com/mrabhishek),
[Andres Almiray](https://github.com/aalmiray),
[Ben Evans](https://github.com/kittylyst),
[Erik Costlow](https://github.com/erikcostlow) and
[Brian Fox](https://github.com/brianf).
[Mike Samuel](https://github.com/mikesamuel) founded the project and wrote the
original sanitizer; he is no longer involved in day-to-day maintenance.

If you would like to contribute, open an
[issue](https://github.com/OWASP/java-html-sanitizer/issues) -- that is the
best way to reach the maintainers.

We welcome [issue reports](https://github.com/OWASP/java-html-sanitizer/issues) and PRs.
PRs that change behavior or that add functionality should include both positive and
[negative tests](https://www.guru99.com/negative-testing.html).

Please be aware that contributions fall under the project's dual license:
`Apache-2.0 OR BSD-2-Clause`, at the recipient's option. See
[COPYING](https://github.com/OWASP/java-html-sanitizer/blob/main/COPYING).

## License

Dual licensed: **`Apache-2.0 OR BSD-2-Clause`**.  You may use this software
under either the [Apache License, Version 2.0](LICENSE) or the BSD 2-Clause
License, at your option -- you do not need to comply with both.

[COPYING](COPYING) is the authoritative statement of the grant and contains
the full text of both licenses.  `LICENSE` holds only the Apache-2.0 arm, so
that automated tooling which understands a single license file detects one;
it does not narrow the choice offered by `COPYING`.

Every source file carries an SPDX identifier.

## Credits

[Thanks to everyone who has helped with criticism and code](docs/credits.md)
