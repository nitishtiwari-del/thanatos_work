/**
 * Port of `org.jhiccup.HiccupMeter`: a platform pause ("hiccup") measurement
 * tool that writes HdrHistogram interval logs.
 *
 * HiccupMeter runs as a thread in Java; here the sampling and reporting loops
 * are driven by timers, which the agent leaves unreferenced so that it never
 * keeps its host process alive.
 */

import fs from 'node:fs';
import os from 'node:os';
import v8 from 'node:v8';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';

import {
  ArrayIndexOutOfBoundsException,
  FileNotFoundException,
  JavaException,
  RuntimeException,
  NoSuchElementException,
  throwableToString,
} from './java/exceptions.js';
import { parseDouble, parseLong, parseInt as javaParseInt, doubleToString, doubleToLong } from './java/numbers.js';
import { dateToString, formatYyMMddHHmm } from './java/date.js';
import { replaceAllLiteralPattern } from './java/replace.js';
import { PrintStream, stderr } from './java/printstream.js';
import { reportUncaughtException } from './java/thread.js';
import { Scanner } from './java/scanner.js';
import { exitWhenStdInputSevered } from './java/stdin.js';
import { HistogramLogWriter } from './hdr/log-writer.js';
import { SingleWriterRecorder } from './hdr/recorder.js';

const VERSION = '2.0.11-SNAPSHOT';
const versionString = `jHiccup version ${VERSION}`;
const defaultHiccupLogFileName = 'hiccup.%date.%pid.hlog';

/** The module the agent is loaded from, named by `jHiccup`'s `-j` option. */
const AGENT_FILE = fileURLToPath(new URL('./agent.js', import.meta.url));
const METER_BIN = fileURLToPath(new URL('../bin/jhiccup-meter.js', import.meta.url));

const VALID_ARGS =
  '"[-v] [-c] [-x controlProcessArgs] [-o] [-0] [-n] [-p pidOfProcessToAttachTo] [-j jHiccupJarFileName] ' +
  '[-i reportingIntervalMs] [-h] [-t runTimeMs] [-d startDelayMs] ' +
  '[-l logFileName] [-r resolutionMs] [-terminateWithStdInput] [-f inputFileName]"\n';

const HELP_TEXT =
  ' [-h]                        help\n' +
  ' [-v]                        verbose\n' +
  ' [-l logFileName]            Log hiccup information into logFileName and logFileName.hgrm\n' +
  '                             (will replace occurrences of %pid and %date with appropriate information)\n' +
  ' [-o]                        Output log files in CSV format\n' +
  ' [-c]                        Launch a control process in a separate JVM\n' +
  '                             logging hiccup data into logFileName.c and logFileName.c.hgrm\n' +
  ' [-cfmb controlProcessArgs]  Control process filter heap size (in MB): only launch control proc if\n' +
  "                             this process's heap size is larger than the -cfmb parameter\n" +
  ' [-x controlProcessArgs]     Pass additional args to the control process JVM\n' +
  ' [-p pidOfProcessToAttachTo] Attach to the process with given pid and inject jHiccup as an agent\n' +
  ' [-j jHiccupJarFileName]     File name for the jHiccup.jar file, and required with [-p] option above\n' +
  ' [-d startDelayMs]           Delay the beginning of hiccup measurement by\n' +
  '                             startDelayMs milliseconds [default 0]\n' +
  ' [-0]                        Start timestamps at 0 (as opposed to at JVM runtime at start point)\n' +
  ' [-a]                        Allocate a throwaway object on every sample [default false]\n' +
  ' [-i reportingIntervalMs]    Set reporting interval [default 5000]\n' +
  ' [-r resolutionMs]           Set sampling resolution in milliseconds [default 1]\n' +
  ' [-t runTimeMs]              Limit measurement time [default 0, for infinite]\n' +
  ' [-terminateWithStdInput]    Take over standard input, and terminate process when\n' +
  '                             standard input is severed (useful for control\n' +
  '                             processes that wish to terminate when their launching\n' +
  '                             parent does).\n' +
  ' [-f inputFileName]          Read timestamp and latency data from input file\n' +
  '                             instead of sampling it directly\n' +
  ' [-fz]                       (applies only in conjunction with -f) fill in blank time ranges' +
  '                             with zero values. Useful e.g. when processing GC-log derived input.\n' +
  ' [-s numberOfSignificantValueDigits]\n';

