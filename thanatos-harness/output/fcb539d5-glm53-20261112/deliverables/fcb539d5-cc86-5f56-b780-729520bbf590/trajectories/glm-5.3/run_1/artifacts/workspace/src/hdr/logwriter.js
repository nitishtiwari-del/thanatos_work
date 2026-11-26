'use strict';

// Port of HdrHistogram 2.1.12's HistogramLogWriter.

import { ByteBuffer } from './histogram.js';
import { format } from '../java/jformat.js';
import { base64Encode, deflate, BEST_COMPRESSION } from '../java/jbase64.js';
import { IllegalArgumentException } from '../java/longmath.js';
import { dateToString } from '../java/jformat.js';

const HISTOGRAM_LOG_FORMAT_VERSION = '1.3';

// The tag pattern ".[, \\r\\n]." must match the whole tag (matches()).
function tagContainsDelimiter(tag) {
  return tag.length === 3 &&
    (tag.charCodeAt(1) === 0x2c || tag.charCodeAt(1) === 0x20 ||
      tag.charCodeAt(1) === 0x0d || tag.charCodeAt(1) === 0x0a);
}

export class HistogramLogWriter {
  // out: an object with write(string) / print / println as needed.
  constructor(out) {
    this.log = out;
    this.targetBuffer = null;
    this.baseTime = 0n;
  }

  close() {
    if (this.log.close) this.log.close();
  }

  outputIntervalHistogram(startTimeStampSec, endTimeStampSec, histogram, maxValueUnitRatio) {
    // Emulates both overloads: the one-argument form takes the histogram
    // first and uses its timestamps and the default maxValueUnitRatio.
    if (endTimeStampSec === undefined || endTimeStampSec instanceof Object) {
      histogram = startTimeStampSec;
      // Java: (histogram.getStartTimeStamp() - baseTime)/1000.0, where both
      // are longs (the subtraction wraps as a 64 bit long):
      const asLong = (v) => BigInt.asIntN(64, typeof v === 'bigint' ? v : BigInt(Math.trunc(v)));
      const baseTime = asLong(this.baseTime);
      startTimeStampSec = Number(asLong(histogram.getStartTimeStamp()) - baseTime) / 1000.0;
      endTimeStampSec = Number(asLong(histogram.getEndTimeStamp()) - baseTime) / 1000.0;
      maxValueUnitRatio = 1000000.0;
    }
    const needed = histogram.getNeededByteBufferCapacity();
    if ((this.targetBuffer === null) || this.targetBuffer.capacity < needed) {
      this.targetBuffer = new ByteBuffer(needed);
    }
    this.targetBuffer.position = 0;

    const compressedLength = histogram.encodeIntoCompressedByteBuffer(this.targetBuffer,
      BEST_COMPRESSION);
    const compressedArray = this.targetBuffer.buf.subarray(0, compressedLength);

    const tag = histogram.getTag();
    if (tag === null || tag === undefined) {
      this.log.write(format('%.3f,%.3f,%.3f,%s\n', [
        startTimeStampSec,
        endTimeStampSec - startTimeStampSec,
        histogram.getMaxValueAsDouble() / maxValueUnitRatio,
        base64Encode(compressedArray),
      ]));
    } else {
      if (tagContainsDelimiter(tag)) {
        throw new IllegalArgumentException('Tag string cannot contain commas, spaces, or line breaks');
      }
      this.log.write(format('Tag=%s,%.3f,%.3f,%.3f,%s\n', [
        tag,
        startTimeStampSec,
        endTimeStampSec - startTimeStampSec,
        histogram.getMaxValueAsDouble() / maxValueUnitRatio,
        base64Encode(compressedArray),
      ]));
    }
  }

  outputIntervalHistogramWithDefaults(histogram) {
    this.outputIntervalHistogram(
      (Number(histogram.getStartTimeStamp() - this.baseTime)) / 1000.0,
      (Number(histogram.getEndTimeStamp() - this.baseTime)) / 1000.0,
      histogram, 1000000.0);
  }

  outputStartTime(startTimeMsec) {
    this.log.write(format('#[StartTime: %.3f (seconds since epoch), %s]\n',
      [Number(startTimeMsec) / 1000.0, dateToString(startTimeMsec)]));
  }

  outputBaseTime(baseTimeMsec) {
    this.log.write(format('#[BaseTime: %.3f (seconds since epoch)]\n',
      [Number(baseTimeMsec) / 1000.0]));
  }

  outputComment(comment) {
    this.log.write(format('#%s\n', [comment]));
  }

  outputLegend() {
    this.log.write('"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"\n');
  }

  outputLogFormatVersion() {
    this.outputComment('[Histogram log format version ' + HISTOGRAM_LOG_FORMAT_VERSION + ']');
  }

  setBaseTime(baseTimeMsec) {
    this.baseTime = typeof baseTimeMsec === 'bigint' ? baseTimeMsec : BigInt(Math.trunc(baseTimeMsec));
  }

  getBaseTime() {
    return this.baseTime;
  }
}
