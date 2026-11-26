# jHiccup

----------------------------------------------------------------------------

Written by Gil Tene of Azul Systems, and released to the public domain
as explained at http://creativecommons.org/publicdomain/zero/1.0

----------------------------------------------------------------------------

Version: 2.0.11-SNAPSHOT
----------------------------------------------------------------------------

jHiccup is a non-intrusive instrumentation tool that logs and records
platform "hiccups" - including the pauses that often happen when
Node.js applications are executed and/or any OS or hardware platform noise
that may cause the running application to not be continuously runnable.

jHiccup can be executed in one of three main ways:

1. It can be run as an agent inside a Node.js process (using
   `node --import <repository>/src/preload.js`, with the HiccupMeter options
   taken from the `JHICCUP_AGENT_ARGS` environment variable)

2. It can be injected into a running process (using: `jHiccup -p <pid>`)

3. It can also be run using a convenient wrapper command for your
   existing Node.js application (using: `jHiccup node myProg.js ...`)

----------------------------------------------------------------------------

### Example jHiccup plot
![example plot]

----------------------------------------------------------------------------

## Commands

This package installs five commands:

* `jhiccup-meter` - the jHiccup meter. Samples platform pauses at a fixed
  resolution (option `-r`, in msec) and logs a HdrHistogram interval log
  (option `-l logname`, with `%pid`, `%date` (`yyMMdd.HHmm`) and `%host`
  filled in) for each reporting interval (option `-i`, in msec).
  With `-f inputFileName`, hiccup data is read from a file (each line holding
  a timestamp in msec and a latency in msec) instead of being sampled.
  With `-t runTimeMs` the meter terminates after the given time; with
  `-terminateWithStdInput` the meter ends (with status 1) when its standard
  input closes. With `-c`, a separate control process meter is started,
  logging into `<logname>.c`. Use `-v` for verbose output, `-d startDelayMs`
  to delay the start of measurement, `-0` to start log timestamps at 0,
  `-a` to allocate a throwaway object on every sample, `-o` for CSV output
  format, `-s numberOfSignificantValueDigits` to set histogram resolution,
  and `-fz` (with `-f`) to fill blank time ranges with zero values.

* `jhiccup-attach` - attach to another running Node.js process and start
  the jHiccup agent in it: `jhiccup-attach -p <pid> -j <agentFile> <options>`.
  Use `-v` to print the derived agent arguments.

* `jhiccup-idle` - a simple program that idles for a configurable amount of
  time (`-t runTimeMs`) and then exits. It will also exit if its stdin pipe
  is severed (unless `-n` is given). Useful for testing and demonstrating
  wrappers. `-v` prints verbose output.

* `jhiccup-log-processor` - the HdrHistogram log processor: processes
  jHiccup (or other HdrHistogram) interval logs and produces percentile
  distribution output, interval summary logs, moving window logs and tag
  lists. Options include `-i inputFileName` (standard input by default),
  `-o outputFileName` (standard output by default; also writes
  `<out>.hgrm` and, with `-mwp`, `<out>.mwp`), `-csv`, `-start`/`-end`
  (a time range), `-tag`/`-listtags`, `-mwp`/`-mwpl` (moving window
  percentile and length), `-outputValueUnitRatio`,
  `-percentilesOutputTicksPerHalf`,
  `-correctLogWithKnownCoordinatedOmission`, and `-v`.

* `jHiccup` - the wrapper: `jHiccup [options] <node> [node options] <script>
  [arguments]` parses jHiccup options (`-d`, `-t`, `-i`, `-r`, `-l`, `-c`,
  `-o`, `-0`, `-v`), runs the given command with the jHiccup agent loaded
  (and with those options), and exits with the command's exit status.
  With `-p <pid>` and no command, it attaches to the given process instead.

----------------------------------------------------------------------------

# Using jHiccup as an agent:

jHiccup is most often used as an agent inside a Node.js process. This is
useful for platforms and runtimes that don't provide a wrapper mechanism.

E.g. if your program were normally executed as:

```sh
node myProg.js -a -b -c
```

You can run it with jHiccup measuring it:

```sh
JHICCUP_AGENT_ARGS="-l myLog -i 1000" node --import /path/to/jHiccup/src/preload.js myProg.js -a -b -c
```

The HiccupMeter options are taken from the `JHICCUP_AGENT_ARGS` environment
variable. The agent never keeps the host process alive, and does not change
the host's arguments, output or exit status. On a configuration error, the
meter's error text is written to standard error and the process ends with
status 1 before the host script runs.

The simplest way to use jHiccup as an agent is via the wrapper command:

```sh
jHiccup node myProg.js -a -b -c
```

or:

```sh
jHiccup -d 60000 -l myLog node myProg.js -a -b -c
```

----------------------------------------------------------------------------

# Using jHiccup with an already-running process:

jHiccup can be attached to an already-running Node.js process, given its pid:

```sh
jHiccup -p <pid>
```

which is equivalent to:

```sh
jhiccup-attach -p <pid> -j <repository>/src/agent.js
```

(the `-v` option prints the derived agent arguments).

----------------------------------------------------------------------------

# Plotting jHiccup log files:

jHiccup log files can be processed with the log processor:

```sh
jhiccup-log-processor -i hiccup.261112.1305.12345.hlog
```

The `jHiccupPlotter.xls` spreadsheet (see below) can be used to plot the
CSV output produced by the jHiccup log processor.

----------------------------------------------------------------------------

### Example jHiccup plot
![example plot]

----------------------------------------------------------------------------

# jHiccup Plotter

The jHiccupPlotter.xls MS Excel workbook can be used to plot and analyze the
CSV format log data files produced by jHiccup and the jHiccup log processor.

jHiccupPlotter can be obtained from:

https://raw.githubusercontent.com/jHiccup/jHiccup/master/jHiccupPlotter.xls

You can use jHiccupPlotter by loading it into a recent MS Excel version,
selecting the two columns of CSV data you wish to plot (interval start time
and interval max latency), and pasting them into the "Input Data" tab area
shown in the workbook.

----------------------------------------------------------------------------

# Building and testing

The package has no runtime dependencies. To run the tests:

```sh
npm test
```

The test command runs Node.js's built-in test runner (`node --test`) over the
test files in the `test/` directory.

[example plot]: examplePlot.png "Example jHiccup plot"