/** `args[i]`, with Java's out-of-bounds exception text. */
function argAt(args, index) {
  if (index >= args.length) throw new ArrayIndexOutOfBoundsException(String(index));
  return args[index];
}

/** `new File(parent, name).getPath()` semantics for the control process log. */
function controlProcessLogFileNameFor(logFileName) {
  const normalized = logFileName.replace(/\/{2,}/g, '/').replace(/(?!^)\/+$/, '');
  const separator = normalized.lastIndexOf('/');
  const name = `${normalized.substring(separator + 1)}.c`;
  if (separator < 0) return name;
  const parent = separator === 0 ? '/' : normalized.substring(0, separator);
  return parent === '/' ? `/${name}` : `${parent}/${name}`;
}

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

    this.lowestTrackableValue = 1000 * 20;
    this.highestTrackableValue = 30 * 24 * 3600 * 1000 * 1000 * 1000;
    this.numberOfSignificantValueDigits = 2;

    this.error = false;
    this.errorMessage = '';

    try {
      for (let i = 0; i < args.length; ++i) {
        const arg = args[i];
        if (arg === '-v') this.verbose = true;
        else if (arg === '-0') this.startTimeAtZero = true;
        else if (arg === '-a') this.allocateObjects = true;
        else if (arg === '-p') {
          this.attachToProcess = true;
          this.pidOfProcessToAttachTo = argAt(args, ++i);
        } else if (arg === '-j') this.agentJarFileName = argAt(args, ++i);
        else if (arg === '-terminateWithStdInput') this.terminateWithStdInput = true;
        else if (arg === '-i') this.reportingIntervalMs = parseLong(argAt(args, ++i));
        else if (arg === '-t') this.runTimeMs = parseLong(argAt(args, ++i));
        else if (arg === '-d') {
          this.startDelayMs = parseLong(argAt(args, ++i));
          this.startDelayMsExplicitlySpecified = true;
        } else if (arg === '-r') this.resolutionMs = parseDouble(argAt(args, ++i));
        else if (arg === '-s') this.numberOfSignificantValueDigits = javaParseInt(argAt(args, ++i));
        else if (arg === '-l') {
          this.logFileName = argAt(args, ++i);
          this.logFileExplicitlySpecified = true;
        } else if (arg === '-f') {
          this.inputFileName = argAt(args, ++i);
          this.lowestTrackableValue = 1;
        } else if (arg === '-fz') this.fillInZerosInInputFile = true;
        else if (arg === '-c') this.launchControlProcess = true;
        else if (arg === '-cfmb') {
          this.launchControlProcessHeapSizeMBFilter = parseLong(argAt(args, ++i));
        } else if (arg === '-x') {
          this.controlProcessJvmArgs = argAt(args, ++i);
          this.controlProcessJvmArgsExplicitlySpecified = true;
        } else if (arg === '-o') this.logFormatCsv = true;
        else throw new JavaException(`Invalid args: ${arg}`);
      }

      this.logFileName = this.#fillInPidAndDate(this.logFileName);

      if (this.attachToProcess) {
        if (!this.startDelayMsExplicitlySpecified) this.startDelayMs = 0n;
        if (this.agentJarFileName === null) {
          throw new JavaException('Invalid args, missing agent jar file name, specify with -j option');
        }
        this.agentArgs =
          `-d ${this.startDelayMs}` +
          ` -i ${this.reportingIntervalMs}` +
          (this.startTimeAtZero ? ' -0' : '') +
          ` -s ${this.numberOfSignificantValueDigits}` +
          ` -r ${doubleToString(this.resolutionMs)}`;
        if (this.runTimeMs !== 0n) this.agentArgs += ` -t ${this.runTimeMs}`;
        if (this.logFileExplicitlySpecified) this.agentArgs += ` -l ${this.logFileName}`;
        if (this.launchControlProcess) this.agentArgs += ' -c';
        if (this.controlProcessJvmArgsExplicitlySpecified) {
          this.agentArgs += ` -x ${this.controlProcessJvmArgs}`;
        }
        if (this.verbose) this.agentArgs += ' -v';
        if (this.logFormatCsv) this.agentArgs += ' -o';
      }

      if (this.launchControlProcess && this.launchControlProcessHeapSizeMBFilter > 0n) {
        const estimatedHeapMB = Math.trunc(v8.getHeapStatistics().heap_size_limit / (1024 * 1024));
        if (estimatedHeapMB < this.launchControlProcessHeapSizeMBFilter) {
          this.launchControlProcess = false;
        }
      }

      if (this.launchControlProcess) {
        this.controlProcessLogFileName = controlProcessLogFileNameFor(this.logFileName);
        this.controlProcessCommand = [
          process.execPath,
          METER_BIN,
          '-l',
          this.controlProcessLogFileName,
          '-i',
          String(this.reportingIntervalMs),
          '-d',
          String(this.startDelayMs),
          ...(this.startTimeAtZero ? ['-0'] : []),
          ...(this.logFormatCsv ? ['-o'] : []),
          '-s',
          String(this.numberOfSignificantValueDigits),
          '-r',
          doubleToString(this.resolutionMs),
          '-terminateWithStdInput',
        ];
      }
      if (this.resolutionMs < 0) {
        stderr.println('resolutionMs must be positive.');
        process.exit(1);
      }
    } catch (e) {
      this.error = true;
      this.errorMessage = 'Error: launched with the following args:\n';
      for (const arg of args) this.errorMessage += `${arg} `;
      this.errorMessage += `\nWhich was parsed as an error, indicated by the following exception:\n${throwableToString(e)}`;
      stderr.println(this.errorMessage);
      stderr.println(`valid arguments = ${VALID_ARGS}`);
      stderr.println(HELP_TEXT);
    }
  }

  /** Expands `%pid`, `%date` and `%host` in a log file name. */
  #fillInPidAndDate(logFileName) {
    const processID = String(process.pid);
    const formattedDate = formatYyMMddHHmm(Date.now());
    logFileName = replaceAllLiteralPattern(logFileName, '%pid', processID);
    logFileName = replaceAllLiteralPattern(logFileName, '%date', formattedDate);
    let host = process.env.HOSTNAME;
    if (host === undefined) host = process.env.HOST;
    if (host === undefined) host = process.env.COMPUTERNAME;
    if (host === undefined) host = os.hostname();
    return replaceAllLiteralPattern(logFileName, '%host', host);
  }
}

