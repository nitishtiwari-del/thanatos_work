'use strict';

// Ports of HdrHistogram 2.1.12's HistogramLogScanner and HistogramLogReader.

const { Scanner, LOG_DELIMITER } = require('../java/scanner');
const { ByteBuffer } = require('./bytebuffer');
const { parseBase64Binary } = require('./encoding');
const { decodeFromCompressedByteBuffer } = require('./encodable');
const { doubleToLong } = require('../java/lang');
const {
  illegalStateException,
  runtimeException,
  isJavaThrowable,
  JavaThrowable,
} = require('../java/throwable');

const COMMENT = /^\#[^\n\r\u0085\u2028\u2029]*$/;
const START_TIME = /^#\[StartTime:$/;
const BASE_TIME = /^#\[BaseTime:$/;
const LEGEND = /^"StartTimestamp"[^\n\r\u0085\u2028\u2029]*$/;
const TAG = /^Tag\=[^\n\r\u0085\u2028\u2029]*$/;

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
      throw illegalStateException();
    }
    this.gotIt = true;
    const compressedPayloadString = this.scanner.next();
    const buffer = ByteBuffer.wrap(parseBase64Binary(compressedPayloadString));
    return decodeFromCompressedByteBuffer(buffer, 0);
  }
}

class HistogramLogScanner {
  constructor(text) {
    this.scanner = new Scanner(text, LOG_DELIMITER);
    this.lazyReader = new LazyHistogramReader(this.scanner);
  }

  process(handler) {
    while (this.scanner.hasNextLine()) {
      try {
        if (this.scanner.hasNext(COMMENT)) {
          if (this.scanner.hasNext(START_TIME)) {
            this.scanner.next(START_TIME);
            if (this.scanner.hasNextDouble()) {
              const startTimeSec = this.scanner.nextDouble();
              if (handler.onStartTime(startTimeSec)) {
                return;
              }
            }
          } else if (this.scanner.hasNext(BASE_TIME)) {
            this.scanner.next(BASE_TIME);
            if (this.scanner.hasNextDouble()) {
              const baseTimeSec = this.scanner.nextDouble();
              if (handler.onBaseTime(baseTimeSec)) {
                return;
              }
            }
          } else if (handler.onComment(this.scanner.next(COMMENT))) {
            return;
          }
          continue;
        }

        if (this.scanner.hasNext(LEGEND)) {
          continue;
        }

        let tagString = null;
        if (this.scanner.hasNext(TAG)) {
          tagString = this.scanner.next(TAG).substring(4);
        }

        const logTimeStampInSec = this.scanner.nextDouble();
        const intervalLengthSec = this.scanner.nextDouble();
        this.scanner.nextDouble();

        this.lazyReader.allowGet();
        if (handler.onHistogram(tagString, logTimeStampInSec, intervalLengthSec,
          this.lazyReader)) {
          return;
        }
      } catch (error) {
        if (!(error instanceof JavaThrowable)) {
          throw error;
        }
        if (handler.onException(error)) {
          return;
        }
      } finally {
        this.scanner.nextLine();
      }
    }
  }

  hasNextLine() {
    return this.scanner.hasNextLine();
  }
}

class HistogramLogReader {
  constructor(text) {
    this.scanner = new HistogramLogScanner(text);
    this.startTimeSec = 0.0;
    this.observedStartTime = false;
    this.baseTimeSec = 0.0;
    this.observedBaseTime = false;
    this.nextHistogram = null;
    this.absolute = false;
    this.rangeStartTimeSec = 0.0;
    this.rangeEndTimeSec = 0.0;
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
      onHistogram: (tag, timestamp, length, lazyReader) => this.onHistogram(tag, timestamp,
        length, lazyReader),
      onException: (error) => {
        if (isJavaThrowable(error, 'java.util.NoSuchElementException')) {
          return true;
        }
        if (isJavaThrowable(error, 'java.lang.RuntimeException')) {
          throw error;
        }
        throw runtimeException(String(error));
      },
    };
  }

  onHistogram(tag, timestamp, length, lazyReader) {
    const logTimeStampInSec = timestamp;
    if (!this.observedStartTime) {
      this.startTimeSec = logTimeStampInSec;
      this.observedStartTime = true;
    }
    if (!this.observedBaseTime) {
      if (logTimeStampInSec < this.startTimeSec - (365 * 24 * 3600.0)) {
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
      ? absoluteStartTimeStampSec
      : offsetStartTimeStampSec;

    if (startTimeStampToCheckRangeOn < this.rangeStartTimeSec) {
      return false;
    }
    if (startTimeStampToCheckRangeOn > this.rangeEndTimeSec) {
      return true;
    }
    let histogram;
    try {
      histogram = lazyReader.read();
    } catch (error) {
      if (isJavaThrowable(error, 'java.util.zip.DataFormatException')) {
        return true;
      }
      throw error;
    }
    histogram.setStartTimeStamp(doubleToLong(absoluteStartTimeStampSec * 1000.0));
    histogram.setEndTimeStamp(doubleToLong(absoluteEndTimeStampSec * 1000.0));
    histogram.setTag(tag);
    this.nextHistogram = histogram;
    return true;
  }

  getStartTimeSec() {
    return this.startTimeSec;
  }

  nextIntervalHistogram(rangeStartTimeSec = 0.0, rangeEndTimeSec = Number.MAX_VALUE,
    absolute = false) {
    this.rangeStartTimeSec = rangeStartTimeSec;
    this.rangeEndTimeSec = rangeEndTimeSec;
    this.absolute = absolute;
    this.scanner.process(this.handler);
    const histogram = this.nextHistogram;
    this.nextHistogram = null;
    return histogram;
  }

  hasNext() {
    return this.scanner.hasNextLine();
  }
}

module.exports = { HistogramLogReader, HistogramLogScanner };
