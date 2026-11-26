'use strict';

// A port of HdrHistogram 2.1.12's HistogramLogWriter.

const { ByteBuffer } = require('./bytebuffer');
const { printBase64Binary } = require('./encoding');
const { dateToString } = require('../java/time');
const { toLong } = require('../java/lang');
const { illegalArgumentException } = require('../java/throwable');

const HISTOGRAM_LOG_FORMAT_VERSION = '1.3';
const BEST_COMPRESSION = 9;
// Pattern ".[, \r\n]." applied with Matcher.matches(), as in the original.
const CONTAINS_DELIMETER = /^[^\n\r\u0085\u2028\u2029][, \r\n][^\n\r\u0085\u2028\u2029]$/;

class HistogramLogWriter {
  constructor(printStream) {
    this.log = printStream;
    this.targetBuffer = null;
    this.baseTime = 0n;
  }

  outputIntervalHistogram(histogram, startTimeStampSec, endTimeStampSec,
    maxValueUnitRatio = 1000000.0) {
    if (startTimeStampSec === undefined) {
      this.outputIntervalHistogram(histogram,
        Number(toLong(histogram.getStartTimeStamp() - this.baseTime)) / 1000.0,
        Number(toLong(histogram.getEndTimeStamp() - this.baseTime)) / 1000.0);
      return;
    }
    const neededCapacity = histogram.getNeededByteBufferCapacity();
    if (this.targetBuffer === null || this.targetBuffer.capacity < neededCapacity) {
      this.targetBuffer = ByteBuffer.allocate(neededCapacity);
    }
    this.targetBuffer.clear();
    const compressedLength = histogram.encodeIntoCompressedByteBuffer(this.targetBuffer,
      BEST_COMPRESSION);
    const compressedArray = this.targetBuffer.array().subarray(0, compressedLength);
    const tag = histogram.getTag();
    if (tag === null) {
      this.log.format('%.3f,%.3f,%.3f,%s\n',
        startTimeStampSec,
        endTimeStampSec - startTimeStampSec,
        histogram.getMaxValueAsDouble() / maxValueUnitRatio,
        printBase64Binary(compressedArray));
    } else {
      if (CONTAINS_DELIMETER.test(tag)) {
        throw illegalArgumentException('Tag string cannot contain commas, spaces, or line breaks');
      }
      this.log.format('Tag=%s,%.3f,%.3f,%.3f,%s\n',
        tag,
        startTimeStampSec,
        endTimeStampSec - startTimeStampSec,
        histogram.getMaxValueAsDouble() / maxValueUnitRatio,
        printBase64Binary(compressedArray));
    }
  }

  outputStartTime(startTimeMsec) {
    this.log.format('#[StartTime: %.3f (seconds since epoch), %s]\n',
      Number(startTimeMsec) / 1000.0, dateToString(startTimeMsec));
  }

  outputBaseTime(baseTimeMsec) {
    this.log.format('#[BaseTime: %.3f (seconds since epoch)]\n', Number(baseTimeMsec) / 1000.0);
  }

  outputComment(comment) {
    this.log.format('#%s\n', comment);
  }

  outputLegend() {
    this.log.println('"StartTimestamp","Interval_Length","Interval_Max",'
      + '"Interval_Compressed_Histogram"');
  }

  outputLogFormatVersion() {
    this.outputComment(`[Histogram log format version ${HISTOGRAM_LOG_FORMAT_VERSION}]`);
  }

  setBaseTime(baseTimeMsec) {
    this.baseTime = BigInt(baseTimeMsec);
  }

  getBaseTime() {
    return this.baseTime;
  }
}

module.exports = { HistogramLogWriter };
