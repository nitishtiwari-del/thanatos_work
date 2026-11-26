# otp

HOTP (RFC 4226) and TOTP (RFC 6238) one time passcodes, Google Authenticator compatible. The
library was a Go library (`github.com/pquerna/otp`) and is now a Java 17 library built with Maven;
it keeps the behaviour of the Go original, down to its error messages and the bytes of the URLs
and QR codes it produces.

## Layout

- `src/main/java/com/github/pquerna/otp/` — `Key`, `Digits`, `Algorithm`, `Encoder`,
  `OtpException`.
- `.../otp/hotp/Hotp.java`, `.../otp/totp/Totp.java` — the passcodes and the key generators.
- `.../otp/internal/` — the behaviour the Go code got from its standard library and from the
  boombuler barcode module. Nothing here is part of the API:
  - `GoString` — Go strings are byte strings, so these helpers work on a *byte string*: a Java
    string with one character per byte of the Go string. `fromText`/`toText` convert.
    `trimSpace`, `toUpper` and `toLower` follow Go rather than Java (Go trims the white space of
    Unicode, which is not what `String.strip` removes, and maps case rune by rune).
  - `GoUrl`, `GoNetip`, `GoQuote`, `GoPrintable`, `GoNumbers` — `net/url`, `net/netip`,
    `strconv.Quote` with Go's own table of printable runes, and the parts of `strconv` and `fmt`
    the library leans on.
  - `Base32` — `encoding/base32`, with Go's bytes, error texts and offsets.
  - `QrEncoder`, `QrCode` — the QR encoder of the boombuler module at level M in its automatic
    mode, and the scaling of `barcode.Scale`. ZXing supplies the tables of the standard and the
    Reed-Solomon arithmetic; everything else is the behaviour of boombuler, including its numeric
    mode (which parses groups of digits with Go's `strconv.Atoi`, so `"+12"` is a number) and its
    mask penalty, which counts a position detection pattern once for every side that has a quiet
    zone next to it.
- `src/test/java/com/github/pquerna/otp/` — the tests of the Go library, ported one for one:
  `KeyTest`, `hotp/HotpTest`, `totp/TotpTest`, `interop/TwoFactorInteropTest`, plus
  `example/ExampleTest`. They use only the public API, the JDK, JUnit Jupiter, ZXing and
  java-otp, so they can be run against any implementation of the same API.

## Building

Maven runs against the local repository in `/opt/m2/repository`, offline:

```sh
export PATH=/opt/java/openjdk/bin:$PATH
mvn -o -B package
mvn -o -B test
```

## Checking against the Go original

This environment carries the original Go library as `/opt/otp-reference/otp-reference`, behind a
JSON protocol (one request per line of standard input, one answer per line of standard output).
It is handy for comparing a change against the original, and it is a development tool only:
neither the library nor its tests use it.

## Gotchas worth remembering

- Go measures strings in bytes: the length of a passcode, the padding of a secret and the offsets
  in base32 errors all count bytes, not characters.
- `strconv.ParseUint` rejects a sign, so `digits=+5` falls back to the default.
- `url.Parse` lower cases the scheme but not the host, so `Key.type()` keeps the case it was
  given.
- A bracketed host has to be an IPv6 address: `[1.2.3.4]` is an `invalid IP-literal`.
- `Digits.format` builds a `%0<n>d` format string, so a negative number of digits turns into the
  left-justify flag and a very large one makes `fmt` give up with `%!(NOVERB)`.
