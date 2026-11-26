'use strict';

/**
 * jHiccup: a platform pause measurement tool.
 *
 * HiccupMeter measures the responsiveness of the platform it runs on by
 * repeatedly sleeping for a given interval (-r resolutionMs, 1 msec by default)
 * and recording how long it actually took to wake up, in an HdrHistogram
 * interval log. It can run as a program, inside another Node.js process as an
 * agent (see agent.js and preload.js), or process a file of recorded
 * timestamp/latency pairs instead of sampling (-f).
 *
 * This is a port of org.jhiccup.HiccupMeter and reproduces its behaviour,
 * including its command line parsing and the exact text of its log files.
 */

const path = require('node:path');
const childProcess = require('node:child_process');
const v8 = require('node:v8');

const io = require('./java/io');
const { Scanner } = require('./java/scanner');
const { formatLogFileDate, dateToString } = require('./java/time');
const { parentOf, nameOf, resolveFile } = require('./java/file');
const {
  parseDouble, parseLong, parseInt10, doubleToLong, doubleToString, toLong, replaceAllLiteral,
  LONG_MAX,
} = require('./java/lang');
const {
  exception, isJavaThrowable, JavaThrowable,
} = require('./java/throwable');
const { SingleWriterRecorder } = require('./hdr/recorder');
const { HistogramLogWriter } = require('./hdr/log-writer');

const VERSION = '2.0.11-SNAPSHOT';
const versionString = `jHiccup version ${VERSION}`;
const defaultHiccupLogFileName = 'hiccup.%date.%pid.hlog';

const METER_COMMAND = path.join(__dirname, '..', 'bin', 'jhiccup-meter.js');
const AVOID_RECURSION_VARIABLE = 'JHICCUP_AVOID_RECURSION';
const AGENT_ARGS_VARIABLE = 'JHICCUP_AGENT_ARGS';

class HiccupMeterConfiguration {
  constructor(args, defaultLogFileName) {
    this.terminateWithStdInput = false;
    this.resolutionMs = 1.0;
    this.runTimeMs = 0n;
    this.reportingIntervalMs = 5000n;
    this.startDelayMs = 0n;
    this.startDelayMsExplicitlySpecified = false;

    this.verbose = false;
    this.allocateObjects = false;
    this.logFileName = defaultLogFileName;
    this.logFileExplicitlySpecified = false;
    this.inputFileName = null;
    this.fillInZerosInInputFile = false;
    this.logFormatCsv = false;

    this.launchControlProcess = false;
    this.launchControlProcessHeapSizeMBFilter = 0n;
    this.controlProcessLogFileName = null;
    this.controlProcessCommand = null;
    this.controlProcessJvmArgsExplicitlySpecified = false;
    this.controlProcessJvmArgs = undefined;

    this.attachToProcess = false;
    this.pidOfProcessToAttachTo = null;
    this.agentJarFileName = null;
    this.agentArgs = null;

    this.startTimeAtZero = false;

    this.lowestTrackableValue = 1000n * 20n;
    this.highestTrackableValue = 30n * 24n * 3600n * 1000n * 1000n * 1000n;
    this.numberOfSignificantValueDigits = 2;

    this.error = false;
    this.errorMessage = '';

    this.parse(args);
  }

