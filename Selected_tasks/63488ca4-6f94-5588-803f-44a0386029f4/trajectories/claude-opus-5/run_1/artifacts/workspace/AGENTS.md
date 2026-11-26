# dotenv-java (Node.js)

A dependency-free Node.js (>=22, ES modules) port of the Java dotenv library,
version 3.2.0. The port must behave exactly like the Java library does on JDK 11
under a UTF-8 locale, including its failures.

## Layout

- `index.js` — package entry, named in `exports["."]`; re-exports the public API.
- `src/dotenv.js`, `src/dotenv-builder.js`, `src/dotenv-entry.js`,
  `src/dotenv-exception.js` — the public classes (`Dotenv.configure()`,
  `Dotenv.load()`, `Dotenv.Filter.DECLARED_IN_ENV_FILE`, the builder options, the
  loaded instance with `entries`/`get`).
- `src/system.js` — `java.lang.System`: the library's own system property table
  (`getProperty`/`setProperty`/`clearProperty`, never `process.env`) and read
  access to the host environment.
- `src/classpath.js` — the resource roots that replace the Java classpath:
  registered roots first, then `DOTENV_CLASSPATH` (`:` separated), read at load.
- `src/internal/dotenv-parser.js`, `src/internal/dotenv-reader.js`,
  `src/internal/classpath-helper.js` — ports of the Java internals, line for line.
- `src/internal/jdk/*` — the JDK behaviour each public module relies on, written
  once: `strings.js` (`trim`, `substring` bounds, `Character` predicates, Java's
  `$`, `Integer.parseInt`), `regex.js` (Java's `\s`, `\w`, `.`), `charset.js`
  (the `sun.nio.cs.UTF_8` coder), `lines.js` (`BufferedReader.readLine` vs
  `Scanner`), `exceptions.js` (the JDK throwables), `collections.js`,
  `paths.js` (`UnixPath`, `Paths.get`), `uri.js` (`java.net.URI`), `files.js`.
- `test/basic.test.js`, `test/dotenv.test.js` — the ported JUnit suites, each
  test named after its JUnit method; fixtures stay in `src/test/resources`.

## Behaviour notes (hard-won)

- Failures: where Java throws `DotenvException` the error is a `DotenvException`;
  where another JDK exception escapes, the error's `name` is that exception's
  simple name and its `message` is Java's `getMessage()`. A `DotenvException`
  wrapping a cause carries the cause's `toString()` text, so every JDK error also
  knows its fully qualified class name (`javaClassName`).
- `ignoreIfMissing` only swallows the "could not find" `DotenvException`; an
  `IOException` (unreadable file, directory, malformed UTF-8) is always wrapped
  and thrown.
- Java's regex `$` matches before a final line terminator, which
  `DotenvReader`'s `replaceFirst("\\.env$", "")` depends on; `matches()` then
  still requires the whole input, so `^...$` patterns map to JavaScript directly.
- JavaScript drops a capture group whose single iteration is empty, while Java
  records the empty match: the value group of the entry regex therefore stands
  for `""` when JavaScript reports it as absent.
- File system reads decode UTF-8 strictly (`MalformedInputException: Input
  length = N`) and break lines on LF/CR/CRLF only. Resource reads decode with
  U+FFFD, break lines on U+0085/U+2028/U+2029 too, and stop once the rest of the
  file holds nothing but `Character.isWhitespace` code units.
- The JDK's UTF-8 decoder consumes a different number of bytes per malformed
  sequence than WHATWG does (e.g. a UTF-8 encoded surrogate is one error of
  three bytes), hence the hand-written decoder.
- A path is bytes: `Paths.get(String)` collapses duplicate and trailing slashes
  and rejects NUL; a `file:` URI is percent decoded byte by byte (`(byte) c`
  truncates), and those bytes reach system calls as a C string, so they stop at
  the first NUL.
- Reading a directory fails as `java.io.IOException: Is a directory`, without the
  path; a failure to open carries the path.

## Workflow

- `npm test` and `npm run coverage` (no dependencies to install).
- Fixtures are reached through `setClasspathRoots(["src/test/resources"])`, and
  the tests `chdir` to the repository root first.
- No Java or Maven tooling may come back: no `*.java`, `*.class`, `*.jar`,
  `pom.xml`, wrappers or Gradle files.
