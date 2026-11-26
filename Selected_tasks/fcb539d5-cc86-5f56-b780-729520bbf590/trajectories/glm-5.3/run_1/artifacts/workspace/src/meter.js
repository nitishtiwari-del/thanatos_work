'use strict';

// Port of jHiccup's org.jhiccup.HiccupMeter (2.0.11-SNAPSHOT) run loop, its
// HiccupRecorder/InputRecorder samplers and the SingleWriterRecorder behavior
// the meter relies on.

import fs from 'node:fs';
import { Histogram } from './hdr/histogram.js';
import { HistogramLogWriter } from './hdr/logwriter.js';
import { dateToString } from './java/jformat.js';
import { Scanner } from './java/jscanner.js';
import { systemExit, exceptionText } from './java/system.js';
import { FileNotFoundException } from './java/longmath.js';
import { JavaException } from './logprocessor.js';
import { HiccupMeterConfiguration, VERSION, defaultHiccupLogFileName } from './hiccupmeter.js';
import { spawn } from 'node:child_process';

const versionString = 'jHiccup version ' + VERSION;

// (long) cast, as used by the original's arithmetic:
export function doubleToLong(v) {
  if (typeof v === 'bigint') return v;
  if (Number.isNaN(v)) return 0n;
  if (v >= 9.223372036854776e18) return 9223372036854775807n;
  if (v <= -9.223372036854776e18) return -9223372036854775808n;
  return BigInt(Math.trunc(v));
}

export function sleep(ms, unref) {
  return new Promise((resolve) => {
    const t = setTimeout(() => resolve(), ms);
    if (unref && t.unref) t.unref();
  });
}

// ---------------------------------------------------------------------------
// SingleWriterRecorder
// ---------------------------------------------------------------------------
export class SingleWriterRecorder {
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    this.activeHistogram = new Histogram(lowestDiscernibleValue, highestTrackableValue,
      numberOfSignificantValueDigits);
    this.inactiveHistogram = null;
    this.activeHistogram.setStartTimeStamp(BigInt(Date.now()));
  }

  recordValueWithExpectedInterval(value, expectedInterval) {
    this.activeHistogram.recordValueWithExpectedInterval(value, expectedInterval);
  }

  recordValueWithCount(value, count) {
    this.activeHistogram.recordValueWithCount(value, count);
  }

  getIntervalHistogram(histogramToRecycle) {
    if (histogramToRecycle === undefined) histogramToRecycle = null;
    if (histogramToRecycle !== null) {
      this.validateFitAsReplacementHistogram(histogramToRecycle);
    }
    this.inactiveHistogram = histogramToRecycle;
    this.performIntervalSample();
    const sampledHistogram = this.inactiveHistogram;
    this.inactiveHistogram = null;
    return sampledHistogram;
  }

  reset() {
    this.performIntervalSample();
    this.performIntervalSample();
  }

  validateFitAsReplacementHistogram(replacementHistogram) {
    if ((this.activeHistogram.lowestDiscernibleValue !== replacementHistogram.lowestDiscernibleValue) ||
        (this.activeHistogram.numberOfSignificantValueDigits !==
          replacementHistogram.numberOfSignificantValueDigits)) {
      throw new JavaException('java.lang.IllegalStateException',
        'replacement histogram does not match a histogram previously returned by this recorder');
    }
  }

  performIntervalSample() {
    if (this.inactiveHistogram === null) {
      this.inactiveHistogram = this.activeHistogram.copy();
    }
    this.inactiveHistogram.reset();
    const temp = this.inactiveHistogram;
    this.inactiveHistogram = this.activeHistogram;
    this.activeHistogram = temp;
    const now = BigInt(Date.now());
    this.activeHistogram.setStartTimeStamp(now);
    this.inactiveHistogram.setEndTimeStamp(now);
  }
}

// ---------------------------------------------------------------------------
// HiccupMeter
// ---------------------------------------------------------------------------
export class HiccupMeter {
  constructor(args, defaultLogFileName, options) {
    options = options || {};
    this.name = 'HiccupMeter';
    this.agentMode = !!options.agentMode;
    this.config = new HiccupMeterConfiguration(args, defaultLogFileName);
    // Open the log file (as the Java constructor does, right after the config).
    // Java's FileOutputStream throws FileNotFoundException when the file
    // cannot be opened (or created):
    let fd;
    try {
      fd = fs.openSync(this.config.logFileName, 'w');
    } catch (e) {
      if (e && (e.code === 'ENOENT' || e.code === 'EACCES' || e.code === 'EISDIR' ||
          e.code === 'ENOTDIR' || e.code === 'ELOOP' || e.code === 'ENAMETOOLONG' ||
          e.code === 'EPERM' || e.code === 'EROFS' || e.code === 'EEXIST')) {
        throw new FileNotFoundException(this.config.logFileName + ' (No such file or directory)');
      }
      throw e;
    }
    this.log = openLogFile(fd);
    this.histogramLogWriter = new HistogramLogWriter(this.log);
  }

