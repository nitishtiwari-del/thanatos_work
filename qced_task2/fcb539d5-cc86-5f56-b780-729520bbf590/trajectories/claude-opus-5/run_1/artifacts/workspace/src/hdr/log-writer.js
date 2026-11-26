/**
 * Port of HdrHistogram 2.1.12's `HistogramLogWriter`.
 */

import { format } from '../java/format.js';
import { dateToString } from '../java/date.js';
import { IllegalArgumentException } from '../java/exceptions.js';

const HISTOGRAM_LOG_FORMAT_VERSION = '1.3';
/** `Pattern.compile(".[, \\r\\n].")`, applied with `Matcher.matches()`. */
const CONTAINS_DELIMITER = /^[^\n\r\u0085\u2028\u2029][, \r\n][^\n\r\u0085\u2028\u2029]$/;
/** `Deflater.BEST_COMPRESSION`. */
const BEST_COMPRESSION = 9;

class HistogramLogWriter {
  constructor(printStream) {
    this.log = printStream;
    this.baseTime = 0;
  }

  outputIntervalHistogram(histogram, startTimeStampSec, endTimeStampSec, maxValueUnitRatio = 1000000.0) {
    const start = startTimeStampSec ?? (histogram.getStartTimeStamp() - this.baseTime) / 1000.0;
    const end = endTimeStampSec ?? (histogram.getEndTimeStamp() - this.baseTime) / 1000.0;
    const payload = histogram.toBase64CompressedString(BEST_COMPRESSION);
    const tag = histogram.getTag();
    if (tag === null) {
      this.log.print(
        format('%.3f,%.3f,%.3f,%s\n', start, end - start, histogram.getMaxValueAsDouble() / maxValueUnitRatio, payload),
      );
    } else {
      if (CONTAINS_DELIMITER.test(tag)) {
        throw new IllegalArgumentException('Tag string cannot contain commas, spaces, or line breaks');
      }
      this.log.print(
        format(
          'Tag=%s,%.3f,%.3f,%.3f,%s\n',
          tag,
          start,
          end - start,
          histogram.getMaxValueAsDouble() / maxValueUnitRatio,
          payload,
        ),
      );
    }
  }

  outputStartTime(startTimeMsec) {
    this.log.print(
      format(
        '#[StartTime: %.3f (seconds since epoch), %s]\n',
        startTimeMsec / 1000.0,
        dateToString(startTimeMsec),
      ),
    );
  }

  outputBaseTime(baseTimeMsec) {
    this.log.print(format('#[BaseTime: %.3f (seconds since epoch)]\n', baseTimeMsec / 1000.0));
  }

  outputComment(comment) {
    this.log.print(`#${comment}\n`);
  }

  outputLegend() {
    this.log.println(
      '"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"',
    );
  }

  outputLogFormatVersion() {
    this.outputComment(`[Histogram log format version ${HISTOGRAM_LOG_FORMAT_VERSION}]`);
  }

  setBaseTime(baseTimeMsec) {
    this.baseTime = baseTimeMsec;
  }

  getBaseTime() {
    return this.baseTime;
  }
}

export { HistogramLogWriter };
