'use strict';

// Port of the decoding half of HdrHistogram 2.1.12: AbstractHistogram's
// static decodeFromByteBuffer / decodeFromCompressedByteBuffer, Histogram's
// and DoubleHistogram's decode entry points, and EncodableHistogram's dispatch.

import {
  IllegalArgumentException, ArrayIndexOutOfBoundsException, RuntimeException,
} from '../java/longmath.js';
import { ByteBuffer, Histogram, getCookieBase, getWordSizeInBytesFromCookie,
  LONG_MAX } from './histogram.js';
import { DoubleHistogram, DHIST_encodingCookie, DHIST_compressedEncodingCookie,
  isDoubleHistogramCookie, isCompressedDoubleHistogramCookie,
  isNonCompressedDoubleHistogramCookie } from './doublehistogram.js';
import { Inflater } from '../java/jbase64.js';

const V0EncodingCookieBase = 0x1c849308;
const V0CompressedEncodingCookieBase = 0x1c849309;
const V1EncodingCookieBase = 0x1c849301;
const V1CompressedEncodingCookieBase = 0x1c849302;
const V2EncodingCookieBase = 0x1c849303;
const V2CompressedEncodingCookieBase = 0x1c849304;
const V2maxWordSizeInBytes = 9;
const ENCODING_HEADER_SIZE = 40;
const V0_ENCODING_HEADER_SIZE = 32;

export class DataFormatException extends Error {
  constructor(message) {
    super(message || 'invalid data');
    this.name = 'java.util.zip.DataFormatException';
  }
}

// AbstractHistogram.decodeFromByteBuffer(buffer, histogramClass, minBarForHighestTrackableValue)
export function histogramDecodeFromByteBuffer(buffer, minBarForHighestTrackableValue, decompressor) {
  const cookie = buffer.getInt();
  let payloadLengthInBytes;
  let normalizingIndexOffset;
  let numberOfSignificantValueDigits;
  let lowestTrackableUnitValue;
  let highestTrackableValue;
  let integerToDoubleValueConversionRatio;

  if ((getCookieBase(cookie) === V2EncodingCookieBase) ||
      (getCookieBase(cookie) === V1EncodingCookieBase)) {
    if (getCookieBase(cookie) === V2EncodingCookieBase) {
      if (getWordSizeInBytesFromCookie(cookie) !== V2maxWordSizeInBytes) {
        throw new IllegalArgumentException('The buffer does not contain a Histogram (no valid cookie found)');
      }
    }
    payloadLengthInBytes = buffer.getInt();
    normalizingIndexOffset = buffer.getInt();
    numberOfSignificantValueDigits = buffer.getInt();
    lowestTrackableUnitValue = buffer.getLong();
    highestTrackableValue = buffer.getLong();
    integerToDoubleValueConversionRatio = buffer.getDouble();
  } else if (getCookieBase(cookie) === V0EncodingCookieBase) {
    numberOfSignificantValueDigits = buffer.getInt();
    lowestTrackableUnitValue = buffer.getLong();
    highestTrackableValue = buffer.getLong();
    buffer.getLong(); // Discard totalCount field in V0 header.
    payloadLengthInBytes = 0x7fffffff;
    integerToDoubleValueConversionRatio = 1.0;
    normalizingIndexOffset = 0;
  } else {
    throw new IllegalArgumentException('The buffer does not contain a Histogram (no valid cookie found)');
  }
  highestTrackableValue = highestTrackableValue > minBarForHighestTrackableValue
    ? highestTrackableValue : minBarForHighestTrackableValue;

  // Construct histogram:
  const histogram = new Histogram(lowestTrackableUnitValue, highestTrackableValue,
    numberOfSignificantValueDigits);
  histogram.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
  histogram.setNormalizingIndexOffset(normalizingIndexOffset);
  histogram.setAutoResize(true);

  let payLoadSourceBuffer;

  const expectedCapacity = Math.min(
    histogram.getNeededV0PayloadByteBufferCapacity(histogram.countsArrayLength),
    payloadLengthInBytes);

  if (!decompressor) {
    // No compressed source buffer. Payload is in buffer, after header.
    if (expectedCapacity > buffer.remaining()) {
      throw new IllegalArgumentException('The buffer does not contain the full Histogram payload');
    }
    payLoadSourceBuffer = buffer;
  } else {
    // Compressed source buffer. Payload needs to be decoded from there.
    payLoadSourceBuffer = new ByteBuffer(expectedCapacity);
    const decompressedByteCount = decompressor.inflate(expectedCapacity);
    decompressedByteCount.copy(payLoadSourceBuffer.buf, 0);
    if ((payloadLengthInBytes !== 0x7fffffff) && (decompressedByteCount.length < payloadLengthInBytes)) {
      throw new IllegalArgumentException('The buffer does not contain the indicated payload amount');
    }
  }

  const filledLength = histogram.fillCountsArrayFromSourceBuffer(
    payLoadSourceBuffer,
    expectedCapacity,
    getWordSizeInBytesFromCookie(cookie));

  histogram.establishInternalTackingValues(filledLength);

  return histogram;
}

