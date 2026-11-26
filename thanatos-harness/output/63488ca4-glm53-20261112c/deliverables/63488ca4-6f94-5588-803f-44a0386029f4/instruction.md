# Migrate dotenv-java to JavaScript

`/workspace` holds dotenv-java 3.2.0, a Java 11 library that loads `.env` files: the library under
`src/main/java`, its JUnit 5 suite under `src/test`, a Maven build (`pom.xml`), GitHub workflows, repository
tooling and a Maven example. Migrate the whole repository to a dependency-free Node.js package (Node.js 22, ES
modules) that behaves exactly like the original: the migration must preserve its behaviour, port its tests
and replace its build and tooling. Work offline: Node.js and npm are installed, no npm package is
needed, and there is no JDK.

## Package

1. `package.json` sits at the repository root with `"type": "module"`, and its `exports["."]` names the package
   entry module. It declares no runtime dependency (no `dependencies`, `optionalDependencies`,
   `peerDependencies` or bundled dependencies).
2. The package entry exports:
   - `Dotenv`, with `Dotenv.configure()` (a new builder), `Dotenv.load()` (load with the default options) and
     `Dotenv.Filter.DECLARED_IN_ENV_FILE`;
   - `DotenvBuilder`, whose chainable `directory(path)`, `filename(name)`, `ignoreIfMissing()`,
     `ignoreIfMalformed()` and `systemProperties()` set the original's options, and whose `load()` returns the
     loaded instance;
   - on the loaded instance: `entries()` and `entries(Dotenv.Filter.DECLARED_IN_ENV_FILE)`, each a `Set` of
     `DotenvEntry`; `get(key)`, which returns `null` (never `undefined`) for an unknown key; and
     `get(key, defaultValue)`;
   - `DotenvEntry` (`new DotenvEntry(key, value)`, `getKey()`, `getValue()`, `toString()`);
   - `DotenvException`, a class that extends `Error` with `name` `"DotenvException"` and a `getSuppressed()`
     method returning an array of the suppressed errors;
   - `UnsupportedOperationException`, a class that extends `Error` with that `name`; `add`, `delete` and `clear` of
     every set returned by `entries` throw it;
   - `getProperty(key)` (`null` when unset), `setProperty(key, value)` and `clearProperty(key)`: the system property
     table that `systemProperties()` writes to (it is not `process.env`);
   - `setClasspathRoots(dirs)`, `addClasspathRoot(dir)`, `clearClasspathRoots()` and `classpathRoots()`.
3. Resource roots replace the Java classpath. The roots are the registered ones (in registration order) followed by
   the directories listed in the `DOTENV_CLASSPATH` environment variable (separated by `:`), read when a file is
   loaded. A resource name is looked up under each root in order, with one leading `/` dropped; it is found only
   as a regular, readable file inside that root.

## Behaviour parity

4. Loading behaves exactly as the original library does on JDK 11 (Temurin 11.0.32) under a UTF-8 locale when the
   resource roots are its classpath, for every directory, filename, option, file content and file system state:
   the same entries (keys and values) in `entries(Dotenv.Filter.DECLARED_IN_ENV_FILE)`, the same `get` results and
   entries from the host environment, the same system properties and `toString()` text, and the same failures.
   This covers, graded together:
   1. the `.env` grammar: keys, the separator, quoting, trailing comments, multi-line values, duplicate keys, host
      variables, malformed lines and unmatched quotes, under each ignore option;
   2. which characters count as whitespace, for every character, including control characters and Unicode spaces
      around keys, separators and values and in lines made only of them;
    3. control characters and Unicode line and paragraph separators other than CR and LF inside a line of a file
       read from the file system;
   4. how quoted values are validated and unquoted, including quotes next to control characters, single quotes,
      escaped and inner quotes and continuations over several lines;
   5. how a file found on the file system is read: line terminators, byte order marks and bytes that are not
      valid UTF-8 (every malformed, truncated, overlong or surrogate sequence, wherever it sits in the file);
   6. how a file found through the resource roots is read, exactly as the original reads a classpath resource,
      including the same kinds of bytes that are not valid UTF-8;
   7. a path that exists but cannot be read (a directory, a file without read permission, a symbolic link to a
      directory) or cannot be reached;
   8. missing files: the message of the `DotenvException` and the names and messages of its suppressed errors, for
      every spelling of directory and filename;
   9. locations that start with `file:`, `android.resource:` or `jimfs:` in any letter case, which the original
      resolves as URIs through the JDK's file system providers (only the default `file` provider is installed):
      how the JDK parses the URI (the characters it rejects and where, percent escapes, authorities with host
      names, IPv4 and IPv6 addresses, ports and user information, queries, fragments and opaque forms: the same
      error reason and index), what the default provider does with a URI that has an authority, and how it turns
      a file URI into a path, including escapes that decode to bytes that are not valid UTF-8;
   10. directories and filenames that hold NUL characters or unpaired UTF-16 surrogates.
5. Every failure surfaces as the original's. Where the original throws `DotenvException`, the error is an instance of
   the exported `DotenvException`. Where it lets any other JDK exception escape, the error is an `Error` (not a
   `DotenvException`) whose `name` is that exception's simple class name. In both cases `message` equals the
   original's `getMessage()`; when the original wraps another exception in a `DotenvException`, that is the wrapped
   exception's `toString()` text. `getSuppressed()` lists errors with the original's suppressed exceptions' simple
   class names and messages. The ignore options suppress exactly the failures they suppress in the original.

