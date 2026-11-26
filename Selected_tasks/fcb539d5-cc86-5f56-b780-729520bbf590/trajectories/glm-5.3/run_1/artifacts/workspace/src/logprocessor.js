'use strict';

// Port of HdrHistogram 2.1.12's HistogramLogProcessor (the class the original
// jHiccupLogProcessor script runs), as a Node.js command.

import fs from 'node:fs';
import { format, dateToString } from './java/jformat.js';
import { FileNotFoundException, doubleToLong, IllegalStateException } from './java/longmath.js';
import { systemExit, SystemExit, exceptionText as sysExceptionText } from './java/system.js';
import { parseLong, parseIntJava, parseDouble, doubleToString } from './java/jdouble.js';
import { Scanner } from './java/jscanner.js';
import { HistogramLogReader } from './hdr/logreader.js';
import { Histogram } from './hdr/histogram.js';
import { DoubleHistogram } from './hdr/doublehistogram.js';
import { outputPercentileDistribution } from './hdr/histogram.js';

const VERSION = '2.1.12';
const versionString = 'Histogram Log Processor version ' + VERSION;

// A throwable that prints as "java.lang.X: message" (mirrors the Java class).
export class JavaException extends Error {
  constructor(className, message) {
    super(message);
    this.name = className;
  }
  toString() {
    return this.message === undefined || this.message === ''
      ? this.name : this.name + ': ' + this.message;
  }
}