  createHiccupRecorder(recorder) {
    return new HiccupRecorder(this, recorder, this.config.allocateObjects);
  }

  getVersionString() {
    return versionString;
  }

  async run() {
    const config = this.config;
    const recorder = new SingleWriterRecorder(
      config.lowestTrackableValue,
      config.highestTrackableValue,
      config.numberOfSignificantValueDigits,
    );

    let intervalHistogram = null;

    const uptimeAtInitialStartTime = Math.trunc(process.uptime() * 1000);
    let now = BigInt(Date.now());
    const jvmStartTime = now - BigInt(uptimeAtInitialStartTime);
    let reportingStartTime = jvmStartTime;

    let hiccupRecorder;
    if (config.inputFileName === null) {
      // Normal operating mode.
      // Launch a hiccup recorder, a process termination monitor, and an
      // optional control process:
      hiccupRecorder = this.createHiccupRecorder(recorder);
      if (config.terminateWithStdInput) {
        startTerminateWithStdInputReader();
      }
      if (config.controlProcessCommand !== null) {
        this.controlProcess = startExecProcess(config.controlProcessCommand, 'ControlProcess',
          this.log, config.verbose);
      }
    } else {
      // Take input from file instead of sampling it ourselves.
      // Launch an input hiccup recorder, but no termination monitoring or
      // control process:
      hiccupRecorder = new InputRecorder(this, recorder, config.inputFileName);
    }

    this.histogramLogWriter.outputComment('[Logged with ' + this.getVersionString() + ']');
    this.histogramLogWriter.outputLogFormatVersion();

    try {
      let startTime;

      if (config.inputFileName === null) {
        // Normal operating mode:
        if (config.startDelayMs > 0n) {
          // Run hiccup recorder during startDelayMs time to let code warm up:
          await hiccupRecorder.start();
          while (config.startDelayMs > (BigInt(Date.now()) - jvmStartTime)) {
            await sleep(this.agentMode ? 100 : 100, this.agentMode);
          }
          await hiccupRecorder.terminate();
          await hiccupRecorder.join();

          recorder.reset();
          hiccupRecorder = this.createHiccupRecorder(recorder);
        }
        await hiccupRecorder.start();
        startTime = BigInt(Date.now());
        if (config.startTimeAtZero) {
          reportingStartTime = startTime;
        }

        this.histogramLogWriter.outputStartTime(reportingStartTime);
        this.histogramLogWriter.setBaseTime(reportingStartTime);
      } else {
        // Reading from input file, not sampling ourselves...:
        await hiccupRecorder.start();
        now = reportingStartTime = hiccupRecorder.getCurrentTimeMsecWithDelay(0n);

        while (config.startDelayMs > (now - reportingStartTime)) {
          now = hiccupRecorder.getCurrentTimeMsecWithDelay(0n);
        }

        startTime = now;

        this.histogramLogWriter.outputComment('[Data read from input file "' + config.inputFileName +
          '" at ' + dateToString(Date.now()) + ']');
      }

      this.histogramLogWriter.outputLegend();

      let nextReportingTime = startTime + config.reportingIntervalMs;
      let intervalStartTimeMsec = 0n;

      while ((now >= 0n) && ((config.runTimeMs === 0n) || (config.runTimeMs >= (now - startTime)))) {
        now = await hiccupRecorder.getCurrentTimeMsecWithDelay(nextReportingTime);
        if (now >= nextReportingTime) {
          // Get the latest interval histogram, recycle for the next interval:
          intervalHistogram = recorder.getIntervalHistogram(intervalHistogram);

          while (now >= nextReportingTime) {
            nextReportingTime += config.reportingIntervalMs;
          }

          if (config.inputFileName !== null) {
            // When read from input file, use timestamps from file input:
            intervalHistogram.setStartTimeStamp(intervalStartTimeMsec);
            intervalHistogram.setEndTimeStamp(now);
            intervalStartTimeMsec = now;
          }

          if (intervalHistogram.getTotalCount() > 0n) {
            this.histogramLogWriter.outputIntervalHistogram(intervalHistogram);
          }
        }
      }
    } catch (e) {
      if (e && e.interrupted) {
        if (config.verbose) {
          this.log.write('# HiccupMeter terminating...\n');
        }
      } else {
        throw e;
      }
    }

    await hiccupRecorder.terminate();
    await hiccupRecorder.join();
  }
}

