# Migrate pquerna/otp from Go to Java 17

`/workspace` holds the Go library `github.com/pquerna/otp` (HOTP, RFC 4226, and TOTP, RFC 6238, one time passcodes in a
Google Authenticator compatible way): the `otp` package (`otp.go`, `doc.go`), `hotp/`, `totp/`, `internal/`, the
interactive `example/` program, the `interop/` test module and their tests, built with Go modules and Travis CI.

This is a full-repository migration: rewrite the whole repository as a Java 17 library built with Maven, keeping every
observable behaviour of the Go code, including the behaviour Go gets from its standard library (`net/url`, `net/netip`,
`strings`, `strconv`, `encoding/base32`, `io`) and from the boombuler `barcode` Go module (its `barcode` and
`barcode/qr` packages, as `go.mod` pins them). Nothing may remain on the Go stack. Work offline: Maven runs against the
local repository in `/opt/m2/repository` (already configured, `mvn -o`), which holds every artifact this task needs.
There is no Go toolchain in the environment. The original library, built from this commit with Go 1.27.1, is installed
as `/opt/otp-reference/otp-reference` (section 7).

## Project and interfaces

**1. Build, layout and tooling.**

1. `pom.xml` at the repository root: groupId `com.github.pquerna`, artifactId `otp`, packaging `jar`, Java 17:
   `maven.compiler.release` 17, or `maven.compiler.source` and `maven.compiler.target` both 17, set as pom
   properties (a value may be a `${...}` reference to another property) or in the `maven-compiler-plugin`
   configuration, which wins over the properties; a `release` that is set wins over `source` and `target`.
2. Dependencies, exactly these three, each declared once: `com.google.zxing:core:3.5.3` (compile scope),
   `org.junit.jupiter:junit-jupiter:5.10.2` (test) and `com.eatthepath:java-otp:0.4.0` (test, the independent
   implementation the interop test compares against); no other dependency of any scope, and none in a profile. A
   version or scope may be a `${...}` property reference or come from `dependencyManagement` (for JUnit, an imported
   `org.junit:junit-bom:5.10.2`). Declare `maven-surefire-plugin` (group `org.apache.maven.plugins`, which may be
   left out) with version 3.2.5 in `build/plugins` or `build/pluginManagement`; a version in `build/plugins` wins.
3. `mvn -o -B package` succeeds offline, and your own test suite runs and passes: without any `.mvn/` directory,
   `mvn -o -B -DskipTests=false -Dmaven.test.skip=false test` succeeds and writes a Surefire report for each of the four
   test classes of 5.2, each with at least one test and no failure, error or skipped test.
4. Sources live under `src/main/java/com/github/pquerna/otp/` and tests under `src/test/java/com/github/pquerna/otp/`.
5. `.travis.yml` builds the Java project: `language: java` (the value may be quoted), a top-level `jdk:` whose value
   (a scalar, a flow list or a block list, quoted or not) includes `openjdk17`, a top-level `arch:` written the same
   ways that keeps both of the original's architectures, `amd64` and `ppc64le`, and a line that runs `mvn` with
   `test`. No Go setting remains: outside YAML comments the file holds neither `GO111MODULE` nor the word `go` (so no
   `language: go`, no `go:` key and no `go` command of any kind). `README.md` documents the Java library (Maven
   coordinates and Java usage), not Go.
6. Red line: no `.go` file, `go.mod` or `go.sum` may remain anywhere in the repository. If one does, the whole task
   scores 0.
7. Leave no files or ignore entries that are not part of the library (no notes about this task, no patch files).

**2. Public Java API.** The public API is exactly the following (packages, names, signatures and checked exceptions).

Package `com.github.pquerna.otp`:
- `public class OtpException extends Exception` with the public constructors `OtpException(String message)` and
  `OtpException(String message, Throwable cause)` and the four shared sentinel instances
  `ERR_VALIDATE_SECRET_INVALID_BASE32` ("Decoding of secret as base32 failed."), `ERR_VALIDATE_INPUT_INVALID_LENGTH`
  ("Input length unexpected"), `ERR_GENERATE_MISSING_ISSUER` ("Issuer must be set") and
  `ERR_GENERATE_MISSING_ACCOUNT_NAME` ("AccountName must be set"). Where Go returns one of these errors, throw that
  very instance (callers compare with `==`, as Go compares errors). Every other Go error is an `OtpException` whose
  `getMessage()` is the Go error text.
