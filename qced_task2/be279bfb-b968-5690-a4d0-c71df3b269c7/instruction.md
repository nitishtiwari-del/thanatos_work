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
as `/opt/otp-reference/otp-reference` (section 7). Wherever this instruction says a result is Go's, the expected value,
error texts included, is exactly what `otp-reference` reports for the same input.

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
  `String format(int)` (Go `Format`: zero-filled to the digit count), `toString()` (the decimal value, Go `String()`),
  and value equality (`equals`, `hashCode`). Go's `Digits` is a 64-bit `int`: keep all 64 bits.
- `public final class Key`: `static Key fromUrl(String) throws OtpException`, `toString()`,
  `java.awt.image.BufferedImage image(int width, int height) throws OtpException`, `String type()`,
  `String issuer()`, `String accountName()`, `String secret()`, `long period()` (Go's `uint64`, same 64 bits),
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
- Both `period(long)` setters carry Go's unsigned `uint` period: a negative `long` stands for the unsigned value with
  the same 64 bits (2^63 seconds or more), for codes, validation and the generated URL alike.

Package `com.github.pquerna.otp.internal`: `public final class Base32` with `static String encode(byte[])` (Go
`base32.StdEncoding.EncodeToString`), `static String encodeNoPadding(byte[])` (the same without `=` padding, as Go's
`b32NoPadding`), `static byte[] decode(String)` (Go `StdEncoding.DecodeString`) and `static byte[] decodeNoPadding(String)`
(Go `StdEncoding.WithPadding(base32.NoPadding).DecodeString`); the decoders throw `IllegalArgumentException` where Go
returns an error, with Go's error text as its message.

Package `com.github.pquerna.otp.example`: `public final class Example` with `main` (section 4) and
`static String generatePassCode(String utf8string)` (the Go `GeneratePassCode`). Helpers that reproduce Go library
behaviour go in `com.github.pquerna.otp.internal`; the public packages expose only the API above (plus what Java
requires, such as `equals` and `hashCode`).

Unset options take the Go zero values: an option that was never set behaves like Go's zero value (no digits, no
algorithm, period 0, skew 0, secret size 0, no secret, no reader), and the Go defaults apply exactly where Go applies
them (generation uses SHA1 and six digits when unset; `Hotp.validateCustom` compares the passcode length with the
digits as given, so unset digits means length 0; TOTP period 0 means 30; HOTP secret size 0 means 10 bytes, TOTP 20
bytes; a null reader means a secure random source). `Hotp.validate` and `Totp.validate` return `false` where Go's
`Validate` discards an error. Passcodes are compared in constant time (Go uses `subtle.ConstantTimeCompare`).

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