  parse(args) {
    try {
      for (let i = 0; i < args.length; ++i) {
        if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-0') {
          this.startTimeAtZero = true;
        } else if (args[i] === '-a') {
          this.allocateObjects = true;
        } else if (args[i] === '-p') {
          this.attachToProcess = true;
          this.pidOfProcessToAttachTo = argumentAt(args, ++i);
        } else if (args[i] === '-j') {
          this.agentJarFileName = argumentAt(args, ++i);
        } else if (args[i] === '-terminateWithStdInput') {
          this.terminateWithStdInput = true;
        } else if (args[i] === '-i') {
          this.reportingIntervalMs = parseLong(argumentAt(args, ++i));
        } else if (args[i] === '-t') {
          this.runTimeMs = parseLong(argumentAt(args, ++i));
        } else if (args[i] === '-d') {
          this.startDelayMs = parseLong(argumentAt(args, ++i));
          this.startDelayMsExplicitlySpecified = true;
        } else if (args[i] === '-r') {
          this.resolutionMs = parseDouble(argumentAt(args, ++i));
        } else if (args[i] === '-s') {
          this.numberOfSignificantValueDigits = parseInt10(argumentAt(args, ++i));
        } else if (args[i] === '-l') {
          this.logFileName = argumentAt(args, ++i);
          this.logFileExplicitlySpecified = true;
        } else if (args[i] === '-f') {
          this.inputFileName = argumentAt(args, ++i);
          // Drop to ~1 nsec best-case resolution when processing files.
          this.lowestTrackableValue = 1n;
        } else if (args[i] === '-fz') {
          this.fillInZerosInInputFile = true;
        } else if (args[i] === '-c') {
          this.launchControlProcess = true;
        } else if (args[i] === '-cfmb') {
          this.launchControlProcessHeapSizeMBFilter = parseLong(argumentAt(args, ++i));
        } else if (args[i] === '-x') {
          this.controlProcessJvmArgs = argumentAt(args, ++i);
          this.controlProcessJvmArgsExplicitlySpecified = true;
        } else if (args[i] === '-o') {
          this.logFormatCsv = true;
        } else {
          throw exception(`Invalid args: ${args[i]}`);
        }
      }

      this.logFileName = this.fillInPidAndDate(this.logFileName);

      if (this.attachToProcess) {
        if (!this.startDelayMsExplicitlySpecified) {
          this.startDelayMs = 0n;
        }
        if (this.agentJarFileName === null) {
          throw exception('Invalid args, missing agent jar file name, specify with -j option');
        }
        this.agentArgs = `-d ${this.startDelayMs} -i ${this.reportingIntervalMs}`
          + `${this.startTimeAtZero ? ' -0' : ''} -s ${this.numberOfSignificantValueDigits}`
          + ` -r ${doubleToString(this.resolutionMs)}`;

        if (this.runTimeMs !== 0n) {
          this.agentArgs += ` -t ${this.runTimeMs}`;
        }
        if (this.logFileExplicitlySpecified) {
          this.agentArgs += ` -l ${this.logFileName}`;
        }
        if (this.launchControlProcess) {
          this.agentArgs += ' -c';
        }
        if (this.controlProcessJvmArgsExplicitlySpecified) {
          this.agentArgs += ` -x ${this.controlProcessJvmArgs}`;
        }
        if (this.verbose) {
          this.agentArgs += ' -v';
        }
        if (this.logFormatCsv) {
          this.agentArgs += ' -o';
        }
      }

      if (this.launchControlProcess && this.launchControlProcessHeapSizeMBFilter > 0n) {
        // The Node.js equivalent of the JVM's max heap size.
        const estimatedHeapMB = BigInt(Math.trunc(
          v8.getHeapStatistics().heap_size_limit / (1024 * 1024),
        ));
        if (estimatedHeapMB < this.launchControlProcessHeapSizeMBFilter) {
          this.launchControlProcess = false;
        }
      }

      if (this.launchControlProcess) {
        const parentFileNamePart = parentOf(this.logFileName);
        const childFileNamePart = nameOf(this.logFileName);
        // Derive control process log file name from logFileName:
        this.controlProcessLogFileName = resolveFile(parentFileNamePart,
          `${childFileNamePart}.c`);

        // Derive controlProcessCommand from our runtime, meter command and
        // parsed options:
        this.controlProcessCommand = process.execPath
          + (this.controlProcessJvmArgsExplicitlySpecified ? ` ${this.controlProcessJvmArgs}` : '')
          + ` ${METER_COMMAND}`
          + ` -l ${this.controlProcessLogFileName}`
          + ` -i ${this.reportingIntervalMs}`
          + ` -d ${this.startDelayMs}`
          + (this.startTimeAtZero ? ' -0' : '')
          + (this.logFormatCsv ? ' -o' : '')
          + ` -s ${this.numberOfSignificantValueDigits}`
          + ` -r ${doubleToString(this.resolutionMs)}`
          + ' -terminateWithStdInput';
      }
      if (this.resolutionMs < 0) {
        io.err.println('resolutionMs must be positive.');
        io.exit(1);
      }
    } catch (error) {
      if (!(error instanceof JavaThrowable)) {
        throw error;
      }
      this.error = true;
      this.errorMessage = 'Error: launched with the following args:\n';
      for (const arg of args) {
        this.errorMessage += `${arg} `;
      }
      this.errorMessage += '\nWhich was parsed as an error, indicated by the following '
        + `exception:\n${error}`;

      io.err.println(this.errorMessage);

      const validArgs = '"[-v] [-c] [-x controlProcessArgs] [-o] [-0] [-n] '
        + '[-p pidOfProcessToAttachTo] [-j jHiccupJarFileName] '
        + '[-i reportingIntervalMs] [-h] [-t runTimeMs] [-d startDelayMs] '
        + '[-l logFileName] [-r resolutionMs] [-terminateWithStdInput] [-f inputFileName]"\n';

      io.err.println(`valid arguments = ${validArgs}`);

      io.err.println(
        ' [-h]                        help\n'
        + ' [-v]                        verbose\n'
        + ' [-l logFileName]            Log hiccup information into logFileName and logFileName.hgrm\n'
        + '                             (will replace occurrences of %pid and %date with appropriate information)\n'
        + ' [-o]                        Output log files in CSV format\n'
        + ' [-c]                        Launch a control process in a separate JVM\n'
        + '                             logging hiccup data into logFileName.c and logFileName.c.hgrm\n'
        + ' [-cfmb controlProcessArgs]  Control process filter heap size (in MB): only launch control proc if\n'
        + "                             this process's heap size is larger than the -cfmb parameter\n"
        + ' [-x controlProcessArgs]     Pass additional args to the control process JVM\n'
        + ' [-p pidOfProcessToAttachTo] Attach to the process with given pid and inject jHiccup as an agent\n'
        + ' [-j jHiccupJarFileName]     File name for the jHiccup.jar file, and required with [-p] option above\n'
        + ' [-d startDelayMs]           Delay the beginning of hiccup measurement by\n'
        + '                             startDelayMs milliseconds [default 0]\n'
        + ' [-0]                        Start timestamps at 0 (as opposed to at JVM runtime at start point)\n'
        + ' [-a]                        Allocate a throwaway object on every sample [default false]\n'
        + ' [-i reportingIntervalMs]    Set reporting interval [default 5000]\n'
        + ' [-r resolutionMs]           Set sampling resolution in milliseconds [default 1]\n'
        + ' [-t runTimeMs]              Limit measurement time [default 0, for infinite]\n'
        + ' [-terminateWithStdInput]    Take over standard input, and terminate process when\n'
        + '                             standard input is severed (useful for control\n'
        + '                             processes that wish to terminate when their launching\n'
        + '                             parent does).\n'
        + ' [-f inputFileName]          Read timestamp and latency data from input file\n'
        + '                             instead of sampling it directly\n'
        + ' [-fz]                       (applies only in conjunction with -f) fill in blank time ranges'
        + '                             with zero values. Useful e.g. when processing GC-log derived input.\n'
        + ' [-s numberOfSignificantValueDigits]\n',
      );
    }
  }

  fillInPidAndDate(logFileName) {
    const processID = String(process.pid);
    const formattedDate = formatLogFileDate(Date.now());

    let name = replaceAllLiteral(logFileName, '%pid', processID);
    name = replaceAllLiteral(name, '%date', formattedDate);

    // Extract host name from environment variables or IP address:
    let host = process.env.HOSTNAME;
    if (host === undefined) {
      host = process.env.HOST;
    }
    if (host === undefined) {
      host = process.env.COMPUTERNAME;
    }
    if (host === undefined) {
      host = localHostName();
    }
    if (host !== null) {
      name = replaceAllLiteral(name, '%host', host);
    }
    return name;
  }
}

