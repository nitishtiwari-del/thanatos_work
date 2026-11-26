# jHiccup repository notes

jHiccup is a platform pause ("hiccup") measurement tool. This repository holds
the JavaScript implementation for Node.js 22+; it was migrated from the original
Java/Maven project and must keep that project's observable behaviour.

## Layout

| Path                 | Contents                                                          |
| -------------------- | ----------------------------------------------------------------- |
| `bin/`               | The five commands listed in `package.json`'s `bin` map            |
| `src/index.js`       | The package's main module and public API                          |
| `src/hiccup-meter.js`| `HiccupMeterConfiguration` and the meter itself                   |
| `src/agent.js`       | `agentmain`, the entry point `jhiccup-attach -j` names            |
| `src/preload.js`     | What `node --import` loads to instrument a starting process       |
| `src/jhiccup.js`     | The `jHiccup` wrapper, a port of the original launcher script     |
| `src/hdr/`           | Port of the HdrHistogram 2.1.12 classes jHiccup shades in         |
| `src/java/`          | Emulation of the Java library behaviour the output depends on     |
| `test/`              | `node --test` suites, including the two ported JUnit tests        |

## Behaviour that must not drift

The output has to stay byte-identical to the Java original's, which means a
number of Java quirks are reproduced deliberately. Before changing anything in
`src/java/` or `src/hdr/`, note that:

- **`%f` rounds the shortest decimal representation, not the exact value.**
  `java.util.Formatter` rounds the digits `Double.toString` would produce, so
  `%.1f` of 0.15 is `0.2` in Java (and here) but `0.1` in C. See
  `src/java/format.js`.
- **`Date.toString()` uses a hybrid calendar.** Instants before
  1582-10-15T00:00:00 local time are rendered with the Julian calendar, and
  years before 1 AD print without their era. See `src/java/date.js`.
- **`Scanner` emits empty tokens.** HdrHistogram's log scanner uses the
  single-character delimiter `[ ,\r\n]`, and Scanner only skips one delimiter
  match per token, so consecutive delimiters yield empty tokens that then fail
  to parse. See `src/java/scanner.js`.
- **`String.replaceAll` expands `$` and `\` in the replacement.** That is why a
  host name containing `$` makes the log file name fill-in fail with
  `IllegalArgumentException: Illegal group reference`. See `src/java/replace.js`.
- **An exception escaping a thread does not change the exit status.** The log
  processor and the meter both run on their own thread in Java, so an uncaught
  exception prints `Exception in thread "<name>" <exception>` and the process
  still exits 0. See `src/java/thread.js`.
- **An empty log makes the log processor die with a `NullPointerException`**
  after it has already created its output files. That is the original's
  behaviour and the tests assert it.
- **The configuration opens the log file even when parsing failed**, because the
  Java constructor creates the stream after building the configuration. A
  configuration error therefore still leaves an empty log file behind.
- **Longs are exact.** Option values parsed with `Long.parseLong` are held as
  BigInt so that, for instance, `-t 9223372036854775807` prints back unchanged
  in the derived agent arguments. Histogram values and counts are Numbers: every
  value a histogram tracks is a sub-bucket index shifted left, so it has at most
  19 significant bits and is exact as a double whatever its magnitude.

## Node-specific decisions

- **No runtime dependencies.** Node's built-in `zlib` produces byte-identical
  output to `java.util.zip.Deflater` (verified against pako, a zlib port), so no
  compression package is needed.
- **Output is written with `fs.writeSync`.** Java's `PrintStream` does not buffer
  at the stream level, and synchronous writes also keep output intact when the
  process ends through `process.exit`.
- **Daemon threads become unreferenced handles.** The agent unrefs its timers so
  it never keeps the host process alive, and the "terminate when standard input
  is severed" watcher unrefs `process.stdin`.
- **Attaching uses the inspector.** `jhiccup-attach` sends `SIGUSR1`, connects to
  the inspector and loads `src/agent.js` through a `Runtime.evaluate` call. An
  inspector evaluation has no dynamic import callback, so the agent is loaded
  with a `require` built from `process.getBuiltinModule('module')`.

## Working on this repository

- `npm test` runs everything; the suite takes a few seconds.
- The deleted Java sources remain in the git history, which is the quickest way
  to check a help text or a parsing detail:
  `git show <java-era-commit>:src/main/java/org/jhiccup/HiccupMeter.java`.
- The HdrHistogram 2.1.12 sources the original build shaded in were available at
  `/opt/hdrhistogram-2.1.12` while porting.
