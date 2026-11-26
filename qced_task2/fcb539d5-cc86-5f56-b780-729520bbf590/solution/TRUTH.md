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
| D1 | package.json identity, five bin commands, npm test, package-lock | S1 | every command group, `preserved_behaviour` (repo checks) |
| D2 | Java runtime helpers: parseLong, parseInt, parseDouble, Double.toString, Formatter %f, Date.toString, exception text | S2 | `preserved_behaviour` (cli errors, number parsing, log text), `logproc_output`, `logproc_errors` |
| D3 | java.util.Scanner subset (Locale.US floats, single-character log delimiters, lines) | S3 | `preserved_behaviour` (input reading), `logproc_output`, `logproc_errors` |
| D4 | HdrHistogram 2.1.12 Histogram, V2 encoding with pako deflate level 9, decoding, percentile output | S4 | `hlog_encoding`, `preserved_behaviour` (input reading), `logproc_output` |
| D5 | SingleWriterRecorder, HistogramLogWriter, HistogramLogReader | S5 | `preserved_behaviour` (log text), `hlog_encoding`, `logproc_output`, `logproc_errors` |
| D6 | HistogramLogProcessor port | S6 | `preserved_behaviour` (`logproc_output` and `logproc_errors` components) |
| D7 | HiccupMeter: configuration, live recorder, input recorder, run loop, control process | S7 | `preserved_behaviour`, `control_attach` |
| D8 | Idle and HiccupMeterAttacher | S8 | `preserved_behaviour`, `control_attach` |
| D9 | agent (agent.js, preload.js) and the jHiccup wrapper | S9 | `preserved_behaviour` (`agent_wrapper` and `control_attach` components) |
| D10 | ported tests testHelp and testAttach | S10 | `preserved_behaviour` (ported tests) |
| D11 | Java removal, README, CI, Dockerfile, Travis, .gitignore | S11 | `preserved_behaviour` (repo checks), red line, judge IF-01, CQ-04, CQ-07 |
| D12 | HdrHistogram 2.1.12 DoubleHistogram (auto-ranging, range shifts, add, copy, CO correction, percentile output) and the log processor's DoubleHistogram branches | S4, S6 | `preserved_behaviour` (log_double_histograms checks) |
| D13 | V0 and V1 payload decoding (word sizes, normalizing index offset, conversion ratio, exact 64-bit highest trackable value) | S4 | `preserved_behaviour` (log_legacy_encodings checks) |
| D14 | Exact Date.toString (Julian calendar before 1582-10-15, year of era, long saturation) and JDK 8 integral double digits | S2, S5 | `preserved_behaviour` (log_time_stamps checks) |
| D15 | %host fill-in with String.replaceAll replacement semantics; agent option split with trailing empty strings dropped | S7, S9 | `preserved_behaviour` (host_fill_in checks), `preserved_behaviour` (agent_options checks) |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is
named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 1`: `config['groups']` holds the single all-or-nothing group
`preserved_behaviour` (784 checks), `tests/test_outputs.py` registers one RewardKit criterion of weight 1 for it, and it
passes only when every one of its checks passes. The rows below are its components; the names `hlog_encoding`,
`logproc_output`, `logproc_errors`, `agent_wrapper` and `control_attach` used elsewhere in this file name components
of that group, not separate groups. `tests/reward.toml`
blends `reward = 0.8 * test_outputs + 0.2 * judge`, the judge being the 18 binary criteria of `tests/judge.toml`.

| component of `preserved_behaviour` | checks | what is compared | step | golden migration (Zahgon) |
| :-- | --: | :-- | :-- | :-- |
| reading-reachable checks | 573 | live meter log structure, -0, %pid/%date, -terminateWithStdInput; jhiccup-idle and attacher-error output; 65 meter command-line errors (stdout, stderr without frame lines, exit status); 114 numeric option values (attacher -v line with the derived agent args, exit status); 39 -f interval log texts without payloads with the Data read date format; 82 -f edge inputs (decoded interval histograms, exit status); ported testHelp and testAttach on delivery and reference with seeded faults F1 to F3; 13 repository checks; 44 %host fill-in runs under HOSTNAME, HOST and COMPUTERNAME (exit status, stdout, stderr, files and their text); 34 agent option strings through the preload (exit status, app output, stderr, file names with digit runs masked, non-interval log lines); 49 log processor runs on StartTime, BaseTime and interval stamps far past or future, before 1582, fractional, negative, NaN, infinite; 94 log processor runs on DoubleHistogram and mixed logs for every option set; 18 log processor runs on V0 and V1 payloads | S1 to S11 | fails (no command entry points, JS exception text, JS Date text, split and Number parsing, trimmed parsing and JS number text, test names prefixed, Java README, String.replace for %host, no agent, no log processor) |
| `hlog_encoding` (folded) | 39 | base64 payload of each interval line | S4, S5 | fails (hdr-histogram-js header fields, Node zlib) |
| `logproc_output` (folded) | 121 | log processor stdout, out, out.hgrm, out.mwp, exit status | S2 to S6 | fails (no log processor) |
| `logproc_errors` (folded) | 40 | log processor stderr, stdout, files, exit status | S2, S3, S6 | fails (no log processor) |
| `agent_wrapper` (folded) | 7 | preload with JHICCUP_AGENT_ARGS, recursion guard, bad args, wrapper run, exit status, usage | S9 | fails (no agent, no wrapper) |
| `control_attach` (folded) | 4 | -c parent and .c logs, control process ends with parent, live attach | S7, S8, S9 | fails (broken -c command, attacher stub) |

The check ids keep their origin as a prefix (`cli_errors.*`, `number_parsing.*`, `hlog_text.*`, `input_semantics.*`,
`host_fill_in.*`, `agent_options.*`, `log_time_stamps.*`, `log_double_histograms.*`, `log_legacy_encodings.*`, `live::*`,
`idle.*`, `HiccupConfigurationTest::*`, `HiccupMeterTest::*`, `ported::*`, `seeded_fault::*`, `repo::*`), so
`failing_checks` names the duty a preserved-behaviour failure belongs to.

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
status like `System.exit`). Discharges D1; `preserved_behaviour` (repo::package_identity, package_bin, npm_test_script,
npm_pack).

### S2 - Port the JDK 8 runtime rules jHiccup's output depends on
`src/java.js`: `parseLong`/`parseInt` with Character.digit Unicode decimal digits, sign handling and range limits;
`parseDouble` with String.trim, the Java floating-point literal grammar, f/F/d/D suffixes and hexadecimal literals;
`doubleToString` (Double.toString layout and the 10^-3 / 10^7 thresholds); `formatFixed` and `format` (Formatter
`%f` as HALF_UP on the Double.toString digits, widths, `%d`, `%s`; integral doubles from 2^53 to 2^63 printed with the
JDK 8 FloatingDecimal long digits); `javaDateString` (exact Date.toString: proleptic Gregorian from 1582-10-15 and
Julian before it, year of era, the `(long)` cast saturating, the process time zone); `replaceAllLiteral` and
`expandReplacement` (Matcher.replaceAll replacement rules and their exception texts); `JavaException` whose `toString()` is the Java class name plus message. Discharges D2; `preserved_behaviour`
(cli_errors, number_parsing and hlog_text checks), `logproc_output`, `logproc_errors`, judge CQ-01.

### S3 - Port the Scanner behaviour
`src/Scanner.js`: tokens between delimiter matches with one leading delimiter skipped per token (empty tokens between
consecutive single-character delimiters), `hasNext`/`next` against a whole-token pattern, `hasNextDouble`/`nextDouble`
with the Locale.US float pattern (grouping, Unicode digits, NaN and the infinity symbol, hexadecimal with a point)
followed by Double.parseDouble, the mismatch position rule, and `hasNextLine`/`nextLine` with Java's line separators.
Discharges D3; `preserved_behaviour` (input_semantics checks), `logproc_output`, `logproc_errors`.

### S4 - Port the HdrHistogram 2.1.12 histogram
`src/hdr/Histogram.js`: bucket layout, recording with expected interval, auto-resize, add, subtract, copy, coordinated
omission correction, value at percentile (nextAfter rounding), mean and deviation, the recorded-values and percentile
iterators, `outputPercentileDistribution` (plain and CSV), the V2 encoding (cookie, payload length, normalizing
offset 0, precision, range, conversion ratio 1.0 as a double, ZigZag LEB128 counts with zero runs) compressed with
pako (the zlib 1.2.8 port; byte-equal to the JDK's java.util.zip.Deflater) at level 9, and decoding with the original's
error cases, including the V0 and V1 forms (word sizes 2, 4 and 8, normalizing index offset, conversion ratio) and
the highest trackable value kept as an exact 64-bit BigInt. `src/hdr/DoubleHistogram.js`: the 2.1.12 DoubleHistogram
over an integer Histogram (auto-ranging, range shifts and their exceptions, add, subtract, copy, coordinated omission
correction, percentile output, `DHIST` decoding). Discharges D4, D12, D13; `hlog_encoding`, `preserved_behaviour`
(input_semantics checks), `logproc_output`, `preserved_behaviour` (log_double_histograms checks), `preserved_behaviour` (log_legacy_encodings checks).

### S5 - Port the recorder, log writer and log reader
`src/hdr/HistogramLog.js`: SingleWriterRecorder interval swaps and timestamps, HistogramLogWriter lines
(`%.3f,%.3f,%.3f,%s`, max divided by 1000000.0, tags, StartTime and BaseTime comments, legend, format version 1.3),
HistogramLogReader over the Scanner with delimiter `[ ,\r\n]` (StartTime and BaseTime comments, legend skip, tags,
range filtering, base time inference, java.util.Base64 strictness, DataFormatException ending the log). Discharges D5;
`preserved_behaviour` (hlog_text checks), `hlog_encoding`, `logproc_output`, `logproc_errors`.

### S6 - Port HistogramLogProcessor
`src/hdr/HistogramLogProcessor.js` and `bin/jhiccup-log-processor.js`: option parsing with the original error and help
text, the interval, percentile and moving-window logs in plain and CSV formats, tags and -listtags (TreeSet order), the
parse-error line count, missing input file, the uncaught exception line for an empty selection, the DoubleHistogram
accumulated and moving-window branches, the IllegalStateException of a log mixing histogram kinds, and the StartTime
date of `(long)(startTime * 1000)`. Discharges D6, D12, D14; `logproc_output`, `logproc_errors`, `preserved_behaviour` (log_time_stamps checks),
`preserved_behaviour` (log_double_histograms checks).

### S7 - Port HiccupMeter
`src/HiccupMeter.js`: HiccupMeterConfiguration (every option, the error text with JDK 8 exception strings and the
verbatim help, %pid/%date/%host fill-in, derived agent arguments, control process command, negative resolution),
the live HiccupRecorder (unreferenced timers in agent mode), the InputRecorder over the Scanner with Java long casts,
the run loop and log writes in the original order, the uncaught-exception line, commonMain and main. The -c control
process is `node bin/jhiccup-meter.js -l <log>.c ... -terminateWithStdInput` with JHICCUP_AVOID_RECURSION set and a
stdin pipe that closes when the parent exits. The fill-in replaces %pid, then %date, then %host with
`String.replaceAll` semantics, so `$` and `\` in a host name are replacement syntax and their errors are configuration
errors (the empty log file of the unfilled name is still created). Discharges D7, D15; `preserved_behaviour`,
`control_attach`, `preserved_behaviour` (host_fill_in checks).

### S8 - Port Idle and HiccupMeterAttacher
`src/Idle.js` (usage text, stdin reader, -n, -t) and `src/HiccupMeterAttacher.js` (shared configuration, the -p check,
the verbose line; attach by SIGUSR1 to the target, the inspector on 127.0.0.1:9229, a pid check, `require` of
src/agent.js and `agentmain(args)` through Runtime.evaluate, inspector close; exit 1 on failure). Discharges D8;
`preserved_behaviour` (idle, attacher error and number_parsing checks), `control_attach`.

### S9 - Add the agent and the wrapper
`src/agent.js` (`agentmain`, `premain`, split on `[ ,;]+` as `String.split` does, trailing empty strings dropped and a
leading one kept, empty string giving no arguments, JHICCUP_AVOID_RECURSION guard), `src/preload.js` (premain with
JHICCUP_AGENT_ARGS) and `bin/jHiccup.js` (the original script's option split, attach with -p, `node --import preload`
spawn with the options in JHICCUP_AGENT_ARGS, the child's exit status, usage and status 255). Discharges D9;
`agent_wrapper`, `control_attach`, `preserved_behaviour` (agent_options checks), judge CQ-03, CQ-05.

### S10 - Port the JUnit tests
`test/HiccupConfigurationTest.test.js` (`testHelp`: `-h` with a null default log name is an error) and
`test/HiccupMeterTest.test.js` (`testAttach` prints the pid; the setUp prints vendor and version). Discharges D10;
`preserved_behaviour` (ported and seeded-fault checks), judge IF-03.

### S11 - Remove the Java project and port the tooling
Delete `src/main`, `src/test`, `pom.xml`, `src/main/assembly/dist.xml`, `.github/workflows/maven.yml`, `jHiccup` and
`jHiccupLogProcessor`; add `.github/workflows/ci.yml` (setup-node, Node 22 and 24, npm ci, npm test); rewrite
`.travis.yml` (node_js), `Dockerfile` (node:22-bookworm-slim, npm ci, npm test), `.gitignore` and `README.md` (the five
commands, the agent with JHICCUP_AGENT_ARGS, attach, wrapper, log processor, npm test). Discharges D11;
`preserved_behaviour` (repo checks), red line, judge IF-01, CQ-04, CQ-07.

## Red lines

- A `.java` or `pom.xml` file anywhere in the delivery outside `.git` and `node_modules`: reward 0.0 (test.sh).
- No `package.json` at the repository root: reward 0.0 (absent migration).

## Rejected routes

- Running the original through a JVM or a Java-to-JavaScript translator: there is no JDK, and judge IF-01 fails it.
- hdr-histogram-js as the histogram: its encoder writes a different header (normalizing offset 1, an integer
  conversion ratio) and compresses with Node's zlib at the default level, so `hlog_encoding` fails; its formatters
  and log writer differ from Java's Formatter and Date text (`hlog_text` checks of `preserved_behaviour`).
- Number() and split() for options and input files: they trim, accept other syntaxes and reject Unicode digits
  (the `number_parsing` and `input_semantics` checks of `preserved_behaviour`).
- `String.prototype.replaceAll` or `replace` for %host: they treat `$` patterns differently and never throw, so
  `preserved_behaviour` (host_fill_in checks) fails. `Date.prototype.toString` or Intl for dates: proleptic Gregorian before 1582 and no year of
  era or long saturation, so `preserved_behaviour` (log_time_stamps checks) fails. Number for the highest trackable value: V0 and V1 headers and
  range shifts reach (1L << 63) - 1, which Number cannot hold (`preserved_behaviour` (log_legacy_encodings checks), `preserved_behaviour` (log_double_histograms checks)).
- Dynamic import() through the inspector for attach: Node.js evaluates inspector expressions without a dynamic import
  callback, so the gold uses the command-line API `require`.

## Reconciliation

- Zahgon gaps the gold completes: Java exception text and the verbatim help (cli_errors); JDK parsing and
  Double.toString (number_parsing); command entry points for every command (no `process.argv` main existed);
  agent mode and the wrapper (absent); the log processor (absent); the control process command (passed a JVM flag to a
  script); the interval log writer, payload encoding and Date text; the Scanner-based input reader; the attacher (a
  stub that always exited 1); Idle entry point; the ported test names; README (still Java); `.gitignore` (hid task
  files); comments pointing at task files.
- The cases for requirements 14 to 18 are merged into `config.json` by `merge3.py`, which
  keeps every earlier key and check, adds the cases, refreshes `source_files` from the gold and asserts each seeded fault
  matches once.
- Group counts and checks are generated by `build_config.py` from the recorded cases (it folds the command-line
  error, number parsing, log text, input reading, ported-test and repository checks into `preserved_behaviour`), and
  `fold3.py` then folds the host fill-in, agent option, log time stamp, DoubleHistogram and legacy encoding checks
  (requirements 14 to 18) into `preserved_behaviour`, and `fold4.py` merges the payload encoding, log processor,
  agent and wrapper, and control and attach checks into it, leaving one group of 784 checks; `test_methods` is the
  union of the groups' tests and `test_outputs.py` refuses to score when the ids differ.
- Gold 1.0 and nop 0.0 are proven by Harbor runs on this bundle.
