# Migrate jHiccup from Java to JavaScript

`/workspace` holds jHiccup 2.0.11-SNAPSHOT, a Java 7 tool (Maven build, HdrHistogram 2.1.12 shaded into
`jHiccup.jar`, two bash launchers) that measures platform pauses ("hiccups") and logs them as HdrHistogram interval
logs, plus the HdrHistogram log processor it ships. Rewrite the whole repository as a JavaScript package for
Node.js 22 (installed in the image) that behaves exactly like the original, then remove the Java project.

There is no JDK and no network. The offline npm cache (already configured) holds only pako 1.0.11,
hdr-histogram-js 3.0.1, base64-js 1.5.1 and @assemblyscript/loader 0.19.23. The HdrHistogram 2.1.12 Java sources
that the original build bundles are in `/opt/hdrhistogram-2.1.12` (read only).

"The original" below means the repository in `/workspace` built with its `pom.xml` and run on JDK 8 (OpenJDK
1.8.0) with `TZ=UTC`, the `en_US` locale and UTF-8 file and console encoding; every command is graded under the
same `TZ`, locale and encoding.

## Package and commands

- `package.json` at the repository root: `"name": "jhiccup"`, `"version": "2.0.11-SNAPSHOT"`, a `"test"` script
  that runs `node --test`, and a `"bin"` map with five commands, each a file of the repository that starts with
  `#!/usr/bin/env node`:
  - `jhiccup-meter`: the original's `org.jhiccup.HiccupMeter`;
  - `jhiccup-attach`: `org.jhiccup.HiccupMeterAttacher`;
  - `jhiccup-idle`: `org.jhiccup.Idle`;
  - `jhiccup-log-processor`: the HdrHistogram 2.1.12 `HistogramLogProcessor` that the original's
    `jHiccupLogProcessor` script runs;
  - `jHiccup`: the wrapper the original's `jHiccup` script is.
- Commands are graded as `node <bin file> <arguments>` after the dependencies `package.json` declares are installed
  from the offline cache (`npm ci` when `package-lock.json` exists, else `npm install`), so a dependency can only be
  one of the four cached packages.
- `src/index.js` is the package's main module. It exports `HiccupMeterConfiguration`:
  `new HiccupMeterConfiguration(args, defaultLogFileName)` parses an argument array as the Java constructor does,
  including what it writes to standard error, and exposes the Java field `error`.
- The agent: `node --import <repository>/src/preload.js <script> ...` starts jHiccup inside that Node.js process with
  the HiccupMeter options taken from the environment variable `JHICCUP_AGENT_ARGS`. `src/agent.js` exports
  `agentmain(argsString)`, which starts it in the process it is called in; `jhiccup-attach -j` names this file.

## Required behavior

1. **Same results as the original.** For every command line and input, `jhiccup-meter`, `jhiccup-attach`,
   `jhiccup-idle` and `jhiccup-log-processor` write the same standard output, the same standard error and the same
   files (same bytes) as the original class, and exit with the same status. Where the original prints a Java
   exception, print the same text (for an uncaught exception, the line `Exception in thread "<name>" <exception>`;
   the stack frame lines after it, the ones starting with a tab and `at `, are not compared). The exceptions to
   this rule are only the ones items 9 to 11 state, live sampling data, and the time inside the
   `#[Data read from input file "<name>" at <time>]` comment, which must still be written as
   `java.util.Date.toString()` writes the current time.
2. **Command-line errors.** For every invalid `jhiccup-meter` command line (unknown or misplaced option, missing
   value, value its option's parser rejects, `-p` given to the meter, a negative resolution, a histogram that cannot
   be created for the given options, an input or log file that cannot be opened), standard error is byte-identical to
   the original's (the exception exactly as JDK 8's `toString()` writes it, and the original's help text), standard
   output is the same, and the exit status is the same.
3. **Number parsing and printing.** Every numeric option value is accepted or rejected, and takes its value,
   exactly as the original's parsing of that option does on JDK 8: the same set of accepted strings and the same
   value for each. Numbers in the arguments the original derives from its options are printed as Java prints that
   value. Graded through
   `jhiccup-attach -v -p <pid> -j <file> <options>`: the line
   `Attaching to process <pid> and launching jHiccup agent from jar <file> with args: <agent args>` on standard
   output (nothing for a rejected value) and the exit status, here with a pid that has no process, so the attach
   itself fails (exit status 1).