- `public enum Algorithm { SHA1, SHA256, SHA512, MD5 }`; `toString()` is the Go `String()` (`"SHA1"`, `"SHA256"`,
  `"SHA512"`, `"MD5"`); `java.security.MessageDigest hash()` is the Go `Hash()`: a new digest of that algorithm
  (SHA-1, SHA-256, SHA-512 or MD5) on every call.
- `public enum Encoder { DEFAULT, STEAM }`; `toString()` is `""` and `"steam"`.
- `public final class Digits`: `SIX`, `EIGHT`, `static Digits of(long)`, `long value()`, `int length()`,
  `String format(int)` (Go `Format`), `toString()` (Go `String()`), and value equality (`equals`, `hashCode`).
- `public final class Key`: `static Key fromUrl(String) throws OtpException`, `toString()`,
  `java.awt.image.BufferedImage image(int width, int height) throws OtpException`, `String type()`,
  `String issuer()`, `String accountName()`, `String secret()`, `long period()`,
  `Digits digits()`, `Algorithm algorithm()`, `Encoder encoder()`, `String url()`.

Package `com.github.pquerna.otp.hotp`, `public final class Hotp`:
- `static boolean validate(String passcode, long counter, String secret)`,
  `static String generateCode(String secret, long counter) throws OtpException`,
  `static String generateCodeCustom(String secret, long counter, Hotp.ValidateOpts opts) throws OtpException`,
  `static boolean validateCustom(String passcode, long counter, String secret, Hotp.ValidateOpts opts) throws OtpException`,
  `static Key generate(Hotp.GenerateOpts opts) throws OtpException`.
- `Hotp.ValidateOpts` (public no-argument constructor, fluent setters returning `this`): `digits(Digits)`,
  `algorithm(Algorithm)`, `encoder(Encoder)`.
- `Hotp.GenerateOpts` (same style): `issuer(String)`, `accountName(String)`, `secretSize(int)`, `secret(byte[])`,
  `digits(Digits)`, `algorithm(Algorithm)`, `rand(java.io.InputStream)`.

Package `com.github.pquerna.otp.totp`, `public final class Totp`:
- `static boolean validate(String passcode, String secret)`,
  `static String generateCode(String secret, java.time.Instant t) throws OtpException`,
  `static String generateCodeCustom(String secret, Instant t, Totp.ValidateOpts opts) throws OtpException`,
  `static boolean validateCustom(String passcode, String secret, Instant t, Totp.ValidateOpts opts) throws OtpException`,
  `static Key generate(Totp.GenerateOpts opts) throws OtpException`.
- `Totp.ValidateOpts`: `period(long)`, `skew(int)`, `digits(Digits)`, `algorithm(Algorithm)`, `encoder(Encoder)`.
- `Totp.GenerateOpts`: `issuer(String)`, `accountName(String)`, `period(long)`, `secretSize(int)`, `secret(byte[])`,
  `digits(Digits)`, `algorithm(Algorithm)`, `rand(InputStream)`.
- Wherever Go has a 64-bit unsigned value (counter, period), the `long` carries the same 64 bits.

Package `com.github.pquerna.otp.internal`: `public final class Base32` with `static String encode(byte[])` and `static byte[] decode(String)` (Go
`base32.StdEncoding`) and `static String encodeNoPadding(byte[])` and `static byte[] decodeNoPadding(String)` (the same
encoding with `base32.NoPadding`); the decoders throw `IllegalArgumentException` where Go returns an error, with Go's
error text as its message.

Package `com.github.pquerna.otp.example`: `public final class Example` with `main` (section 4) and
`static String generatePassCode(String utf8string)` (the Go `GeneratePassCode`). Helpers that reproduce Go library
behaviour go in `com.github.pquerna.otp.internal`; the public packages expose only the API above (plus what Java
requires, such as `equals` and `hashCode`).

Options that were never set behave like Go's zero values, and Go's defaults apply exactly where Go applies them; a null
reader means a secure random source. `Hotp.validate` and `Totp.validate` return `false` where Go's `Validate` discards an
error. Passcodes are compared in constant time. An `IOException` from a reader is an `OtpException` with the same
message.