// ---------------------------------------------------------------------------
// Configuration (HistogramLogProcessor.HistogramLogProcessorConfiguration)
// ---------------------------------------------------------------------------
export class HistogramLogProcessorConfiguration {
  constructor(args) {
    this.verbose = false;
    this.outputFileName = null;
    this.inputFileName = null;
    this.tag = null;
    this.rangeStartTimeSec = 0.0;
    this.rangeEndTimeSec = Number.MAX_VALUE;
    this.logFormatCsv = false;
    this.listTags = false;
    this.allTags = false;
    this.movingWindow = false;
    this.movingWindowPercentileToReport = 99.0;
    this.movingWindowLengthInMsec = 60000n; // 1 minute
    this.percentilesOutputTicksPerHalf = 5;
    this.outputValueUnitRatio = 1000000.0; // default to msec units for output.
    this.expectedIntervalForCoordinatedOmissionCorrection = 0.0;
    this.errorMessage = '';
    this.error = false;

    let askedForHelp = false;
    let i = 0;
    // Java's args[++i] throws java.lang.ArrayIndexOutOfBoundsException when
    // the option value is missing:
    const next = () => {
      if (i + 1 >= args.length) {
        throw new JavaException('java.lang.ArrayIndexOutOfBoundsException', String(i + 1));
      }
      return args[++i];
    };
    try {
      for (; i < args.length; ++i) {
        if (args[i] === '-csv') {
          this.logFormatCsv = true;
        } else if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-listtags') {
          this.listTags = true;
        } else if (args[i] === '-alltags') {
          this.allTags = true;
        } else if (args[i] === '-i') {
          this.inputFileName = next();
        } else if (args[i] === '-tag') {
          this.tag = next();
        } else if (args[i] === '-mwp') {
          this.movingWindowPercentileToReport = parseDouble(next());
          this.movingWindow = true;
        } else if (args[i] === '-mwpl') {
          this.movingWindowLengthInMsec = parseLong(next());
          this.movingWindow = true;
        } else if (args[i] === '-start') {
          this.rangeStartTimeSec = parseDouble(next());
        } else if (args[i] === '-end') {
          this.rangeEndTimeSec = parseDouble(next());
        } else if (args[i] === '-o') {
          this.outputFileName = next();
        } else if (args[i] === '-percentilesOutputTicksPerHalf') {
          this.percentilesOutputTicksPerHalf = parseIntJava(next());
        } else if (args[i] === '-outputValueUnitRatio') {
          this.outputValueUnitRatio = parseDouble(next());
        } else if (args[i] === '-correctLogWithKnownCoordinatedOmission') {
          this.expectedIntervalForCoordinatedOmissionCorrection = parseDouble(next());
        } else if (args[i] === '-h') {
          askedForHelp = true;
          throw new JavaException('java.lang.Exception', 'Help: ' + args[i]);
        } else {
          throw new JavaException('java.lang.Exception', 'Invalid args: ' + args[i]);
        }
      }
    } catch (e) {
      this.error = true;
      this.errorMessage = 'Error: ' + versionString + ' launched with the following args:\n';

      for (const arg of args) {
        this.errorMessage += arg + ' ';
      }
      if (!askedForHelp) {
        this.errorMessage += '\nWhich was parsed as an error, indicated by the following exception:\n' + e;
        process.stderr.write(this.errorMessage + '\n');
      }

      const validArgs =
        '"[-csv] [-v] [-i inputFileName] [-o outputFileName] [-tag tag] ' +
        '[-start rangeStartTimeSec] [-end rangeEndTimeSec] ' +
        '[-outputValueUnitRatio r] [-correctLogWithKnownCoordinatedOmission i] [-listtags]';

      process.stderr.write('valid arguments = ' + validArgs + '\n');

      process.stderr.write(
        ' [-h]                                         help\n' +
        ' [-v]                                         Provide verbose error output\n' +
        ' [-csv]                                       Use CSV format for output log files\n' +
        ' [-i logFileName]                             File name of Histogram Log to process (default is standard input)\n' +
        ' [-o outputFileName]                          File name to output to (default is standard output)\n' +
        ' [-tag tag]                                   The tag (default no tag) of the histogram lines to be processed\n' +
        ' [-start rangeStartTimeSec]                   The start time for the range in the file, in seconds (default 0.0)\n' +
        ' [-end rangeEndTimeSec]                       The end time for the range in the file, in seconds (default is infinite)\n' +
        ' [-outputValueUnitRatio r]                    The scaling factor by which to divide histogram recorded values units\n' +
        '                                              in output. [default = 1000000.0 (1 msec in nsec)]\n' +
        ' [-correctLogWithKnownCoordinatedOmission i]  When the supplied expected interval i is than 0, performs coordinated\n' +
        '                                              omission corection on the input log\'s interval histograms by adding\n' +
        '                                              missing values as appropriate based on the supplied expected interval\n' +
        '                                              value i (in wahtever units the log histograms were recorded with). This\n' +
        '                                              feature should only be used when the input log is known to have been\n' +
        '                                              recorded with coordinated ommisions, and when an expected interval is known.\n' +
        ' [-listtags]                                  list all tags found on histogram lines the input file.'
        + '\n');
      systemExit(1);
    }
  }
}

// (double) cast of a Java long value (BigInt or Number):
function jdoubleOf(v) {
  return typeof v === 'bigint' ? Number(v) : v;
}


// ---------------------------------------------------------------------------
// The processor
// ---------------------------------------------------------------------------
export class HistogramLogProcessor {
  constructor(args) {
    this.config = new HistogramLogProcessorConfiguration(args);
    this.lineNumber = 0;
    if (this.config.inputFileName !== null) {
      let text;
      try {
        const data = fs.readFileSync(this.config.inputFileName);
        text = data.toString('utf8');
      } catch (e) {
        if (e.code === 'ENOENT' || e.code === 'EACCES' || e.code === 'EISDIR' || e.code === 'ELOOP' ||
            e.code === 'ENOTDIR' || e.code === 'ENAMETOOLONG') {
          throw new FileNotFoundException(e.message);
        }
        throw e;
      }
      this.logReader = new HistogramLogReader(new Scanner(text, 'csv'));
    } else {
      this.logReader = new HistogramLogReader(new Scanner(readStdinSync(), 'csv'));
    }
  }

