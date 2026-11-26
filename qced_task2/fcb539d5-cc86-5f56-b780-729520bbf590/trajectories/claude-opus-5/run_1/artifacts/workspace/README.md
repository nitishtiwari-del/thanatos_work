# jHiccup

[![Node CI](https://github.com/giltene/jhiccup/workflows/Node%20CI/badge.svg)](https://github.com/giltene/jHiccup/actions)
[![Gitter](https://img.shields.io/gitter/room/gitterHQ/gitter.svg)](https://gitter.im/giltene/jHiccup?utm_source=badge&utm_medium=badge&utm_campaign=pr-badge&utm_content=badge)

----------------------------------------------------------------------------

Written by Gil Tene of Azul Systems, and released to the public domain
as explained at http://creativecommons.org/publicdomain/zero/1.0

----------------------------------------------------------------------------

Version: 2.0.11-SNAPSHOT
----------------------------------------------------------------------------

jHiccup is a non-intrusive instrumentation tool that logs and records
platform "hiccups" - including the runtime stalls that often happen when
applications are executed and/or any OS or hardware platform noise
that may cause the running application to not be continuously runnable.

jHiccup can be executed in one of four main ways:

1. It can be run as an agent, loaded into your own program
   (using: `node --import /path/to/jHiccup/src/preload.js myProgram.js`)

2. It can be injected into a running application (using: `jHiccup -p <pid>`)

3. It can be run using a convenient wrapper command for your existing
   application (using: `jHiccup node myProg.js ...`)

4. It can be run on its own, or over a recorded latency file
   (using: `jhiccup-meter`)

----------------------------------------------------------------------------

### Example jHiccup plot
![example plot]

----------------------------------------------------------------------------
# Installing

jHiccup requires Node.js 22 or later and has no runtime dependencies.

    % npm install

That makes the following five commands available:

| Command                 | What it does                                                           |
| ----------------------- | ---------------------------------------------------------------------- |
| `jhiccup-meter`         | Records hiccups, or processes a recorded latency file (`-f`)            |
| `jhiccup-attach`        | Starts the jHiccup agent inside an already running Node process         |
| `jhiccup-idle`          | An idle workload, useful for sanity checks and control process runs     |
| `jhiccup-log-processor` | Turns a histogram log into human readable interval and percentile logs  |
| `jHiccup`               | Wrapper that runs a command with the jHiccup agent loaded               |

----------------------------------------------------------------------------
# Using jHiccup as an agent:

jHiccup is most often used as an agent. This is useful for platforms and
environments where an agent is simpler to integrate into launch scripts,
or in environments where using the `jHiccup` wrapper command is not practical.

jHiccup is loaded as an agent with Node's `--import` flag, and takes its
options from the `JHICCUP_AGENT_ARGS` environment variable:

    % node --import /path/to/jHiccup/src/preload.js myProgram.js

or

    % JHICCUP_AGENT_ARGS="<options>" node --import /path/to/jHiccup/src/preload.js myProgram.js -a -b -c

You can find the available options for the agent mode by running:

    % JHICCUP_AGENT_ARGS="-h" node --import /path/to/jHiccup/src/preload.js myProgram.js

Here is an agent usage example with explicit parameters:

    % JHICCUP_AGENT_ARGS="-d 2000 -i 1000 -l hiccuplog -c" \
        node --import /path/to/jHiccup/src/preload.js myProgram.js -a -b -c

This example will record hiccups experienced during the running of
`myProgram.js` in log file `hiccuplog`, while at the same time recording the
hiccups experienced by a control process running in a separate Node process in
the log file `hiccuplog.c`. Measurement will start 2 seconds after startup
(rather than immediately), and interval data will be recorded every 1 second
(rather than the default 5 seconds).

Useful agent related notes:

Note 1: When used as an agent, jHiccup will treat spaces, commas, and
semicolons in `JHICCUP_AGENT_ARGS` as delimiting characters (`[ ,;]+`). For
example, the option string `-d 0 -i 1000` is equivalent to the option string
`-d,0,-i,1000`. This is useful for environments where placing space delimiters
into quoted strings is difficult or confusing.

Note 2: setting `JHICCUP_AVOID_RECURSION` suppresses the agent entirely. That
is how a jHiccup control process avoids starting a jHiccup of its own.

Note 3: `NODE_OPTIONS` often allows one to add the jHiccup agent without
significant launch script surgery. For example:

    export NODE_OPTIONS='--import /path/to/jHiccup/src/preload.js'
    export JHICCUP_AGENT_ARGS='-d 20000 -i 1000'

----------------------------------------------------------------------------

# Reading and processing the jHiccup log with jhiccup-log-processor:

jHiccup logs hiccup information in a histogram log (see
[HdrHistogram.org](http://hdrhistogram.org/)). This histogram log contains a full, high fidelity
histogram of all collected results in each interval, in a highly compressed
form (typically using only ~200-400 bytes per interval). However, other than
the timestamp and maximum hiccup magnitude found in the given interval, the
rest of the log line for each interval is not human readable (it is a base64
encoding of a compressed HdrHistogram).

To translate the jHiccup log file to a more human-readable form, the
`jhiccup-log-processor` utility is provided. In its simplest form, this utility
can be used as such

    % jhiccup-log-processor -i mylog.hlog -o mylog

Which will produce log files `mylog` and `mylog.hgrm` containing a human readable
interval log (with selected percentiles in each interval), as well as a human
readable histogram percentile distribution log.

`jhiccup-log-processor` can also be used to produce log files for an arbitrary
section of the jHiccup log, by using the optional `-start` and `-end` parameters.

See `jhiccup-log-processor -h` for more details.

----------------------------------------------------------------------------

# Hiccup Charts: Plotting jHiccup results

Since jHiccup uses [HdrHistogram](http://hdrhistogram.org/) and produces
HdrHistogram logs, various tools that plot and view histogram logs can be
used to analyze jhiccup data. Some common tools include
[HistggramLogAnalyzer](https://github.com/HdrHistogram/HistogramLogAnalyzer)
, [HdrHistogramVisualizer](https://github.com/ennerf/HdrHistogramVisualizer)
, and a javascript-based in-browser [histogram log parser](https://hdrhistogram.github.io/HdrHistogramJSDemo/logparser.html)

----------------------------------------------------------------------------

# Launching jHiccup by attaching it to an existing, running application:

The jHiccup agent can be injected into a live, running Node application:

    % jHiccup -p <pid>

or, directly:

    % jhiccup-attach -p <pid> -j /path/to/jHiccup/src/agent.js

NOTE: attaching works by opening the target process's inspector, so the target
must be a Node process owned by the same user, and must not already have an
inspector session open.

----------------------------------------------------------------------------

# Running jHiccup using the Wrapper Command form:

In the wrapper form, all it takes is adding the word "jHiccup" in
front of whatever the invocation command line is.

For example, if your program were normally executed as:

    node <node args> myProgram.js -a -b -c

The launch line would become:

    jHiccup node <node args> myProgram.js -a -b -c

or, to override the defaults by making the recording start delay 60 seconds
and log to hlog, it would become:

    jHiccup -d 60000 -l hlog node <node args> myProgram.js -a -b -c

The package also includes a simple "Idle" program to facilitate sanity checks
without an external program. Here is a simple sanity test example: jHiccup
with a 4 sec delay on recording start, wrapping an Idle run that does nothing
for 30 seconds and exits:

    % jHiccup -d 4000 node ./bin/jhiccup-idle.js -t 30000

[Run `jHiccup -h` for more details.]

----------------------------------------------------------------------------

# Using a control process to concurrently record baseline idle load hiccups:

It is often useful to compare the hiccup behavior experienced by a running
application with a "control" hiccup level of an idle workload, running on
the same system and at the same time as the observed application. To make
such control measurement convenient, jHiccup supports a `-c` option that will
launch a concurrently executing "control process" and will separately log
hiccup information of an idle workload running in a separate Node process for
the duration of the instrumented application run. When selected, the control
process log file name will match those used for the launching application,
followed with a `.c`.

For example:

    % jHiccup -l mylog -c node myProgram.js -a -b -c

Will produce log file `mylog` detailing the hiccup behavior during the
execution of `myProgram.js`, as well as a log file `mylog.c` detailing
the hiccup behavior of an idle workload running in a separate Node process at
the same time.

----------------------------------------------------------------------------

# Log file name recognizes and fills in %pid , %date , and %host terms

When a log file name is specified with the `-l` option, the terms `%pid`,
`%date`,  and `%host` will be filled in with the appropriate information.
The default log file name setting is simply `hiccup.%date.%pid.hlog`.

----------------------------------------------------------------------------

# Using jHiccup to process latency log files:

`jhiccup-meter` supports a mode `-f` that will take latency input from a file
instead of recording it. This is useful for producing jHiccup-style text and
graphical output for recorded latency data collected by some other means.

When provided to the `-f` option, an input file is expected to contain two
white-space delimited values per line (in either integer or real number format),
representing a time stamp and a measured latency, both in millisecond units.

It's important to note that the default "expected interval between samples"
resolution in jHiccup is 1 millisecond. When processing input files, it is
imperative that an appropriate value be supplied to the `-r` option, and that
this value correctly represent the expected interval between samples in the
provided input file. jHiccup will use this parameter to determine whether
additional, artificial values should be added to the histogram recording,
between input samples that are farther apart in time than the expected interval
specified to the `-r` option. This behavior corrects for "coordinated omission"
situations (where long response times lead to "skipped" requests that would have
typically correlated with "bad" response times). A "large" value
(e.g. `-r 100000`) can easily be specified to avoid any correction of this
situation.

Example:

    % jhiccup-meter -i 1000 -f inputLatenies -l latencies.hlog

----------------------------------------------------------------------------

# Using jHiccup to process pause logs from e.g. gc log files:

When run in the file injection mode (`-f`), `jhiccup-meter` supports an optional
"fill zeros" (`-fz`) mode. This mode is useful for processing input that
represents pause events rather than latencies.

A common use case for this feature is producing hiccup logs from GC logs.
GC logs will generally include pause information, which can be parsed out
to a "pauses log". jHiccup can take a "pauses log" as input.

When provided to the `-f` option, in conjunction with a `-fz` option, an
input file is expected to contain two white-space delimited values per
line (in either integer or real number format), representing a time stamp
and a measured length of a pause, both in millisecond units.

Example:

    % awk -F": " '/Total time for which application threads were stopped/ {printf "%4.0f %4.3f\n", $1*1000.0, $3*1000.0;}' gc.log > gcPauses.log

    % jhiccup-meter -i 1000 -f gcPauses.log -fz -l pauses.hlog

----------------------------------------------------------------------------

# Supported/Tested platforms:

jHiccup is expected to work and has been tested on the following platforms:
- Various Linux flavors
- Mac OS X

If you use jHiccup on other operating systems and setups, please report back
on your experience so that we can expand the list.

----------------------------------------------------------------------------

# Note: Use of HdrHistogram.

jHiccup makes systemic use of HdrHistogram to collect and report on the
statistical distribution of hiccups, and reads and writes HdrHistogram
interval logs. The HdrHistogram encoding, log format and log processor are
included in this package, ported from HdrHistogram 2.1.12. HdrHistogram
sources and documentation can be found on GitHub, at
http://hdrhistogram.github.io/HdrHistogram/

----------------------------------------------------------------------------

# Using jHiccup as a library:

`src/index.js` is the package's main module. It exports the jHiccup API,
including `HiccupMeterConfiguration`, and the ported HdrHistogram classes:

```js
import { HiccupMeterConfiguration } from 'jhiccup';

const config = new HiccupMeterConfiguration(['-i', '1000'], 'hiccup.hlog');
```

----------------------------------------------------------------------------

# Testing jHiccup:

The test suite runs with Node's built-in test runner:

    % npm test

[example plot]:https://raw.github.com/giltene/jHiccup/master/examplePlot.png "Example jHiccup plot"
