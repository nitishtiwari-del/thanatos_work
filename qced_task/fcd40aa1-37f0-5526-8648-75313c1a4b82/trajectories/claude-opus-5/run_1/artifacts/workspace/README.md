# OWASP HTML Sanitizer for Go

[![Build](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml/badge.svg)](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml) [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/2602/badge)](https://www.bestpractices.dev/projects/2602)

A fast and easy to configure HTML sanitizer written in Go which lets you
include HTML authored by third parties in your web application while
protecting against XSS.

This is a port of the OWASP Java HTML Sanitizer: it sanitizes the same
documents the same way.  The module needs nothing beyond the Go standard
library.

This code was written with security best practices in mind, has an extensive
test suite, and has undergone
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
*  [Questions?](#questions)
*  [Contributing](#contributing)
*  [License](#license)
*  [Credits](#credits)

## Getting Started

Add the module to your program:

```sh
go get github.com/OWASP/java-html-sanitizer
```

and sanitize a document with one of the prepackaged policies:

```Go
package main

import (
	"fmt"

	sanitizer "github.com/OWASP/java-html-sanitizer"
)

func main() {
	policy := sanitizer.Formatting().And(sanitizer.Links())
	fmt.Println(policy.Sanitize(`<b>Hello</b> <a href="http://example.com/">world</a>`))
}
```

[docs/](docs/README.md) has more, including why the library returns
normalized, sanitized output instead of declaring arbitrary input safe.

## Repository Layout

Building requires Go 1.23 or newer.  From the repository root:

```sh
go build ./...
go vet ./...
go test ./...
```

* The root package, `sanitizer`, is the library: the HTML lexer, the tag
  balancer, the policy builder, the prepackaged policies and the renderer.
* [cmd/html-sanitize/](cmd/html-sanitize) is a command that sanitizes one
  document with policies named on the command line or built from policy
  files.
* [examples/](examples) contains sample policies to read and copy.
* [empiricism/](empiricism/README.md) contains the browser experiments that
  collected the sanitizer's HTML element tables, and the generator that turns
  them into Go source.  Regenerate the tables with `go generate ./...`.
* [docs/](docs/README.md) contains user, security, and historical
  documentation.

## The html-sanitize command

```sh
go run ./cmd/html-sanitize -p formatting -p links page.html
```

The command reads one document, as UTF-8, from the file named on the command
line or from standard input, and writes the sanitized document to standard
output.  Its flags are:

* `-p`, `--policy NAME` a named policy, repeatable: `formatting`, `blocks`,
  `styles`, `links`, `tables` and `images` are the prepackaged policies, and
  `ebay`, `slashdot` and `urltext` are the example policies.
* `-f`, `--policy-file PFILE` a policy built from a JSON policy file,
  repeatable; the format is below.
* `--report` also write every change-listener event to standard error, one
  JSON array per event, such as `["discardedTag","script"]`.

All the policies, in command-line order, are combined left to right; at least
one is required.  The exit status is 0 on success, 1 for a policy that the
builder or a CSS schema rejects, and 2 for a usage error.

A policy file is a JSON array of steps, applied in order to one new policy
builder:

```json
[
  {"allowCommonInlineFormattingElements": true},
  {"allowElements": ["a"]},
  {"allowAttributes": ["href"], "onElements": ["a"]},
  {"allowStandardUrlProtocols": true},
  {"requireRelsOnLinks": ["nofollow"]},
  {"allowStyling": {"properties": ["color", "font-size"]}}
]
```

Every step is an object with exactly one builder-method key.  The keys are
`allowElements` (with an optional `renameTo`), `disallowElements`,
`allowCommonInlineFormattingElements`, `allowCommonBlockElements`,
`allowTextIn`, `disallowTextIn`, `allowWithoutAttributes`,
`disallowWithoutAttributes`, `allowAttributes` and `disallowAttributes` (each
with exactly one of `globally` or `onElements`, and an optional `matching`
list of `{"values": [...], "ignoreCase": bool}` matchers or of `"identity"`
and `"reject"`), `requireRelNofollowOnLinks`, `requireRelsOnLinks`,
`skipRelsOnLinks`, `allowUrlProtocols`, `disallowUrlProtocols`,
`allowStandardUrlProtocols`, `allowOnlyRelativeUrls`, `allowStyling` (`true`,
`"default"`, `{"properties": [...]}`, `{"define": {...}}`,
`{"union": [...]}`, `{"intersection": [...]}` or
`{"base": ..., "overrides": {...}}`) and `allowUrlsInStyles` (`"identity"` or
`"reject"`).

## Prepackaged Policies

You can use the prepackaged policies:

```Go
policy := sanitizer.Formatting().And(sanitizer.Links())
safeHTML := policy.Sanitize(untrustedHTML)
```

## Crafting a policy

The tests show how to configure your own policy:

```Go
factory, err := sanitizer.NewPolicyBuilder().
	AllowElements("a").
	AllowURLProtocols("https").
	AllowAttributes("href").OnElements("a").
	RequireRelNofollowOnLinks().
	ToFactory()
if err != nil {
	return err
}
safeHTML := factory.Sanitize(untrustedHTML)
```

A builder keeps the first error it finds, so a chain of calls needs only one
check, at `ToFactory`.

## Custom Policies

You can write custom policies to do things like changing `h1`s to `div`s with
a certain class:

```Go
factory, err := sanitizer.NewPolicyBuilder().
	AllowElements("p").
	AllowElementsWithPolicy(
		sanitizer.NewElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				// Add a class attribute.
				attrs = append(attrs, "class", "header-"+elementName)
				// Return the name to include the element, false to drop it.
				return "div", attrs, true
			}),
		"h1", "h2", "h3", "h4", "h5", "h6").
	ToFactory()
```

Please note that the elements "a", "font", "img", "input" and "span" need to
be explicitly allowed using the `AllowWithoutAttributes` method if you want
them to be allowed through the filter when these elements do not include any
attributes.

Attribute policies allow running custom code too.  Adding an attribute policy
does not water down any default policy like the `style` or URL attribute
checks.

```Go
factory, err := sanitizer.NewPolicyBuilder().
	AllowElements("div", "span").
	AllowAttributes("data-foo").
	Matching(sanitizer.NewAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			// Return the value for the attribute, or false to drop it.
			return value, true
		})).
	OnElements("div", "span").
	ToFactory()
```

## Preprocessors

Preprocessors allow inserting text and large scale structural changes.

```Go
// Provide the user with info about links before they click.
// Before:                       <a href="https://example.com/...">
// After:  (https://example.com) <a href="https://example.com/...">
type originBeforeLink struct {
	sanitizer.ReceiverWrapper
}

func (w *originBeforeLink) OpenTag(elementName string, attrs []string) {
	if elementName == "a" {
		for i := 0; i+1 < len(attrs); i += 2 {
			if attrs[i] == "href" {
				if u, err := url.Parse(attrs[i+1]); err == nil && u.Host != "" {
					w.Text(" (" + u.Scheme + "://" + u.Host + ") ")
				}
			}
		}
	}
	w.ReceiverWrapper.OpenTag(elementName, attrs)
}

factory, err := sanitizer.NewPolicyBuilder().
	WithPreprocessor(sanitizer.ProcessorFunc(
		func(sink sanitizer.StreamEventReceiver) sanitizer.StreamEventReceiver {
			wrapper := &originBeforeLink{}
			wrapper.Underlying = sink
			return wrapper
		})).
	AllowElements("a").
	AllowAttributes("href").OnElements("a").
	AllowStandardURLProtocols().
	ToFactory()
```

Preprocessing happens before a policy is applied, so it cannot affect the
security of the output.

## Telemetry

When a policy rejects an element or an attribute it notifies a
`sanitizer.ChangeListener`.

You can use this to keep track of policy violation trends and find out when
someone is making an effort to breach your security.

```Go
// If you need to associate reports with some context, you can do so.
myContext := &MyContext{}

sanitizedHTML := factory.SanitizeWithListener(unsanitizedHTML, myListener, myContext)
```

## Questions?

If you have a question about using the library, please open an issue.

## Contributing

Want to help?  [AGENTS.md](AGENTS.md) describes the layout of the code, the
conventions it follows and the checks to run.

## License

Apache License 2.0 or BSD 2-Clause; see [LICENSE](LICENSE) and
[COPYING](COPYING).

## Credits

[Credits](docs/credits.md)