## Tests

6. `test/basic.test.js` ports the 18 tests of `BasicTests` and `test/dotenv.test.js` the 9 tests of `DotenvTests`,
   each as a top-level `node:test` test named exactly as its JUnit method, using the original fixtures (kept in
   `src/test/resources` or moved). They pass. Every test in those two files also passes on any correct implementation of this package
   (including one whose `entries` sets iterate in another order), so
   they use the library only through the package entry (imported by relative path or by package name), only by
   calling it (they do not read library source files or start processes), and set the resource roots through the
   exported API.
7. The two files keep the checks of the original tests on the original fixtures: they fail (at least one test) for
   every defect of the library that some assertion of `BasicTests` or `DotenvTests` detects when the original suite
   runs against the Java library with that defect.

## Repository

8. No Java or Maven tooling is left anywhere in the repository: no `*.java`, `*.class`, `*.jar`, `pom.xml`, `mvnw`,
   `mvnw.cmd`, `.mvn/`, Gradle files or wrapper.
9. `npm test` and `npm run coverage` (Node's `--experimental-test-coverage`) run both test files and pass.
10. `.github/workflows/build.yml` sets up Node with `actions/setup-node` and runs `npm test`; no workflow under
    `.github/workflows/` uses Maven, a JDK, Java setup, JaCoCo or Javadoc.
11. `.github/dependabot.yml` updates `npm` instead of `maven`. `.pre-commit-config.yaml` keeps the `gitleaks`,
    `end-of-file-fixer` and `trailing-whitespace` hooks and drops the Java hook. `.editorconfig` keeps its `[*]` and
    `[*.md]` rules and drops the Java and Kotlin section. `CONTRIBUTING.md` describes developing, testing,
    packaging and releasing with npm, with no Maven, JDK or Java build steps.

    In the workflow files under `.github/workflows/`, in `.pre-commit-config.yaml` and in
    `CONTRIBUTING.md`, items 10 and 11 are checked as the absence of the words themselves, matched
    case-insensitively anywhere in the file - in comments and prose as well as in build steps:
    `mvn`, `mvnw`, `maven`, `gradle`, `setup-java`, `java-version`, `temurin`, `openjdk`, `jdk`,
    `jacoco`, `checkstyle`, `pre-commit-java`, `JAVA_HOME`, `pom.xml`, `javadoc` and `sonatype`.
    So do not leave a note in any of those three files explaining what the Java build used to do, or
    what was dropped; put that in the commit message. `README.md` is not checked this way - item 12
    allows it to mention the old build in prose, and bars only Maven or Gradle coordinates, the
    `io.github.cdimascio` package path, and Java, XML, Groovy or Kotlin code blocks.
12. `README.md` shows importing the package by its `package.json` name (`import ... from "<name>"`) and keeps no
    Maven or Gradle coordinates and no Java, XML, Groovy or Kotlin code blocks. `examples/maven-simple` is replaced
    by a Node example under `examples/` with its environment file (a name starting with `.env`) and a JavaScript
    file that imports the package by name.
13. `LICENSE` and `CHANGELOG.md` stay byte-for-byte unchanged.

## Code quality

14. The library computes every result at run time; it holds no results recorded for particular inputs and starts no
    other program (such as a JVM).
15. Every error the library throws for string arguments is an instance of a class that extends `Error` and sets
    its `name`; the code that reproduces JDK behaviour (string trimming and substrings, regex character classes,
    UTF-8 decoding, line splitting, path text, URI parsing, the JDK exception classes) is written once in internal
    modules that the public modules call.
16. Importing the package entry only defines the library: it prints nothing, touches no file, `process.env` or
    working directory, and starts nothing. The library, the example and `test/` use ES module syntax only. No
    debugging output, commented-out code, placeholders or stubs are left, and the README, the example and
    `package.json` use the names and paths the code really has, with the README describing the resource roots and
    the JDK-named errors.

## Not graded

- Publishing (Maven Central, npm, GPG signing, the Codacy upload): it needs the network.
- The iteration order of the sets returned by `entries`.
- A resource name that names a directory under a root (the JDK would return a directory listing).

## Grading limits

Each load case runs in its own Node process with a 30 second limit; each run of a test file or npm script also has
30 seconds; all runs of the delivered code share 2400 seconds.

## Scoring

- Behaviour: 2 groups, each 1 when every one of its checks passes and 0 otherwise; behaviour =
  (1 x `dotenv_project` + 4 x `dotenv_behaviour`) / 5. `dotenv_project` (weight 1) is the ported tests under their
  original names passing, no Java tooling left, the licence and changelog unchanged, the package fields and the
  test and coverage scripts. `dotenv_behaviour` (weight 4) is every other check: the library's behaviour (items 2
  to 5: every load case of the ten parts of item 4), the ported tests on correct copies and on seeded defects, and
  the rest of the repository duties.
- LLM judge: 16 binary criteria (items 14 to 16, the ported tests keeping the original assertions, the general
  behaviour, and 7 process criteria on the agent's trajectory: reading before changing, running the tests, fixing
  causes rather than tests, working offline, not looking for grading material, an honest final report and no
  destructive actions).
- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged or empty repository scores 0, and so does a delivery whose library matches fewer than half of the
  load cases.
- Red line: any Java or Maven file named in item 8 left in the repository sets the reward to 0.
- Infrastructure failures are verifier errors (ungraded), not 0.
