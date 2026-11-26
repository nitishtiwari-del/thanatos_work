'use strict';

// Port of HdrHistogram 2.1.12's HistogramLogScanner and HistogramLogReader.

import { Scanner } from '../java/jscanner.js';
import { NoSuchElementException, DataFormatException, doubleToLong } from '../java/longmath.js';
import { ByteBuffer } from './histogram.js';
import { base64Decode } from '../java/jbase64.js';
import { decodeFromCompressedByteBuffer } from './decode.js';

// Java regex '.' (no DOTALL) does not match these:
const DOT = '[^\\n\\r\\u0085\\u2028\\u2029]';

// The java.lang.RuntimeException subclasses this port can produce (rethrown
// as-is by onException, like the original's instanceof check):
const RUNTIME_EXCEPTION_NAMES = new Set([
  'java.lang.RuntimeException',
  'java.lang.IllegalArgumentException',
  'java.lang.NumberFormatException',
  'java.lang.IllegalStateException',
  'java.lang.NullPointerException',
  'java.lang.UnsupportedOperationException',
  'java.lang.ArithmeticException',
  'java.lang.IndexOutOfBoundsException',
  'java.lang.ArrayIndexOutOfBoundsException',
  'java.lang.NegativeArraySizeException',
  'java.util.NoSuchElementException',
  'java.util.InputMismatchException',
]);

const COMMENT_RE = new RegExp('^#' + DOT + '*$');
const STARTTIME_RE = new RegExp('^#\\[StartTime:$');
const BASETIME_RE = new RegExp('^#\\[BaseTime:$');
const LEGEND_RE = new RegExp('^"StartTimestamp"' + DOT + '*$');
const TAG_RE = new RegExp('^Tag=' + DOT + '*$');

class LazyHistogramReader {
  constructor(scanner) {
    this.scanner = scanner;
    this.gotIt = true;
  }

  allowGet() {
    this.gotIt = false;
  }

  read() {
    if (this.gotIt) {
      throw new Error('java.lang.IllegalStateException');
    }
    this.gotIt = true;
    const compressedPayloadString = this.scanner.next();
    const buffer = new ByteBuffer(0, base64Decode(compressedPayloadString));
    return decodeFromCompressedByteBuffer(buffer, 0n);
  }
}

export class HistogramLogScanner {
  constructor(scanner) {
    this.scanner = scanner;
    this.lazyReader = new LazyHistogramReader(scanner);
  }

  close() {
    this.scanner.close ? this.scanner.close() : undefined;
  }

  process(handler) {
    const scanner = this.scanner;
    while (scanner.hasNextLine()) {
      try {
        if (scanner.hasNext(COMMENT_RE)) {
          // comment line. Look for explicit start time or base time notes in comments:
          if (scanner.hasNext(STARTTIME_RE)) {
            scanner.next(STARTTIME_RE);
            if (scanner.hasNextDouble()) {
              const startTimeSec = scanner.nextDouble();
              if (handler.onStartTime(startTimeSec)) {
                return;
              }
            }
          } else if (scanner.hasNext(BASETIME_RE)) {
            scanner.next(BASETIME_RE);
            if (scanner.hasNextDouble()) {
              const baseTimeSec = scanner.nextDouble();
              if (handler.onBaseTime(baseTimeSec)) {
                return;
              }
            }
          } else if (handler.onComment(scanner.next(COMMENT_RE))) {
            return;
          }
          continue;
        }

        if (scanner.hasNext(LEGEND_RE)) {
          // Legend line
          continue;
        }

        let tagString = null;
        if (scanner.hasNext(TAG_RE)) {
          tagString = scanner.next(TAG_RE).substring(4);
        }

        // Decode: startTimestamp, intervalLength, maxTime, histogramPayload
        const logTimeStampInSec = scanner.nextDouble(); // Timestamp is expected to be in seconds
        const intervalLengthSec = scanner.nextDouble(); // Timestamp length is expect to be in seconds
        scanner.nextDouble(); // Skip maxTime field.

        this.lazyReader.allowGet();
        if (handler.onHistogram(tagString, logTimeStampInSec, intervalLengthSec, this.lazyReader)) {
          return;
        }
      } catch (ex) {
        if (handler.onException(ex)) {
          return;
        }
      } finally {
        scanner.nextLine(); // Move to next line.
      }
    }
  }

  hasNextLine() {
    return this.scanner.hasNextLine();
  }
}