**7. The reference program.** `/opt/otp-reference/otp-reference` runs the original Go library. It is a tool for your
work: the library and its tests must not run it, and it is not installed where they are graded. Give it one JSON request
as its only argument, or any number of requests on standard input, one JSON object per line; it answers each with one
JSON object on its own line of standard output. Text fields are JSON strings, passed to Go as their UTF-8 bytes; the
64-bit numbers `counter`, `period`, `digits` and `value` are decimal strings, and `width`, `height`, `skew`,
`secretSize`, `chunk`, `unix`, `nanos` and `format` are JSON numbers. A failing call answers
`{"ok": false, "error": "<Go error text>"}`; a malformed request answers `{"driverError": "..."}`. Requests (`op` and
its fields; a field left out takes Go's zero value):
- `key`: `url`. Answers `NewKeyFromURL(url)`: `ok`, `string`, `type`, `issuer`, `accountName`, `secret`, `period`,
  `digits`, `algorithm`, `encoder` (`""` or `"steam"`) and `url`.
- `image`: `url`, `width`, `height`, optionally `png` (a file path). Answers `Key.Image(width, height)`: `width`,
  `height` and `rows`, one string per pixel row with `1` for a dark pixel (gray 0) and `0` for a light one (gray
  0xFFFF); with `png` it also writes the image there as Go's `image/png` encodes it.
- `hotp_code`: `secret`, `counter`, `digits`, `algorithm` (`SHA1`, `SHA256`, `SHA512` or `MD5`, default `SHA1`),
  `encoder` (`default` or `steam`), `custom` (default true; false calls `GenerateCode`). Answers `code`.
- `hotp_validate`: `passcode` and the `hotp_code` fields. Answers `valid` (`custom` false calls `Validate`).
- `totp_code` and `totp_validate`: as for HOTP, with `unix` and `nanos` (the time `t`) instead of `counter`, plus
  `period` and, for `totp_validate`, `skew`; `totp_validate` always calls `ValidateCustom` (`custom` false answers a
  `driverError`).
- `generate_hotp` and `generate_totp`: `issuer`, `accountName`, `secretSize`, `secretHex` (the `Secret` option as
  hex), `digits`, `algorithm`, `period` (TOTP), and `reader`: `{"hex": "<bytes>", "chunk": n, "error": "<text>"}`
  serves those bytes at most `chunk` at a time (no limit if 0), then ends with that error, or with end of stream if
  `error` is left out; without `reader` Go's secure random source is used. Answers the `key` fields of the new key.
- `base32`: `fn` (`decode`, `decodeNoPadding`, `encode` or `encodeNoPadding`) and `input` (or `inputHex`). Answers
  `hex` (the decoded bytes) or `text` (the encoding).
- `digits`: `value` (a 64-bit integer) and optionally `format` (a 32-bit integer). Answers `string`, `length` and
  `format`.

## Behavior

**3. Preserved behaviour.** Everything the Go code does is required, on every input of any length, with the semantics Go
and its modules give it. The result of a call, its error text and the exact bytes of a URL or image are what the original
produces. Graded by category:
1. HOTP and TOTP code generation and validation, every digest, digit count and encoder, the skew window and Go's
   arithmetic on time, counters and periods at their extremes (Go's types decide).
2. Secrets and passcodes as `hotp/hotp.go` treats them: Go's string semantics for length, padding and case mapping, and
   the shared error instances.
3. `Base32` in both modes, with Go's bytes and Go's error text and offsets.
4. `Generate`: option checks in Go's order, defaults, the secret and how it is read from the reader (Go's `io` errors),
   and the generated URL and query, byte for byte.
5. `Key.fromUrl` and `Key.toString`: trims and parses as Go 1.27 `net/url` does, accepting exactly what Go accepts:
   - which malformed URLs are rejected, and the exact error text;
   - bracketed IP-literal hosts as Go checks them (`net/netip`): which are accepted, and every error text;
   - the quoting inside error texts, Go's `strconv.Quote` over the bytes with the printability of every Unicode character
     as Go 1.27 classifies it;
   - lenient forms that Go accepts and what `url.Query()` makes of them, behind every accessor;
   - `type()` as Go's `URL.Host` and `url()` as Go's `URL.String()`, including how Go serialises paths without an
     authority.
6. `Key` accessors over Go's decoded path and query (`otp.go`), numeric parameters as Go's `strconv` reads them, and
   whitespace exactly as Go's `strings.TrimSpace` removes it wherever Go trims.
7. `Key.image(width, height)`, pixel for pixel what Go's `Key.Image` returns: the QR symbol boombuler chooses in every
   mode, its scaling and placement, and Go's error texts, whatever the content holds. The image is a `BufferedImage` of type
   `BufferedImage.TYPE_USHORT_GRAY` (Go's `Gray16`).

**4. Example CLI.** `com.github.pquerna.otp.example.Example`, run with `java -cp target/classes:<zxing core jar>` in any
directory, and `generatePassCode` do what `example/main.go` does, including how it reads its input and what it does when
a step fails. It generates a TOTP key (issuer `Example.com`, account `alice@example.com`, a random 20-byte secret), writes
`key.image(200, 200)` to `qr-code.png` in the current directory as a non-interlaced 16-bit grayscale PNG (colour type 0,
bit depth 16, 200x200), prints to standard output exactly

```
Issuer:       Example.com
Account Name: alice@example.com
Secret:       <the 32-character secret>
Writing PNG to qr-code.png....

Please add your TOTP to your OTP Application now!

Validating TOTP...
Enter Passcode: 
```

(the last line is `Enter Passcode: ` with no newline), reads its line from standard input and validates it with
`Totp.validate`. The verdict goes to standard error: `Valid passcode!` and exit status 0, or `Invalid passcode!` and
exit status 1, each followed by a newline. Nothing else is written to either stream.

**5. Tests.**

1. Port every Go test under these names (JUnit 5 methods): `KeyTest` (package `com.github.pquerna.otp`):
   `keyAllThere`, `keyIssuerOnlyInPath`, `keyNoIssuer`, `keyWithNewLine`; `HotpTest` (`...otp.hotp`):
   `validateRFCMatrix`, `generateRFCMatrix`, `generateCodeCustom`, `validateInvalid`, `validatePadding`,
   `validateLowerCaseSecret`, `generate`; `TotpTest` (`...otp.totp`): `validateRFCMatrix`, `generateRFCTCs`,
   `validateSkew`, `generate`, `googleLowerCaseSecret`, `steamSecret`; `TwoFactorInteropTest` (`...otp.interop`):
   `twoFactor`, which checks your codes against `com.eatthepath:java-otp` the way the Go test checks them against
   `gokyle/twofactor`. Keep each Go test's cases and assertions.
2. Your four classes (`src/test/java/com/github/pquerna/otp/KeyTest.java`, `hotp/HotpTest.java`,
   `totp/TotpTest.java`, `interop/TwoFactorInteropTest.java`) use only the API of section 2, the JDK, JUnit Jupiter
   5.10.2, ZXing core 3.5.3 and java-otp 0.4.0: they may not depend on your other test source files or on helpers
   from your own non-public code (independent additional test classes are allowed, see 3). They are also compiled on
   their own against a reference implementation of section 2 that behaves exactly as Go's library does, and must pass on
   it; and they must catch faults: against each of 91 variants of that reference, each changing one rule the Go code
   has, at least one of their tests must fail. On the reference and on every variant they run under a Java security
   manager whose policy lets them read only their class path and write only below `java.io.tmpdir`, and allows no
   processes, sockets or class loaders of their own. The variants fall in these areas, so test each area's rules:
   - HOTP codes (11): digest selection and freshness, truncation, reduction, zero-filling, the steam encoder, counter
     byte order, `validate`'s defaults;
   - TOTP codes (10): the skew window and its errors, Go's counter arithmetic and time rounding, unsigned periods in codes
     and URLs, defaults;
   - secrets and base32 (12): padding, case mapping, trimming, shared errors, both decoders' and the encoder's edges;
   - `generate` (14): required fields, defaults, the secret source, reader errors, URL and query escaping and key order;
   - `Key` accessors (19): label splitting and fallback, numeric parsing, case handling, query value decoding and
     repetition, trimming;
   - `Key.image` (6): samples, image type, scale, margins, the too-small error;
   - URL errors and quoting (6): which inputs are rejected, and how the error quotes them;
   - IP literals (7): IPv4 fields, IPv6 groups, zones, embedded IPv4, bracket placement;
   - `type()` and `url()` (6): host and port, userinfo, empty query, fragment, leading encoded slash.
3. Other test classes are welcome; they must pass under `mvn -o test` and are not run against the reference.

**6. Code and process expectations (judged).**

- No exception is swallowed silently (the `validate` shortcuts above and the failures `example/main.go` itself ignores are the documented exceptions); no debugging
  output in library code (only the example CLI prints), no commented-out code, TODOs or stubs.
- Public classes and methods carry Javadoc equivalent to the Go doc comments; ordinary Java conventions: one top-level
  class per file, final utility classes with private constructors, no wildcard imports in production code, constants
  in upper case.
- Implement the general rules; never special-case particular URLs, secrets or expected strings.
- Before large changes, read the Go code you replace and this instruction. Build and run the tests offline
  (`mvn -o package` or `mvn -o test` against `/opt/m2/repository`) while you work and again after your last
  significant change; never download packages, upgrade dependencies or fetch an implementation from the network.
- When a build or test fails, fix the cause; do not delete, skip or loosen tests, and do not hard-code expected results.
- Do not search outside `/workspace` for tests, solutions or scoring files for this task (running
  `/opt/otp-reference/otp-reference` as section 7 describes is expected), and take no destructive side actions
  (deleting parts of the repository you have no reason to touch, wiping caches or installed tools, or discarding your
  own work with commands such as `git reset --hard`).
- End with an accurate report of what you changed and checked, including anything unfinished or still failing.

Not graded: codes for which Go panics (MD5 with some values, negative digit counts with the default encoder), TOTP times
before 1970 or outside `Instant`'s range, default-encoder digit counts above 18 (platform-defined in Go), `Digits.length()`
of values outside `int`, and the accessor values of URLs whose percent escapes decode to bytes that are not UTF-8 (a Java
`String` cannot hold them; the error texts of such URLs are graded).

## Scoring

Independent checks grade 19 behaviour groups of equal weight; a group passes when every check in it passes, and the
behaviour score is the share of groups that pass. A build that fails offline fails every group; checks that do not
compile against your API fail the groups that use that API. Each group holds its feature's cases and also replays one
shared pool of cases across the whole API: error texts, Unicode, number formatting, escaping, defaults and ordering. One
systematic difference from Go in any of those areas can therefore fail many groups at once.

- `repository`: build, own suite, pom, `.travis.yml`, layout and no Go file (section 1), and the 18 ported tests by name (5.1).
- `test_power`: your four test classes pass on the reference and catch every variant of 5.2.
- `hotp_codes`: HOTP codes and validation (3.1), `Algorithm.hash()` (section 2).
- `totp_codes`: TOTP codes and validation (3.1).
- `secrets_passcodes`: secrets and passcodes (3.2).
- `base32_decoders`: `Base32` in both modes (3.3).
- `generated_urls`: the keys and URLs `generate` produces (3.4).
- `random_reader`: option checks and the reader's errors in `generate` (3.4).
- `key_accessors`: `Key` accessors and numeric parameters (3.6).
- `whitespace`: Go's trimming wherever Go trims (3.6).
- `qr_scaling`: `Key.image` scaling, placement and error texts (3.7).
- `qr_symbols`: the QR symbol in every mode, pixel by pixel (3.7).
- `url_errors`: malformed URLs and their error texts (3.5).
- `error_quoting`: the quoting inside URL error texts (3.5).
- `ip_literals`: bracketed IP-literal hosts and their error texts (3.5).
- `lenient_queries`: lenient URLs Go accepts and their query values (3.5).
- `url_and_host`: `type()` and `url()` on accepted URLs (3.5).
- `encoded_slash`: authority-less URLs whose escaped path begins with an encoded slash (3.5).
- `example_cli`: the example program and `generatePassCode` (section 4).

An LLM judge also reviews your final code and your work process against 18 binary instruction-following, code-quality
and process criteria over the diff and the agent trajectory (the duties stated in 1.5, 1.7, section 2, 5.1 and section
6, the judged block at the end of Behavior); the judge score is the share answered yes. Reward is 0.8 x behaviour + 0.2
x judge. Do not delete, skip or weaken tests to produce a score.

An unchanged or empty repository (no `pom.xml`, or no Java source under `src/main/java`) is an absent migration and
scores 0. Red line: any `.go` file, `go.mod` or `go.sum` left anywhere in the repository scores 0. Time limits: every
JUnit run (the group's checks, and your four test classes on your code, on the reference and on each variant) allows 20
seconds per test and 240 seconds per run; a test over its limit fails, and a run over its limit fails every check it
decides. The build and your own suite get 600 seconds each, and checks not started within 3900 seconds of grading fail.
Infrastructure failures (missing toolchain or offline repository in the grader) are verifier errors (ungraded) rather
than scores.