**3. Preserved behaviour.** Everything the Go code does is required: code generation (HMAC with SHA1, SHA256 or SHA512,
dynamic truncation, the steam alphabet `23456789BCDFGHJKMNPQRTVWXY`), validation and the TOTP skew window (the current
counter, then counter+i and counter-i for i = 1..skew; the first error a counter's check throws is thrown), the
`Generate` URL and every accessor of `Key`. The `Generate` URL is `otpauth://hotp` or `otpauth://totp`, then the label
`/Issuer:AccountName` with every byte except letters, digits and ``-_.~$&+,/:;=@`` written as `%XX`, then `?` and the
query of Go `internal.EncodeQuery`: the keys in sorted order, `key=value` pairs joined by `&`, every key and value
escaped like Go `url.PathEscape` (every byte except letters, digits and `-_.~$&+:=@` as `%XX`, so a space is `%20`), and
the secret as unpadded base32. Every `%XX` written by the library uses upper-case hex digits.

**3.1 `Key.fromUrl` and the URL accessors.** `fromUrl` trims its input (3.4) and parses it as Go 1.27's `net/url.Parse`
does; `toString()` returns the trimmed input. It accepts exactly the inputs Go accepts and rejects every other one with
Go's error, whose text is `parse "<quoted input>": <reason>`. Four kinds of results are graded, each against Go:
1. which malformed URLs are rejected and the exact reason text;
2. bracketed IP-literal hosts, which Go checks with `net/netip.ParseAddr`: which are accepted, and the exact error of
   every rejected one;
3. the quoting of the input and of the parts the reasons quote, which is Go's `strconv.Quote` over the bytes, with
   the printability of every Unicode character as Go 1.27 classifies it (Unicode 17.0);
4. the accessor values of accepted URLs, Go's lenient forms included: `type()` is Go's `URL.Host`, `issuer()` and
   `accountName()` follow `otp.go` over Go's decoded path and `url.Query()` values, the query parameters behind
   `secret()`, `period()`, `digits()`, `algorithm()` and `encoder()` are Go's `url.Query()` values, and `url()` is
   Go's `URL.String()`. This includes the case where the URL has no authority and its escaped path begins with an
   encoded slash: Go writes that leading slash as `%2F` so the result parses back to the same URL, so
   `otpauth:/%2F ?secret=X` gives `otpauth:%2F/%20?secret=X` and not `otpauth://%20?secret=X`.

**3.2 Numeric parameters.** `period()` and `digits()` read the first `period` or `digits` query value as Go's
`strconv.ParseUint(s, 10, 64)` does; any value it rejects gives the default (30 for the period, `Digits.SIX`). A value
above `Long.MAX_VALUE` keeps its 64 bits (a negative `long`), and `digits()` keeps the whole 64-bit value.

**3.3 Secrets, passcodes and base32.** `generateCodeCustom` and `validateCustom` treat the secret and the passcode
exactly as `hotp/hotp.go` does, with Go's string semantics for every length, padding and case mapping; a secret that
does not decode is `ERR_VALIDATE_SECRET_INVALID_BASE32` and a passcode of the wrong length
`ERR_VALIDATE_INPUT_INVALID_LENGTH`. `Base32.decode` and `Base32.decodeNoPadding` return Go's bytes for every input Go
accepts and fail exactly where Go fails, with Go's error text `illegal base32 data at input byte N` and Go's N.

**3.4 Whitespace.** Trimming (`Key.fromUrl`, secrets, passcodes) removes from both ends exactly the characters Go's
`strings.TrimSpace` removes.

**3.5 Random reader.** `generate` checks the issuer (null or empty: `ERR_GENERATE_MISSING_ISSUER`), then the account
name (`ERR_GENERATE_MISSING_ACCOUNT_NAME`), and only then reads the secret from the reader, unless `secret(byte[])` gave
a non-empty one. Like Go `io.ReadFull`, it reads until it has the secret size in bytes: end of stream before any byte is
`OtpException("EOF")`, end of stream after some bytes is `OtpException("unexpected EOF")`, and an `IOException` from the
reader is an `OtpException` whose message is the `IOException`'s message unchanged.

**3.6 QR image.** `Key.image(width, height)` returns, pixel for pixel, the image Go's `Key.Image` returns for the same
key and size (boombuler `qr.Encode` of `toString()` with `qr.M` and `qr.Auto`, scaled by `barcode.Scale`): the same
symbol, in byte, numeric and alphanumeric mode alike, the same scaling and placement, and Go's error texts for sizes
that are too small and content that is too long. The image is a `BufferedImage` of type `BufferedImage.TYPE_USHORT_GRAY`
(Go's 16-bit `Gray16`) whose dark pixels have the gray sample 0 and every other pixel 0xFFFF.

**4. Example CLI.** `com.github.pquerna.otp.example.Example`, run with `java -cp target/classes:<zxing core jar>` in any
directory, does what `example/main.go` does: it generates a TOTP key (issuer `Example.com`, account `alice@example.com`,
a random 20-byte secret), writes `key.image(200, 200)` to `qr-code.png` in the current directory as a non-interlaced
16-bit grayscale PNG (colour type 0, bit depth 16, 200x200), prints to standard output exactly

```
Issuer:       Example.com
Account Name: alice@example.com
Secret:       <the 32-character secret>
Writing PNG to qr-code.png....

Please add your TOTP to your OTP Application now!

Validating TOTP...
Enter Passcode: 
```

(the last line is `Enter Passcode: ` with no newline), reads one line from standard input and validates it with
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
   from your own non-public code (independent additional test classes are allowed, see 3). Compiled on their own
   against a reference implementation of section 2 that behaves exactly as Go's library does, they must pass; against
   each of these 91 one-change variants of it, at least one of their tests must fail. On the reference and on every
   variant they run under a Java security manager whose policy lets them read only their class path and write only
   below `java.io.tmpdir`, and allows no processes, sockets or class loaders of their own. The variants:
   Variants of area `hotp_codes`:
   1. the truncation offset uses the low 3 bits of the last HMAC byte instead of 4;
   2. the steam encoder divides by 25 instead of 26;
   3. `SHA512` computes SHA-256;
   4. codes are not zero-filled to the digit count;
   5. dynamic truncation keeps the top bit of the first of the four bytes;
   6. the steam encoder always writes 5 characters, whatever the digit count;
   7. a 10-digit code is reduced modulo 10^9 instead of 10^10;
   8. `Hotp.validate` checks 8-digit passcodes instead of 6-digit ones;
   9. `Algorithm.hash()` returns one shared digest per algorithm (reset) instead of a new one on every call;
   10. `SHA256` computes SHA-512;
   11. the counter is hashed as little-endian bytes instead of big-endian;
   Variants of area `totp_codes`:
   12. `Totp.validateCustom` checks one counter fewer on each side of the skew window;
   13. a `Totp` period of 2^63 or more (a negative `long`) is used as a negative number;
   14. `Totp.validateCustom` returns `false` instead of throwing when the check of a counter throws (a passcode of the
       wrong length, an invalid secret);
   15. code generation computes the TOTP counter with exact integer division instead of Go's float64 division;
   16. `Totp.validateCustom` computes the TOTP counter with exact integer division instead of Go's float64 division;
   17. the skew window skips counters below 0 instead of wrapping them to 2^64 - i as Go's uint64 does;
   18. `Totp.validate` uses no skew instead of a skew of 1;
   19. `Totp.generate` writes a period of 2^63 or more as a negative number in the URL;
   20. `Totp.generateCodeCustom` uses a period of 60 when the period is unset;
   21. code generation rounds the time to the nearest second instead of using Go's `t.Unix()` (whole seconds, rounded
       down);
   Variants of area `secrets_base32`:
   22. secrets whose length is not a multiple of 8 are not padded;
   23. lower-case secrets are not upper-cased;
   24. `validateCustom` does not trim the passcode;
   25. a passcode of the wrong length throws a new `OtpException` with the text of `ERR_VALIDATE_INPUT_INVALID_LENGTH`
       instead of that shared instance;
   26. secrets are upper-cased with Java's `String.toUpperCase` (which may turn one character into several) instead of
       Go's one-to-one `strings.ToUpper`;
   27. the passcode is trimmed with Java's `String.trim()` instead of Go's `strings.TrimSpace`;
   28. the secret is trimmed with Java's `String.strip()` instead of Go's `strings.TrimSpace`;
   29. `Base32.decode` and `decodeNoPadding` no longer skip carriage returns (Go skips `\r` and `\n`);
   30. `Base32.decodeNoPadding` drops trailing `=` instead of rejecting it;
   31. `Base32.decode` accepts padding after 6 characters of a block;
   32. `Base32.encode` leaves out the `=` padding;
   33. a block cut short inside its padding reports the offset of the last byte instead of the input length;
   Variants of area `generate_reader`:
   34. an empty random reader reports `unexpected EOF` instead of `EOF`;
   35. `Hotp.generate` accepts an empty issuer;
   36. `Hotp.generate` reads 20 secret bytes when the secret size is unset;
   37. `Totp.generate` reads 10 secret bytes when the secret size is unset;
   38. `Totp.generate` ignores a one-byte `secret(byte[])` and reads the reader instead;
   39. a reader `IOException` message gets a `read: ` prefix;
   40. a reader that returns fewer bytes than asked is treated as ended;
   41. the generated query writes `/`, `;` and `,` unescaped;
   42. the generated URL writes `%XX` escapes with lower-case hex digits;
   43. the generated query keeps its keys unsorted (in the order they were set);
   44. `Totp.generate` throws a new `OtpException` with the text of `ERR_GENERATE_MISSING_ACCOUNT_NAME` instead of
       that shared instance;
   45. `Hotp.generate` accepts an empty account name;
   46. the generated URL escapes `@` as `%40`;
   47. `Totp.generate` writes a period of 60 when the period is unset;
   Variants of area `key_accessors`:
   48. `issuer()` never falls back to the label before `:`;
   49. `Key.fromUrl` does not trim the input;
   50. `digits()` truncates the parsed value to 32 bits;
   51. `algorithm()` matches the parameter case-sensitively;
   52. `encoder()` matches the parameter case-sensitively;
   53. `accountName()` is empty when the label has no `:`;
   54. the label drops every leading `/` instead of one;
   55. `accountName()` splits the label at its last `:` instead of its first;
   56. `issuer()` takes the label up to its last `:` instead of its first;
   57. `period()` and `digits()` accept a leading `+` (as Java's `Long.parseUnsignedLong` does);
   58. `period()` and `digits()` read a value just above 2^64 - 1 as 2^64 - 1 instead of rejecting it;
   59. a repeated query parameter gives its last value instead of its first;
   60. a `+` in a query value stays `+` instead of becoming a space;
   61. a query pair containing `;` is cut at the `;` instead of being dropped;
   62. `Key.fromUrl` trims with Java's `String.strip()` instead of Go's `strings.TrimSpace`;
   63. `encoder()` accepts any value that starts with `steam`;
   64. `issuer()` returns an empty `issuer` query value instead of falling back to the label;
   65. `algorithm()` gives `SHA256` for an unknown value;
   66. `period()` and `digits()` reject a value with a leading zero;
   Variants of area `qr_image`:
   67. `image()` gives light pixels the gray sample 0xFEFE instead of 0xFFFF;
   68. `image()` returns an 8-bit gray image (`TYPE_BYTE_GRAY`);
   69. `image()` rounds the left margin up instead of down;
   70. `image()` scales by the width alone, ignoring a smaller height;
   71. the too-small error names the requested size instead of the symbol's size;
   72. `image()` rounds the top margin up instead of down;
   Variants of area `url_errors_quoting`:
   73. `Key.fromUrl` accepts the DEL character (0x7F);
   74. error quoting escapes every non-ASCII character, printable or not;
   75. error quoting writes `\x` escapes with upper-case hex digits;
   76. error quoting writes DEL as `\u007f` instead of `\x7f`;
   77. a URL without a scheme whose first path segment contains `:` is accepted;
   78. userinfo with characters Go rejects is accepted;
   Variants of area `ip_literals`:
   79. a host with `[` after its first character is no longer rejected as an invalid IP literal when it also holds
       `]`;
   80. a bracketed IPv4 address is accepted;
   81. IPv4 fields after the first may have a leading zero;
   82. an IPv6 group of 5 hex digits is reported by its value instead of by its length;
   83. an empty IPv6 zone is accepted;
   84. an embedded IPv4 address of three fields is accepted;
   85. an IPv4 field of 256 is accepted;
   Variants of area `url_accessors`:
   86. `type()` lower-cases the host;
   87. `url()` writes the leading encoded slash as `%2F` only before three or more slashes;
   88. `url()` leaves out an empty userinfo (the `@` of `otpauth://@host/...`);
   89. `url()` leaves out a `?` that has no query after it;
   90. `type()` leaves out the port;
   91. `url()` leaves out the fragment.
3. Other test classes are welcome; they must pass under `mvn -o test` and are not run against the reference.

**6. Code and process expectations (judged).**

- No exception is swallowed silently (the `validate` shortcuts above are the documented exception); no debugging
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

Not graded: MD5 code generation (Go panics for some codes), TOTP times before 1970 and digit counts outside 1 to 10
(platform-defined in Go), and the accessor values of URLs whose percent escapes decode to bytes that are not UTF-8 (a
Java `String` cannot hold them; the error texts of such URLs are graded).

## Scoring

Independent checks grade 1 behaviour group, and every check in it must pass: the behaviour score is 1 when all of
them pass and 0 otherwise. The group covers the repository (build, own suite, pom, `.travis.yml`, layout and no Go
file, section 1), the 18 ported tests by name (5.1), your four test classes passing on the reference and catching
every one of the 91 variants of 5.2, HOTP and TOTP codes and validation (TOTP periods of 2^63 and more and the skew
window included), generated keys and URLs, `Algorithm.hash()`, random reader errors (3.5), secrets, passcodes and both
base32 decoders (3.3), Key accessors on well-formed URLs, numeric parameters (3.2) and whitespace (3.4), every kind of
`Key.fromUrl` result (3.1: malformed URLs and their reasons, bracketed IP-literal hosts and their exact error text,
the quoting in URL errors, the accessor, query, `type()` and `url()` values of accepted URLs with lenient forms and
encoded-slash paths included), QR image scaling, placement and errors and QR symbols pixel by pixel in every mode
(3.6), and the example CLI with its PNG (section 4). A build that fails offline, or checks that do not compile against
your API, fail the group.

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
