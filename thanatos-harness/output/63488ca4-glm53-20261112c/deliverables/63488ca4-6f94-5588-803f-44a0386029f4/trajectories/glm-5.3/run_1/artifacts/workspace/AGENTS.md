# Migration notes: dotenv-java 3.2.0 -> Node.js package (ESM, no deps)

This repository is being migrated from a Java 11 Maven library to a dependency-free
Node.js 22 ES-module package that must behave **exactly** like the original on
Temurin 11 under a UTF-8 locale. Keep the facts below in mind for every change.

## JDK semantics that the port must reproduce

- `String.trim()` trims code units `<= ' '` (0x00..0x20) from both ends (NOT Unicode whitespace).
- Java regex `\s` = `[ \t\n\x0B\f\r]` (ASCII only); `\w` = `[A-Za-z_0-9]` (ASCII only).
- `Pattern.matcher(s).matches()` must match the ENTIRE string. `$` also matches just
  before a *final* line terminator at the end of the input (`\n \r \r\n \u0085 \u2028 \u2029`).
- `String.toLowerCase()` (root locale): per-code-point simple mapping + U+0130 -> `i`+U+0307.
- `Files.readAllLines(path)` (UTF-8): BufferedReader semantics — a line ends at `\n`, `\r`
  or `\r\n`; BOM is kept as U+FEFF; malformed/truncated/overlong/surrogate UTF-8 throws
  `java.nio.charset.MalformedInputException: Input length = N` where N is the JDK UTF-8
  decoder's malformed length for the first bad sequence. Wrapped by DotenvParser into
  `DotenvException` with the IOException's `toString()` as message.
- `Scanner(InputStream, "utf-8")` (classpath resource): `hasNext()` is true while a
  `javaWhitespace` token remains; `nextLine()` ends at `\n`, `\r`, `\r\n`, `\u0085`,
  `\u2028`, `\u2029` (NOT just CR/LF).
- `java.io.InputStreamReader` defaults to REPORT for malformed input, so a Scanner read that
  runs into bytes that are not valid UTF-8 *fails*. `Scanner.hasNext()` cannot throw a checked
  exception (`Scanner.ioException()` exists for it), so the error is swallowed and the source is
  treated as closed: the characters the failing read had already decoded are lost and the lines
  end with those the reads before it delivered. `jdk-lines.js` models the pipeline (1024-char
  scanner buffer reads fed by the decoder); a small resource yields NO lines and NO error.
- `java.util.Scanner` (classpath path) is read like the original reads a classpath resource.
- `Paths.get(String)`: `InvalidPathException` (name "InvalidPathException") for NUL bytes or
  unpaired surrogates; `toString()`/`Path` text must match java.nio.file Unix semantics.
  NUL message: `Nul character not allowed at index I: <input>` (char index); unpaired surrogate:
  `Input length = 1: <input>` (the UTF-8 encoder's malformed length, no index).
- `URI.create(s)` -> `IllegalArgumentException` whose message is the `URISyntaxException`
  message: `<reason>[ at index N]: <input>`; `Paths.get(URI)` -> default file provider only:
  `FileSystemNotFoundException("Provider \"<scheme>\" not installed")`, and
  `IllegalArgumentException` from `UnixUriUtils.fromUri` for opaque URIs, fragments, queries,
  missing/relative paths, and *any* non-empty authority component (`URI has an authority
  component`); an empty authority parses as absent, so `file:///x` still works.
- `java.net.URI` decodes percent escapes with the UTF-8 REPLACE action, so an escape that decodes
  to bytes that are not valid UTF-8 becomes U+FFFD (not an error).
- `DotenvException` gets `getSuppressed()`; missing file: message is
  `Could not find <location> on the classpath` plus a suppressed DotenvException
  `Could not find <path> on the file system (working directory: <cwd>)`.
- Resource roots (item 3 of the task): registered roots in registration order, then the
  `DOTENV_CLASSPATH` env var split on `:` (empty entries dropped), read when a file is loaded;
  the name has one leading `/` dropped; found only as a regular readable file.

## Layout

- `src/main/js/dotenv.js` — package entry (exports). `src/main/js/internal/*.js` — JDK parity
  helpers (trim/substring, regex char classes, UTF-8 decoder, line splitting, path text,
  URI parsing, JDK exception classes). No Java, no Maven anywhere.
- `test/basic.test.js` (18 tests of `BasicTests`), `test/dotenv.test.js` (9 of `DotenvTests`),
  each named exactly as its JUnit method, `node:test` top-level tests.
- Fixtures stay in `src/test/resources` (they are read from disk and via resource roots).
- `package.json` at repo root, `"type": "module"`, `exports["."]` = entry, no dependencies.

## Things that must never come back

`*.java`, `*.class`, `*.jar`, `pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, Gradle. The words
`mvn mvnw maven gradle setup-java java-version temurin openjdk jdk jacoco checkstyle
pre-commit-java JAVA_HOME pom.xml javadoc sonatype` must not appear (case-insensitively)
in `.github/workflows/*.yml`, `.github/dependabot.yml`, `.pre-commit-config.yaml`,
`CONTRIBUTING.md`.