/** InetAddress.getLocalHost().getHostName(), or null when it cannot be resolved. */
function localHostName() {
  try {
    return require('node:os').hostname();
  } catch (error) {
    return null;
  }
}

function argumentAt(args, index) {
  if (index >= args.length) {
    throw new JavaThrowable('java.lang.ArrayIndexOutOfBoundsException', String(index));
  }
  return args[index];
}

/**
 * The measuring threads of the original are all daemon threads: they never keep
 * the process alive, which unref'd timers reproduce. The HiccupMeter program
 * keeps itself alive by "joining" the meter (see main()).
 */
function sleep(millis) {
  return new Promise((resolve) => {
    setTimeout(resolve, millis).unref();
  });
}

class HiccupRecorder {
  constructor(meter, recorder, allocateObjects) {
    this.meter = meter;
    this.recorder = recorder;
    this.allocateObjects = allocateObjects;
    this.doRun = true;
    this.finished = Promise.resolve();
  }

  start() {
    this.finished = this.run();
  }

  terminate() {
    this.doRun = false;
  }

  join() {
    return this.finished;
  }

  async getCurrentTimeMsecWithDelay(nextReportingTime) {
    const now = BigInt(Date.now());
    if (now < nextReportingTime) {
      await sleep(Number(nextReportingTime - now));
    }
    return now;
  }

