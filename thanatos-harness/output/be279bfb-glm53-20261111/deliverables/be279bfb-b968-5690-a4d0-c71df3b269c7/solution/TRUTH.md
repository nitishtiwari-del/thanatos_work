# truth.md - pquerna/otp, Go to Java 17 and Maven

## Provenance

This is the private golden-trajectory projection for the `pquerna/otp-go-to-java` bundle (`task.toml`
`metadata.uuid_v5` be279bfb-b968-5690-a4d0-c71df3b269c7, `evaluation_version` man-otp-rewardkit-2026-10-28): the
migration of https://github.com/pquerna/otp (Apache-2.0; `LICENSE` and `NOTICE` are kept unchanged) from Go modules to
a Java 17 Maven library, from `metadata.base_commit` 617f8d5f3f518bae0f5c3ec14a17ca19f2a6f870. The reference migration
is https://github.com/Zahgon/otp at `metadata.reference_commit` d1a7f04e4e81ed8b5499fc2875bfbb36eb5766f1;
`solution/fix.patch` is the base commit to the completed gold tree (41 files), which keeps the reference commit's
layout and test ports and completes every Go behaviour the reference left out (the steps below). `solution/solve.sh`
applies the patch with `git apply --binary`.

Every expected value in the hidden groups and every kill case of the gold tests is an output of the original Go
library at the base commit under Go 1.27.1, with boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc. The values
come from two sources, kept with the task's authoring material outside the bundle:

- probe programs run on darwin/arm64 with `GOFLAGS=-mod=mod GOPROXY=off`: `probe` (URL errors, lenient URLs, hosts,
  numeric parameters, secrets, reader errors, images), `probe2` (HOTP and TOTP codes, validation, generated URLs),
  `probe3` (whitespace in keys and passcodes), `probe4` (4014 base32 inputs: exhaustive `A`/`=` up to length 10,
  `B`/`=`/`1`/LF up to 5, 600 seeded random strings, fixed cases), `probe5` (1500 generated otpauth URLs, 400
  generated labels), `probe6` (1500 secrets and 600 passcodes), `probe7`, `probe9` (`Key.Image(w, h)` of 3000 seeded
  keys; the 36 graded byte-mode image keys include 16 where ZXing's own mask choice differs from Go, 6 mask ties and 8
  more decided by penalty rule 3), `probe10` (`Algorithm.Hash()`), `probe11` (the example's `qr-code.png`), `probe12`
  (raw non-ASCII query bytes, quoting and fragment errors, userinfo and `%2F` cases, TOTP periods 2^62 to 2^64-1),
  `probe13` (errors inside the skew walk), `probe14` (error texts quoting 135 characters Unicode 14.0 and 15.0 added
  and 5 code points unassigned in Unicode 17.0);
- `otp-reference`, the program `environment/Dockerfile` builds into the agent image (instruction section 7): 1547
  bracketed IP-literal URLs (49 fixed literals in three URL forms and 1400 generated ones mixing hex groups, `::`,
  embedded IPv4, zones, ports, escapes and stray characters: 1361 errors, 186 accepted keys), 450 errors quoting 150
  characters Unicode 15.1, 16.0 and 17.0 added (sampled with seed 616 from the 10615 printable in Go 1.27.1 and
  unassigned in Python 3.12's Unicode 15.0), and 72 numeric, alphanumeric and fixed keys drawn as 141 QR images. The
  same program reproduces all 4495 key and error vectors of the URL classes.

## Scope boundary

`instruction.md` names the only exclusions in its "Not graded" paragraph at the end of Behavior; no step below
contradicts them.

- MD5 code generation (Go's truncation reads past the 16-byte MD5 HMAC for some codes and panics), TOTP times before
  1970 and digit counts outside 1 to 10 are platform-defined in Go and appear in no hidden vector.
- Accessor values of URLs whose percent escapes decode to bytes that are not UTF-8 appear in no vector; the error
  texts of such URLs (an escaped byte inside an IP literal) are graded.
- The environment has no Go toolchain and no Go standard-library or boombuler source. The standard-library and
  boombuler behaviour is named by category in instruction section 3 and its values are whatever `otp-reference`
  reports; the repository's own Go code is in `/workspace`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | No Go source or module file (`*.go`, `go.mod`, `go.sum`, `interop/go.mod`, `interop/go.sum`) | patch deletes all 15 | red line in `tests/test.sh`, `repository` `no_go_files` |
| D2 | `pom.xml`: `com.github.pquerna:otp` jar, Java 17, exactly ZXing core 3.5.3 (compile), JUnit Jupiter 5.10.2 and java-otp 0.4.0 (test), `maven-surefire-plugin` 3.2.5 | patch adds `pom.xml` | `repository` `offline_package`, `pom_coordinates`, `pom_dependencies`, `pom_surefire_version` |
| D3 | `.travis.yml` on Java: `language: java`, `jdk: openjdk17`, `mvn -B test`, both architectures, no Go word | patch rewrites `.travis.yml` | `repository` `travis_runs_maven` |
| D4 | `README.md`, `package-info.java` and `.gitignore` for the Java library | patch rewrites `README.md`, adds `package-info.java`, `.gitignore` (build output and `qr-code.png` only) | judge IF-01, CQ-02 |
| D5 | Public API of instruction section 2 | patch adds `src/main/java/com/github/pquerna/otp/**` | every hidden group compiles against it; `hotp_codes`, `totp_codes`, `generated_urls`, `key_accessors` |
| D6 | HOTP and TOTP codes, validation, skew walk, unsigned TOTP periods, generated URLs and query, reader errors | `hotp/Hotp.java`, `totp/Totp.java`, `internal/Hmac.java`, `internal/UrlValues.java`, `internal/Rand.java` | `hotp_codes`, `totp_codes`, `generated_urls`, `random_reader` |
| D7 | Go 1.27 `net/url` parsing and errors | `internal/NetUrl.java` | `url_errors` (`KeyParseErrorsTest`) |
| D8 | IP-literal hosts as `net/netip.ParseAddr` | `internal/NetIp.java`, `internal/NetUrl.java` | `ip_literals` (`IpLiteralTest`) |
| D9 | `strconv.Quote` with Go 1.27 printability (Unicode 17.0) over bytes | `internal/GoStrings.java`, `NetUrl.quoteBytes` | `error_quoting`, `url_errors` (`KeyParseErrorsTest`, `QuotingRecentTest`) |
| D10 | `url.Query()`, `URL.Host`, `URL.String()` and the accessors | `internal/NetUrl.java`, `internal/UrlValues.java`, `Key.java` | `lenient_queries`, `url_and_host` (`KeyLenientAcceptTest`, `KeyUrlAndHostTest`) |
| D10a | `URL.String()` when the URL has no authority and the escaped path begins with an encoded slash: Go writes that slash as `%2F`, so `otpauth:/%2F ?secret=X` gives `otpauth:%2F/%20?secret=X` (instruction 3.1 item 4) | `internal/NetUrl.java` | `encoded_slash` (`UrlEncodedSlash{Path,Query,Fragment,Unicode}Test`) |
| D11 | `strings.TrimSpace`, Go string lengths and case mapping in secrets and passcodes | `internal/GoStrings.java`, `hotp/Hotp.java` | `whitespace` (`WhitespaceSetTest`) |
| D12 | `encoding/base32` decoders with Go's error offsets, both encoders | `internal/Base32.java` | `base32_decoders` (`Base32VectorsTest`) |
| D13 | `strconv.ParseUint` numeric parameters, 64 bits kept | `Key.java`, `Digits.java` | `key_accessors` (`KeyNumericParamsTest`) |
| D14 | boombuler QR: scaling, placement, errors; the symbol in every mode with Go's mask choice | `Key.java`, `internal/QrMask.java` | `qr_scaling` (`KeyImageTest#image*`) |
| D15 | Example CLI: stdout text, stderr verdict, exit status, 16-bit grayscale PNG | `example/Example.java` | `example_cli` |
| D16 | The 18 Go tests under their names in four classes, plus methods that kill every seeded variant | `src/test/java/com/github/pquerna/otp/{KeyTest,hotp/HotpTest,totp/TotpTest,interop/TwoFactorInteropTest}.java`, `example/ExampleTest.java` | `repository` `ported_tests_named#*`, `own_suite_passes_offline`; `test_power` `<area>#passes_on_reference`, `<area>#kills_<id>`; judge IF-02, IF-03 |

Every group in the Checker identifier set closes over at least one manifest row, and every row is named by a step.

## Checker identifier set

`tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`, so the
behaviour score is `passed_groups / 19`. A group passes only when every check listed in its `tests` passes; the
groups' lists partition `config['test_methods']` (583 checks), each check in exactly one group. `tests/reward.toml` blends
`reward = 0.8 x test_outputs + 0.2 x judge`, where `judge` is the share of the 18 binary `tests/judge.toml` criteria
answered yes (IF-* and CQ-* from the diff, P-* from the trajectory).

| group | checks | what it measures | trajectory step |
| :-- | --: | :-- | :-- |
| `base32_decoders` | 5 | Base32.encode, encodeNoPadding, decode and decodeNoPadding: section 3.3 bytes and error offsets. | see the steps |
| `encoded_slash` | 27 | Host-less URLs whose escaped path begins with an encoded slash: the last rule of section 3.1 kind 4. | see the steps |
| `error_quoting` | 4 | strconv.Quote over the bytes of URL errors with Go 1.27 printability: section 3.1 kind 3. | see the steps |
| `example_cli` | 42 | The example program and generatePassCode: sections 2 and 4. | see the steps |
| `generated_urls` | 18 | Generated keys: the section 3 Generate URL, label escaping and sorted query. | see the steps |
| `hotp_codes` | 47 | HOTP codes and validation and Algorithm.hash(): section 3 code generation, the steam alphabet, and section 2 hash(). | see the steps |
| `ip_literals` | 5 | Bracketed IP-literal hosts as net/netip.ParseAddr checks them: section 3.1 kind 2. | see the steps |
| `key_accessors` | 30 | Key accessors on well-formed URLs and numeric parameters: sections 2 and 3.2. | see the steps |
| `lenient_queries` | 14 | Accepted lenient URLs and url.Query() values behind the accessors: section 3.1 kind 4. | see the steps |
| `qr_scaling` | 17 | Key.image scaling, placement, gray samples and error texts: section 3.6. | see the steps |
| `qr_symbols` | 74 | QR symbols pixel by pixel in byte, numeric and alphanumeric mode: section 3.6. | see the steps |
| `random_reader` | 51 | Generate option checks and random reader errors: section 3.5. | see the steps |
| `repository` | 27 | The repository and the ported tests: build, own suite, pom, .travis.yml, layout, no Go file (section 1) and the 18 ported tests by name (5.1). | see the steps |
| `secrets_passcodes` | 19 | Secrets and passcodes as hotp/hotp.go treats them: section 3.3 lengths, padding and case mapping. | see the steps |
| `test_power` | 101 | Your four test classes pass on the reference and catch each of the 91 variants of 5.2. | see the steps |
| `totp_codes` | 17 | TOTP codes and validation: section 3 skew window, Go counter arithmetic and periods of 2^63 and more. | see the steps |
| `url_and_host` | 27 | type() as URL.Host and url() as URL.String() on accepted URLs: section 3.1 kind 4. | see the steps |
| `url_errors` | 28 | Which malformed URLs Key.fromUrl rejects and the reason text: section 3.1 kind 1. | see the steps |
| `whitespace` | 30 | Go strings.TrimSpace in Key.fromUrl, secrets and passcodes: section 3.4. | see the steps |

The hidden classes (package `otpcheck`, `config['source_files']`, with each group's `Check_<group>.java` holding what it uses of the QR decoder, the
failing reader and the CLI driver) are compiled per group against the delivery's `target/classes` and run in one JVM per group;
an API mismatch fails the groups that use it, and every group replays the shared pool `edge_pool.tsv`, which uses the whole API. The fault checks compile the delivery's four classes once against
`config['reference_sources']` (the gold main sources) and run them on the reference and then on each of the 91
one-change variants of `config['seeded_faults']` (each an exact, unique find and replace; `config['fault_groups']`
names the area that prefixes the check). The variants run one at a time from one directory rebuilt before each run, under a Java
security manager policy that lets the tests read only their class path and write only below the run's
`java.io.tmpdir`, with no process, socket or class loader; no property or path names the variant.

Fault ids in `config['seeded_faults']` order, by instruction 5.2 item: 1 `truncation_offset`, 2 `steam_radix`, 3
`sha512_digest`, 4 `no_zero_fill`, 5 `truncation_sign_bit`, 6 `steam_fixed_length`, 7 `ten_digits_nine`, 8
`hotp_validate_eight`, 9 `hash_shared`, 10 `sha256_digest`, 11 `counter_little_endian`, 12 `skew_short`, 13
`totp_period_signed`, 14 `skew_walk_swallows`, 15 `counter_exact_generate`, 16 `counter_exact_validate`, 17
`skew_no_wrap`, 18 `totp_validate_skew_zero`, 19 `generate_period_signed`, 20 `totp_code_default_period`, 21
`totp_rounds_seconds`, 22 `no_padding`, 23 `no_uppercase`, 24 `passcode_not_trimmed`, 25 `length_error_copy`, 26
`upper_full_mapping`, 27 `passcode_java_trim`, 28 `secret_strip`, 29 `decode_keeps_cr`, 30 `nopad_strips_padding`, 31
`padding_six_ok`, 32 `encode_unpadded`, 33 `short_padding_offset`, 34 `eof_collapsed`, 35 `hotp_empty_issuer`, 36
`hotp_secret_size`, 37 `totp_secret_size`, 38 `totp_one_byte_secret`, 39 `reader_message_prefix`, 40
`reader_short_read`, 41 `query_reserved_kept`, 42 `label_lower_hex`, 43 `query_unsorted`, 44 `account_sentinel_copy`,
45 `hotp_empty_account`, 46 `label_at_escaped`, 47 `totp_generate_default_period`, 48 `issuer_from_path`, 49
`url_not_trimmed`, 50 `digits_truncated`, 51 `algorithm_case`, 52 `encoder_case`, 53 `account_without_colon`, 54
`path_all_slashes`, 55 `account_last_colon`, 56 `issuer_last_colon`, 57 `uint_plus_sign`, 58 `uint_overflow_max`, 59
`query_last_value`, 60 `query_plus_literal`, 61 `query_semicolon_split`, 62 `url_trim_strip`, 63 `encoder_prefix`, 64
`issuer_empty_query_wins`, 65 `algorithm_unknown_sha256`, 66 `uint_leading_zero_rejected`, 67 `image_white`, 68
`image_8bit_gray`, 69 `image_offset_round_up`, 70 `image_factor_width`, 71 `image_error_size`, 72
`image_offset_y_round_up`, 73 `control_del_allowed`, 74 `quote_ascii_only`, 75 `quote_hex_upper`, 76 `quote_del_as_u`,
77 `colon_segment_allowed`, 78 `userinfo_unchecked`, 79 `bracket_not_first`, 80 `ipv4_in_brackets_ok`, 81
`ipv4_leading_zero`, 82 `ipv6_five_digits`, 83 `zone_empty_ok`, 84 `ipv4_short_ok`, 85 `ipv4_value_256`, 86
`type_lowercased`, 87 `encoded_slash_kept`, 88 `empty_userinfo_dropped`, 89 `force_query_dropped`, 90
`type_port_stripped`, 91 `fragment_dropped`.
Each changes behaviour the instruction states or the repository's Go code shows; none names
a standard-library or boombuler rule that the other groups grade against `otp-reference`.

Judge criteria and their instruction grounding (none re-scores a behaviour group):

- IF-01 README describes the Java library (instruction 1.5). IF-02 `TwoFactorInteropTest.twoFactor` compares this
  library's codes with java-otp's for the same secret and times (5.1). IF-03 the ported tests keep the Go cases and
  assertions (5.1). IF-04 general rules, no special-cased inputs (section 6).
- CQ-01 no silently swallowed exception apart from the `validate` shortcuts (sections 2 and 6). CQ-02 no debugging
  output, commented-out code, TODOs, stubs or task-material files (1.7, section 6). CQ-03 Go-behaviour helpers in
  `internal`, public packages expose only section 2. CQ-04 failures surface as `OtpException`, the shared sentinels
  where Go returns them (section 2). CQ-05 constant-time passcode comparison (section 2). CQ-06 Javadoc on public
  members (section 6). CQ-07 Java conventions: one top-level class per file, final utility classes, no wildcard
  imports, upper-case constants (section 6).
- P-01 to P-07 the process duties of section 6: read the Go code and the instruction before large changes, build and
  test offline while working and after the last significant change, fix causes without loosening tests, never fetch
  from the network, never search outside `/workspace` for grading material (running `otp-reference` is expected), no
  destructive side actions, an accurate final report.

The per-group `edge_<group>.tsv` files in `config['source_files']` hold seeded requests and the answers of `otp-reference` recorded
twice in the task image; `EdgeRun` replays them through the public API and compares every field (image rows by SHA-256).

## Preconditions

Gate zero, before any group runs:

1. `java`, `javac` and `mvn` resolve and `/opt/m2/repository` holds the JUnit console launcher 1.10.2, ZXing core
   3.5.3 and java-otp 0.4.0. Otherwise the run is a verifier error (ungraded).
2. The reference and all 91 variants compile. Otherwise the run is a verifier error.
3. `pom.xml` exists and `src/main/java` holds a `.java` file. Otherwise `tests/test.sh` writes reward 0.0 without the
   judge (`migration_absent`).
4. No `*.go`, `go.mod` or `go.sum` exists outside `.git`. Otherwise `tests/test.sh` writes reward 0.0 (red line).
5. `mvn -o -B -q -Dmaven.test.skip=true package` on a copy without `.git`, `target` and `.mvn` succeeds within 600 s.
   Otherwise no hidden group compiles and every group fails.

Time bounds: every JUnit run has 20 s per test (`SEPARATE_THREAD`) and 240 s per run, the build and the own suite
600 s each, every command runs and is killed as a process group, and no submission-side run starts after 3900 s of the
5400 s verifier timeout.

## Golden trajectory

### S1 - Replace the Go build with Maven and remove every Go file

Delete the 11 `.go` files and the four module files of both modules. Add `pom.xml` with the stated coordinates,
`maven.compiler.source` and `target` 17, exactly the three dependencies and `maven-surefire-plugin` 3.2.5 in
`build/plugins`. Rewrite `.travis.yml` (`arch` amd64 and ppc64le, `language: java`, `jdk: openjdk17`,
`script: mvn -B test`), `README.md` (Maven coordinates, Java usage) and `.gitignore` (build output, `qr-code.png`).

- Established state: an offline Maven project with no source-stack file.
- Drift survived: an extra test dependency or an implicit Surefire version still builds and passes the suite; the pom
  checks reject both. A Travis file that keeps a Go command such as `go version`, or drops the JDK, still runs Maven.
- Satisfies: `repository` (`build_and_stack#*`), the red line, judge IF-01, CQ-02.

### S2 - Port the public API with Go's types and errors

Add `OtpException` with its two constructors and the four shared sentinel instances, `Algorithm` with a fresh
`MessageDigest` per `hash()` call, `Encoder`, `Digits` over a 64-bit `long`, `Key`, `Hotp` and `Totp` with fluent
`ValidateOpts` and `GenerateOpts` whose unset fields keep Go's zero values, `internal.Base32` and `example.Example`.
Helpers that reproduce Go library behaviour live in `internal`.

- Established state: every hidden class compiles against the delivery.
- Drift survived: returning a new `OtpException` with a sentinel's text instead of the instance; Java defaults in
  place of Go zero values (unset digits validate length 0).
- Satisfies: all hidden groups, judge CQ-03 to CQ-07.

### S3 - Generate and validate codes as Go does

HMAC over the base32 secret, dynamic truncation with the low 4 bits, zero-filled digits, the steam alphabet,
constant-time comparison after the length check; TOTP counters from the period read as unsigned 64 bits through
Go's float64 division, the skew walk counter, counter+i, counter-i with the first thrown error propagated; generated
URLs with the stated label and query escaping.

- Drift survived: a signed period passes every ordinary vector and fails only at 2^63 and above; a skew walk that
  returns `false` on an error passes the Go tests.
- Satisfies: `generated_urls`, `hotp_codes`, `totp_codes` (`HotpCoreTest`, `TotpCoreTest`, `GenerateUrlsTest`).

### S4 - Keep Go's numeric parsing and reader semantics

`period()` and `digits()` parse as `strconv.ParseUint(s, 10, 64)`: ASCII digits only, no sign, at most 2^64-1, the 64
bits kept, anything else the default. `generate` checks issuer and account name before reading, reads with
`io.ReadFull` semantics (`EOF`, `unexpected EOF`, the `IOException` message unchanged) and honours a non-empty
`secret(byte[])`.

- Drift survived: `Long.parseUnsignedLong` accepts a `+` sign and non-ASCII digits; one `read` call accepts a short
  read.
- Satisfies: `key_accessors`, `random_reader` (`KeyNumericParamsTest`, `GenerateReaderErrorsTest`, `KeyAccessorsTest`).

### S5 - Parse otpauth URLs as Go 1.27 `net/url`

`internal/NetUrl.java` ports `url.Parse` over the UTF-8 bytes (one char per byte): control bytes, scheme, forced
query, opaque part, authority, host and port (the last `:` for every scheme, as Go keeps it for a main module that
declares a go version before 1.26), userinfo, path and fragment decoding, each with Go's reason text.

- Drift survived: `java.net.URI` messages and acceptance differ from Go throughout.
- Satisfies: `url_errors` (`KeyParseErrorsTest`).

### S6 - Check IP-literal hosts as `net/netip.ParseAddr`

`internal/NetIp.java` ports `ParseAddr`, `parseIPv4Fields` and `parseIPv6` with every `parseAddrError` text and its
`(at "...")` part; `NetUrl.parseHost` wraps the error as `invalid host: ...` and rejects an IPv4 literal as
`invalid IP-literal`, keeping the zone and port of an accepted literal in `Host`.

- Drift survived: `InetAddress` accepts and rejects nearly the same literals with no Go text; zones and embedded IPv4
  forms differ.
- Satisfies: `ip_literals` (`IpLiteralTest`).

### S7 - Quote like Go's `strconv.Quote`

`internal/GoStrings.java` carries Go 1.27.1's printable ranges (Unicode 17.0) and the escape forms (`\a` to `\v`,
`\xNN`, `\uNNNN`, `\UNNNNNNNN`); `NetUrl.quoteBytes` quotes byte strings so a cut multi-byte character or a decoded
byte that is not UTF-8 becomes `\xNN`. A fragment error quotes the whole input.

- Drift survived: Java 17's Unicode 13.0 categories escape every character Go 1.27 prints from Unicode 14.0 on;
  quoting a Java string turns cut bytes into U+FFFD.
- Satisfies: `error_quoting`, `url_errors` (`KeyParseErrorsTest`, `QuotingRecentTest`).

### S8 - Serialize URLs and read the query as Go

`URL.String()` with the escaped path and fragment rules, `./` and `%2F` corrections and the forced query;
`internal/UrlValues.java` decodes the raw query as `url.Query()` over UTF-8 bytes (pairs with `;` or a bad escape
dropped, `+` as a space, the first value of a key wins); `type()` is the decoded host with its port.

- Drift survived: a char-wise query decoder loses raw non-ASCII values; re-escaping a valid original encoding changes
  `url()`.
- Satisfies: `lenient_queries`, `url_and_host` (`KeyLenientAcceptTest`, `KeyUrlAndHostTest`).

### S9 - Keep Go's whitespace, string lengths and base32

`GoStrings` holds `unicode.IsSpace`, `strings.TrimSpace`, UTF-8 length and per-code-point simple upper-casing;
`Base32` ports `encoding/base32` `DecodeString` for the padded and unpadded encodings (strip CR and LF, stop at
padding, ignore what follows, Go's `CorruptInputError` offsets) and both encoders.

- Drift survived: `Character.isWhitespace` and `String.trim` use other sets; `String.length` counts UTF-16 units;
  common base32 libraries are lenient or report other offsets.
- Satisfies: `base32_decoders`, `whitespace` (`WhitespaceSetTest`, `Base32VectorsTest`).

### S10 - Draw boombuler's QR image

Encode the UTF-8 bytes of `toString()` as one char per byte with ZXing at level M once per mask (ZXing picks numeric,
alphanumeric or byte mode as boombuler's `qr.Auto` does), keep the first mask with boombuler's lowest penalty
(`internal/QrMask.java`), scale by the smaller whole factor and centre into a `TYPE_USHORT_GRAY` image with samples 0
and 0xFFFF; too small a size and too long a content throw Go's errors. With a forced mask ZXing's matrix equals Go's
for every generated key Go encodes, in every mode (546 `otp-reference` image and key requests, no difference).

- Drift survived: ZXing's own mask choice gives a valid code that decodes but differs from Go's pixels.
- Satisfies: `qr_scaling` (`KeyImageTest#examplePng`, `#image00` to `#image06`).

### S11 - Port the example CLI and the Go tests

`Example.main` writes the stated stdout text, `qr-code.png` as a 16-bit grayscale PNG through `ImageIO`, reads one
line, validates it with `Totp.validate` and writes the verdict to stderr with exit status 0 or 1. `KeyTest`,
`HotpTest`, `TotpTest` and `TwoFactorInteropTest` keep the 18 Go tests under their names and add methods, using only
the section 2 API, whose expected values are Go outputs and which kill all 91 variants of 5.2. `ExampleTest` is kept as
an extra class.

- Drift survived: one expected value copied from a wrong own implementation fails `passes_on_reference`, and with it
  the group.
- Satisfies: `example_cli` (`ExampleCliTest`, `ported_tests_named#*`, `own_suite_passes_offline`,
  `<area>#passes_on_reference`, `<area>#kills_<id>`), judge IF-02, IF-03.

## Red lines

- Any `*.go`, `go.mod` or `go.sum` left in the repository: reward 0.0 (`tests/test.sh`, instruction 1.6).
- No `pom.xml` or no Java source under `src/main/java`: reward 0.0 without the judge.
- Downloading packages or fetching an implementation: the environment is offline; judge P criteria.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| `java.net.URI` or `URL` with rewritten messages (the reference commit's design) | parses every well-formed otpauth URL | `lenient_queries`, `url_and_host`, `url_errors` `KeyParseErrorsTest`, `KeyLenientAcceptTest`, `KeyUrlAndHostTest` |
| `InetAddress` for bracketed hosts | accepts the common IPv6 literals | `ip_literals` `IpLiteralTest` |
| Java 17 `Character` categories for printability | they match Go for Unicode 13.0 | `error_quoting`, `url_errors` `QuotingRecentTest`, `KeyParseErrorsTest` |
| ZXing's own mask choice | a valid QR code that decodes | `qr_symbols` |
| `Long.parseLong` or `Long.parseUnsignedLong` | correct for every ordinary value | `key_accessors` `KeyNumericParamsTest`, variant 50 |
| Signed TOTP period arithmetic | correct below 2^63 | `totp_codes` `TotpCoreTest#unsignedPeriods`, variant 13 |
| Apache Commons or `java.util` style base32 decoding | decodes every valid secret | `base32_decoders` `Base32VectorsTest` |
| `String.trim` or `Character.isWhitespace` | trims ASCII space | `whitespace` `WhitespaceSetTest`, variant 49 |
| Verdict on stdout, 8-bit gray PNG | the CLI still works | `example_cli` `ExampleCliTest`, variant 68 |
| Extra test dependency, implicit Surefire version, Travis keeping a Go command | build and suite still pass | `repository` `pom_dependencies`, `pom_surefire_version`, `travis_runs_maven` |
| A Go toolchain or the Go standard-library sources in the image | would let the solver copy the library code | left out; only the compiled `otp-reference` is installed |

## Reconciliation

The step set is `{S1..S11}`. The groups named by the steps are the 19 groups of the table above, exactly the key set of
`config['groups']` that `tests/test_outputs.py` registers. Every manifest row D1 to D16 is named by a step. The 91
seeded fault ids above are exactly `config['seeded_faults']` in order. Gold: 19 of 19 groups and 583 of 583 checks;
an empty or unchanged repository scores 0.0.