/** The sampling loop; `HiccupMeter.HiccupRecorder` in Java. */
class HiccupRecorder {
  constructor(meter, recorder, allocateObjects) {
    this.meter = meter;
    this.recorder = recorder;
    this.allocateObjects = allocateObjects;
    this.doRun = true;
    this.lastSleepTimeObj = null;
  }

  terminate() {
    this.doRun = false;
  }

  async run() {
    const resolutionMs = this.meter.config.resolutionMs;
    const resolutionNsec = doubleToLong(resolutionMs * 1000 * 1000);
    let shortestObservedDeltaTimeNsec = Infinity;
    let timeBeforeMeasurement = null;
    while (this.doRun) {
      if (resolutionMs !== 0) {
        await this.meter.sleep(resolutionNsec / 1e6);
        if (this.allocateObjects) {
          // Allocate an object to make sure potential allocation stalls are measured.
          this.lastSleepTimeObj = { value: timeBeforeMeasurement };
        }
      } else {
        // Java spins here; yielding keeps the reporting loop running.
        await this.meter.yieldToEventLoop();
      }
      const timeAfterMeasurement = process.hrtime.bigint();
      if (timeBeforeMeasurement === null) {
        // Java's first iteration starts from Long.MAX_VALUE and is skipped.
        timeBeforeMeasurement = timeAfterMeasurement;
        continue;
      }
      const deltaTimeNsec = Number(timeAfterMeasurement - timeBeforeMeasurement);
      timeBeforeMeasurement = timeAfterMeasurement;
      if (deltaTimeNsec < 0) continue;
      if (deltaTimeNsec < shortestObservedDeltaTimeNsec) {
        shortestObservedDeltaTimeNsec = deltaTimeNsec;
      }
      this.recorder.recordValueWithExpectedInterval(
        deltaTimeNsec - shortestObservedDeltaTimeNsec,
        resolutionNsec,
      );
    }
  }
}