  outputTimeRange(log, title) {
    log.write(format('#[%s between %.3f and', [title, this.config.rangeStartTimeSec]));
    if (this.config.rangeEndTimeSec < Number.MAX_VALUE) {
      log.write(format(' %.3f', [this.config.rangeEndTimeSec]));
    } else {
      log.write(format(' %s', ['<Infinite>']));
    }
    log.write(format(' seconds (relative to StartTime)]\n', []));
  }

  outputStartTime(log, startTime) {
    log.write(format('#[StartTime: %.3f (seconds since epoch), %s]\n',
      [startTime, dateToString(doubleToLong(startTime * 1000.0))]));
  }

  copyCorrectedForCoordinatedOmission(inputHistogram) {
    let histogram = inputHistogram;
    if (histogram instanceof DoubleHistogram) {
      if (this.config.expectedIntervalForCoordinatedOmissionCorrection > 0.0) {
        histogram = histogram.copyCorrectedForCoordinatedOmission(
          this.config.expectedIntervalForCoordinatedOmissionCorrection);
      }
    } else if (histogram) {
      const expectedInterval = doubleToLong(this.config.expectedIntervalForCoordinatedOmissionCorrection);
      if (expectedInterval > 0n) {
        histogram = histogram.copyCorrectedForCoordinatedOmission(expectedInterval);
      }
    }
    return histogram;
  }

  getIntervalHistogram() {
    let histogram = null;
    try {
      histogram = this.logReader.nextIntervalHistogram(this.config.rangeStartTimeSec,
        this.config.rangeEndTimeSec);
      if (this.config.expectedIntervalForCoordinatedOmissionCorrection > 0.0) {
        histogram = this.copyCorrectedForCoordinatedOmission(histogram);
      }
    } catch (ex) {
      process.stderr.write('Log file parsing error at line number ' + this.lineNumber +
        ': line appears to be malformed.\n');
      if (this.config.verbose) {
        throw ex;
      }
      systemExit(1);
    }
    this.lineNumber++;
    return histogram;
  }

  getIntervalHistogramForTag(tag) {
    let histogram;
    if (tag === null || tag === undefined) {
      do {
        histogram = this.getIntervalHistogram();
      } while ((histogram !== null) && histogram.getTag() !== null);
    } else {
      do {
        histogram = this.getIntervalHistogram();
      } while ((histogram !== null) && tag !== histogram.getTag());
    }
    return histogram;
  }

