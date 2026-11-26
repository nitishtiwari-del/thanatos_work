<!-- SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause -->

# Browser Parser Experiments

This directory measures how browsers nest and balance HTML tags.  It converts
those observations into the element tables used by the sanitizer.

This is an internal maintenance tool.  Its generator is built and vetted with
the rest of the module, but nothing here is part of the library.

## Files and data flow

1. [html-containment.html](html-containment.html) and
   [html-containment.js](html-containment.js) probe a browser's parser.
2. The probe emits JSON that is saved as [canned-data.json](canned-data.json).
3. [gentables](gentables/main.go) reads that JSON and writes the element
   tables as Go source.
4. The generated file is
   [elementtables_canned.go](../elementtables_canned.go), which
   `go generate ./...` rewrites in place:

   ```sh
   go generate ./...
   ```

[canned-data.js](canned-data.js) holds the same observations in the form the
probe page reads back, so that opening the page without `?rerun` displays
them.

`canned-data.json`, `canned-data.js` and `elementtables_canned.go` are
different representations of the same browser observations.  Never hand-edit
`elementtables_canned.go`.

## Regenerating the tables

You need a browser with JavaScript enabled and
[Go 1.23 or newer](../README.md#repository-layout).

1. Open the local `empiricism/html-containment.html` file in your browser and
   follow its `?rerun` link.  The full probe can take a long time; wait for it
   to finish.  Without `?rerun`, the page displays the saved observations.
2. Copy the complete JSON dump at the bottom of the page into
   `canned-data.json`, and the same dump, as the `var cannedData = ...`
   assignment at the end of `canned-data.js`, into that file.  Record the
   browser version used when describing the change.
3. From the repository root, regenerate the tables and run the checks:

   ```sh
   go generate ./...
   go test ./...
   ```

4. Review the diffs in `canned-data.json`, `canned-data.js` and
   `elementtables_canned.go`.  Explain changes in browser observations and add
   corresponding sanitizer tests where behaviour changes.

For a quick diagnostic run, use `?rerun&shortlist`.  Its output covers only a
subset of elements; do not use it to replace the complete `canned-data.json`.

Because these tables affect parsing and balancing of attacker-controlled HTML,
treat every data change as security-sensitive.  Include adversarial cases for
raw-text elements, misnested tags, foreign SVG and MathML content, case
differences, and serialize/reparse mutation where relevant.
