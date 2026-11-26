'use strict';

// A port of HdrHistogram 2.1.12's HistogramLogProcessor, the program the
// original jHiccupLogProcessor script runs out of jHiccup.jar.

const { Histogram } = require('./histogram');
const { DoubleHistogram } = require('./double-histogram');
const { HistogramLogReader } = require('./log-reader');
const io = require('../java/io');
const { dateToString } = require('../java/time');
const {
  parseDouble, parseLong, parseInt10, doubleToLong, doubleToString,
} = require('../java/lang');
const {
  exception, illegalStateException, isJavaThrowable, JavaThrowable,
} = require('../java/throwable');

const VERSION_STRING = 'Histogram Log Processor version 2.1.12';
const THREAD_NAME = 'HistogramLogProcessor';

class HistogramLogProcessorConfiguration {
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
    this.movingWindowLengthInMsec = 60000n;
    this.percentilesOutputTicksPerHalf = 5;
    this.outputValueUnitRatio = 1000000.0;
    this.expectedIntervalForCoordinatedOmissionCorrection = 0.0;
    this.errorMessage = '';

    let askedForHelp = false;
    try {
      for (let i = 0; i < args.length; ++i) {
        if (args[i] === '-csv') {
          this.logFormatCsv = true;
        } else if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-listtags') {
          this.listTags = true;
        } else if (args[i] === '-alltags') {
          this.allTags = true;
        } else if (args[i] === '-i') {
          this.inputFileName = argumentAt(args, ++i);
        } else if (args[i] === '-tag') {
          this.tag = argumentAt(args, ++i);
        } else if (args[i] === '-mwp') {
          this.movingWindowPercentileToReport = parseDouble(argumentAt(args, ++i));
          this.movingWindow = true;
        } else if (args[i] === '-mwpl') {
          this.movingWindowLengthInMsec = parseLong(argumentAt(args, ++i));
          this.movingWindow = true;
        } else if (args[i] === '-start') {
          this.rangeStartTimeSec = parseDouble(argumentAt(args, ++i));
        } else if (args[i] === '-end') {
          this.rangeEndTimeSec = parseDouble(argumentAt(args, ++i));
        } else if (args[i] === '-o') {
          this.outputFileName = argumentAt(args, ++i);
        } else if (args[i] === '-percentilesOutputTicksPerHalf') {
          this.percentilesOutputTicksPerHalf = parseInt10(argumentAt(args, ++i));
        } else if (args[i] === '-outputValueUnitRatio') {
          this.outputValueUnitRatio = parseDouble(argumentAt(args, ++i));
        } else if (args[i] === '-correctLogWithKnownCoordinatedOmission') {
          this.expectedIntervalForCoordinatedOmissionCorrection = parseDouble(
            argumentAt(args, ++i),
          );
        } else if (args[i] === '-h') {
          askedForHelp = true;
          throw exception(`Help: ${args[i]}`);
        } else {
          throw exception(`Invalid args: ${args[i]}`);
        }
      }
    } catch (error) {
      if (!(error instanceof JavaThrowable)) {
        throw error;
      }
      this.errorMessage = `Error: ${VERSION_STRING} launched with the following args:\n`;
      for (const arg of args) {
        this.errorMessage += `${arg} `;
      }
      if (!askedForHelp) {
        this.errorMessage += '\nWhich was parsed as an error, indicated by the following '
          + `exception:\n${error}`;
        io.err.println(this.errorMessage);
      }

      const validArgs = '"[-csv] [-v] [-i inputFileName] [-o outputFileName] [-tag tag] '
        + '[-start rangeStartTimeSec] [-end rangeEndTimeSec] '
        + '[-outputValueUnitRatio r] [-correctLogWithKnownCoordinatedOmission i] [-listtags]';

      io.err.println(`valid arguments = ${validArgs}`);

      io.err.println(
        ' [-h]                                         help\n'
        + ' [-v]                                         Provide verbose error output\n'
        + ' [-csv]                                       Use CSV format for output log files\n'
        + ' [-i logFileName]                             File name of Histogram Log to process (default is standard input)\n'
        + ' [-o outputFileName]                          File name to output to (default is standard output)\n'
        + ' [-tag tag]                                   The tag (default no tag) of the histogram lines to be processed\n'
        + ' [-start rangeStartTimeSec]                   The start time for the range in the file, in seconds (default 0.0)\n'
        + ' [-end rangeEndTimeSec]                       The end time for the range in the file, in seconds (default is infinite)\n'
        + ' [-outputValueUnitRatio r]                    The scaling factor by which to divide histogram recorded values units\n'
        + '                                              in output. [default = 1000000.0 (1 msec in nsec)]\n'
        + ' [-correctLogWithKnownCoordinatedOmission i]  When the supplied expected interval i is than 0, performs coordinated\n'
        + '                                              omission corection on the input log\'s interval histograms by adding\n'
        + '                                              missing values as appropriate based on the supplied expected interval\n'
        + '                                              value i (in wahtever units the log histograms were recorded with). This\n'
        + '                                              feature should only be used when the input log is known to have been\n'
        + '                                              recorded with coordinated ommisions, and when an expected interval is known.\n'
        + ' [-listtags]                                  list all tags found on histogram lines the input file.',
      );
      io.exit(1);
    }
  }
}