  run() {
    const config = this.config;
    let timeIntervalLog = null;
    let movingWindowLog = null;
    let histogramPercentileLog = process.stdout;
    let firstStartTime = 0.0;
    let timeIntervalLogLegendWritten = false;
    let movingWindowLogLegendWritten = false;

    const movingWindowQueue = [];

    if (config.listTags) {
      const tags = new Set();
      let nullTagFound = false;
      let histogram;
      while ((histogram = this.getIntervalHistogram()) !== null) {
        const tag = histogram.getTag();
        if (tag !== null && tag !== undefined) {
          tags.add(histogram.getTag());
        } else {
          nullTagFound = true;
        }
      }
      process.stdout.write('Tags found in input file:\n');
      if (nullTagFound) {
        process.stdout.write('[NO TAG (default)]\n');
      }
      const sorted = [...tags].sort(); // TreeSet: natural String ordering
      for (const tag of sorted) {
        process.stdout.write(tag + '\n');
      }
      // listtags does nothing other than list tags:
      return;
    }

    let logFormat;
    let movingWindowLogFormat;
    if (config.logFormatCsv) {
      logFormat = '%.3f,%d,%.3f,%.3f,%.3f,%d,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f\n';
      movingWindowLogFormat = '%.3f,%d,%.3f,%.3f\n';
    } else {
      logFormat = '%4.3f: I:%d ( %7.3f %7.3f %7.3f ) T:%d ( %7.3f %7.3f %7.3f %7.3f %7.3f %7.3f )\n';
      movingWindowLogFormat = '%4.3f: I:%d P:%7.3f M:%7.3f\n';
    }

    try {
      if (config.outputFileName !== null) {
        try {
          timeIntervalLog = openPrintStream(config.outputFileName);
          this.outputTimeRange(timeIntervalLog, 'Interval percentile log');
        } catch (ex) {
          process.stderr.write('Failed to open output file ' + config.outputFileName + '\n');
          timeIntervalLog = null;
        }
        const hgrmOutputFileName = config.outputFileName + '.hgrm';
        try {
          histogramPercentileLog = openPrintStream(hgrmOutputFileName);
          this.outputTimeRange(histogramPercentileLog, 'Overall percentile distribution');
        } catch (ex) {
          process.stderr.write('Failed to open percentiles histogram output file ' + hgrmOutputFileName + '\n');
          histogramPercentileLog = process.stdout;
        }
        if (config.movingWindow) {
          const movingWindowOutputFileName = config.outputFileName + '.mwp';
          try {
            movingWindowLog = openPrintStream(movingWindowOutputFileName);
            this.outputTimeRange(movingWindowLog, 'Moving window log for ' +
              doubleToString(config.movingWindowPercentileToReport) + ' percentile');
          } catch (ex) {
            process.stderr.write('Failed to open moving window output file ' + movingWindowOutputFileName + '\n');
            movingWindowLog = null;
          }
        }
      }

      let intervalHistogram = this.getIntervalHistogramForTag(config.tag);
      const logUsesDoubleHistograms = intervalHistogram instanceof DoubleHistogram;

      if (!logUsesDoubleHistograms && intervalHistogram === null) {
        // Java dereferences the null interval histogram:
        throw new JavaException('java.lang.NullPointerException', '');
      }

      let accumulatedRegularHistogram = logUsesDoubleHistograms
        ? new Histogram(3)
        : intervalHistogram.copy();
      accumulatedRegularHistogram.reset();
      accumulatedRegularHistogram.setAutoResize(true);

      let accumulatedDoubleHistogram = logUsesDoubleHistograms
        ? intervalHistogram.copy()
        : new DoubleHistogram(3);
      accumulatedDoubleHistogram.reset();
      accumulatedDoubleHistogram.setAutoResize(true);

      let movingWindowSumHistogram = logUsesDoubleHistograms
        ? new DoubleHistogram(3)
        : new Histogram(3);

      while (intervalHistogram !== null) {
        // handle accumulated histogram:
        if (intervalHistogram instanceof DoubleHistogram) {
          if (!logUsesDoubleHistograms) {
            throw new IllegalStateException('Encountered a DoubleHistogram line in a log of Histograms.');
          }
          accumulatedDoubleHistogram.add(intervalHistogram);
        } else {
          if (logUsesDoubleHistograms) {
            throw new IllegalStateException('Encountered a Histogram line in a log of DoubleHistograms.');
          }
          accumulatedRegularHistogram.add(intervalHistogram);
        }

        const windowCutOffTimeStamp = BigInt.asIntN(64,
          intervalHistogram.getEndTimeStamp() - config.movingWindowLengthInMsec);
        // handle moving window:
        if (config.movingWindow) {
          // Add the current interval histogram to the moving window sums:
          if ((movingWindowSumHistogram instanceof DoubleHistogram) &&
              (intervalHistogram instanceof DoubleHistogram)) {
            movingWindowSumHistogram.add(intervalHistogram);
          } else if ((movingWindowSumHistogram instanceof Histogram) &&
              (intervalHistogram instanceof Histogram)) {
            movingWindowSumHistogram.add(intervalHistogram);
          }
          // Remove previous, now-out-of-window interval histograms from moving window:
          while (movingWindowQueue.length > 0 &&
              movingWindowQueue[0].getEndTimeStamp() <= windowCutOffTimeStamp) {
            const prevHist = movingWindowQueue.shift();
            if (movingWindowSumHistogram instanceof DoubleHistogram) {
              if (prevHist !== null) {
                movingWindowSumHistogram.subtract(prevHist);
              }
            } else if (movingWindowSumHistogram instanceof Histogram) {
              if (prevHist !== null) {
                movingWindowSumHistogram.subtract(prevHist);
              }
            }
          }
          // Add interval histogram to moving window previous intervals memory:
          movingWindowQueue.push(intervalHistogram);
        }

        if ((firstStartTime === 0.0) && (this.logReader.getStartTimeSec() !== 0.0)) {
          firstStartTime = this.logReader.getStartTimeSec();

          this.outputStartTime(histogramPercentileLog, firstStartTime);

          if (timeIntervalLog !== null) {
            this.outputStartTime(timeIntervalLog, firstStartTime);
          }
        }

        if (timeIntervalLog !== null) {
          if (!timeIntervalLogLegendWritten) {
            timeIntervalLogLegendWritten = true;
            if (config.logFormatCsv) {
              timeIntervalLog.write('"Timestamp","Int_Count","Int_50%","Int_90%","Int_Max","Total_Count",' +
                '"Total_50%","Total_90%","Total_99%","Total_99.9%","Total_99.99%","Total_Max"\n');
            } else {
              timeIntervalLog.write('Time: IntervalPercentiles:count ( 50% 90% Max ) TotalPercentiles:count ( 50% 90% 99% 99.9% 99.99% Max )\n');
            }
          }

          if (logUsesDoubleHistograms) {
            timeIntervalLog.write(format(logFormat, [
              ((Number(intervalHistogram.getEndTimeStamp()) / 1000.0) - this.logReader.getStartTimeSec()),
              intervalHistogram.getTotalCount(),
              jdoubleOf(intervalHistogram.getValueAtPercentile(50.0)) / config.outputValueUnitRatio,
              jdoubleOf(intervalHistogram.getValueAtPercentile(90.0)) / config.outputValueUnitRatio,
              intervalHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
              accumulatedDoubleHistogram.getTotalCount(),
              jdoubleOf(accumulatedDoubleHistogram.getValueAtPercentile(50.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedDoubleHistogram.getValueAtPercentile(90.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedDoubleHistogram.getValueAtPercentile(99.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedDoubleHistogram.getValueAtPercentile(99.9)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedDoubleHistogram.getValueAtPercentile(99.99)) / config.outputValueUnitRatio,
              accumulatedDoubleHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
            ]));
          } else {
            timeIntervalLog.write(format(logFormat, [
              ((Number(intervalHistogram.getEndTimeStamp()) / 1000.0) - this.logReader.getStartTimeSec()),
              intervalHistogram.getTotalCount(),
              jdoubleOf(intervalHistogram.getValueAtPercentile(50.0)) / config.outputValueUnitRatio,
              jdoubleOf(intervalHistogram.getValueAtPercentile(90.0)) / config.outputValueUnitRatio,
              intervalHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
              accumulatedRegularHistogram.getTotalCount(),
              jdoubleOf(accumulatedRegularHistogram.getValueAtPercentile(50.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedRegularHistogram.getValueAtPercentile(90.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedRegularHistogram.getValueAtPercentile(99.0)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedRegularHistogram.getValueAtPercentile(99.9)) / config.outputValueUnitRatio,
              jdoubleOf(accumulatedRegularHistogram.getValueAtPercentile(99.99)) / config.outputValueUnitRatio,
              accumulatedRegularHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
            ]));
          }
        }

        if (movingWindowLog !== null) {
          if (!movingWindowLogLegendWritten) {
            movingWindowLogLegendWritten = true;
            if (config.logFormatCsv) {
              movingWindowLog.write('"Timestamp","Window_Count","' +
                doubleToString(config.movingWindowPercentileToReport) + '%\'ile","Max"\n');
            } else {
              movingWindowLog.write('Time: WindoCount ' +
                doubleToString(config.movingWindowPercentileToReport) + "%'ile Max\n");
            }
          }
          if (intervalHistogram instanceof DoubleHistogram) {
            movingWindowLog.write(format(movingWindowLogFormat, [
              ((Number(intervalHistogram.getEndTimeStamp()) / 1000.0) - this.logReader.getStartTimeSec()),
              movingWindowSumHistogram.getTotalCount(),
              jdoubleOf(movingWindowSumHistogram.getValueAtPercentile(config.movingWindowPercentileToReport)) /
                config.outputValueUnitRatio,
              movingWindowSumHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
            ]));
          } else {
            movingWindowLog.write(format(movingWindowLogFormat, [
              ((Number(intervalHistogram.getEndTimeStamp()) / 1000.0) - this.logReader.getStartTimeSec()),
              movingWindowSumHistogram.getTotalCount(),
              jdoubleOf(movingWindowSumHistogram.getValueAtPercentile(config.movingWindowPercentileToReport)) /
                config.outputValueUnitRatio,
              movingWindowSumHistogram.getMaxValueAsDouble() / config.outputValueUnitRatio,
            ]));
          }
        }

        intervalHistogram = this.getIntervalHistogramForTag(config.tag);
      }

      if (logUsesDoubleHistograms) {
        accumulatedDoubleHistogram.outputPercentileDistribution(histogramPercentileLog,
          config.percentilesOutputTicksPerHalf, config.outputValueUnitRatio, config.logFormatCsv);
      } else {
        outputPercentileDistribution(accumulatedRegularHistogram, histogramPercentileLog,
          config.percentilesOutputTicksPerHalf, config.outputValueUnitRatio, config.logFormatCsv);
      }
    } finally {
      if (timeIntervalLog !== null) {
        timeIntervalLog.close();
      }
      if (movingWindowLog !== null) {
        movingWindowLog.close();
      }
      if (histogramPercentileLog !== process.stdout) {
        histogramPercentileLog.close();
      }
    }
  }
}

// A PrintStream-like wrapper over a file descriptor, mirroring the buffering
// behavior of new PrintStream(new FileOutputStream(name), false).
export function openPrintStream(fileName) {
  // new PrintStream(new FileOutputStream(name), false): the file is created and
  // truncated at construction, and every write goes straight to the file.
  const fd = fs.openSync(fileName, 'w');
  let closed = false;
  return {
    write(str) {
      if (!closed) {
        fs.writeSync(fd, Buffer.from(str, 'utf8'));
      }
      return true;
    },
    close() {
      if (!closed) {
        closed = true;
        fs.closeSync(fd);
      }
    },
  };
}

// A synchronous wait (used when a non-blocking standard input reports
// EAGAIN, to avoid a busy loop):
const sleepy = new Int32Array(new SharedArrayBuffer(4));
function waitMs(ms) {
  Atomics.wait(sleepy, 0, 0, ms);
}

export function readStdinSync() {
  const chunks = [];
  const buf = Buffer.alloc(65536);
  while (true) {
    let n;
    try {
      n = fs.readSync(0, buf, 0, buf.length, null);
    } catch (e) {
      if (e.code === 'EAGAIN') {
        waitMs(1);
        continue;
      }
      if (e.code === 'EOF') break;
      throw e;
    }
    if (n === 0) break;
    chunks.push(Buffer.from(buf.subarray(0, n)));
  }
  return Buffer.concat(chunks).toString('utf8');
}

export function main(args) {
  let processor;
  try {
    processor = new HistogramLogProcessor(args);
  } catch (ex) {
    if (ex instanceof FileNotFoundException) {
      process.stderr.write('failed to open input file.\n');
      return;
    }
    throw ex;
  }
  // Java runs the processing in a separate thread. An uncaught exception there
  // prints "Exception in thread "HistogramLogProcessor" <ex>" and the JVM
  // exits with status 0 (the main thread has already returned).
  try {
    processor.run();
  } catch (ex) {
    if (ex instanceof SystemExit) {
      throw ex; // System.exit(1): set the process status, printing nothing
    }
    process.stderr.write('Exception in thread "HistogramLogProcessor" ' + sysExceptionText(ex) + '\n');
    return;
  }
}