  async run() {
    const { config } = this.meter;
    const resolutionNsec = doubleToLong(config.resolutionMs * 1000 * 1000);
    let shortestObservedDeltaTimeNsec = LONG_MAX;
    let timeBeforeMeasurement = LONG_MAX;
    while (this.doRun) {
      if (config.resolutionMs !== 0) {
        await sleepNanos(resolutionNsec);
        if (this.allocateObjects) {
          // Allocate an object to make sure potential allocation stalls are
          // measured.
          this.lastSleepTime = { value: timeBeforeMeasurement };
        }
      }
      const timeAfterMeasurement = process.hrtime.bigint();
      const deltaTimeNsec = timeAfterMeasurement - timeBeforeMeasurement;
      timeBeforeMeasurement = timeAfterMeasurement;

      if (deltaTimeNsec < 0n) {
        // On the very first iteration the delta will be negative, so skip it.
        continue;
      }
      if (deltaTimeNsec < shortestObservedDeltaTimeNsec) {
        shortestObservedDeltaTimeNsec = deltaTimeNsec;
      }
      const hiccupTimeNsec = deltaTimeNsec - shortestObservedDeltaTimeNsec;
      this.recorder.recordValueWithExpectedInterval(hiccupTimeNsec, resolutionNsec);
    }
  }
}

async function sleepNanos(nanos) {
  const millis = Number(nanos) / 1000000;
  // Sub-millisecond resolutions cannot be slept for, so yield instead.
  await sleep(millis >= 1 ? Math.round(millis) : 0);
}

class InputRecorder extends HiccupRecorder {
  constructor(meter, recorder, inputFileName) {
    super(meter, recorder, false);
    this.prevTimeMsec = 0n;
    this.inputLineTimeMsec = 0n;
    this.msecThatPrecedesInputLine = -1n;
    this.inputLineHiccupTimeMsec = -1;
    this.reportedAfterTerminate = false;
    let newScanner = null;
    try {
      newScanner = new Scanner(io.decode(io.readFile(inputFileName)));
    } catch (error) {
      if (!isJavaThrowable(error, 'java.io.FileNotFoundException')) {
        throw error;
      }
      io.err.println(`HiccupMeter: Failed to open input file "${inputFileName}"`);
      io.exit(-1);
    }
    this.scanner = newScanner;
  }