function argumentAt(args, index) {
  if (index >= args.length) {
    throw new JavaThrowable('java.lang.ArrayIndexOutOfBoundsException', String(index));
  }
  return args[index];
}

class HistogramLogProcessor {
  constructor(args) {
    this.config = new HistogramLogProcessorConfiguration(args);
    this.lineNumber = 0;
    const input = this.config.inputFileName !== null
      ? io.readFile(this.config.inputFileName)
      : io.readAll(0);
    this.logReader = new HistogramLogReader(io.decode(input));
  }

  outputTimeRange(log, title) {
    log.format('#[%s between %.3f and', title, this.config.rangeStartTimeSec);
    if (this.config.rangeEndTimeSec < Number.MAX_VALUE) {
      log.format(' %.3f', this.config.rangeEndTimeSec);
    } else {
      log.format(' %s', '<Infinite>');
    }
    log.format(' seconds (relative to StartTime)]\n');
  }

  outputStartTime(log, startTime) {
    log.format('#[StartTime: %.3f (seconds since epoch), %s]\n',
      startTime, dateToString(doubleToLong(startTime * 1000)));
  }

  copyCorrectedForCoordinatedOmission(inputHistogram) {
    let histogram = inputHistogram;
    if (histogram instanceof DoubleHistogram) {
      if (this.config.expectedIntervalForCoordinatedOmissionCorrection > 0.0) {
        histogram = histogram.copyCorrectedForCoordinatedOmission(
          this.config.expectedIntervalForCoordinatedOmissionCorrection,
        );
      }
    } else if (histogram instanceof Histogram) {
      const expectedInterval = doubleToLong(
        this.config.expectedIntervalForCoordinatedOmissionCorrection,
      );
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
    } catch (error) {
      if (!isJavaThrowable(error, 'java.lang.RuntimeException')) {
        throw error;
      }
      io.err.println(`Log file parsing error at line number ${this.lineNumber}`
        + ': line appears to be malformed.');
      if (this.config.verbose) {
        throw error;
      } else {
        io.exit(1);
      }
    }
    this.lineNumber++;
    return histogram;
  }

  getIntervalHistogramWithTag(tag) {
    let histogram;
    if (tag === null) {
      do {
        histogram = this.getIntervalHistogram();
      } while (histogram !== null && histogram.getTag() !== null);
    } else {
      do {
        histogram = this.getIntervalHistogram();
      } while (histogram !== null && tag !== histogram.getTag());
    }
    return histogram;
  }