// A PrintStream-over-file wrapper (Java's FileOutputStream + PrintStream).
function openLogFile(fd) {
  return {
    write(str) {
      fs.writeSync(fd, Buffer.from(str, 'utf8'));
      return true;
    },
    close() {
      try {
        fs.closeSync(fd);
      } catch (e) { /* already closed */ }
    },
  };
}

// ---------------------------------------------------------------------------
// The samplers
// ---------------------------------------------------------------------------
export class HiccupRecorder {
  constructor(meter, recorder, allocateObjects) {
    this.meter = meter;
    this.recorder = recorder;
    this.allocateObjects = allocateObjects;
    this.doRun = false;
    this.timer = null;
    this.lastSleepTimeObj = null;
  }

  async start() {
    this.doRun = true;
    const resolutionNsec = doubleToLong(this.meter.config.resolutionMs * 1000 * 1000);
    this.resolutionNsec = resolutionNsec;
    if (resolutionNsec > 0n) {
      const interval = Number(resolutionNsec) / 1e6;
      // As with the original's thread, the first iteration's delta (measured
      // against Long.MAX_VALUE) is negative and skipped:
      let shortestObservedDeltaTimeNsec = 9223372036854775807n;
      let timeBeforeMeasurement = 9223372036854775807n;
      const self = this;
      const tick = () => {
        if (!self.doRun) return;
        // (the sleep is the timer delay itself; the measured delta between
        // consecutive ticks is the sample, as with the original's sleep)
        const timeAfterMeasurement = process.hrtime.bigint();
        const deltaTimeNsec = BigInt.asIntN(64, timeAfterMeasurement - timeBeforeMeasurement);
        timeBeforeMeasurement = timeAfterMeasurement;

        if (deltaTimeNsec >= 0n) {
          if (deltaTimeNsec < shortestObservedDeltaTimeNsec) {
            shortestObservedDeltaTimeNsec = deltaTimeNsec;
          }
          const hiccupTimeNsec = deltaTimeNsec - shortestObservedDeltaTimeNsec;
          self.recorder.recordValueWithExpectedInterval(hiccupTimeNsec, self.resolutionNsec);
          if (self.allocateObjects) {
            // Allocate an object to make sure potential allocation stalls are measured:
            self.lastSleepTimeObj = timeBeforeMeasurement;
          }
        }
        // The recorder is a daemon thread in the original: it must never keep
        // the process alive (the meter's reporting waits do that when needed).
        self.timer = setTimeout(tick, interval);
        if (self.timer.unref) self.timer.unref();
      };
      this.timer = setTimeout(tick, interval);
      if (this.timer.unref) this.timer.unref();
    }
  }

  async terminate() {
    this.doRun = false;
  }

  async join() {
    if (this.timer !== null && this.timer !== undefined) {
      clearTimeout(this.timer);
      this.timer = null;
    }
  }

  getCurrentTimeMsecWithDelay(nextReportingTime) {
    const now = BigInt(Date.now());
    return sleepUntil(now, nextReportingTime, this.meter.agentMode);
  }
}

export class InputRecorder extends HiccupRecorder {
  constructor(meter, recorder, inputFileName) {
    super(meter, recorder, false);
    this.prevTimeMsec = 0n;
    this.inputLineTimeMsec = 0n;
    this.msecThatPrecedesInputLine = -1n;
    this.inputLineHiccupTimeMsec = -1;
    this.reportedAfterTerminate = false;
    // Open the input file as the Java constructor does:
    let text;
    try {
      const data = fs.readFileSync(inputFileName);
      text = data.toString('utf8');
    } catch (e) {
      if (e.code === 'ENOENT' || e.code === 'EACCES' || e.code === 'EISDIR' || e.code === 'ELOOP' ||
          e.code === 'ENOTDIR' || e.code === 'ENAMETOOLONG') {
        process.stderr.write('HiccupMeter: Failed to open input file "' + inputFileName + '"\n');
        systemExit(-1);
      }
      throw e;
    }
    this.scanner = new Scanner(text, 'default');
  }