/** `HiccupMeter.InputRecorder`: replays timestamp/latency pairs from a file. */
class InputRecorder {
  constructor(meter, recorder, inputFileName) {
    this.meter = meter;
    this.recorder = recorder;
    this.prevTimeMsec = 0;
    this.inputLineTimeMsec = 0;
    this.msecThatPrecedesInputLine = -1;
    this.inputLineHiccupTimeMsec = -1;
    this.reportedAfterTerminate = false;
    let text = null;
    try {
      text = fs.readFileSync(inputFileName, 'utf8');
    } catch {
      stderr.println(`HiccupMeter: Failed to open input file "${inputFileName}"`);
      process.exit(255);
    }
    this.scanner = new Scanner(text);
  }

  #processInputLine() {
    if (this.scanner.hasNextLine()) {
      try {
        this.inputLineTimeMsec = doubleToLong(this.scanner.nextDouble());
        this.inputLineHiccupTimeMsec = this.scanner.nextDouble();
        this.msecThatPrecedesInputLine = this.meter.config.fillInZerosInInputFile
          ? this.inputLineTimeMsec - doubleToLong(Math.ceil(this.inputLineHiccupTimeMsec))
          : this.inputLineTimeMsec;
        if (this.inputLineTimeMsec < this.prevTimeMsec) return -1;
        return this.inputLineTimeMsec;
      } catch (e) {
        if (e instanceof NoSuchElementException) return -1;
        throw e;
      }
    }
    return -1;
  }

  terminate() {
    // The input recorder has no sampling loop to stop.
  }

  getCurrentTimeMsecWithDelay(nextReportingTime) {
    const config = this.meter.config;
    do {
      if (nextReportingTime < this.msecThatPrecedesInputLine) {
        const ticks = doubleToLong((nextReportingTime - this.prevTimeMsec) / config.resolutionMs);
        if (config.fillInZerosInInputFile && ticks > 0) {
          this.recorder.recordValueWithCount(0, ticks);
        }
        this.prevTimeMsec = nextReportingTime;
        return nextReportingTime;
      }
      if (this.msecThatPrecedesInputLine >= this.prevTimeMsec) {
        const ticks = doubleToLong(
          (this.msecThatPrecedesInputLine - this.prevTimeMsec) / config.resolutionMs,
        );
        if (config.fillInZerosInInputFile && ticks > 0) {
          this.recorder.recordValueWithCount(0, ticks);
        }
        this.recorder.recordValueWithExpectedInterval(
          doubleToLong(this.inputLineHiccupTimeMsec * 1000000.0),
          doubleToLong(config.resolutionMs * 1000000),
        );
        this.prevTimeMsec = this.inputLineTimeMsec;
      }
    } while (this.#processInputLine() >= 0);

    if (!this.reportedAfterTerminate) {
      const ticks = doubleToLong((nextReportingTime - this.prevTimeMsec) / config.resolutionMs);
      if (config.fillInZerosInInputFile && ticks > 0) {
        this.recorder.recordValueWithCount(0, ticks);
      }
      this.reportedAfterTerminate = true;
      return nextReportingTime;
    }
    return -1;
  }
}