  run() {
    let timeIntervalLog = null;
    let movingWindowLog = null;
    let histogramPercentileLog = io.out;
    let firstStartTime = 0.0;
    let timeIntervalLogLegendWritten = false;
    let movingWindowLogLegendWritten = false;
    const movingWindowQueue = [];
    const { config } = this;

    if (config.listTags) {
      const tags = new Set();
      let nullTagFound = false;
      let histogram = this.getIntervalHistogram();
      while (histogram !== null) {
        const tag = histogram.getTag();
        if (tag !== null) {
          tags.add(tag);
        } else {
          nullTagFound = true;
        }
        histogram = this.getIntervalHistogram();
      }
      io.out.println('Tags found in input file:');
      if (nullTagFound) {
        io.out.println('[NO TAG (default)]');
      }
      for (const tag of [...tags].sort(compareJavaStrings)) {
        io.out.println(tag);
      }
      return;
    }

    const logFormat = config.logFormatCsv
      ? '%.3f,%d,%.3f,%.3f,%.3f,%d,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f\n'
      : '%4.3f: I:%d ( %7.3f %7.3f %7.3f ) T:%d ( %7.3f %7.3f %7.3f %7.3f %7.3f %7.3f )\n';
    const movingWindowLogFormat = config.logFormatCsv
      ? '%.3f,%d,%.3f,%.3f\n'
      : '%4.3f: I:%d P:%7.3f M:%7.3f\n';

    try {
      if (config.outputFileName !== null) {
        try {
          timeIntervalLog = io.PrintStream.open(config.outputFileName);
          this.outputTimeRange(timeIntervalLog, 'Interval percentile log');
        } catch (error) {
          rethrowUnlessFileNotFound(error);
          io.err.println(`Failed to open output file ${config.outputFileName}`);
        }
        const hgrmOutputFileName = `${config.outputFileName}.hgrm`;
        try {
          histogramPercentileLog = io.PrintStream.open(hgrmOutputFileName);
          this.outputTimeRange(histogramPercentileLog, 'Overall percentile distribution');
        } catch (error) {
          rethrowUnlessFileNotFound(error);
          io.err.println(`Failed to open percentiles histogram output file ${hgrmOutputFileName}`);
        }
        if (config.movingWindow) {
          const movingWindowOutputFileName = `${config.outputFileName}.mwp`;
          try {
            movingWindowLog = io.PrintStream.open(movingWindowOutputFileName);
            this.outputTimeRange(movingWindowLog, 'Moving window log for '
              + `${doubleToString(config.movingWindowPercentileToReport)} percentile`);
          } catch (error) {
            rethrowUnlessFileNotFound(error);
            io.err.println('Failed to open moving window output file '
              + `${movingWindowOutputFileName}`);
          }
        }
      }

      let intervalHistogram = this.getIntervalHistogramWithTag(config.tag);
      const logUsesDoubleHistograms = intervalHistogram instanceof DoubleHistogram;

      if (!logUsesDoubleHistograms && intervalHistogram === null) {
        // The original casts the (null) first histogram here.
        throw new JavaThrowable('java.lang.NullPointerException');
      }

      const accumulatedRegularHistogram = logUsesDoubleHistograms
        ? Histogram.withSignificantDigits(3)
        : intervalHistogram.copy();
      accumulatedRegularHistogram.reset();
      accumulatedRegularHistogram.setAutoResize(true);

      const accumulatedDoubleHistogram = logUsesDoubleHistograms
        ? intervalHistogram.copy()
        : DoubleHistogram.withSignificantDigits(3);
      accumulatedDoubleHistogram.reset();
      accumulatedDoubleHistogram.setAutoResize(true);

      const movingWindowSumHistogram = logUsesDoubleHistograms
        ? DoubleHistogram.withSignificantDigits(3)
        : Histogram.withSignificantDigits(3);

      while (intervalHistogram !== null) {
        if (intervalHistogram instanceof DoubleHistogram) {
          if (!logUsesDoubleHistograms) {
            throw illegalStateException(
              'Encountered a DoubleHistogram line in a log of Histograms.',
            );
          }
          accumulatedDoubleHistogram.add(intervalHistogram);
        } else {
          if (logUsesDoubleHistograms) {
            throw illegalStateException(
              'Encountered a Histogram line in a log of DoubleHistograms.',
            );
          }
          accumulatedRegularHistogram.add(intervalHistogram);
        }

        const windowCutOffTimeStamp = intervalHistogram.getEndTimeStamp()
          - config.movingWindowLengthInMsec;
        if (config.movingWindow) {
          if (movingWindowSumHistogram instanceof DoubleHistogram
            && intervalHistogram instanceof DoubleHistogram) {
            movingWindowSumHistogram.add(intervalHistogram);
          } else if (movingWindowSumHistogram instanceof Histogram
            && intervalHistogram instanceof Histogram) {
            movingWindowSumHistogram.add(intervalHistogram);
          }
          while (movingWindowQueue.length > 0
            && movingWindowQueue[0].getEndTimeStamp() <= windowCutOffTimeStamp) {
            const previousHistogram = movingWindowQueue.shift();
            movingWindowSumHistogram.subtract(previousHistogram);
          }
          movingWindowQueue.push(intervalHistogram);
        }

        if (firstStartTime === 0.0 && this.logReader.getStartTimeSec() !== 0.0) {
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
              timeIntervalLog.println('"Timestamp","Int_Count","Int_50%","Int_90%","Int_Max",'
                + '"Total_Count","Total_50%","Total_90%","Total_99%","Total_99.9%",'
                + '"Total_99.99%","Total_Max"');
            } else {
              timeIntervalLog.println('Time: IntervalPercentiles:count ( 50% 90% Max ) '
                + 'TotalPercentiles:count ( 50% 90% 99% 99.9% 99.99% Max )');
            }
          }
          const accumulated = logUsesDoubleHistograms
            ? accumulatedDoubleHistogram
            : accumulatedRegularHistogram;
          const ratio = config.outputValueUnitRatio;
          timeIntervalLog.format(logFormat,
            (Number(intervalHistogram.getEndTimeStamp()) / 1000.0)
              - this.logReader.getStartTimeSec(),
            intervalHistogram.getTotalCount(),
            Number(intervalHistogram.getValueAtPercentile(50.0)) / ratio,
            Number(intervalHistogram.getValueAtPercentile(90.0)) / ratio,
            Number(intervalHistogram.getMaxValue()) / ratio,
            accumulated.getTotalCount(),
            Number(accumulated.getValueAtPercentile(50.0)) / ratio,
            Number(accumulated.getValueAtPercentile(90.0)) / ratio,
            Number(accumulated.getValueAtPercentile(99.0)) / ratio,
            Number(accumulated.getValueAtPercentile(99.9)) / ratio,
            Number(accumulated.getValueAtPercentile(99.99)) / ratio,
            Number(accumulated.getMaxValue()) / ratio);
        }

        if (movingWindowLog !== null) {
          if (!movingWindowLogLegendWritten) {
            movingWindowLogLegendWritten = true;
            const percentileText = doubleToString(config.movingWindowPercentileToReport);
            if (config.logFormatCsv) {
              movingWindowLog.println(`"Timestamp","Window_Count","${percentileText}%'ile","Max"`);
            } else {
              movingWindowLog.println(`Time: WindoCount ${percentileText}%'ile Max`);
            }
          }
          const ratio = config.outputValueUnitRatio;
          movingWindowLog.format(movingWindowLogFormat,
            (Number(intervalHistogram.getEndTimeStamp()) / 1000.0)
              - this.logReader.getStartTimeSec(),
            movingWindowSumHistogram.getTotalCount(),
            Number(movingWindowSumHistogram.getValueAtPercentile(
              config.movingWindowPercentileToReport,
            )) / ratio,
            Number(movingWindowSumHistogram.getMaxValue()) / ratio);
        }

        intervalHistogram = this.getIntervalHistogramWithTag(config.tag);
      }

