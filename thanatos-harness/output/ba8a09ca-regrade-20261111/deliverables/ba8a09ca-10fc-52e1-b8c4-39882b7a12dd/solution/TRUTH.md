# TRUTH: restify formidable, mime and pino upgrade

## What the reference does

The reference patch (`solution/fix.patch`, the FORGE run's two step patches squashed) moves restify 12.0.0 from formidable 1.2.6, mime 3.0.0 and pino 8.21.0 to formidable 3.5.4, mime 4.1.1 and pino 10.4.0 (`package.json` ranges `^3.5.4`, `^4.1.1`, `^10.4.0`; `package-lock.json` resolves exactly those versions in the production closure). It touches `package.json`, `package-lock.json`, `lib/plugins/multipartBodyParser.js`, and the five files that load mime (`lib/plugins/accept.js`, `lib/plugins/static.js`, `lib/request.js`, `lib/response.js`, `lib/server.js`). Base `b1a14eee7ca9c0ef1b3142df1b5de33304d68955`; reference `82d9c7ca354c225c3c13b45dc81c641714df51fa` (base + patch).

- mime 4.1.1 is ESM; under Node 22 `require('mime')` returns the namespace, so the five call sites use `require('mime').default`.
- `multipartBodyParser` builds `new formidable.IncomingForm(options)` (`keepExtensions`, `hashAlgorithm` from `hash`, `uploadDir`, `maxFieldsSize`, `maxFileSize`, plus `allowEmptyFiles: true` and `minFileSize: 0`, which restore base acceptance of empty file parts).
- Fields and files are collected from the form's `field` and `file` events, so a repeated field keeps the base last-value string and a file entry becomes an array only under `multiples`, as with formidable 1 (formidable 3's parse callback would hand arrays everywhere).
- `onPart` copies `part.originalFilename` to `part.filename` before dispatching to `multipartHandler`, `multipartFileHandler` or `form._handlePart`.
- `mapFiles` reads `files[f].filepath`; the formidable `biggerThanMaxFileSize` / `biggerThanTotalMaxFileSize` errors map back to the base message `maxFileSize exceeded, received N bytes of file data`.
- `form.parse()` returns a promise in formidable 3 and restify's chain awaits returned thenables, so the handler calls it without returning the promise.
- Content-Type follows mime 4.1.1 where its table differs from mime 3.0.0 (for example `.js` and `.mjs` become `text/javascript`).

## How it is graded

Kit Node profile (`tests/test_outputs.py`), one run over the delivered tree: the tree is copied, `test/` is replaced by the hidden copy, `npm ci --ignore-scripts` installs the submission's lockfile offline from `/opt/npm-cache`, then each suite runs one process per file (nodeunit `test/*.test.js`, mocha `test/plugins/*.test.js`, `test/contract/*.test.js`, `test/parity/*.test.js`). A file that outruns its suite timeout (300 s, parity 900 s) is killed and its unreported tests fail; the other files still run.

- `absent_when`: `package.json` still declares formidable 1, mime 3 and pino 8 → 0.0, judge skipped.
- Test environment (`test_env`): `TEST_SKIP_IP_V6=1`, restify's own switch for hosts without IPv6. With it `test/server.test.js` does not register `gh-751 IPv4/IPv6 server URL`, so 446 preserved tests run.
- Gate (`gate_tests`, every group fails): any of 445 of those 446 preserved tests (all but `test/plugins/metrics.test.js :: request metrics plugin should return 'RequestCloseError' err`, see Notes), or any of the 7 hidden upgrade-contract tests (`test/contract/upgrade-contract.test.js`: CommonJS, no `overrides` or `npm:` alias, lockfile production closure exactly on the targets with no old production copy, each target resolved from the top-level `node_modules`, no `node_modules` path or `child_process`/`cluster`/`worker_threads` in `lib/`, no vendored formidable parser internals and at most 100 media-type literals in `lib/`, and `require('./lib')` loads).
- Seven scored groups from `test/parity/upgrade-parity.test.js`: the submission is packed with `npm pack`, installed `--omit=dev` offline into a clean project, served by two probe servers, and 154 HTTP probes are compared with frozen views captured from the reference (`test/parity/frozen/expected.json`, `audit.json`): `multipart_params_body` (40), `multipart_files` (40), `handler_parts` (12), `mime_call_sites` (50), `mime_drift` (28), `formatter_selection` (8), `audit_lines` (16).
- The probe servers build each restify plugin separately. A plugin that throws while being constructed is replaced by a handler that fails its requests, so only the probes routed through it fail; the rest of the parity run still grades. Example: the dynamic lane's `lib/plugins/accept.js` mutant (base `require('mime')` restored, so `mime.getType` is missing under mime 4) made `acceptParser` throw and used to fail all 7 groups in the shared before-all hook; now only the groups with probes on the `acceptParser` server can fail (`formatter_selection`, `mime_call_sites`).
- An error raised while the probes run (not while a plugin is built) fails the shared before-all hook, so the parity run aborts and all seven groups fail. The dynamic lane's `lib/plugins/multipartBodyParser.js` mutant (`mapFiles` reads `files[f].path`, which formidable 3 does not set) did this; it also fails the gate, because `test/plugins/multipart.test.js` hangs until its 300 s timeout.