  processInputLine() {
    if (this.scanner.hasNextLine()) {
      try {
        this.inputLineTimeMsec = doubleToLong(this.scanner.nextDouble());
        this.inputLineHiccupTimeMsec = this.scanner.nextDouble();
        this.msecThatPrecedesInputLine = this.meter.config.fillInZerosInInputFile
          ? this.inputLineTimeMsec - BigInt(Math.ceil(this.inputLineHiccupTimeMsec))
          : this.inputLineTimeMsec;
        if (this.inputLineTimeMsec < this.prevTimeMsec) {
          return -1n; // Input time is going backwards. Can't have that. Terminate.
        }
        return this.inputLineTimeMsec;
      } catch (e) {
        if (e && e.name === 'java.util.NoSuchElementException') {
          return -1n;
        }
        throw e;
      }
    }
    return -1n;
  }

  // Java's InputRecorder overrides run() to just sleep in a loop: no live
  // sampling happens in -f mode (the input file drives the recording, through
  // getCurrentTimeMsecWithDelay below):
  async start() {
    this.doRun = true;
  }

  async join() {
    // (no sampling timer to stop)
  }

  getCurrentTimeMsecWithDelay(nextReportingTime) {
    const config = this.meter.config;
    const recorder = this.recorder;
    // The following loop will terminate either at the next reporting time, or
    // when input is exhausted:
    do {
      if (nextReportingTime < this.msecThatPrecedesInputLine) {
        // Nothing in the input before the nextReportingTime:
        const numberOfTicksBeforeNextReportingTime =
          doubleToLong((Number(nextReportingTime - this.prevTimeMsec)) / config.resolutionMs);
        if (config.fillInZerosInInputFile && (numberOfTicksBeforeNextReportingTime > 0n)) {
          recorder.recordValueWithCount(0n, numberOfTicksBeforeNextReportingTime);
        }
        // Indicate that we've processed input up to nextReportingTime:
        this.prevTimeMsec = nextReportingTime;
        return nextReportingTime;
      } else if (this.msecThatPrecedesInputLine >= this.prevTimeMsec) {
        // Process previously read input:
        const numberOfTicksBeforeInputHiccup =
          doubleToLong((Number(this.msecThatPrecedesInputLine - this.prevTimeMsec)) /
            config.resolutionMs);
        if (config.fillInZerosInInputFile && (numberOfTicksBeforeInputHiccup > 0n)) {
          recorder.recordValueWithCount(0n, numberOfTicksBeforeInputHiccup);
        }

        const hiccupTimeNsec = doubleToLong(this.inputLineHiccupTimeMsec * 1000000.0);
        recorder.recordValueWithExpectedInterval(hiccupTimeNsec,
          doubleToLong(config.resolutionMs * 1000000));

        // indicate that we've processed input up to the end of the previously
        // read line:
        this.prevTimeMsec = this.inputLineTimeMsec;
      }
      // Read next line:
    } while (this.processInputLine() >= 0n);

    if (!this.reportedAfterTerminate) {
      // Fill last report with zeros if/as needed:
      const numberOfTicksBeforeNextReportingTime =
        doubleToLong((Number(nextReportingTime - this.prevTimeMsec)) / config.resolutionMs);
      if (config.fillInZerosInInputFile && (numberOfTicksBeforeNextReportingTime > 0n)) {
        recorder.recordValueWithCount(0n, numberOfTicksBeforeNextReportingTime);
      }
      this.reportedAfterTerminate = true;
      return nextReportingTime;
    }
    // Input exhausted :
    return -1n;
  }
}

// Java's getCurrentTimeMsecWithDelay: returns the time captured before the
// (optional) wait. In agent mode the wait must not keep the host process
// alive; in standalone mode it must (the main thread joins the meter).
export function sleepUntil(now, nextReportingTime, unref) {
  if (now < nextReportingTime) {
    return new Promise((resolve) => {
      const t = setTimeout(() => resolve(now), Number(nextReportingTime - now));
      if (unref && t.unref) t.unref();
    });
  }
  return now;
}

// State of the standard-input termination monitor: the standalone meter ends
// the process with status 1 when stdin is severed, but must stop monitoring
// (and let the process exit naturally) once the meter itself has ended.
let stdinMonitorActive = false;

function startTerminateWithStdInputReader() {
  // Reading standard input; when it is severed, exit with status 1.
  stdinMonitorActive = true;
  process.stdin.on('end', () => { if (stdinMonitorActive) process.exit(1); });
  process.stdin.on('close', () => { if (stdinMonitorActive) process.exit(1); });
  process.stdin.on('error', () => { if (stdinMonitorActive) process.exit(1); });
  process.stdin.resume();
}

