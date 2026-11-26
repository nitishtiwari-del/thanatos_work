/**
 * Port of HdrHistogram 2.1.12's `HistogramLogScanner` and `HistogramLogReader`.
 */

import { Scanner, JAVA_DOT } from '../java/scanner.js';
import {
  DataFormatException,
  NoSuchElementException,
  IllegalStateException,
} from '../java/exceptions.js';
import { parseBase64Binary } from '../java/base64.js';
import { doubleToLong } from '../java/numbers.js';
import { ByteBuffer } from '../java/bytebuffer.js';
import { Histogram, LONG_MAX } from './histogram.js';
import { DoubleHistogram } from './double-histogram.js';

const COMMENT_PATTERN = `#${JAVA_DOT}*`;
const START_TIME_PATTERN = '#\\[StartTime:';
const BASE_TIME_PATTERN = '#\\[BaseTime:';
const LEGEND_PATTERN = `"StartTimestamp"${JAVA_DOT}*`;
const TAG_PATTERN = `Tag=${JAVA_DOT}*`;
const LOG_DELIMITER = '[ ,\\r\\n]';

/** `EncodableHistogram.decodeFromCompressedByteBuffer`. */
function decodeEncodableHistogram(buffer, minBarForHighestTrackableValue) {
  const cookie = buffer.getInt(buffer.position);
  if (DoubleHistogram.isDoubleHistogramCookie(cookie)) {
    return DoubleHistogram.decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
  }
  return Histogram.decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
}

class HistogramLogScanner {
  constructor(text) {
    this.scanner = new Scanner(text).useDelimiter(LOG_DELIMITER);
    this.gotIt = true;
  }

  /** `LazyHistogramReader.read()`. */
  #readHistogram() {
    if (this.gotIt) throw new IllegalStateException();
    this.gotIt = true;
    const compressedPayloadString = this.scanner.next();
    const buffer = ByteBuffer.wrap(parseBase64Binary(compressedPayloadString));
    return decodeEncodableHistogram(buffer, 0);
  }

  hasNextLine() {
    return this.scanner.hasNextLine();
  }

  process(handler) {
    const scanner = this.scanner;
    while (scanner.hasNextLine()) {
      try {
        if (scanner.hasNext(COMMENT_PATTERN)) {
          if (scanner.hasNext(START_TIME_PATTERN)) {
            scanner.next(START_TIME_PATTERN);
            if (scanner.hasNextDouble() && handler.onStartTime(scanner.nextDouble())) return;
          } else if (scanner.hasNext(BASE_TIME_PATTERN)) {
            scanner.next(BASE_TIME_PATTERN);
            if (scanner.hasNextDouble() && handler.onBaseTime(scanner.nextDouble())) return;
          } else if (handler.onComment(scanner.next(COMMENT_PATTERN))) {
            return;
          }
          continue;
        }
        if (scanner.hasNext(LEGEND_PATTERN)) continue;
        let tagString = null;
        if (scanner.hasNext(TAG_PATTERN)) {
          tagString = scanner.next(TAG_PATTERN).substring(4);
        }
        const logTimeStampInSec = scanner.nextDouble();
        const intervalLengthSec = scanner.nextDouble();
        scanner.nextDouble();
        this.gotIt = false;
        if (handler.onHistogram(tagString, logTimeStampInSec, intervalLengthSec, () => this.#readHistogram())) {
          return;
        }
      } catch (e) {
        if (handler.onException(e)) return;
      } finally {
        scanner.nextLine();
      }
    }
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
      onHistogram: (tag, timestamp, length, lazyReader) =>
        this.#onHistogram(tag, timestamp, length, lazyReader),
      onException: (e) => {
        if (e instanceof NoSuchElementException) return true;
        throw e;
      },
    };
  }

  #onHistogram(tag, timestamp, length, lazyReader) {
    const logTimeStampInSec = timestamp;
    if (!this.observedStartTime) {
      this.startTimeSec = logTimeStampInSec;
      this.observedStartTime = true;
    }
    if (!this.observedBaseTime) {
      this.baseTimeSec =
        logTimeStampInSec < this.startTimeSec - 365 * 24 * 3600.0 ? this.startTimeSec : 0.0;
      this.observedBaseTime = true;
    }
    const absoluteStartTimeStampSec = logTimeStampInSec + this.baseTimeSec;
    const offsetStartTimeStampSec = absoluteStartTimeStampSec - this.startTimeSec;
    const absoluteEndTimeStampSec = absoluteStartTimeStampSec + length;
    const startTimeStampToCheckRangeOn = this.absolute
      ? absoluteStartTimeStampSec
      : offsetStartTimeStampSec;
    if (startTimeStampToCheckRangeOn < this.rangeStartTimeSec) return false;
    if (startTimeStampToCheckRangeOn > this.rangeEndTimeSec) return true;
    let histogram;
    try {
      histogram = lazyReader();
    } catch (e) {
      if (e instanceof DataFormatException) return true;
      throw e;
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

  nextIntervalHistogram(rangeStartTimeSec = 0.0, rangeEndTimeSec = LONG_MAX * 1.0, absolute = false) {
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

export { HistogramLogReader, HistogramLogScanner };