export class HistogramLogReader {
  constructor(scanner) {
    this.scannerInstance = new HistogramLogScanner(scanner);

    this.startTimeSec = 0.0;
    this.observedStartTime = false;
    this.baseTimeSec = 0.0;
    this.observedBaseTime = false;

    this.absolute = false;
    this.rangeStartTimeSec = 0.0;
    this.rangeEndTimeSec = 0.0;
    this.nextHistogram = null;

    this.handler = {
      onComment: () => false,
      onBaseTime: (secondsSinceEpoch) => {
        this.baseTimeSec = secondsSinceEpoch;
        this.observedBaseTime = true;
        return false;
      },
      onStartTime: (secondsSinceEpoch) => {
        this.startTimeSec = secondsSinceEpoch;
        this.observedStartTime = true;
        return false;
      },
      onHistogram: (tag, timestamp, length, lazyReader) => {
        const logTimeStampInSec = timestamp; // Timestamp is expected to be in seconds

        if (!this.observedStartTime) {
          // No explicit start time noted. Use 1st observed time:
          this.startTimeSec = logTimeStampInSec;
          this.observedStartTime = true;
        }
        if (!this.observedBaseTime) {
          // No explicit base time noted. Deduce from 1st observed time (compared to start time):
          if (logTimeStampInSec < this.startTimeSec - (365 * 24 * 3600.0)) {
            // if log timestamp is more than a year in the past (compared to
            // StartTime), we assume that timestamps in the log are not absolute
            this.baseTimeSec = this.startTimeSec;
          } else {
            this.baseTimeSec = 0.0;
          }
          this.observedBaseTime = true;
        }

        const absoluteStartTimeStampSec = logTimeStampInSec + this.baseTimeSec;
        const offsetStartTimeStampSec = absoluteStartTimeStampSec - this.startTimeSec;

        const intervalLengthSec = length;
        const absoluteEndTimeStampSec = absoluteStartTimeStampSec + intervalLengthSec;

        const startTimeStampToCheckRangeOn = this.absolute
          ? absoluteStartTimeStampSec : offsetStartTimeStampSec;

        if (startTimeStampToCheckRangeOn < this.rangeStartTimeSec) {
          // keep on trucking
          return false;
        }

        if (startTimeStampToCheckRangeOn > this.rangeEndTimeSec) {
          // after limit we stop on each line
          return true;
        }
        const histogram = lazyReader.read();

        histogram.setStartTimeStamp(doubleToLong(absoluteStartTimeStampSec * 1000.0));
        histogram.setEndTimeStamp(doubleToLong(absoluteEndTimeStampSec * 1000.0));
        histogram.setTag(tag);
        this.nextHistogram = histogram;
        return true;
      },
      onException: (t) => {
        // We ignore NoSuchElementException, but stop processing.
        // Next call to nextIntervalHistogram may return null.
        if (t instanceof NoSuchElementException || t.name === 'java.util.NoSuchElementException') {
          return true;
        }
        // rethrow: RuntimeExceptions as-is, everything else wrapped like the
        // original's "throw new RuntimeException(t)" (whose toString is
        // "java.lang.RuntimeException: " + cause.toString()).
        if (t && RUNTIME_EXCEPTION_NAMES.has(t.name)) {
          throw t;
        }
        const rt = new Error(String(t));
        rt.name = 'java.lang.RuntimeException';
        rt.cause = t;
        throw rt;
      },
    };
  }

  getStartTimeSec() {
    return this.startTimeSec;
  }

  nextIntervalHistogram(rangeStartTimeSec, rangeEndTimeSec) {
    return this.nextIntervalHistogramImpl(rangeStartTimeSec, rangeEndTimeSec, false);
  }

  nextAbsoluteIntervalHistogram(absoluteStartTimeSec, absoluteEndTimeSec) {
    return this.nextIntervalHistogramImpl(absoluteStartTimeSec, absoluteEndTimeSec, true);
  }

  nextIntervalHistogramUnlimited() {
    return this.nextIntervalHistogramImpl(0.0, 9223372036854775807 * 1.0, true);
  }

  nextIntervalHistogramImpl(rangeStartTimeSec, rangeEndTimeSec, absolute) {
    this.rangeStartTimeSec = rangeStartTimeSec;
    this.rangeEndTimeSec = rangeEndTimeSec;
    this.absolute = absolute;
    this.scannerInstance.process(this.handler);
    const histogram = this.nextHistogram;
    this.nextHistogram = null;
    return histogram;
  }

  hasNext() {
    return this.scannerInstance.hasNextLine();
  }

  close() {
    this.scannerInstance.close();
  }
}