class HiccupMeter {
  constructor(args, defaultLogFileName, { keepAlive = true } = {}) {
    this.config = new HiccupMeterConfiguration(args, defaultLogFileName);
    this.log = PrintStream.toFile(this.config.logFileName);
    this.histogramLogWriter = new HistogramLogWriter(this.log);
    this.keepAlive = keepAlive;
  }

  getVersionString() {
    return versionString;
  }

  /** A delay that only keeps the process alive when jHiccup is the main program. */
  sleep(millis) {
    return new Promise((resolve) => {
      const timer = setTimeout(resolve, millis);
      if (!this.keepAlive) timer.unref();
    });
  }

  yieldToEventLoop() {
    return new Promise((resolve) => setImmediate(resolve));
  }

  async #currentTimeMsecWithDelay(nextReportingTime) {
    const now = Date.now();
    if (now < nextReportingTime) await this.sleep(nextReportingTime - now);
    return now;
  }

  start() {
    this.runPromise = this.#run().catch((e) => reportUncaughtException('HiccupMeter', e));
    return this.runPromise;
  }

  async #run() {
    const config = this.config;
    const recorder = new SingleWriterRecorder(
      config.lowestTrackableValue,
      config.highestTrackableValue,
      config.numberOfSignificantValueDigits,
    );
    let intervalHistogram = null;
    let hiccupRecorder;
    let recorderLoop = null;

    const uptimeAtInitialStartTime = Math.round(process.uptime() * 1000);
    let now = Date.now();
    const jvmStartTime = now - uptimeAtInitialStartTime;
    let reportingStartTime = jvmStartTime;

    if (config.inputFileName === null) {
      hiccupRecorder = new HiccupRecorder(this, recorder, config.allocateObjects);
      if (config.terminateWithStdInput) exitWhenStdInputSevered();
      if (config.controlProcessCommand !== null) this.#execControlProcess();
    } else {
      hiccupRecorder = new InputRecorder(this, recorder, config.inputFileName);
    }

    this.histogramLogWriter.outputComment(`[Logged with ${this.getVersionString()}]`);
    this.histogramLogWriter.outputLogFormatVersion();

    let startTime;
    if (config.inputFileName === null) {
      if (config.startDelayMs > 0n) {
        recorderLoop = hiccupRecorder.run();
        while (config.startDelayMs > BigInt(Date.now() - jvmStartTime)) await this.sleep(100);
        hiccupRecorder.terminate();
        await recorderLoop;
        recorder.reset();
        hiccupRecorder = new HiccupRecorder(this, recorder, config.allocateObjects);
      }
      recorderLoop = hiccupRecorder.run();
      startTime = Date.now();
      if (config.startTimeAtZero) reportingStartTime = startTime;
      this.histogramLogWriter.outputStartTime(reportingStartTime);
      this.histogramLogWriter.setBaseTime(reportingStartTime);
    } else {
      now = reportingStartTime = hiccupRecorder.getCurrentTimeMsecWithDelay(0);
      while (config.startDelayMs > BigInt(now - reportingStartTime)) {
        now = hiccupRecorder.getCurrentTimeMsecWithDelay(0);
      }
      startTime = now;
      this.histogramLogWriter.outputComment(
        `[Data read from input file "${config.inputFileName}" at ${dateToString(Date.now())}]`,
      );
    }

    this.histogramLogWriter.outputLegend();

    const reportingIntervalMs = Number(config.reportingIntervalMs);
    const runTimeMs = Number(config.runTimeMs);
    let nextReportingTime = startTime + reportingIntervalMs;
    let intervalStartTimeMsec = 0;

    while (now >= 0 && (runTimeMs === 0 || runTimeMs >= now - startTime)) {
      now =
        config.inputFileName === null
          ? await this.#currentTimeMsecWithDelay(nextReportingTime)
          : hiccupRecorder.getCurrentTimeMsecWithDelay(nextReportingTime);
      if (now >= nextReportingTime) {
        intervalHistogram = recorder.getIntervalHistogram(intervalHistogram);
        while (now >= nextReportingTime) nextReportingTime += reportingIntervalMs;
        if (config.inputFileName !== null) {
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
    if (recorderLoop !== null) await recorderLoop;
  }

  /** `HiccupMeter.ExecProcess`: runs the control process for this process's life. */
  #execControlProcess() {
    const command = this.config.controlProcessCommand;
    if (this.config.verbose) {
      this.log.println(`# HiccupMeter Executing ControlProcess command: ${command.join(' ')}`);
    }
    try {
      const child = spawn(command[0], command.slice(1), {
        stdio: ['pipe', 'ignore', 'ignore'],
        env: { ...process.env, JHICCUP_AVOID_RECURSION: 'true' },
      });
      child.unref();
      if (typeof child.stdin.unref === 'function') child.stdin.unref();
      child.on('error', () => stderr.println('HiccupMeter: ControlProcess terminated.'));
    } catch {
      stderr.println('HiccupMeter: ControlProcess terminated.');
    }
  }
}