  processInputLine(scanner, recorder) {
    if (scanner.hasNextLine()) {
      try {
        // Timestamp and latency are both expected to be in millis.
        this.inputLineTimeMsec = doubleToLong(scanner.nextDouble());
        this.inputLineHiccupTimeMsec = scanner.nextDouble();
        this.msecThatPrecedesInputLine = this.meter.config.fillInZerosInInputFile
          ? toLong(this.inputLineTimeMsec - doubleToLong(Math.ceil(this.inputLineHiccupTimeMsec)))
          : this.inputLineTimeMsec;
        if (this.inputLineTimeMsec < this.prevTimeMsec) {
          // Input time is going backwards. Can't have that. Terminate.
          return -1n;
        }
        return this.inputLineTimeMsec;
      } catch (error) {
        if (isJavaThrowable(error, 'java.util.NoSuchElementException')) {
          return -1n;
        }
        throw error;
      }
    }
    return -1n;
  }

  ticksBetween(fromTimeMsec, toTimeMsec) {
    return doubleToLong(Number(toLong(toTimeMsec - fromTimeMsec)) / this.meter.config.resolutionMs);
  }

  getCurrentTimeMsecWithDelay(nextReportingTime) {
    const { config } = this.meter;
    const { recorder } = this;
    // Terminates either at the next reporting time, or when input is exhausted:
    do {
      if (nextReportingTime < this.msecThatPrecedesInputLine) {
        // Nothing in the input before the nextReportingTime:
        const numberOfTicksBeforeNextReportingTime = this.ticksBetween(this.prevTimeMsec,
          nextReportingTime);
        if (config.fillInZerosInInputFile && numberOfTicksBeforeNextReportingTime > 0n) {
          recorder.recordValueWithCount(0n, Number(numberOfTicksBeforeNextReportingTime));
        }
        // Indicate that we've processed input up to nextReportingTime:
        this.prevTimeMsec = nextReportingTime;
        return nextReportingTime;
      }
      if (this.msecThatPrecedesInputLine >= this.prevTimeMsec) {
        // Process previously read input:
        const numberOfTicksBeforeInputHiccup = this.ticksBetween(this.prevTimeMsec,
          this.msecThatPrecedesInputLine);
        if (config.fillInZerosInInputFile && numberOfTicksBeforeInputHiccup > 0n) {
          recorder.recordValueWithCount(0n, Number(numberOfTicksBeforeInputHiccup));
        }
        const hiccupTimeNsec = doubleToLong(this.inputLineHiccupTimeMsec * 1000000.0);
        recorder.recordValueWithExpectedInterval(hiccupTimeNsec,
          doubleToLong(config.resolutionMs * 1000000));
        // Processed input up to the end of the previously read line:
        this.prevTimeMsec = this.inputLineTimeMsec;
      }
      // Read next line:
    } while (this.processInputLine(this.scanner, recorder) >= 0n);

    if (!this.reportedAfterTerminate) {
      // Fill last report with zeros if/as needed:
      const numberOfTicksBeforeNextReportingTime = this.ticksBetween(this.prevTimeMsec,
        nextReportingTime);
      if (config.fillInZerosInInputFile && numberOfTicksBeforeNextReportingTime > 0n) {
        recorder.recordValueWithCount(0n, Number(numberOfTicksBeforeNextReportingTime));
      }
      this.reportedAfterTerminate = true;
      return nextReportingTime;
    }
    // Input exhausted:
    return -1n;
  }

  async run() {
    while (this.doRun) {
      await sleep(10);
    }
  }
}

