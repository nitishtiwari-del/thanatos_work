# jHiccup (JavaScript port) — repository notes

The Java project (jHiccup 2.0.11-SNAPSHOT) has been ported to a Node.js package
(see README.md). Everything is pure Node (no runtime dependencies): zlib via
`node:zlib`, base64 by hand, Java `long` semantics with `BigInt`.

## Layout

- `bin/` — the five commands (`jhiccup-meter`, `jhiccup-attach`, `jhiccup-idle`,
  `jhiccup-log-processor`, `jHiccup`), each starting with `#!/usr/bin/env node`.
- `src/hiccupmeter.js` — `HiccupMeterConfiguration` (arg parsing, error text,
  `%pid`/`%date`/`%host` fill-in, `agentArgs`, control process command).
- `src/meter.js` — `HiccupMeter` (live + `-f` meter), `HiccupRecorder`,
  `InputRecorder`, `agentmain`/`premain`, the control process and the
  standard-input monitors.
- `src/attacher.js` + `src/attach-bootstrap.cjs` — attach via SIGUSR1 →
  inspector `/json/list` → WebSocket `Runtime.evaluate` (+ `require()` of the
  bootstrap, because a direct `import()` in the inspector context fails with
  `ERR_VM_DYNAMIC_IMPORT_CALLBACK_MISSING`).
- `src/logprocessor.js` — the HistogramLogProcessor port (option parsing,
  percentile/interval/moving-window output, tags, coordinated omission).
- `src/hdr/` — HdrHistogram 2.1.12 port (`histogram.js`, `doublehistogram.js`,
  `logwriter.js`, `logreader.js`, `decode.js`).
- `src/java/` — Java runtime behaviors: `jscanner.js` (java.util.Scanner),
  `jdouble.js` (Double.parseDouble/toString), `jformat.js` (Formatter
  `%s/%d/%f`, `Date.toString()`, `SimpleDateFormat("yyMMdd.HHmm")`),
  `jbase64.js` (Base64 + Deflater level 9 / Inflater), `longmath.js` (Java
  long arithmetic + exception classes), `system.js` (`System.exit` as a
  `SystemExit` exception + `runMain`).
- `test/` — `HiccupConfigurationTest.test.js` (`testHelp`), `HiccupMeterTest.test.js`
  (`testAttach`), `javacompat.test.js`. Run with `npm test` (`node --test`).

## Behaviors that must not regress

- Histogram payloads: HdrHistogram V2 compressed, deflate level
  **9** (`BEST_COMPRESSION`, zlib header `78 da`) — HistogramLogWriter passes
  the level explicitly for both Histogram and DoubleHistogram.
- `%.Nf` must round HALF_UP on the **exact binary value** of the double (Java
  Formatter semantics), e.g. `%.2f` of 2.675 → `2.67`, of 1.005 → `1.00`.
- The config error text (including the original's typos and the unbalanced
  quote in the log processor's "valid arguments" line) is byte-critical.
- `Matcher.replaceAll` replacement semantics for `%host`: `$`+digit →
  `IndexOutOfBoundsException("No group N")`, `$`+non-digit →
  `IllegalArgumentException("Illegal group reference")`, trailing `$` →
  `StringIndexOutOfBoundsException`, `\` escapes.
- Java's split removes trailing empty strings (`agentArgsSplit`).
- Uncaught thread exceptions print `Exception in thread "<name>" <ex>` and the
  process still exits 0 (only the main thread's death exits non-zero).
- The recorder/control/stdin monitors are daemon threads: they must never
  keep the process alive (`unref`d timers, `process.stdin.destroy()` when the
  meter/idle ends).
- `System.exit` is a thrown `SystemExit` handled by `runMain`; make sure no
  `catch` swallows it without rethrowing (it must set `process.exitCode` and
  print nothing).

## Testing notes

The environment has no JDK; the original's behavior was derived from the Java
sources (`/opt/hdrhistogram-2.1.12` and the former `/tmp/orig` copies) and
cross-checked with hdr-histogram-js 3.0.1 (in `/tmp/hdrcross`) for the V2
payload format. `npm test` must stay green.
