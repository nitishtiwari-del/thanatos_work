<!-- SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause -->

# Browser Parser Experiments

This directory measures how browsers nest and balance HTML tags.  It converts
those observations into the element tables used by the sanitizer.

This is an internal maintenance tool.  Its generator is part of the module, so
`go build ./...` compiles and checks it, but it is not published.

## Files and data flow

1. [html-containment.html](html-containment.html) and
   [html-containment.js](html-containment.js) probe a browser's parser.
2. The probe emits JSON that is saved as [canned-data.json](canned-data.json).
3. [rebuild.sh](rebuild.sh) parses and formats that JSON into
   [canned-data.js](canned-data.js), then runs the
   [Go generator](main.go).
4. The generator writes the library's element tables as
   [elementtables_canned.go](../elementtables_canned.go).  `go generate ./...`
   runs the generator alone.

`canned-data.json`, `canned-data.js`, and `elementtables_canned.go` are
different representations of the same browser observations.  Never hand-edit
`elementtables_canned.go`.

## Regenerating the tables

You need a browser with JavaScript enabled, Bash, Python 3, Perl, and
[Go 1.23 or newer](../README.md#repository-layout).

1. Open the local `empiricism/html-containment.html` file in your browser and
   follow its `?rerun` link.  The full probe can take a long time; wait for it
   to finish.  Without `?rerun`, the page displays the saved observations.
2. Copy the complete JSON dump at the bottom of the page into
   `canned-data.json`.  Record the browser version used when describing the
   change.
3. From the repository root, run:

   ```sh
   ./empiricism/rebuild.sh
   ```

4. Review the diffs in `canned-data.json`, `canned-data.js`, and the generated
   Go file.  Explain changes in browser observations and add corresponding
   sanitizer tests where behavior changes.
5. Run the complete module before proposing the update:

   ```sh
   go vet ./... && go test ./...
   ```

For a quick diagnostic run, use `?rerun&shortlist`.  Its output covers only a
subset of elements; do not use it to replace the complete `canned-data.json`.

A normal build uses the checked-in tables and does not run browser
experiments.

Because these tables affect parsing and balancing of attacker-controlled HTML,
treat every data change as security-sensitive.  Include adversarial cases for
raw-text elements, misnested tags, foreign SVG and MathML content, case
differences, and serialize/reparse mutation where relevant.