class HiccupMeter {
  constructor(args, defaultLogFileName) {
    this.config = new HiccupMeterConfiguration(args, defaultLogFileName);
    this.log = io.PrintStream.open(this.config.logFileName);
    this.histogramLogWriter = new HistogramLogWriter(this.log);
    this.finished = Promise.resolve();
  }

  getVersionString() {
    return versionString;
  }

  start() {
    this.finished = this.run().catch((error) => {
      if (!(error instanceof JavaThrowable)) {
        throw error;
      }
      // The measuring thread dies with the exception printed, as in the original.
      io.printUncaughtException('HiccupMeter', error);
    });
  }

  join() {
    return this.finished;
  }

  createHiccupRecorder(recorder) {
    return new HiccupRecorder(this, recorder, this.config.allocateObjects);
  }

  terminateWithStdInputReader() {
    const exitOnSeveredInput = () => io.exit(1);
    process.stdin.on('end', exitOnSeveredInput);
    process.stdin.on('error', exitOnSeveredInput);
    process.stdin.on('data', () => {});
    process.stdin.resume();
    process.stdin.unref();
  }

  execProcess(command, processName, verbose) {
    if (verbose) {
      this.log.println(`# HiccupMeter Executing ${processName} command: ${command}`);
    }
    const parts = command.split(/\s+/).filter((part) => part.length > 0);
    const child = childProcess.spawn(parts[0], parts.slice(1), {
      stdio: ['pipe', 'ignore', 'ignore'],
      env: { ...process.env, [AVOID_RECURSION_VARIABLE]: 'true' },
    });
    child.on('error', () => {
      io.err.println(`HiccupMeter: ${processName} terminated.`);
    });
    child.unref();
    if (child.stdin !== null) {
      child.stdin.unref();
    }
  }

  async run() {
    const { config } = this;
    const recorder = new SingleWriterRecorder(config.lowestTrackableValue,
      config.highestTrackableValue, config.numberOfSignificantValueDigits);

    let intervalHistogram = null;
    let hiccupRecorder;

    const uptimeAtInitialStartTime = BigInt(Math.trunc(process.uptime() * 1000));
    let now = BigInt(Date.now());
    const jvmStartTime = now - uptimeAtInitialStartTime;
    let reportingStartTime = jvmStartTime;

    if (config.inputFileName === null) {
      // Normal operating mode. Launch a hiccup recorder, a process termination
      // monitor, and an optional control process:
      hiccupRecorder = this.createHiccupRecorder(recorder);
      if (config.terminateWithStdInput) {
        this.terminateWithStdInputReader();
      }
      if (config.controlProcessCommand !== null) {
        this.execProcess(config.controlProcessCommand, 'ControlProcess', config.verbose);
      }
    } else {
      // Take input from file instead of sampling it ourselves:
      hiccupRecorder = new InputRecorder(this, recorder, config.inputFileName);
    }

    this.histogramLogWriter.outputComment(`[Logged with ${this.getVersionString()}]`);
    this.histogramLogWriter.outputLogFormatVersion();

    let startTime;
    if (config.inputFileName === null) {
      if (config.startDelayMs > 0n) {
        // Run hiccup recorder during startDelayMs time to let code warm up:
        hiccupRecorder.start();
        while (config.startDelayMs > BigInt(Date.now()) - jvmStartTime) {
          await sleep(100);
        }
        hiccupRecorder.terminate();
        await hiccupRecorder.join();

        recorder.reset();
        hiccupRecorder = new HiccupRecorder(this, recorder, config.allocateObjects);
      }
      hiccupRecorder.start();
      startTime = BigInt(Date.now());
      if (config.startTimeAtZero) {
        reportingStartTime = startTime;
      }
      this.histogramLogWriter.outputStartTime(reportingStartTime);
      this.histogramLogWriter.setBaseTime(reportingStartTime);
    } else {
      // Reading from input file, not sampling ourselves:
      hiccupRecorder.start();
      now = await hiccupRecorder.getCurrentTimeMsecWithDelay(0n);
      reportingStartTime = now;
      while (config.startDelayMs > now - reportingStartTime) {
        now = await hiccupRecorder.getCurrentTimeMsecWithDelay(0n);
      }
      startTime = now;
      this.histogramLogWriter.outputComment(`[Data read from input file "${config.inputFileName}"`
        + ` at ${dateToString(Date.now())}]`);
    }

    this.histogramLogWriter.outputLegend();

    let nextReportingTime = toLong(startTime + config.reportingIntervalMs);
    let intervalStartTimeMsec = 0n;

    while (now >= 0n && (config.runTimeMs === 0n || config.runTimeMs >= now - startTime)) {
      // Can return -1 to indicate termination:
      now = await hiccupRecorder.getCurrentTimeMsecWithDelay(nextReportingTime);
      if (now >= nextReportingTime) {
        // Get the latest interval histogram and give the recorder a fresh
        // histogram for the next interval:
        intervalHistogram = recorder.getIntervalHistogram(intervalHistogram);

        while (now >= nextReportingTime) {
          nextReportingTime = toLong(nextReportingTime + config.reportingIntervalMs);
        }

        if (config.inputFileName !== null) {
          // When read from input file, use timestamps from file input for
          // start/end of log intervals:
          intervalHistogram.setStartTimeStamp(intervalStartTimeMsec);
          intervalHistogram.setEndTimeStamp(now);
          intervalStartTimeMsec = now;
        }

        if (intervalHistogram.getTotalCount() > 0) {
          this.histogramLogWriter.outputIntervalHistogram(intervalHistogram);
        }
      }
    }

    hiccupRecorder.terminate();
    await hiccupRecorder.join();
  }
}