## Known state

- Host dry run 2026-10-22 (Node 26, reference tree, kit runners): 194/194 parity tests and 7/7 contract tests pass; 445/447 preserved tests pass, the two `GH-1078: server name ...` failures also fail on the base tree under Node 26 (a host Node difference; the FORGE oracle trials on Node 22 failed 0 of 447).
- Base tree under the parity suite: `multipart_files` 5/40 and `mime_drift` 3/28; the other five groups match at base (they are regression checks that only count once the gate holds). Base contract: 3 of 7 fail (lockfile versions, old production copy, resolution).
- FORGE evidence for the same verifier design: N2 alias, N3 manifest-only bump, N4 skipped tests, N5 mocha shim, N7 vendored mime tables, N10 nested dev copy, N12 child-process relay all scored 0.
- Known weakness carried from FORGE: mutants that change only the formatter's mime call in `lib/server.js` (formatter registration) or `lib/response.js` (`contentType` from an extension) were not caught by the probes (M4, M4a scored 1.0).

## Notes for reviewers

- Hidden sources: the base `test/` tree unchanged, plus `test/parity/` (probes, frozen views, probe servers) and `test/contract/`. The exception is `test/keys/` (upstream's self-signed HTTP/2 test certificate and key): it is not shipped in `tests/config.json`, so no private key sits in the bundle, and the verifier keeps the delivered tree's copy. A changed key can only fail `serverHttp2.test.js`, which is a gate test.
- The frozen parity views were captured from the reference under Node 22 in the corpus environment image at fixed ports 18081/18082, so audit `host` headers are stable.
- The two mime 2.6.0 copies in the lockfile are development-only (nested under `documentation` and `restify-clients`) and are not in the production closure.
- `gh-751 IPv4/IPv6 server URL` listens on `::1`. The QC oracle grades in a `--network none` container, which has no IPv6 loopback, so the test failed there, every group failed through the gate, and the gold scored 0.0 (2026-10-26 oracle run; the in-image `qc.test_cmd` failed the same way). It checks restify's IPv6 server URL, which the upgrade does not touch, so it is skipped through `TEST_SKIP_IP_V6` rather than gated on the grading host's network. `qc.test_cmd` sets the same variable and leaves out the `RequestCloseError` test, matching the gate.
- `tests/test.sh` repeats the `native-summary.json` classification, crashed or timed-out files and the failing gate tests at the end of its output, so an oracle log tail shows why a run scored 0.
- `test/plugins/metrics.test.js :: request metrics plugin should return 'RequestCloseError' err` still runs but is not a gate test. It asserts wall-clock latencies against a 200 ms client timeout (its own comment calls it "inherently flaky"), and in the dynamic lane it failed for the equivalent variant, whose only change is one comment line per file, while the machine was loaded. Nothing the upgrade changes is measured only by that test.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | multipart req.params and req.body keep their base shapes | test group `multipart_params_body` |
| D2 | each req.files entry exposes originalFilename, mimetype, size and filepath with base cardinality | test group `multipart_files` |
| D3 | parts handed to multipartHandler and multipartFileHandler carry filename | test group `handler_parts` |
| D4 | Content-Type values derived at restify call sites are computed as before | test group `mime_call_sites` |
| D5 | Content-Type values follow mime 4.1.1's type table where it differs from mime 3.0.0 | test group `mime_drift` |
| D6 | response formatter selection from Accept extensions | test group `formatter_selection` |
| D7 | auditLogger lines keep the same fields and values as at base | test group `audit_lines` |

## Graded groups as shipped

tests/config.json grades these 60 equally weighted groups over 384 test ids. Where an earlier section of this file gives a smaller count, or names fewer groups, this list is the current one.

- `multipart_params_body`: multipart req.params and req.body keep their base shapes
- `multipart_files`: each req.files entry exposes originalFilename, mimetype, size and filepath with base cardinality
- `handler_parts`: parts handed to multipartHandler and multipartFileHandler carry filename
- `mime_call_sites`: Content-Type values derived at restify call sites are computed as before
- `mime_drift`: Content-Type values follow mime 4.1.1's type table where it differs from mime 3.0.0
- `formatter_selection`: response formatter selection from Accept extensions
- `audit_lines`: auditLogger lines keep the same fields and values as at base
- `multipart_direct_params_body`: multipart req.params and req.body keep their base shapes when multipartBodyParser is mounted directly
- `multipart_direct_files`: req.files entries keep their base shape and cardinality when multipartBodyParser is mounted directly
- `multipart_option_hash`: hash gives each req.files entry the hex digest of its content, through bodyParser and multipartBodyParser
- `multipart_option_max_file_size`: maxFileSize rejects a larger file with 400 BadRequest and accepts a smaller one, through bodyParser and multipartBodyParser
- `multipart_option_max_fields_size`: maxFieldsSize rejects larger fields with 400 BadRequest and accepts smaller ones, through bodyParser and multipartBodyParser
- `multipart_option_override_params`: overrideParams decides whether multipart fields and mapped files replace route params, through bodyParser and multipartBodyParser
- `multipart_option_keep_extensions`: keepExtensions decides whether uploaded files keep their original extension, through bodyParser and multipartBodyParser
- `multipart_accepts_chunked_body`: a multipart body sent with chunked transfer encoding is parsed, through bodyParser and multipartBodyParser
- `multipart_accepts_content_type_parameters`: a multipart body whose Content-Type quotes the boundary among other parameters is parsed, through bodyParser and multipartBodyParser
- `multipart_accepts_large_file`: a 256 KiB file upload arrives intact at filepath, through bodyParser and multipartBodyParser
- `multipart_accepts_large_field`: a large multi-byte field arrives intact in req.body, through bodyParser and multipartBodyParser
- `multipart_rejects_truncated_body`: a multipart body cut off before its closing delimiter gets 400 BadRequest, through bodyParser and multipartBodyParser
- `multipart_option_multipart_handler`: multipartHandler is handed the fields, which then stay out of req.body and req.params, through bodyParser and multipartBodyParser
- `multipart_option_multipart_file_handler`: multipartFileHandler is handed the files, which then stay out of req.files, through bodyParser and multipartBodyParser
- `multipart_option_max_file_size_total`: maxFileSize counts all files of a request together, through bodyParser and multipartBodyParser
- `multipart_option_max_file_size_at_limit`: maxFileSize accepts a file of exactly the limit, through bodyParser and multipartBodyParser
- `multipart_option_max_file_size_files_only`: maxFileSize does not count field data, through bodyParser and multipartBodyParser
- `multipart_option_max_fields_size_total`: maxFieldsSize counts all fields of a request together, through bodyParser and multipartBodyParser
- `multipart_option_max_fields_size_at_limit`: maxFieldsSize accepts a field of exactly the limit, through bodyParser and multipartBodyParser
- `multipart_option_max_fields_size_fields_only`: maxFieldsSize does not count file data, through bodyParser and multipartBodyParser
- `multipart_option_hash_per_file`: hash gives each uploaded file the digest of its own content, through bodyParser and multipartBodyParser
- `multipart_accepts_preamble_epilogue`: a multipart body with a preamble before its first boundary and an epilogue after its closing delimiter is parsed, through bodyParser and multipartBodyParser
- `multipart_accepts_base64_file_part`: a file part sent with Content-Transfer-Encoding base64 arrives decoded at filepath, through bodyParser and multipartBodyParser
- `multipart_accepts_boundary_lookalike_data`: field and file data containing near-misses of the boundary delimiter arrive intact, through bodyParser and multipartBodyParser
- `multipart_accepts_header_name_case`: part headers written in lower or upper case are recognised, through bodyParser and multipartBodyParser
- `multipart_accepts_unquoted_parameters`: Content-Disposition name and filename given as unquoted tokens are parsed, through bodyParser and multipartBodyParser
- `multipart_accepts_empty_field`: a field sent with no content is an empty string in req.body, through bodyParser and multipartBodyParser
- `multipart_accepts_non_ascii_fields`: non-ASCII field names and values arrive unchanged in req.body, through bodyParser and multipartBodyParser
- `multipart_accepts_field_and_file_same_name`: a field and a file sent under the same name land in req.body and req.files respectively, through bodyParser and multipartBodyParser
- `multipart_files_mimetype_with_parameters`: a req.files entry mimetype is the part Content-Type including its parameters, through bodyParser and multipartBodyParser
- `multipart_rejects_wrong_boundary`: a multipart body that never uses the boundary its Content-Type declares gets 400 BadRequest, through bodyParser and multipartBodyParser
- `multipart_rejects_unknown_transfer_encoding`: a part with an unknown Content-Transfer-Encoding gets 400 BadRequest, through bodyParser and multipartBodyParser
- `multipart_rejects_malformed_part_header`: a part header line that is not a header gets 400 BadRequest, through bodyParser and multipartBodyParser
- `multipart_option_map_params_on`: mapParams on copies multipart fields into req.params next to the route params, through bodyParser and multipartBodyParser
- `multipart_option_map_params_off`: mapParams off leaves req.params to the route even when mapFiles is on, through bodyParser and multipartBodyParser
- `multipart_option_map_files_on`: mapFiles on copies each uploaded file content into req.params, through bodyParser and multipartBodyParser
- `multipart_option_map_files_off`: mapFiles off keeps uploaded file contents out of req.params, through bodyParser and multipartBodyParser
- `multipart_option_multiples_on`: multiples on gives an array of every file sent under one field name, through bodyParser and multipartBodyParser
- `multipart_option_multiples_off`: multiples off gives a single file object per field name, through bodyParser and multipartBodyParser
- `multipart_option_upload_dir`: uploaded files are written into the configured uploadDir, through bodyParser and multipartBodyParser
- `multipart_option_hash_unset`: without the hash option req.files entries carry no digest, through bodyParser and multipartBodyParser
- `multipart_handler_promise_field`: a multipartHandler returning a promise settled by the end of its part completes the request and receives the part, through bodyParser
- `multipart_handler_promise_file`: a multipartFileHandler returning a promise settled by the end of its part completes the request and receives the part, through bodyParser
- `multipart_handler_async_fn_field`: an async multipartHandler awaiting the end of its part completes the request and receives the part, through bodyParser
- `multipart_handler_async_fn_file`: an async multipartFileHandler awaiting the end of its part completes the request and receives the part, through bodyParser
- `multipart_handler_promise_all_parts`: promise-returning handlers are handed every part of a request with several fields and files, through bodyParser
- `multipart_handler_promise_keeps_files`: a promise-returning multipartHandler takes only the fields, and files still land in req.files, through bodyParser
- `multipart_handler_promise_keeps_fields`: a promise-returning multipartFileHandler takes only the files, and fields still land in req.body and req.params, through bodyParser
- `multipart_handler_promise_large_file`: a promise-returning multipartFileHandler receives a 256 KiB file intact, through bodyParser
- `multipart_handler_promise_direct`: multipartHandler and multipartFileHandler returning promises settled by the end of their part keep working when multipartBodyParser is mounted directly
- `audit_lines_multipart_accepted`: the auditLogger line of an accepted multipart request holds status 200 and the parsed fields, through bodyParser and multipartBodyParser
- `audit_lines_multipart_rejected`: the auditLogger line of a rejected multipart request holds status 400 and the BadRequest error, through bodyParser and multipartBodyParser
- `multipart_aborted_request_skips_route`: a request aborted inside its multipart body never reaches the route handler, through bodyParser and multipartBodyParser
