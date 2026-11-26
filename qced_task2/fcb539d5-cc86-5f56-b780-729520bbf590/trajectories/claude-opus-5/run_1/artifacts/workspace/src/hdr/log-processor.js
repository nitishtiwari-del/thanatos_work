/**
 * Port of HdrHistogram 2.1.12's `HistogramLogProcessor`, the program the
 * original `jHiccupLogProcessor` script runs out of the shaded jHiccup jar.
 */

import fs from 'node:fs';
import {
  ArrayIndexOutOfBoundsException,
  JavaException,
  IllegalStateException,
  NullPointerException,
  isRuntimeException,
  throwableToString,
} from '../java/exceptions.js';
import { format } from '../java/format.js';
import { dateToString } from '../java/date.js';
import { parseDouble, parseLong, parseInt as javaParseInt, doubleToString, doubleToLong } from '../java/numbers.js';
import { PrintStream, stdout, stderr } from '../java/printstream.js';
import { Histogram } from './histogram.js';
import { DoubleHistogram } from './double-histogram.js';
import { HistogramLogReader } from './log-reader.js';

/** The version of the HdrHistogram release jHiccup shades in. */
const HDR_HISTOGRAM_VERSION = '2.1.12';
const versionString = `Histogram Log Processor version ${HDR_HISTOGRAM_VERSION}`;
const DOUBLE_MAX_VALUE = 1.7976931348623157e308;

const VALID_ARGS =
  '"[-csv] [-v] [-i inputFileName] [-o outputFileName] [-tag tag] ' +
  '[-start rangeStartTimeSec] [-end rangeEndTimeSec] ' +
  '[-outputValueUnitRatio r] [-correctLogWithKnownCoordinatedOmission i] [-listtags]';

const HELP_TEXT =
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
  ' [-listtags]                                  list all tags found on histogram lines the input file.';

class HistogramLogProcessorConfiguration {
  constructor(args) {
    this.verbose = false;
    this.outputFileName = null;
    this.inputFileName = null;
    this.tag = null;
    this.rangeStartTimeSec = 0.0;
    this.rangeEndTimeSec = DOUBLE_MAX_VALUE;
    this.logFormatCsv = false;
    this.listTags = false;
    this.allTags = false;
    this.movingWindow = false;
    this.movingWindowPercentileToReport = 99.0;
    this.movingWindowLengthInMsec = 60000;
    this.percentilesOutputTicksPerHalf = 5;
    this.outputValueUnitRatio = 1000000.0;
    this.expectedIntervalForCoordinatedOmissionCorrection = 0.0;
    this.errorMessage = '';

    let askedForHelp = false;
    try {
      for (let i = 0; i < args.length; ++i) {
        const arg = args[i];
        if (arg === '-csv') this.logFormatCsv = true;
        else if (arg === '-v') this.verbose = true;
        else if (arg === '-listtags') this.listTags = true;
        else if (arg === '-alltags') this.allTags = true;
        else if (arg === '-i') this.inputFileName = argAt(args, ++i);
        else if (arg === '-tag') this.tag = argAt(args, ++i);
        else if (arg === '-mwp') {
          this.movingWindowPercentileToReport = parseDouble(argAt(args, ++i));
          this.movingWindow = true;
        } else if (arg === '-mwpl') {
          this.movingWindowLengthInMsec = Number(parseLong(argAt(args, ++i)));
          this.movingWindow = true;
        } else if (arg === '-start') this.rangeStartTimeSec = parseDouble(argAt(args, ++i));
        else if (arg === '-end') this.rangeEndTimeSec = parseDouble(argAt(args, ++i));
        else if (arg === '-o') this.outputFileName = argAt(args, ++i);
        else if (arg === '-percentilesOutputTicksPerHalf') {
          this.percentilesOutputTicksPerHalf = javaParseInt(argAt(args, ++i));
        } else if (arg === '-outputValueUnitRatio') {
          this.outputValueUnitRatio = parseDouble(argAt(args, ++i));
        } else if (arg === '-correctLogWithKnownCoordinatedOmission') {
          this.expectedIntervalForCoordinatedOmissionCorrection = parseDouble(argAt(args, ++i));
        } else if (arg === '-h') {
          askedForHelp = true;
          throw new JavaException(`Help: ${arg}`);
        } else {
          throw new JavaException(`Invalid args: ${arg}`);
        }
      }
    } catch (e) {
      this.errorMessage = `Error: ${versionString} launched with the following args:\n`;
      for (const arg of args) this.errorMessage += `${arg} `;
      if (!askedForHelp) {
        this.errorMessage +=
          `\nWhich was parsed as an error, indicated by the following exception:\n${throwableToString(e)}`;
        stderr.println(this.errorMessage);
      }
      stderr.println(`valid arguments = ${VALID_ARGS}`);
      stderr.println(HELP_TEXT);
      process.exit(1);
    }
  }
}

