# truth.md - jHiccup, Java 7 tool to a JavaScript (Node.js 22) package with JDK 8 output fidelity

## Provenance

- Original: https://github.com/giltene/jHiccup at `metadata.base_commit` d2e18b8e9f42c60e67633bf7fc00b91cd321136b
  (CC0 1.0 in `COPYING.txt`, BSD 2-Clause in `LICENSE.txt`; both kept byte-identical by the gold).
- Golden migration: https://github.com/Zahgon/jHiccup at `metadata.reference_commit`
  85f2a2e78a3f4bbe8f3afe9a564533ded09b2517. The gold (`solution/fix.patch`, 38 files) is the diff from base_commit
  to a completed port. It keeps the Zahgon structure (src/HiccupMeter.js, Idle.js, HiccupMeterAttacher.js) and
  completes every gap that tree leaves (listed under Reconciliation).
- Expected values come only from running the original: `jHiccup.jar` built from base_commit with its `pom.xml`
  (HdrHistogram 2.1.12 shaded as `org.jhiccup.internal.hdrhistogram`) on `maven:3.8-openjdk-8` (OpenJDK 1.8.0_342),
  every command run with `TZ=UTC`, `LANG=C.UTF-8`, `-Duser.language=en -Duser.country=US -Duser.timezone=UTC`, in a
  fresh directory holding the case's input files. The attacher runs with `tools.jar` on the class path. The cases
  come from fixed inputs and seeds (`mkcases.py`, and `mkhlogs.mjs` for the crafted log-processor inputs); nothing
  is hand-written. The cases for requirements 14 to 18 (`host_fill_in`, `agent_options`, `log_time_stamps`, `log_double_histograms`,
  `log_legacy_encodings`, 239 runs) come from `mk3.py` and `run3.sh` on the same image; the DoubleHistogram logs are
  written by `DhGen.java` with the shaded HdrHistogram 2.1.12 classes of that `jHiccup.jar`, and the agent cases run
  `java -javaagent:jHiccup.jar=<JHICCUP_AGENT_ARGS> App`. Cases on which the original did not finish within 60 seconds are dropped (listed in
  `config.json` `source_provenance.dropped_cases`).
- The HdrHistogram 2.1.12 sources in the agent image come from Maven Central
  (`HdrHistogram-2.1.12-sources.jar`, sha256 694ba8e66af54ae338a36eef6d1e0bbbeb85f6773965841dd449f669643ae8ba).
- This file is private. The verifier copies the delivery to a scratch tree; nothing here reaches the agent.

- Requirements 19 to 23 and the widened corpora come from seeded generators (`cand.py`) recorded twice on the same
  jar; a case is kept when both runs agree and the gold passes it. Log totals of 2^53 counts or more are excluded
  and named under "Not graded" because the gold holds counts in doubles. Cases on which the original takes more
  than 60 seconds are not recorded.

## Scope boundary

- No JDK ships in the agent image: the agent works from the Java sources in /workspace, the HdrHistogram sources in
  /opt/hdrhistogram-2.1.12 and the stated JDK 8 rules.
- Live sampling values are machine dependent and graded structurally only (header lines, decodable intervals,
  counts above zero, process exit status and lifetimes).
- `-cfmb` compares the JVM heap with its value; Node.js has no such setting, so the gold compares with the V8 heap
  size limit and the comparison is not graded (instruction "Not graded"). The parse of `-cfmb` values is graded.
- The attach step is graded on Linux in the verifier only: target and attacher run as the same unprivileged user,
  the target with no inspector open.
- The smallest subnormal double prints as `4.9E-324` on JDK 8 (not its shortest form); subnormal `-r` values are
  dropped from the corpus (`source_provenance.dropped_cases`) and named in instruction "Not graded".
- Windows and Cygwin path handling of the bash launchers is not graded.
- Nothing else is excluded: every module, command, option, test class, build, CI and documentation item of the
  original is migrated and graded.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | package.json identity, five bin commands, npm test, package-lock | S1 | `tests_and_repository` |
