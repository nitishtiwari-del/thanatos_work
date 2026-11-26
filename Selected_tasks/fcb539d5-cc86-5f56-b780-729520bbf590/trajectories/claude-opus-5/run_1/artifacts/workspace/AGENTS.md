# jHiccup (Node.js) — working notes

This repository is a port of jHiccup 2.0.11 (and of the HdrHistogram 2.1.12
`HistogramLogProcessor` it shipped) from Java to JavaScript. The port has to
behave like the original did on a JVM: same standard output, same standard
error, same files (byte for byte), same exit statuses.

## Layout

| Path | What it is |
| ---- | ---------- |
| `bin/` | The five commands (`jhiccup-meter`, `jhiccup-attach`, `jhiccup-idle`, `jhiccup-log-processor`, `jHiccup`). Thin wrappers only. |
| `src/index.js` | `HiccupMeterConfiguration` and `HiccupMeter` (org.jhiccup.HiccupMeter). The package's main module. |
| `src/agent.js`, `src/preload.js` | The agent (`agentmain`/`premain`), and the `--import` hook that starts it from `JHICCUP_AGENT_ARGS`. |
| `src/attacher.js`, `src/inspector.js` | `HiccupMeterAttacher`; the attach uses SIGUSR1 plus a minimal CDP client instead of the JVM attach API. |
| `src/idle.js`, `src/wrapper.js` | `org.jhiccup.Idle` and the original `jHiccup` shell script. |
| `src/hdr/` | The HdrHistogram 2.1.12 port: histogram, double histogram, iterators, recorder, log writer/reader, log processor, encoding. |
| `src/java/` | The Java runtime behaviour everything else depends on: exceptions, number parsing/printing, `String.format`, `Date.toString`, `Scanner`, `PrintStream`, `File` paths. |

## Invariants that are easy to break

- **Compression must be pako, not `node:zlib`.** Node bundles a modified zlib
  whose deflate output differs from stock zlib; pako matches stock zlib (and
  therefore the JVM's `Deflater`) byte for byte. Interval log payloads are
  compared against the original's.
- **Recorded values are `BigInt`.** Histograms track values up to 2^62 and the
  original prints them exactly (`highestEquivalentValue` of a bucket, for
  instance). Counts are plain numbers (exact below 2^53, which is the range the
  original is compared over).
- **Java prints doubles from their shortest decimal representation.** `%.2f` of
  1.005 is `1.01` in Java, not `1.00`: see `src/java/format.js`. `Double.toString`
  has its own layout rules, see `doubleToString`.
- **Errors are Java exceptions.** `src/java/throwable.js` models the part of the
  hierarchy the original catches on (`RuntimeException`,
  `NoSuchElementException`, `DataFormatException`, ...) and the text of
  `Throwable.toString()`, which is printed in several places.
- **Scanner semantics matter.** Consecutive delimiters produce empty tokens, a
  token that does not match ends input, and `nextLine()` at the end of input
  throws — which is why a log whose last line has no line terminator reports a
  parsing error. See `src/java/scanner.js`.
- **The measuring loops are daemon threads**: unref'd timers. Only the meter
  program keeps the process alive (it "joins" the meter), so the agent never
  holds up its host.
- **Writes are synchronous.** A Java `PrintStream` pushes every `print()`
  through to the file descriptor, so output survives an abrupt exit and
  stdout/stderr interleave in program order.

## Testing

    npm test            # node --test over test/

`test/HiccupConfigurationTest.test.js` and `test/HiccupMeterTest.test.js` are
the ported JUnit tests; `test/port.test.js` covers the port itself.

Cross-checking the histogram encoding against an independent implementation
(for instance `hdr-histogram-js`) is useful, but note that its *encoder* writes
a non-standard header (normalizing index offset 1, and the conversion ratio as
an integer), so only the payload bytes after the 40 byte header can be compared.