/** `args[i]`, with Java's out-of-bounds exception text. */
function argAt(args, index) {
  if (index >= args.length) throw new ArrayIndexOutOfBoundsException(String(index));
  return args[index];
}

class HistogramLogProcessor {
  constructor(args) {
    this.config = new HistogramLogProcessorConfiguration(args);
    this.lineNumber = 0;
    const text =
      this.config.inputFileName !== null
        ? fs.readFileSync(this.config.inputFileName, 'utf8')
        : readStdin();
    this.logReader = new HistogramLogReader(text);
  }

  #outputTimeRange(log, title) {
    log.print(format('#[%s between %.3f and', title, this.config.rangeStartTimeSec));
    if (this.config.rangeEndTimeSec < DOUBLE_MAX_VALUE) {
      log.print(format(' %.3f', this.config.rangeEndTimeSec));
    } else {
      log.print(format(' %s', '<Infinite>'));
    }
    log.print(' seconds (relative to StartTime)]\n');
  }

  #outputStartTime(log, startTime) {
    log.print(
      format(
        '#[StartTime: %.3f (seconds since epoch), %s]\n',
        startTime,
        dateToString(doubleToLong(startTime * 1000)),
      ),
    );
  }

  #copyCorrectedForCoordinatedOmission(inputHistogram) {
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
      if (expectedInterval > 0) {
        histogram = histogram.copyCorrectedForCoordinatedOmission(expectedInterval);
      }
    }
    return histogram;
  }

  #getIntervalHistogram() {
    let histogram = null;
    try {
      histogram = this.logReader.nextIntervalHistogram(
        this.config.rangeStartTimeSec,
        this.config.rangeEndTimeSec,
      );
      if (this.config.expectedIntervalForCoordinatedOmissionCorrection > 0.0) {
        histogram = this.#copyCorrectedForCoordinatedOmission(histogram);
      }
    } catch (e) {
      if (!isRuntimeException(e)) throw e;
      stderr.println(
        `Log file parsing error at line number ${this.lineNumber}: line appears to be malformed.`,
      );
      if (this.config.verbose) throw e;
      process.exit(1);
    }
    this.lineNumber++;
    return histogram;
  }

  #getTaggedIntervalHistogram(tag) {
    let histogram;
    if (tag === null) {
      do {
        histogram = this.#getIntervalHistogram();
      } while (histogram !== null && histogram.getTag() !== null);
    } else {
      do {
        histogram = this.#getIntervalHistogram();
      } while (histogram !== null && tag !== histogram.getTag());
    }
    return histogram;
  }

  run() {
    const config = this.config;
    let timeIntervalLog = null;
    let movingWindowLog = null;
    let histogramPercentileLog = stdout;
    let firstStartTime = 0.0;
    let timeIntervalLogLegendWritten = false;
    let movingWindowLogLegendWritten = false;
    const movingWindowQueue = [];

    if (config.listTags) {
      const tags = new Set();
      let histogram;
      let nullTagFound = false;
      while ((histogram = this.#getIntervalHistogram()) !== null) {
        const tag = histogram.getTag();
        if (tag !== null) tags.add(tag);
        else nullTagFound = true;
      }
      stdout.println('Tags found in input file:');
      if (nullTagFound) stdout.println('[NO TAG (default)]');
      for (const tag of [...tags].sort()) stdout.println(tag);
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
          timeIntervalLog = PrintStream.toFile(config.outputFileName);
          this.#outputTimeRange(timeIntervalLog, 'Interval percentile log');
        } catch {
          stderr.println(`Failed to open output file ${config.outputFileName}`);
        }
        const hgrmOutputFileName = `${config.outputFileName}.hgrm`;
        try {
          histogramPercentileLog = PrintStream.toFile(hgrmOutputFileName);
          this.#outputTimeRange(histogramPercentileLog, 'Overall percentile distribution');
        } catch {
          stderr.println(`Failed to open percentiles histogram output file ${hgrmOutputFileName}`);
        }
        if (config.movingWindow) {
          const movingWindowOutputFileName = `${config.outputFileName}.mwp`;
          try {
            movingWindowLog = PrintStream.toFile(movingWindowOutputFileName);
            this.#outputTimeRange(
              movingWindowLog,
              `Moving window log for ${doubleToString(config.movingWindowPercentileToReport)} percentile`,
            );
          } catch {
            stderr.println(`Failed to open moving window output file ${movingWindowOutputFileName}`);
          }
        }
      }

      let intervalHistogram = this.#getTaggedIntervalHistogram(config.tag);
      const logUsesDoubleHistograms = intervalHistogram instanceof DoubleHistogram;

      if (!logUsesDoubleHistograms && intervalHistogram === null) {
        // Java dereferences the null histogram here and dies with an NPE.
        throw new NullPointerException();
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
            throw new IllegalStateException(
              'Encountered a DoubleHistogram line in a log of Histograms.',
            );
          }
          accumulatedDoubleHistogram.add(intervalHistogram);
        } else {
          if (logUsesDoubleHistograms) {
            throw new IllegalStateException(
              'Encountered a Histogram line in a log of DoubleHistograms.',
            );
          }
          accumulatedRegularHistogram.add(intervalHistogram);
        }
        const windowCutOffTimeStamp =
          intervalHistogram.getEndTimeStamp() - config.movingWindowLengthInMsec;
        if (config.movingWindow) {
          if (
            (movingWindowSumHistogram instanceof DoubleHistogram &&
              intervalHistogram instanceof DoubleHistogram) ||
            (movingWindowSumHistogram instanceof Histogram && intervalHistogram instanceof Histogram)
          ) {
            movingWindowSumHistogram.add(intervalHistogram);
          }
          while (
            movingWindowQueue.length > 0 &&
            movingWindowQueue[0].getEndTimeStamp() <= windowCutOffTimeStamp
          ) {
            movingWindowSumHistogram.subtract(movingWindowQueue.shift());
          }
          movingWindowQueue.push(intervalHistogram);
        }
        if (firstStartTime === 0.0 && this.logReader.getStartTimeSec() !== 0.0) {
          firstStartTime = this.logReader.getStartTimeSec();
          this.#outputStartTime(histogramPercentileLog, firstStartTime);
          if (timeIntervalLog !== null) this.#outputStartTime(timeIntervalLog, firstStartTime);
        }
        if (timeIntervalLog !== null) {
          if (!timeIntervalLogLegendWritten) {
            timeIntervalLogLegendWritten = true;
            if (config.logFormatCsv) {
              timeIntervalLog.println(
                '"Timestamp","Int_Count","Int_50%","Int_90%","Int_Max","Total_Count",' +
                  '"Total_50%","Total_90%","Total_99%","Total_99.9%","Total_99.99%","Total_Max"',
              );
            } else {
              timeIntervalLog.println(
                'Time: IntervalPercentiles:count ( 50% 90% Max ) TotalPercentiles:count ( 50% 90% 99% 99.9% 99.99% Max )',
              );
            }
          }
          const accumulated = logUsesDoubleHistograms
            ? accumulatedDoubleHistogram
            : accumulatedRegularHistogram;
          timeIntervalLog.print(
            format(
              logFormat,
              intervalHistogram.getEndTimeStamp() / 1000.0 - this.logReader.getStartTimeSec(),
              intervalHistogram.getTotalCount(),
              intervalHistogram.getValueAtPercentile(50.0) / config.outputValueUnitRatio,
              intervalHistogram.getValueAtPercentile(90.0) / config.outputValueUnitRatio,
              intervalHistogram.getMaxValue() / config.outputValueUnitRatio,
              accumulated.getTotalCount(),
              accumulated.getValueAtPercentile(50.0) / config.outputValueUnitRatio,
              accumulated.getValueAtPercentile(90.0) / config.outputValueUnitRatio,
              accumulated.getValueAtPercentile(99.0) / config.outputValueUnitRatio,
              accumulated.getValueAtPercentile(99.9) / config.outputValueUnitRatio,
              accumulated.getValueAtPercentile(99.99) / config.outputValueUnitRatio,
              accumulated.getMaxValue() / config.outputValueUnitRatio,
            ),
          );
        }
        if (movingWindowLog !== null) {
          if (!movingWindowLogLegendWritten) {
            movingWindowLogLegendWritten = true;
            const percentileText = doubleToString(config.movingWindowPercentileToReport);
            if (config.logFormatCsv) {
              movingWindowLog.println(
                `"Timestamp","Window_Count","${percentileText}%'ile","Max"`,
              );
            } else {
              movingWindowLog.println(`Time: WindoCount ${percentileText}%'ile Max`);
            }
          }
          movingWindowLog.print(
            format(
              movingWindowLogFormat,
              intervalHistogram.getEndTimeStamp() / 1000.0 - this.logReader.getStartTimeSec(),
              movingWindowSumHistogram.getTotalCount(),
              movingWindowSumHistogram.getValueAtPercentile(config.movingWindowPercentileToReport) /
                config.outputValueUnitRatio,
              movingWindowSumHistogram.getMaxValue() / config.outputValueUnitRatio,
            ),
          );
        }
        intervalHistogram = this.#getTaggedIntervalHistogram(config.tag);
      }
      if (logUsesDoubleHistograms) {
        accumulatedDoubleHistogram.outputPercentileDistribution(
          histogramPercentileLog,
          config.percentilesOutputTicksPerHalf,
          config.outputValueUnitRatio,
          config.logFormatCsv,
        );
      } else {
        accumulatedRegularHistogram.outputPercentileDistribution(
          histogramPercentileLog,
          config.percentilesOutputTicksPerHalf,
          config.outputValueUnitRatio,
          config.logFormatCsv,
        );
      }
    } finally {
      if (timeIntervalLog !== null) timeIntervalLog.close();
      if (movingWindowLog !== null) movingWindowLog.close();
      if (histogramPercentileLog !== stdout) histogramPercentileLog.close();
    }
  }
}

function readStdin() {
  try {
    return fs.readFileSync(0, 'utf8');
  } catch (e) {
    if (e.code === 'EAGAIN' || e.code === 'EOF') return '';
    throw e;
  }
}

/**
 * `HistogramLogProcessor.main`: the processor runs on its own thread, so an
 * exception escaping `run()` is reported by the default handler and leaves the
 * exit status at zero.
 */
function main(args) {
  let processor;
  try {
    processor = new HistogramLogProcessor(args);
  } catch {
    stderr.println('failed to open input file.');
    return 0;
  }
  try {
    processor.run();
  } catch (e) {
    stderr.println(`Exception in thread "HistogramLogProcessor" ${throwableToString(e)}`);
    printStackFrames(e);
  }
  return 0;
}

function printStackFrames(e) {
  const stack = e instanceof Error && typeof e.stack === 'string' ? e.stack.split('\n') : [];
  for (const line of stack) {
    const trimmed = line.trim();
    if (trimmed.startsWith('at ')) stderr.println(`\t${trimmed}`);
  }
}

export { HistogramLogProcessor, main, versionString };
