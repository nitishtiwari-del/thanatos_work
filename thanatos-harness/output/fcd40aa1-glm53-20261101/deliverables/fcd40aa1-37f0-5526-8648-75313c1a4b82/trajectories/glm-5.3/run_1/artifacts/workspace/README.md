# OWASP HTML Sanitizer

[![Build](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml/badge.svg)](https://github.com/OWASP/java-html-sanitizer/actions/workflows/build.yml) [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/2602/badge)](https://www.bestpractices.dev/projects/2602)

A fast and easy to configure HTML Sanitizer written in Go which lets
you include HTML authored by third-parties in your web application while
protecting against XSS.

The module is a Go port of the OWASP Java HTML Sanitizer.  It has no
dependencies beyond the Go standard library, and its output matches the
original's byte for byte, including its handling of malformed markup,
character references, tag balancing, foreign (SVG and MathML) content, CSS,
and the change notifications a listener receives.

This code was written with security best practices in mind, has an
extensive test suite, and has undergone
[adversarial security review](docs/attack_review_ground_rules.md).

## Table Of Contents

*  [Getting Started](#getting-started)
*  [Command line](#command-line)
*  [Repository Layout](#repository-layout)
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

[Getting Started](docs/getting_started.md) explains how to add the module to
a project and identifies the main APIs.

## Command line

The module builds a `html-sanitize` command that sanitizes one document with
a named or file-described policy:

```sh
go build -o html-sanitize ./cmd/html-sanitize
./html-sanitize --policy=FORMATTING --policy=LINKS input.html
```

`--help` prints the flags, the policy names, the policy file format, the
report format and the exit statuses.

## Repository Layout

Building requires Go 1.23 or newer.  From the repository root, build the
module, vet it, and run its tests with:

```sh
go build ./...
go vet ./...
go test ./...
```

* The library is the Go package at the repository root.
* [cmd/html-sanitize/](cmd/html-sanitize/) is the command line interface.
* [examples.go](examples.go) holds the sample policies; [examples/](examples/)
  introduces them.
* [empiricism/](empiricism/README.md) contains the browser experiments used
  to generate the sanitizer's HTML element tables.  `go generate .`
  regenerates [elementtables_canned.go](elementtables_canned.go) from the
  recorded browser data.
* [docs/](docs/README.md) contains user, security, and historical
  documentation.

## Prepackaged Policies

You can combine the prepackaged policies in the `Sanitizers` group:

```Go
policy := sanitize.Sanitizers.Formatting.And(sanitize.Sanitizers.Links)
safeHTML := policy.Sanitize(untrustedHTML)
```

## Crafting a policy

The [policy builder tests](policybuilder_test.go) show how to configure your
own policy:

```Go
policy := sanitize.NewPolicyBuilder().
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
policy := sanitize.NewPolicyBuilder().
    AllowElements("p").
    AllowElementsWith(
        func(elementName string, attrs *sanitize.AttrList) string {
            // Add a class attribute.
            attrs.Add("class", "header-"+elementName)
            // Return elementName to include it, "" to drop it.
            return "div"
        }, "h1", "h2", "h3", "h4", "h5", "h6").
    ToFactory()
safeHTML := policy.Sanitize(untrustedHTML)
```

Please note that the elements "a", "font", "img", "input" and "span"
need to be explicitly whitelisted using the `AllowWithoutAttributes()`
method if you want them to be allowed through the filter when these
elements do not include any attributes.

[Attribute policies](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#AttributePolicy)
allow running custom code too.  Adding an attribute policy will not water
down any default policy like `style` or URL attribute checks.

```Go
policy := sanitize.NewPolicyBuilder().
    AllowElements("div", "span").
    AllowAttributes("data-foo").
    Matching(sanitize.AttributePolicyFunc(
        func(elementName, attributeName, value string) (string, bool) {
            // Return the value to keep it, or false to drop it.
            return value, true
        })).
    OnElements("div", "span").
    ToFactory()
```

## Preprocessors

Preprocessors allow inserting text and large scale structural changes.

```Go
policy := sanitize.NewPolicyBuilder().
    WithPreprocessor(sanitize.EventProcessorFunc(
        func(r sanitize.EventReceiver) sanitize.EventReceiver {
            // Wrap r with a receiver that rewrites the stream
            // before the policy sees it.
            return myReceiver{r}
        })).
    AllowElements("a").
    AllowAttributes("href").OnElements("a").
    AllowStandardUrlProtocols().
    ToFactory()
```

Preprocessing happens before a policy is applied, so cannot affect the
security of the output.

## Telemetry

When a policy rejects an element or attribute it notifies a
[ChangeListener](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#ChangeListener).

You can use this to keep track of policy violation trends and find out when
someone is making an effort to breach your security.

```Go
sanitizedHTML := myPolicyFactory.SanitizeWithListener(
    unsanitizedHTML,
    myListener, // implements sanitize.ChangeListener
    myContext)  // passed back to every listener call
```

`DiscardedAttributes` also fires for attributes rejected from an element
that was then dropped for having none left, such as a link whose only `href`
was rejected.  `DiscardedAttribute` receives each rejected attribute's value,
and `DiscardedText` receives tag-like content the policy removed from a kept
literal-content element, and content the renderer could not emit from one.

**Note**: If a string sanitizes with no change notifications, it is not the
case that the input string is necessarily safe to use. Only use the output of
the sanitizer.

The sanitizer ensures that the output is in a sub-set of HTML that commonly
used HTML parsers will agree on the meaning of, but the absence of
notifications does not mean that the input is in such a sub-set,
only that it does not contain structural content that was removed.

See ["Why sanitize when you can validate"](docs/html-validation.md) for more
on this topic.

## Questions?

If you wish to report a vulnerability, please see the
[security policy](SECURITY.md) and the
[attack review ground rules](docs/attack_review_ground_rules.md).

Subscribe to the
[mailing list](https://groups.google.com/g/owasp-java-html-sanitizer-support)
or watch this repository's
[releases](https://github.com/OWASP/java-html-sanitizer/releases) and
[security advisories](https://github.com/OWASP/java-html-sanitizer/security/advisories)
to be notified of known [Vulnerabilities](docs/vulnerabilities.md) and
important updates.

## Contributing

The project is led by [Jim Manico](https://github.com/jmanico).  Release
management and maintenance are shared with
[Abhishek](https://github.com/mrabhishek),
[Andres Almiray](https://github.com/aalmiray),
[Ben Evans](https://github.com/kittylyst),
[Erik Costlow](https://github.com/erikcostlow) and
[Brian Fox](https://github.com/brianfox).
[Mike Samuel](https://github.com/mikesamuel) founded the project and wrote the
original sanitizer; he is no longer involved in day-to-day maintenance.

If you would like to contribute, open an
[issue](https://github.com/OWASP/java-html-sanitizer/issues) -- that is the
best way to reach the maintainers.

We welcome [issue reports](https://github.com/OWASP/java-html-sanitizer/issues)
and PRs.  PRs that change behavior or that add functionality should include
both positive and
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

Every source file carries an SPDX identifier.  Two AntiSamy-derived test
files are third-party code under `BSD-3-Clause` and are listed under
THIRD-PARTY CODE in `COPYING`; they are not compiled into the published
artifact.

## Credits

[Thanks to everyone who has helped with criticism and code](docs/credits.md)
