# jHiccup

[![Node CI](https://github.com/giltene/jHiccup/workflows/Node%20CI/badge.svg)](https://github.com/giltene/jHiccup/actions)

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

This is the Node.js edition of jHiccup: the same measurement tool, the same
log format, and the same log processing, for Node.js programs.

jHiccup can be executed in one of three main ways:

1. It can be run as an agent, before an application
   (using: `node --import <jHiccup>/src/preload.js myApplication.js`)

2. It can be injected into a running application (using: `jHiccup -p <pid>`)

3. It can also be run using a convenient wrapper command for your existing
   application (using: `jHiccup node myApplication.js ...`)

----------------------------------------------------------------------------

### Example jHiccup plot
![example plot]

----------------------------------------------------------------------------
# Installing

    % npm install

The package provides five commands, which `npm install -g` (or `npx`) puts on
the path, and which can also be run directly from a checkout:

| Command                 | File                           | What it does |
| ----------------------- | ------------------------------ | ------------ |
| `jhiccup-meter`         | `bin/jhiccup-meter.js`         | The hiccup meter itself: records hiccups into a histogram log, or processes a latency input file (`-f`). |
| `jhiccup-attach`        | `bin/jhiccup-attach.js`        | Attaches the jHiccup agent to an already running Node.js process (`-p <pid>`). |
| `jhiccup-idle`          | `bin/jhiccup-idle.js`          | An idle program, useful for sanity checks and control runs. |
| `jhiccup-log-processor` | `bin/jhiccup-log-processor.js` | Turns a histogram log into human readable interval and percentile logs. |
| `jHiccup`               | `bin/jhiccup.js`               | The wrapper command: runs another program with the agent loaded, or attaches to a running one. |

Run any of them with `-h` for the full list of options.

----------------------------------------------------------------------------
# Using jHiccup as an agent:

jHiccup is most often used as an agent, loaded before the application starts:

    % node --import <jHiccup>/src/preload.js myApplication.js

The meter options are taken from the `JHICCUP_AGENT_ARGS` environment
variable:

    % JHICCUP_AGENT_ARGS="-d 2000 -i 1000 -l hiccuplog -c" \
        node --import <jHiccup>/src/preload.js myApplication.js -a -b -c

This example will record hiccups experienced during the running of
`myApplication.js` in log file `hiccuplog`, while at the same time recording
the hiccups experienced by a control process running in a separate Node.js
process in the log file `hiccuplog.c`. Measurement will start 2 seconds after
startup (rather than immediately), and interval data will be recorded every
1 second (rather than the default 5 seconds).

Useful agent related notes:

Note 1: `JHICCUP_AGENT_ARGS` treats spaces, commas, and semicolons as
delimiting characters (`[ ,;]+`). For example, the option string `-d 0 -i 1000`
is equivalent to the option string `-d,0,-i,1000`. This is useful for
environments where placing space delimiters into quoted strings is difficult or
confusing.

Note 2: `NODE_OPTIONS` is a common way to add the agent without any launch
script surgery. For example:

    export NODE_OPTIONS='--import /path/to/jHiccup/src/preload.js'
    export JHICCUP_AGENT_ARGS='-d 20000 -i 1000'

Note 3: the agent never keeps the application alive and never changes its
output, its arguments or its exit status. If `JHICCUP_AVOID_RECURSION` is set,
the agent does nothing at all, which is how jHiccup keeps the control process
it launches from measuring itself.

----------------------------------------------------------------------------

# Reading and processing the jHiccup log with jhiccup-log-processor:

jHiccup logs hiccup information in a histogram log (see
[HdrHistogram.org](http://hdrhistogram.org/)). This histogram log contains a
full, high fidelity histogram of all collected results in each interval, in a
highly compressed form (typically using only ~200-400 bytes per interval).
However, other than the timestamp and maximum hiccup magnitude found in the
given interval, the rest of the log line for each interval is not human
readable (it is a base64 encoding of a compressed HdrHistogram).

To translate the jHiccup log file to a more human-readable form, the
`jhiccup-log-processor` utility is provided. In its simplest form, this utility
can be used as such

    % jhiccup-log-processor -i mylog.hlog -o mylog

Which will produce log files `mylog` and `mylog.hgrm` containing a human
readable interval log (with selected percentiles in each interval), as well as
a human readable histogram percentile distribution log.

`jhiccup-log-processor` can also be used to produce log files for an arbitrary
section of the jHiccup log, by using the optional `-start` and `-end`
parameters, to select a single tag with `-tag` (or list the tags found in a log
with `-listtags`), to report a moving window percentile (`-mwp`, `-mwpl`), and
to output CSV instead of text (`-csv`). With no `-i` option it reads the log
from standard input.

See `jhiccup-log-processor -h` for more details.

----------------------------------------------------------------------------

# Hiccup Charts: Plotting jHiccup results

Since jHiccup uses [HdrHistogram](http://hdrhistogram.org/) and produces
HdrHistogram logs, various tools that plot and view histogram logs can be
used to analyze jHiccup data. Some common tools include
[HistogramLogAnalyzer](https://github.com/HdrHistogram/HistogramLogAnalyzer)
, [HdrHistogramVisualizer](https://github.com/ennerf/HdrHistogramVisualizer)
, and a javascript-based in-browser [histogram log parser](https://hdrhistogram.github.io/HdrHistogramJSDemo/logparser.html)

----------------------------------------------------------------------------

# Launching jHiccup by attaching it to an existing, running application:

The jHiccup agent can be injected into a live, running Node.js application:

    % jHiccup -p <pid>

or, equivalently:

    % jhiccup-attach -p <pid> -j <jHiccup>/src/agent.js

The target process is signalled to open its inspector and is then made to load
the agent module. The target has to be a Node.js process of the same user, and
must not have an inspector open already.

----------------------------------------------------------------------------

# Running jHiccup using the wrapper command:

In the wrapper form, all it takes is adding the word "jHiccup" in front of
whatever the invocation command line is.

For example, if your program were normally executed as:

    node <node args> myApplication.js -a -b -c

The launch line would become:

    jHiccup node <node args> myApplication.js -a -b -c

or, to override the defaults by making the recording start delay 60 seconds
and log to hlog, it would become:

    jHiccup -d 60000 -l hlog node <node args> myApplication.js -a -b -c

The package also includes a simple idle program to facilitate sanity checks
without an external program. Here is a simple sanity test example: jHiccup
with a 4 sec delay on recording start, wrapping an idle run that does nothing
for 30 seconds and exits:

    % jHiccup -d 4000 node <jHiccup>/bin/jhiccup-idle.js -t 30000

[Run `jHiccup` with an invalid option for the full usage message.]

----------------------------------------------------------------------------

# Using a control process to concurrently record baseline idle load hiccups:

It is often useful to compare the hiccup behavior experienced by a running
application with a "control" hiccup level of an idle workload, running on
the same system and at the same time as the observed application. To make
such control measurement convenient, jHiccup supports a `-c` option that will
launch a concurrently executing "control process" and will separately log
hiccup information of an idle workload running in a separate process for the
duration of the instrumented application run. When selected, the control
process log file name will match the one used for the launching application,
followed with a `.c`. The control process ends when the process that started
it ends.

For example:

    % jHiccup -l mylog -c node myApplication.js -a -b -c

Will produce log file `mylog` detailing the hiccup behavior during the
execution of `myApplication.js`, as well as a log file `mylog.c` detailing the
hiccup behavior of an idle workload running in a separate process at the same
time.

----------------------------------------------------------------------------

# Log file name recognizes and fills in %pid , %date , and %host terms

When a log file name is specified with the `-l` option, the terms `%pid`,
`%date`, and `%host` will be filled in with the appropriate information.
The default log file name setting is simply `hiccup.%date.%pid.hlog`.

----------------------------------------------------------------------------

# Using jHiccup to process latency log files:

`jhiccup-meter` supports a mode `-f` that will take latency input from a file
instead of recording it. This is useful for producing jHiccup-style text and
graphical output for recorded latency data collected by some other means.

When provided to the `-f` option, an input file is expected to contain two
white-space delimited values per line (in either integer or real number
format), representing a time stamp and a measured latency, both in millisecond
units.

It's important to note that the default "expected interval between samples"
resolution in jHiccup is 1 millisecond. When processing input files, it is
imperative that an appropriate value be supplied to the `-r` option, and that
this value correctly represent the expected interval between samples in the
provided input file. The meter will use this parameter to determine whether
additional, artificial values should be added to the histogram recording,
between input samples that are farther apart in time than the expected
interval specified to the `-r` option. This behavior corrects for "coordinated
omission" situations (where long response times lead to "skipped" requests that
would have typically correlated with "bad" response times). A "large" value
(e.g. `-r 100000`) can easily be specified to avoid any correction of this
situation.

Example:

    % jhiccup-meter -i 1000 -f inputLatencies -l latencies.hlog

----------------------------------------------------------------------------

# Using jHiccup to process pause logs:

When run in the file injection mode (`-f`), `jhiccup-meter` supports an
optional "fill zeros" (`-fz`) mode. This mode is useful for processing input
that represents pause events rather than latencies, for example pauses parsed
out of a garbage collection log.

When provided to the `-f` option, in conjunction with a `-fz` option, an input
file is expected to contain two white-space delimited values per line (in
either integer or real number format), representing a time stamp and a measured
length of a pause, both in millisecond units.

Example (turning a log of "timestamp pauseLength" lines into a hiccup log):

    % jhiccup-meter -i 1000 -f pauses.log -fz -l pauses.hlog

----------------------------------------------------------------------------

# Note: Use of HdrHistogram.

jHiccup depends on and makes systemic use of HdrHistogram to collect and
report on the statistical distribution of hiccups. The histogram
implementation and the histogram log processor included here are ports of
HdrHistogram 2.1.12, whose sources and documentation can be found on GitHub,
at http://hdrhistogram.github.io/HdrHistogram/

----------------------------------------------------------------------------

# Testing jHiccup:

    % npm test

which runs the test files under `test/` with the Node.js test runner.

[example plot]:https://raw.github.com/giltene/jHiccup/master/examplePlot.png "Example jHiccup plot"