/** `HiccupMeter.commonMain`. */
function commonMain(args, exitOnError, options = {}) {
  let hiccupMeter = null;
  try {
    hiccupMeter = new HiccupMeter(args, defaultHiccupLogFileName, options);

    if (hiccupMeter.config.attachToProcess) {
      const errorMessage = 'Cannot use -p option with HiccupMeter (use HiccupMeterAttacher instead)';
      if (exitOnError) {
        stderr.println(errorMessage);
        process.exit(1);
      }
      throw new RuntimeException(`Error: ${errorMessage}`);
    }

    if (hiccupMeter.config.error) {
      if (exitOnError) process.exit(1);
      const failure = new RuntimeException(`Error: ${hiccupMeter.config.errorMessage}`);
      failure.alreadyReported = true;
      throw failure;
    }

    if (hiccupMeter.config.verbose) {
      hiccupMeter.log.print('# Executing: HiccupMeter');
      for (const arg of args) hiccupMeter.log.print(` ${arg}`);
      hiccupMeter.log.println('');
    }

    hiccupMeter.start();
  } catch (e) {
    if (!(e instanceof FileNotFoundException)) throw e;
    stderr.println('HiccupMeter: Failed to open log file.');
    return null;
  }
  return hiccupMeter;
}

/** `HiccupMeter.main`. */
async function main(args) {
  const hiccupMeter = commonMain(args, true);
  if (hiccupMeter !== null) await hiccupMeter.runPromise;
  return 0;
}

/** `String.split(regex)`, which drops trailing empty strings as Java does. */
function javaSplit(text, regex) {
  const parts = text.split(regex);
  while (parts.length > 0 && parts[parts.length - 1] === '') parts.pop();
  return parts;
}

/** The HiccupMeter argument list the agent derives from its option string. */
function parseAgentArgs(argsString) {
  return argsString !== null && argsString !== undefined && argsString !== ''
    ? javaSplit(argsString, /[ ,;]+/)
    : [];
}

/** `HiccupMeter.agentmain`. */
function agentmain(argsString) {
  if (process.env.JHICCUP_AVOID_RECURSION !== undefined) return null;
  const args = parseAgentArgs(argsString);
  try {
    return commonMain(args, false, { keepAlive: false });
  } catch (e) {
    if (!(e instanceof RuntimeException)) throw e;
    // A parse error has already been reported by the configuration itself.
    if (!e.alreadyReported) stderr.println(e.javaMessage);
    process.exit(1);
  }
}

export {
  HiccupMeter,
  HiccupMeterConfiguration,
  commonMain,
  main,
  agentmain,
  parseAgentArgs,
  defaultHiccupLogFileName,
  versionString,
  VERSION,
  AGENT_FILE,
  METER_BIN,
};