4. **Interval log text.** With `-f`, `jhiccup-meter` writes the interval log byte for byte as the original: comment
   lines, legend, and each interval line's start, length and maximum written as HdrHistogram 2.1.12's
   `HistogramLogWriter` writes them through `java.util.Formatter`.
5. **Compressed histograms.** The fourth field of every interval line is the same base64 text as the original's:
   the HdrHistogram 2.1.12 V2 compressed encoding of that interval's histogram, compressed as the original's log
   writer compresses it with `java.util.zip.Deflater` and encoded as `java.util.Base64` encodes it.
6. **Reading the input file.** The `-f` file is read as the original reads it with `java.util.Scanner` (default
   delimiter, `en_US` locale): the same tokens are accepted as numbers with the same values (including the
   locale's number forms), input ends at the same point, and the original's casts and arithmetic decide what is
   recorded, so the same intervals are logged with the same histogram contents.
7. **Log processor output.** For every option set of HistogramLogProcessor 2.1.12 (`-csv`, `-start`, `-end`,
   `-tag`, `-listtags`, `-mwp`, `-mwpl`, `-outputValueUnitRatio`, `-percentilesOutputTicksPerHalf`,
   `-correctLogWithKnownCoordinatedOmission`, `-o`, input from `-i` or standard input), `jhiccup-log-processor`
   writes the same standard output and the same `<out>`, `<out>.hgrm` and `<out>.mwp` files as the original, reading
   logs as its `HistogramLogReader` reads them.
8. **Log processor errors.** For invalid options and for malformed logs (bad numbers, bad or truncated payloads,
   missing fields, blank and comment lines in unusual places), `jhiccup-log-processor` writes the same standard
   error (including the original's line number in `Log file parsing error at line number <n>`), the same standard
   output and files, and exits with the same status.
9. **Live meter.** Without `-f`, `jhiccup-meter -l <log>` writes `#[Logged with jHiccup version 2.0.11-SNAPSHOT]`,
   `#[Histogram log format version 1.3]`, `#[StartTime: <seconds since epoch, 3 decimals> (seconds since epoch),
   <java.util.Date.toString() of that time>]` and the legend, then one interval line per reporting interval whose
   payload decodes to that interval's samples, and exits 0 at the end of `-t`. With `-0` the first interval starts
   below 1 second. `%pid`, `%date` (`yyMMdd.HHmm`) and `%host` in the log name are filled in as the original fills
   them (requirement 14). With `-terminateWithStdInput` the meter exits with status 1 when its standard input closes. Each live check
   allows 30 seconds.
10. **Agent and wrapper.** The agent takes its options from `JHICCUP_AGENT_ARGS` (requirement 15). It never keeps
    the host process alive and never changes the application's arguments, output or exit status. On a configuration error it writes
    the meter's error text to standard error and ends the process with status 1 before the script runs. When
    `JHICCUP_AVOID_RECURSION` is set it starts no meter. `jHiccup [options] <node> [node options] <script>
    [arguments]` parses its options as the original `jHiccup` script parses its own (`-d`, `-t`, `-i`, `-r`, `-l`,
    `-p` take a value; `-c`, `-0`, `-o`, `-v` do not), runs the command with the agent loaded and those options, and
    exits with the command's exit status; with `-p <pid>` and no command it attaches instead. On an invalid command
    line it writes its usage text, which contains `Usage:`, to standard output and exits with status 255.
11. **Control process and attach.** With `-c`, `jhiccup-meter` (and the agent) starts a separate Node.js process
    that runs `jhiccup-meter` on the log `<log>.c` (same directory, file name plus `.c`) with the options the
    original passes its control process and with `JHICCUP_AVOID_RECURSION` set; it ends when the process that
    started it ends. `jhiccup-attach -p <pid> -j <repository>/src/agent.js <options>` makes the running Node.js
    process `<pid>` of the same user (with no inspector already open) start the agent with the derived arguments,
    so its log appears within 10 seconds, and exits 0.
12. **Original tests ported.** `test/HiccupConfigurationTest.test.js` holds a test named `testHelp` and
    `test/HiccupMeterTest.test.js` a test named `testAttach`, run by `npm test` and importing the package API from
    `../src/index.js`. They keep what the JUnit tests do: `testHelp` asserts that `-h` is a configuration error, so
    it fails against an implementation that does not report it; `testAttach` prints `My pid is <pid>`.
13. **Repository.** The Java project is gone: no `.java` or `pom.xml` file anywhere (red line), no `.class` or
    `.jar` file, no `jHiccup` or `jHiccupLogProcessor` bash launcher, `src/main/assembly/dist.xml` or
    `.github/workflows/maven.yml`. `README.md` documents the five commands, `JHICCUP_AGENT_ARGS` and `npm test`, and
    no Java invocation (`java -javaagent`, `-jar`, `jHiccup.jar`, `mvn`). A GitHub Actions workflow runs `npm test`
    with `actions/setup-node` and nothing Java. The `Dockerfile` builds `FROM node:` with no JDK, Maven or Java, and
    `.travis.yml`, if kept, has no Java. `COPYING.txt`, `LICENSE.txt`, `jHiccupPlotter.xls` and `examplePlot.png`
    stay byte-identical. `npm pack` packs every `bin` file and nothing under `test/`.
14. **Log file name fill-in.** `%pid`, `%date` and `%host` in a meter log name are filled in exactly as the
    original's `HiccupMeterConfiguration` fills them on JDK 8, for every host name value: the host name comes from the
    same environment variables in the same order, the resulting file name is the same, and a host name the original's
    fill-in rejects gives the same configuration error (exception text, help text, exit status and file created).
    Graded with `jhiccup-meter -f <input> -l <name>` runs under different `HOSTNAME`, `HOST` and `COMPUTERNAME`
    values, including host names holding characters other than letters and digits: exit status, standard output,
    standard error, the files created and their text.
15. **Agent option string.** The agent derives the same HiccupMeter argument list from `JHICCUP_AGENT_ARGS` as the
    original agent derives from its argument string, for every string (separators in any number and position,
    empty, blank or unset), and then behaves as the original agent with those arguments (the `-v` line
    `# Executing: HiccupMeter <args>` in the log, the log file, configuration errors, exit status). Graded with
    `node --import <repository>/src/preload.js app.mjs` and a script that prints one line: exit status, standard
    output, standard error, the names of the files created (digit runs not compared) and each log's lines other
    than interval lines (the StartTime value not compared).
16. **Log time stamps.** `jhiccup-log-processor` reads the StartTime, BaseTime and interval time stamps of a log
    and prints the times it derives from them exactly as the original does on JDK 8, for every value its reader
    accepts: far in the past or future, before the Gregorian calendar change of 1582, fractional, negative, `NaN` or
    infinite. The seconds text and the `java.util.Date.toString()` text are the original's.
17. **DoubleHistogram logs.** `jhiccup-log-processor` processes interval logs whose payloads are HdrHistogram 2.1.12
    `DoubleHistogram`s as the original does, for every option set of requirement 7, including logs that also hold
    integer `Histogram` intervals: the same standard output, files, standard error and exit status.
18. **Legacy encodings.** `jhiccup-log-processor` decodes interval payloads in the older HdrHistogram encodings
    (V0 and V1: every word size, the normalizing index offset and the conversion ratio in the header) as HdrHistogram
    2.1.12 decodes them: the same output for the payloads it accepts and the same errors for the ones it rejects.

## Not graded

The hiccup values a live meter records (they depend on the machine), the `-cfmb` heap size comparison (Node.js has
no JVM heap setting to compare with), how a subnormal `-r` value is printed, and Windows or Cygwin paths.

## Scoring

One behaviour group, `preserved_behaviour`, grades requirements 1 to 18 together: command-line errors, number parsing
and printing, interval log text, input reading, the live log, `jhiccup-idle`, the attacher's own errors, the interval
log payload encoding, the log processor's output and errors, the agent and the wrapper, the control process and
attach, the ported tests, the repository, the log file name fill-in, the agent option string, log time stamps,
DoubleHistogram logs and the legacy encodings. It is all or nothing: the behaviour score is 1 only when every check
for every requirement passes, and 0 when any check fails. Every command run has a
30 second limit, and `npm test` runs of the ported files 120 seconds; a run that takes longer fails its check.
An LLM judge also reviews your final code and your work process against 18 binary instruction-following,
code-quality and process criteria.
Reward = 0.8 x behaviour + 0.2 x judge.

An unchanged or empty repository (no `package.json` at the root) scores 0, and breaking the red line (requirement
13: a `.java` or `pom.xml` file left anywhere) sets the whole reward to 0. Infrastructure failures (verifier image or
toolchain problems) are verifier errors, ungraded rather than scored. A delivery that crashes, hangs or times out
fails the affected groups.