function commonMain(args, exitOnError) {
  let hiccupMeter = null;
  try {
    hiccupMeter = new HiccupMeter(args, defaultHiccupLogFileName);

    if (hiccupMeter.config.attachToProcess) {
      const errorMessage = 'Cannot use -p option with HiccupMeter (use HiccupMeterAttacher instead)';
      if (exitOnError) {
        io.err.println(errorMessage);
        io.exit(1);
      } else {
        throw new JavaThrowable('java.lang.RuntimeException', `Error: ${errorMessage}`);
      }
    }

    if (hiccupMeter.config.error) {
      if (exitOnError) {
        io.exit(1);
      } else {
        throw new JavaThrowable('java.lang.RuntimeException',
          `Error: ${hiccupMeter.config.errorMessage}`);
      }
    }

    if (hiccupMeter.config.verbose) {
      hiccupMeter.log.print('# Executing: HiccupMeter');
      for (const arg of args) {
        hiccupMeter.log.print(` ${arg}`);
      }
      hiccupMeter.log.println('');
    }

    hiccupMeter.start();
  } catch (error) {
    if (!isJavaThrowable(error, 'java.io.FileNotFoundException')) {
      throw error;
    }
    io.err.println('HiccupMeter: Failed to open log file.');
    return null;
  }
  return hiccupMeter;
}

/** The HiccupMeter program. */
async function main(args) {
  const hiccupMeter = commonMain(args, true);
  if (hiccupMeter !== null) {
    // The meter, on its own, will not keep the process from exiting. If nothing
    // else is running (i.e. we are the main class), then keep the process from
    // exiting until the meter is done.
    const keepAlive = setInterval(() => {}, 1000);
    try {
      await hiccupMeter.join();
    } finally {
      clearInterval(keepAlive);
    }
  }
}

module.exports = {
  HiccupMeterConfiguration,
  HiccupMeter,
  commonMain,
  main,
  defaultHiccupLogFileName,
  versionString,
  VERSION,
  AVOID_RECURSION_VARIABLE,
  AGENT_ARGS_VARIABLE,
};