// AbstractHistogram.decodeFromCompressedByteBuffer(buffer, histogramClass, minBarForHighestTrackableValue)
export function histogramDecodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue) {
  const initialTargetPosition = buffer.position;
  const cookie = buffer.getInt();
  let headerSize;
  if ((getCookieBase(cookie) === V2CompressedEncodingCookieBase) ||
      (getCookieBase(cookie) === V1CompressedEncodingCookieBase)) {
    headerSize = ENCODING_HEADER_SIZE;
  } else if (getCookieBase(cookie) === V0CompressedEncodingCookieBase) {
    headerSize = V0_ENCODING_HEADER_SIZE;
  } else {
    throw new IllegalArgumentException('The buffer does not contain a compressed Histogram');
  }

  const lengthOfCompressedContents = buffer.getInt();
  const decompressor = new Inflater();

  if (initialTargetPosition + 8 + lengthOfCompressedContents > buffer.buf.length) {
    // Inflater.setInput would throw on the oversized range:
    throw new ArrayIndexOutOfBoundsException();
  }
  decompressor.setInput(buffer.buf.subarray(initialTargetPosition + 8,
    initialTargetPosition + 8 + lengthOfCompressedContents));

  const headerBuffer = new ByteBuffer(headerSize);
  decompressor.inflate(headerSize).copy(headerBuffer.buf, 0);
  const histogram = histogramDecodeFromByteBuffer(headerBuffer, minBarForHighestTrackableValue, decompressor);
  return histogram;
}

// DoubleHistogram.constructHistogramFromBuffer
function doubleConstructHistogramFromBuffer(cookie, buffer, minBarForHighestToLowestValueRatio) {
  const numberOfSignificantValueDigits = buffer.getInt();
  const configuredHighestToLowestValueRatio = buffer.getLong();
  let valuesHistogram;
  if (isNonCompressedDoubleHistogramCookie(cookie)) {
    valuesHistogram = histogramDecodeFromByteBuffer(buffer, minBarForHighestToLowestValueRatio, null);
  } else if (isCompressedDoubleHistogramCookie(cookie)) {
    valuesHistogram = histogramDecodeFromCompressedByteBuffer(buffer, minBarForHighestToLowestValueRatio);
  } else {
    throw new IllegalArgumentException('The buffer does not contain a DoubleHistogram');
  }

  // Java constructs the DoubleHistogram reflectively, and wraps any constructor
  // failure (InvocationTargetException et al) in an IllegalStateException:
  let histogram;
  try {
    histogram = new DoubleHistogram(configuredHighestToLowestValueRatio,
      numberOfSignificantValueDigits, valuesHistogram);
  } catch (ex) {
    throw new IllegalStateException('Unable to construct DoubleHistogram of type ' +
      'class org.HdrHistogram.DoubleHistogram');
  }
  histogram.setAutoResize(true);
  return histogram;
}

// DoubleHistogram.decodeFromCompressedByteBuffer(buffer, minBarForHighestToLowestValueRatio)
export function doubleDecodeFromCompressedByteBuffer(buffer, minBarForHighestToLowestValueRatio) {
  const cookie = buffer.getInt();
  if (!isCompressedDoubleHistogramCookie(cookie)) {
    throw new IllegalArgumentException('The buffer does not contain a compressed DoubleHistogram');
  }
  return doubleConstructHistogramFromBuffer(cookie, buffer, minBarForHighestToLowestValueRatio);
}

// DoubleHistogram.decodeFromByteBuffer: wraps DataFormatException in a RuntimeException.
export function doubleDecodeFromByteBuffer(buffer, minBarForHighestToLowestValueRatio) {
  const cookie = buffer.getInt();
  if (!isNonCompressedDoubleHistogramCookie(cookie)) {
    throw new IllegalArgumentException('The buffer does not contain a DoubleHistogram');
  }
  return doubleConstructHistogramFromBuffer(cookie, buffer, minBarForHighestToLowestValueRatio);
}

// EncodableHistogram.decodeFromCompressedByteBuffer
export function decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue) {
  const cookie = buffer.buf.readInt32BE(buffer.position);
  if (isDoubleHistogramCookie(cookie)) {
    return doubleDecodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
  }
  return histogramDecodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
}