function stopStdinMonitor() {
  // Java's main thread returns once the meter thread ends, and the JVM exits
  // regardless of the (daemon) stdin reader thread. Release the handle that
  // keeps the event loop alive without triggering the termination monitors:
  stdinMonitorActive = false;
  try {
    if (process.stdin && typeof process.stdin.destroy === 'function') {
      process.stdin.destroy();
    }
  } catch (e) { /* already destroyed */ }
}

function startExecProcess(command, processName, log, verbose) {
  if (verbose) {
    log.write('# HiccupMeter Executing ' + processName + ' command: ' + command + '\n');
  }
  // Java's Runtime.exec(String) tokenizes the command on whitespace:
  const commandParts = command.split(/\s+/).filter((tok) => tok.length > 0);
  let p;
  try {
    p = spawn(commandParts[0], commandParts.slice(1),
      { stdio: ['pipe', 'inherit', 'inherit'], detached: false });
    // The control process runs with -terminateWithStdInput: it ends when this
    // process does (its stdin pipe is severed). Like the original's daemon
    // ExecProcess thread, it must not keep this process alive:
    if (p.unref) p.unref();
    p.on('error', () => {
      process.stderr.write('HiccupMeter: ' + processName + ' terminated.\n');
    });
  } catch (e) {
    process.stderr.write('HiccupMeter: ' + processName + ' terminated.\n');
    return null;
  }
  return p;
}

// ---------------------------------------------------------------------------
// Entry points
// ---------------------------------------------------------------------------
export function commonMain(args, exitOnError, options) {
  options = options || {};
  let hiccupMeter = null;
  try {
    hiccupMeter = new HiccupMeter(args, defaultHiccupLogFileName, options);

    if (hiccupMeter.config.attachToProcess) {
      const errorMessage = 'Cannot use -p option with HiccupMeter (use HiccupMeterAttacher instead)';
      if (exitOnError) {
        process.stderr.write(errorMessage + '\n');
        systemExit(1);
      } else {
        throw new JavaException('java.lang.RuntimeException', 'Error: ' + errorMessage);
      }
    }

    if (hiccupMeter.config.error) {
      if (exitOnError) {
        systemExit(1);
      } else {
        throw new JavaException('java.lang.RuntimeException', 'Error: ' + hiccupMeter.config.errorMessage);
      }
    }

    if (hiccupMeter.config.verbose) {
      hiccupMeter.log.write('# Executing: HiccupMeter');
      for (const arg of args) {
        hiccupMeter.log.write(' ' + arg);
      }
      hiccupMeter.log.write('\n');
    }
  } catch (e) {
    if (e instanceof FileNotFoundException) {
      process.stderr.write('HiccupMeter: Failed to open log file.\n');
    } else {
      throw e;
    }
    return hiccupMeter;
  }
  return hiccupMeter;
}

// Java's HiccupMeter.main: run the meter and wait for it to end.
export async function main(args, options) {
  const hiccupMeter = commonMain(args, true, options);
  if (hiccupMeter !== null && hiccupMeter !== undefined) {
    // The HiccupMeter thread, on it's own, will not keep the process from
    // exiting. If nothing else is running (i.e. we are the main class), keep
    // the main thread from exiting until the HiccupMeter thread does...
    try {
      await hiccupMeter.run();
    } finally {
      // The main thread returns when the meter thread ends; the JVM then
      // exits (a stdin monitor thread would not keep it alive):
      stopStdinMonitor();
    }
  }
}

export function agentArgsSplit(argsString) {
  if ((argsString === null) || (argsString === '')) {
    return [];
  }
  // Java's String.split("[ ,;]+") discards trailing empty strings:
  const parts = argsString.split(/[ ,;]+/);
  while (parts.length > 0 && parts[parts.length - 1] === '') {
    parts.pop();
  }
  return parts;
}

export async function agentmain(argsString) {
  const args = agentArgsSplit(argsString);
  const avoidRecursion = process.env.JHICCUP_AVOID_RECURSION !== undefined ||
    process.env['org.jhiccup.avoidRecursion'] !== undefined;
  if (avoidRecursion) {
    return; // If this is a -c invocation, we do not want the agent to do anything...
  }
  // commonMain prints the configuration error text (as the Java constructor
  // does) and throws on a configuration error. The caller decides what to do:
  const hiccupMeter = commonMain(args, false, { agentMode: true });
  if (hiccupMeter) {
    // Start the meter without keeping the host process alive:
    hiccupMeter.run().then(() => {}, (err) => {
      // The Java meter thread would die with an uncaught exception:
      process.stderr.write('Exception in thread "HiccupMeter" ' + exceptionText(err) + '\n');
    });
  }
}