      if (logUsesDoubleHistograms) {
        accumulatedDoubleHistogram.outputPercentileDistribution(histogramPercentileLog,
          config.percentilesOutputTicksPerHalf, config.outputValueUnitRatio, config.logFormatCsv);
      } else {
        accumulatedRegularHistogram.outputPercentileDistribution(histogramPercentileLog,
          config.percentilesOutputTicksPerHalf, config.outputValueUnitRatio, config.logFormatCsv);
      }
    } finally {
      if (timeIntervalLog !== null) {
        timeIntervalLog.close();
      }
      if (movingWindowLog !== null) {
        movingWindowLog.close();
      }
      if (histogramPercentileLog !== io.out) {
        histogramPercentileLog.close();
      }
    }
  }
}

function rethrowUnlessFileNotFound(error) {
  if (!isJavaThrowable(error, 'java.io.FileNotFoundException')) {
    throw error;
  }
}

/** String.compareTo(), the ordering of the TreeSet the original lists tags in. */
function compareJavaStrings(first, second) {
  const length = Math.min(first.length, second.length);
  for (let index = 0; index < length; index++) {
    const difference = first.charCodeAt(index) - second.charCodeAt(index);
    if (difference !== 0) {
      return difference;
    }
  }
  return first.length - second.length;
}

function main(args) {
  let processor;
  try {
    processor = new HistogramLogProcessor(args);
  } catch (error) {
    if (!isJavaThrowable(error, 'java.io.FileNotFoundException')) {
      throw error;
    }
    io.err.println('failed to open input file.');
    return;
  }
  try {
    processor.run();
  } catch (error) {
    if (!(error instanceof JavaThrowable)) {
      throw error;
    }
    io.printUncaughtException(THREAD_NAME, error);
  }
}

module.exports = { HistogramLogProcessor, main };
