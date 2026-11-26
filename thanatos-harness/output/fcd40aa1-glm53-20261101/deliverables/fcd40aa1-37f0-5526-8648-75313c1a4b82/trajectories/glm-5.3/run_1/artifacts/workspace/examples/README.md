<!-- SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause -->

# Examples

This file introduces the worked examples of building and applying sanitizer
policies.  The sources are meant to be read and adapted; they live in the
library as [examples.go](../examples.go), so applications can reach them as
`sanitize.EbayPolicy` and friends.

## Included examples

* [EbayPolicy](../examples.go) demonstrates a rich-text policy with CSS and
  attribute rules.
* [SlashdotPolicy](../examples.go) demonstrates a smaller policy, custom
  element names, and normalized attributes.
* [UrlTextPolicy](../examples.go) demonstrates a postprocessor that appends a
  URL's authority as visible text after links and images.

The attribute patterns the eBay and Slashdot policies match are the
original's `java.util.regex` patterns, matched against whole values, and are
compiled at package initialization.

The `html-sanitize` command applies them by name (`--policy=ebay`,
`--policy=slashdot`, `--policy=urltext`), and the tests exercise both accepted
markup and hostile input.

## Build and test

From the repository root:

```sh
go test ./...
```

Treat these policies as examples, not universal security profiles.  Start from
default deny, allow only the markup an application needs, restrict URL
protocols explicitly, and add negative tests for the application's threat
model.  The root [README](../README.md) and
[getting-started guide](../docs/getting_started.md) cover the supported public
API.