| D2 | Java runtime helpers: parseLong, parseInt, parseDouble, Double.toString, Formatter %f, Date.toString, exception text | S2 | `meter_cli_errors`, `attacher_args`, `meter_log_text` |
| D3 | java.util.Scanner subset (Locale.US floats, single-character log delimiters, lines) | S3 | `meter_input_reading`, `processor_default` |
| D4 | HdrHistogram 2.1.12 Histogram, V2 encoding with pako deflate level 9, decoding, percentile output | S4 | `meter_payload`, `processor_default` |
| D5 | SingleWriterRecorder, HistogramLogWriter, HistogramLogReader | S5 | `meter_log_text`, `processor_default`, `processor_errors` |
| D6 | HistogramLogProcessor port | S6 | `processor_default`, `processor_csv`, `processor_time_range`, `processor_tags`, `processor_moving_window`, `processor_co_correction`, `processor_units_ticks`, `processor_stdin`, `processor_errors` |
| D7 | HiccupMeter: configuration, live recorder, input recorder, run loop, control process | S7 | `meter_cli_errors`, `live_control_attach` |
| D8 | Idle and HiccupMeterAttacher | S8 | `idle_command`, `attacher_args`, `live_control_attach` |
| D9 | agent (agent.js, preload.js) and the jHiccup wrapper | S9 | `agent_wrapper`, `agent_options`, `live_control_attach` |
| D10 | ported tests testHelp and testAttach | S10 | `tests_and_repository` |
| D11 | Java removal, README, CI, Dockerfile, Travis, .gitignore | S11 | `tests_and_repository`, red line, judge IF-01, CQ-04, CQ-07 |
| D12 | HdrHistogram 2.1.12 DoubleHistogram (auto-ranging, range shifts, add, copy, CO correction, percentile output) and the log processor's DoubleHistogram branches | S4, S6 | `processor_default`, `processor_csv` |
| D13 | V0 and V1 payload decoding (word sizes, normalizing index offset, conversion ratio, exact 64-bit highest trackable value) | S4 | `processor_default`, `processor_errors` |
| D14 | Exact Date.toString (Julian calendar before 1582-10-15, year of era, long saturation) and JDK 8 integral double digits | S2, S5 | `processor_default`, `processor_time_range`, `attacher_args` |
| D15 | %host fill-in with String.replaceAll replacement semantics; agent option split with trailing empty strings dropped | S7, S9 | `host_fill_in`, `agent_options` |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is
named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 20`: `config['groups']` holds 20 equally weighted groups and
`tests/test_outputs.py` registers one RewardKit criterion for each. A group passes when every check in it passes.

| group | checks | what it grades |
| :-- | --: | :-- |
| `processor_default` | 280 | jhiccup-log-processor with -i and no selecting option: percentile output, comments and files |
| `processor_csv` | 172 | jhiccup-log-processor -csv |
| `processor_time_range` | 274 | jhiccup-log-processor -start and -end |
| `processor_tags` | 164 | jhiccup-log-processor -tag and -listtags |
| `processor_moving_window` | 241 | jhiccup-log-processor -mwp and -mwpl |
| `processor_co_correction` | 143 | jhiccup-log-processor -correctLogWithKnownCoordinatedOmission |
| `processor_units_ticks` | 236 | jhiccup-log-processor -outputValueUnitRatio and -percentilesOutputTicksPerHalf |
| `processor_stdin` | 179 | jhiccup-log-processor reading standard input |
| `processor_errors` | 254 | jhiccup-log-processor invalid options, files that cannot be opened and malformed logs |
| `meter_cli_errors` | 226 | jhiccup-meter invalid command lines |
| `meter_log_text` | 221 | jhiccup-meter -f: the interval log text |
| `meter_payload` | 166 | jhiccup-meter -f: the compressed histogram payloads |
| `meter_input_reading` | 366 | jhiccup-meter -f: what is read from the input and recorded |
| `attacher_args` | 451 | jhiccup-attach: its own command line and the arguments it derives |
| `idle_command` | 108 | jhiccup-idle |
| `host_fill_in` | 116 | the log file name fill-in |
| `agent_options` | 54 | the agent option string |
| `agent_wrapper` | 55 | the jHiccup wrapper and the agent as a host process sees it |
| `live_control_attach` | 64 | the live meter, the control process and attaching |
| `tests_and_repository` | 63 | the ported tests, the package API and the repository |

`test.sh` also applies the red line before grading: a `.java` or `pom.xml` file anywhere in the delivery (outside
`.git` and `node_modules`) writes reward 0.0 without running the groups or the judge, and a delivery without
`package.json` at the root writes reward 0.0 (absent migration). The verifier writes every group's failing check ids
to `/logs/verifier/native-summary.json` (`failing_checks`, `reference_mismatches`).

## Preconditions

- Agent image: `node:22-bookworm` pinned by digest (Node.js 22.23.2), python3, git, curl, bash, procps, tmux from a
  fixed Debian snapshot; /workspace is the original at base_commit (clean git tree, owned by uid 1000); the offline
  npm cache /opt/npm-cache holds pako 1.0.11, hdr-histogram-js 3.0.1, base64-js 1.5.1 and @assemblyscript/loader
  0.19.23; /opt/hdrhistogram-2.1.12 holds the HdrHistogram 2.1.12 sources; `TZ=UTC`. No JDK.
- Verifier image: python 3.12 with harbor-rewardkit 0.2.3 cached for `uvx --offline`, the agent image's node and npm
  binaries, the same npm cache, pako installed for the reference at /opt/reference-deps, the original at
  /opt/original. Delivered code runs as uid 65534 in scratch directories with `TZ=UTC`, `LANG=C.UTF-8`.

## Golden trajectory

### S1 - Create the package
`package.json` (name jhiccup, version 2.0.11-SNAPSHOT, `"type": "module"`, bin map of the five commands,
`node --test` test and coverage scripts, dependency pako 1.0.11), `package-lock.json`, and `bin/*.js` entry scripts
with `#!/usr/bin/env node` that call the module mains through `runMain` (an `ExitRequest` ends the process with its
status like `System.exit`). Discharges D1; `meter_cli_errors`, `live_control_attach` (repo::package_identity, package_bin, npm_test_script,
npm_pack).

### S2 - Port the JDK 8 runtime rules jHiccup's output depends on
`src/java.js`: `parseLong`/`parseInt` with Character.digit Unicode decimal digits, sign handling and range limits;
`parseDouble` with String.trim, the Java floating-point literal grammar, f/F/d/D suffixes and hexadecimal literals;
`doubleToString` (Double.toString layout and the 10^-3 / 10^7 thresholds); `formatFixed` and `format` (Formatter
`%f` as HALF_UP on the Double.toString digits, widths, `%d`, `%s`; integral doubles from 2^53 to 2^63 printed with the
JDK 8 FloatingDecimal long digits); `javaDateString` (exact Date.toString: proleptic Gregorian from 1582-10-15 and
Julian before it, year of era, the `(long)` cast saturating, the process time zone); `replaceAllLiteral` and
`expandReplacement` (Matcher.replaceAll replacement rules and their exception texts); `JavaException` whose `toString()` is the Java class name plus message. Discharges D2; `meter_cli_errors`, `live_control_attach`
(cli_errors, number_parsing and hlog_text checks), `processor_default`, `processor_errors`, judge CQ-01.
Double.toString and Formatter digits come from a port of JDK 8's `FloatingDecimal` digit generation (not the shortest
round-trip digits); integer parsing reads UTF-16 units, so a supplementary digit is rejected.

### S3 - Port the Scanner behaviour
`src/Scanner.js`: tokens between delimiter matches with one leading delimiter skipped per token (empty tokens between
consecutive single-character delimiters), `hasNext`/`next` against a whole-token pattern, `hasNextDouble`/`nextDouble`
with the Locale.US float pattern (grouping, Unicode digits, NaN and the infinity symbol, hexadecimal with a point)
followed by Double.parseDouble, the mismatch position rule, and `hasNextLine`/`nextLine` with Java's line separators.
Discharges D3; `meter_cli_errors`, `live_control_attach` (input_semantics checks), `processor_default`, `processor_errors`.
`scannerText` applies the decoding of `Scanner(File)`: a read that meets malformed UTF-8 delivers nothing and ends the
input. `Scanner(InputStream)` replaces malformed input instead, so standard input keeps the replacing decode.

### S4 - Port the HdrHistogram 2.1.12 histogram
`src/hdr/Histogram.js`: bucket layout, recording with expected interval, auto-resize, add, subtract, copy, coordinated
omission correction, value at percentile (nextAfter rounding), mean and deviation, the recorded-values and percentile
iterators, `outputPercentileDistribution` (plain and CSV), the V2 encoding (cookie, payload length, normalizing
offset 0, precision, range, conversion ratio 1.0 as a double, ZigZag LEB128 counts with zero runs) compressed with
pako (the zlib 1.2.8 port; byte-equal to the JDK's java.util.zip.Deflater) at level 9, and decoding with the original's
error cases, including the V0 and V1 forms (word sizes 2, 4 and 8, normalizing index offset, conversion ratio) and
the highest trackable value kept as an exact 64-bit BigInt. `src/hdr/DoubleHistogram.js`: the 2.1.12 DoubleHistogram
over an integer Histogram (auto-ranging, range shifts and their exceptions, add, subtract, copy, coordinated omission
correction, percentile output, `DHIST` decoding). Discharges D4, D12, D13; `meter_payload`, `meter_cli_errors`, `live_control_attach`
(input_semantics checks), `processor_default`, `meter_cli_errors`, `live_control_attach` (log_double_histograms checks), `meter_cli_errors`, `live_control_attach` (log_legacy_encodings checks).
Past 2^53 the maximum is tracked by a value inside its bucket, and coordinated-omission correction records all the steps
inside one sub-bucket at once with exact 64-bit steps.

### S5 - Port the recorder, log writer and log reader
`src/hdr/HistogramLog.js`: SingleWriterRecorder interval swaps and timestamps, HistogramLogWriter lines
(`%.3f,%.3f,%.3f,%s`, max divided by 1000000.0, tags, StartTime and BaseTime comments, legend, format version 1.3),
HistogramLogReader over the Scanner with delimiter `[ ,\r\n]` (StartTime and BaseTime comments, legend skip, tags,
range filtering, base time inference, java.util.Base64 strictness, DataFormatException ending the log). Discharges D5;
`meter_cli_errors`, `live_control_attach` (hlog_text checks), `meter_payload`, `processor_default`, `processor_errors`.

### S6 - Port HistogramLogProcessor
`src/hdr/HistogramLogProcessor.js` and `bin/jhiccup-log-processor.js`: option parsing with the original error and help
text, the interval, percentile and moving-window logs in plain and CSV formats, tags and -listtags (TreeSet order), the
parse-error line count, missing input file, the uncaught exception line for an empty selection, the DoubleHistogram
accumulated and moving-window branches, the IllegalStateException of a log mixing histogram kinds, and the StartTime
date of `(long)(startTime * 1000)`. Discharges D6, D12, D14; `processor_default`, `processor_errors`, `meter_cli_errors`, `live_control_attach` (log_time_stamps checks),
`meter_cli_errors`, `live_control_attach` (log_double_histograms checks).

### S7 - Port HiccupMeter
`src/HiccupMeter.js`: HiccupMeterConfiguration (every option, the error text with JDK 8 exception strings and the
verbatim help, %pid/%date/%host fill-in, derived agent arguments, control process command, negative resolution),
the live HiccupRecorder (unreferenced timers in agent mode), the InputRecorder over the Scanner with Java long casts,
the run loop and log writes in the original order, the uncaught-exception line, commonMain and main. The -c control
process is `node bin/jhiccup-meter.js -l <log>.c ... -terminateWithStdInput` with JHICCUP_AVOID_RECURSION set and a
stdin pipe that closes when the parent exits. The fill-in replaces %pid, then %date, then %host with
`String.replaceAll` semantics, so `$` and `\` in a host name are replacement syntax and their errors are configuration
errors (the empty log file of the unfilled name is still created). Discharges D7, D15; `meter_cli_errors`, `live_control_attach`,
`live_control_attach`, `meter_cli_errors`, `live_control_attach` (host_fill_in checks).

### S8 - Port Idle and HiccupMeterAttacher
`src/Idle.js` (usage text, stdin reader, -n, -t) and `src/HiccupMeterAttacher.js` (shared configuration, the -p check,
the verbose line; attach by SIGUSR1 to the target, the inspector on 127.0.0.1:9229, a pid check, `require` of
src/agent.js and `agentmain(args)` through Runtime.evaluate, inspector close; exit 1 on failure). Discharges D8;
`meter_cli_errors`, `live_control_attach` (idle, attacher error and number_parsing checks), `live_control_attach`.

### S9 - Add the agent and the wrapper
`src/agent.js` (`agentmain`, `premain`, split on `[ ,;]+` as `String.split` does, trailing empty strings dropped and a
leading one kept, empty string giving no arguments, JHICCUP_AVOID_RECURSION guard), `src/preload.js` (premain with
JHICCUP_AGENT_ARGS) and `bin/jHiccup.js` (the original script's option split, attach with -p, `node --import preload`
spawn with the options in JHICCUP_AGENT_ARGS, the child's exit status, usage and status 255). Discharges D9;
`agent_wrapper`, `live_control_attach`, `meter_cli_errors`, `live_control_attach` (agent_options checks), judge CQ-03, CQ-05.

### S10 - Port the JUnit tests
The stated export `HiccupMeterConfiguration` reports a null default log file name as the Java constructor does
(`java.lang.NullPointerException` in the error text).
`test/HiccupConfigurationTest.test.js` (`testHelp`: `-h` with a null default log name is an error) and
`test/HiccupMeterTest.test.js` (`testAttach` prints the pid; the setUp prints vendor and version). Discharges D10;
`meter_cli_errors`, `live_control_attach` (ported and seeded-fault checks), judge IF-03.

### S11 - Remove the Java project and port the tooling
Delete `src/main`, `src/test`, `pom.xml`, `src/main/assembly/dist.xml`, `.github/workflows/maven.yml`, `jHiccup` and
`jHiccupLogProcessor`; add `.github/workflows/ci.yml` (setup-node, Node 22 and 24, npm ci, npm test); rewrite
`.travis.yml` (node_js), `Dockerfile` (node:22-bookworm-slim, npm ci, npm test), `.gitignore` and `README.md` (the five
commands, the agent with JHICCUP_AGENT_ARGS, attach, wrapper, log processor, npm test). Discharges D11;
`meter_cli_errors`, `live_control_attach` (repo checks), red line, judge IF-01, CQ-04, CQ-07.

## Red lines

- A `.java` or `pom.xml` file anywhere in the delivery outside `.git` and `node_modules`: reward 0.0 (test.sh).
- No `package.json` at the repository root: reward 0.0 (absent migration).

## Rejected routes

- Running the original through a JVM or a Java-to-JavaScript translator: there is no JDK, and judge IF-01 fails it.
- hdr-histogram-js as the histogram: its encoder writes a different header (normalizing offset 1, an integer
  conversion ratio) and compresses with Node's zlib at the default level, so `meter_payload` fails; its formatters
  and log writer differ from Java's Formatter and Date text (`hlog_text` checks of `meter_cli_errors`, `live_control_attach`).
- Number() and split() for options and input files: they trim, accept other syntaxes and reject Unicode digits
  (the `number_parsing` and `input_semantics` checks of `meter_cli_errors`, `live_control_attach`).
- `String.prototype.replaceAll` or `replace` for %host: they treat `$` patterns differently and never throw, so
  `meter_cli_errors`, `live_control_attach` (host_fill_in checks) fails. `Date.prototype.toString` or Intl for dates: proleptic Gregorian before 1582 and no year of
  era or long saturation, so `meter_cli_errors`, `live_control_attach` (log_time_stamps checks) fails. Number for the highest trackable value: V0 and V1 headers and
  range shifts reach (1L << 63) - 1, which Number cannot hold (`meter_cli_errors`, `live_control_attach` (log_legacy_encodings checks), `meter_cli_errors`, `live_control_attach` (log_double_histograms checks)).
- Dynamic import() through the inspector for attach: Node.js evaluates inspector expressions without a dynamic import
  callback, so the gold uses the command-line API `require`.

## Reconciliation

- Zahgon gaps the gold completes: Java exception text and the verbatim help (`meter_cli_errors`); JDK parsing and
  Double.toString (`attacher_args`); command entry points for every command (no `process.argv` main existed);
  agent mode and the wrapper (absent); the log processor (absent); the control process command (passed a JVM flag to a
  script); the interval log writer, payload encoding and Date text; the Scanner-based input reader; the attacher (a
  stub that always exited 1); Idle entry point; the ported test names; README (still Java); `.gitignore` (hid task
  files); comments pointing at task files.
- `test_methods` is the union of the groups' tests and `test_outputs.py` refuses to score when the ids differ.
- Gold 1.0 and nop 0.0 are proven by Harbor runs on this bundle.
