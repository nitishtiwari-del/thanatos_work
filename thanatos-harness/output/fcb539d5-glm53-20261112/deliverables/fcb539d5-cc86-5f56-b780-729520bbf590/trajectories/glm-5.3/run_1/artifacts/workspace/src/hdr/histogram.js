'use strict';

// Core long-value histogram: a port of HdrHistogram 2.1.12's AbstractHistogram
// + Histogram. Values and counts are represented exactly: counts are kept in a
// BigInt64Array, values as BigInt (or exact Numbers in the hot paths).

import {
  IllegalArgumentException, ArrayIndexOutOfBoundsException, RuntimeException,
  numberOfLeadingZeros, doubleToLong,
} from '../java/longmath.js';
import { nextAfter } from '../java/jdouble.js';
import { format } from '../java/jformat.js';
import { deflate, Inflater } from '../java/jbase64.js';

export const LONG_MAX = 9223372036854775807n;

// ---------------------------------------------------------------------------
// Byte buffer (BIG_ENDIAN) matching java.nio.ByteBuffer semantics for the
// operations used by the histogram encoding code.
// ---------------------------------------------------------------------------
export class ByteBuffer {
  constructor(capacity, buffer) {
    this.buf = buffer !== undefined ? buffer : Buffer.alloc(capacity);
    this.capacity = this.buf.length;
    this.position = 0;
    this.limit = this.capacity;
  }

  remaining() { return this.limit - this.position; }

  getInt() {
    if (this.remaining() < 4) throw new Error('java.nio.BufferUnderflowException');
    const v = this.buf.readInt32BE(this.position);
    this.position += 4;
    return v;
  }

  putInt(v) {
    this.buf.writeInt32BE(v | 0, this.position);
    this.position += 4;
  }

  putIntAt(offset, v) {
    this.buf.writeInt32BE(v | 0, offset);
  }

  getLong() {
    if (this.remaining() < 8) throw new Error('java.nio.BufferUnderflowException');
    const v = this.buf.readBigInt64BE(this.position);
    this.position += 8;
    return v;
  }

  putLong(v) {
    this.buf.writeBigInt64BE(BigInt.asIntN(64, v), this.position);
    this.position += 8;
  }

  getShort() {
    if (this.remaining() < 2) throw new Error('java.nio.BufferUnderflowException');
    const v = this.buf.readInt16BE(this.position);
    this.position += 2;
    return v;
  }

  getDouble() {
    if (this.remaining() < 8) throw new Error('java.nio.BufferUnderflowException');
    const v = this.buf.readDoubleBE(this.position);
    this.position += 8;
    return v;
  }

  putDouble(v) {
    this.buf.writeDoubleBE(v, this.position);
    this.position += 8;
  }

  get() {
    if (this.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
    return this.buf.readInt8(this.position++);
  }
}

// ---------------------------------------------------------------------------
// ZigZag LEB128-64b9B encoding (as ZigZagEncoding.java).
// ---------------------------------------------------------------------------
export function zigZagPut(buffer, value) {
  let v = BigInt.asIntN(64, typeof value === 'bigint' ? value : BigInt(value));
  v = BigInt.asUintN(64, (v << 1n) ^ (v >> 63n));
  while (true) {
    let b = v & 0x7fn;
    v >>= 7n;
    if ((v === 0n && (b & 1n) === 0n) || (v === 0x1fffffffffffffn && (b & 1n) === 1n)) {
      buffer.buf.writeUInt8(Number(b), buffer.position++);
      return;
    }
    b |= 0x80n;
    buffer.buf.writeUInt8(Number(b), buffer.position++);
  }
}

export function zigZagGet(buffer) {
  if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
  let v = BigInt(buffer.buf.readInt8(buffer.position++));
  let value = v & 0x7fn;
  if ((v & 0x80n) !== 0n) {
    if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
    v = BigInt(buffer.buf.readInt8(buffer.position++));
    value |= (v & 0x7fn) << 7n;
    if ((v & 0x80n) !== 0n) {
      if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
      v = BigInt(buffer.buf.readInt8(buffer.position++));
      value |= (v & 0x7fn) << 14n;
      if ((v & 0x80n) !== 0n) {
        if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
        v = BigInt(buffer.buf.readInt8(buffer.position++));
        value |= (v & 0x7fn) << 21n;
        if ((v & 0x80n) !== 0n) {
          if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
          v = BigInt(buffer.buf.readInt8(buffer.position++));
          value |= (v & 0x7fn) << 28n;
          if ((v & 0x80n) !== 0n) {
            if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
            v = BigInt(buffer.buf.readInt8(buffer.position++));
            value |= (v & 0x7fn) << 35n;
            if ((v & 0x80n) !== 0n) {
              if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
              v = BigInt(buffer.buf.readInt8(buffer.position++));
              value |= (v & 0x7fn) << 42n;
              if ((v & 0x80n) !== 0n) {
                if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
                v = BigInt(buffer.buf.readInt8(buffer.position++));
                value |= (v & 0x7fn) << 49n;
                if ((v & 0x80n) !== 0n) {
                  if (buffer.remaining() < 1) throw new Error('java.nio.BufferUnderflowException');
                  v = BigInt(buffer.buf.readInt8(buffer.position++));
                  value |= BigInt.asIntN(64, v << 56n); // sign extended
                }
              }
            }
          }
        }
      }
    }
  }
  return BigInt.asIntN(64, (BigInt.asUintN(64, value) >> 1n) ^ (-(value & 1n)));
}

// ---------------------------------------------------------------------------
// The histogram itself (port of AbstractHistogram + Histogram).
// ---------------------------------------------------------------------------
const V0EncodingCookieBase = 0x1c849308;
const V0CompressedEncodingCookieBase = 0x1c849309;
const V1EncodingCookieBase = 0x1c849301;
const V1CompressedEncodingCookieBase = 0x1c849302;
const V2EncodingCookieBase = 0x1c849303;
const V2CompressedEncodingCookieBase = 0x1c849304;
const V2maxWordSizeInBytes = 9;
const ENCODING_HEADER_SIZE = 40;
const V0_ENCODING_HEADER_SIZE = 32;

export function getCookieBase(cookie) {
  return (cookie & ~0xf0) | 0;
}

export function getWordSizeInBytesFromCookie(cookie) {
  if ((getCookieBase(cookie) === V2EncodingCookieBase) ||
      (getCookieBase(cookie) === V2CompressedEncodingCookieBase)) {
    return V2maxWordSizeInBytes;
  }
  const sizeByte = (cookie & 0xf0) >> 4;
  return (sizeByte & 0xe) | 0;
}

export class Histogram {
  // lowestDiscernibleValue and highestTrackableValue: BigInt or exact number.
  // Emulates Java's overloads: Histogram(int digits) -> Histogram(1, 2, digits)
  // with autoResize set.
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    let singleArgForm = false;
    if (highestTrackableValue === undefined && numberOfSignificantValueDigits === undefined &&
        Number.isInteger(lowestDiscernibleValue)) {
      numberOfSignificantValueDigits = lowestDiscernibleValue;
      lowestDiscernibleValue = 1n;
      highestTrackableValue = 2n;
      singleArgForm = true;
    }
    if (typeof lowestDiscernibleValue === 'number') lowestDiscernibleValue = BigInt(lowestDiscernibleValue);
    if (typeof highestTrackableValue === 'number') highestTrackableValue = BigInt(highestTrackableValue);
    if (lowestDiscernibleValue < 1n) {
      throw new IllegalArgumentException('lowestDiscernibleValue must be >= 1');
    }
    if (lowestDiscernibleValue > LONG_MAX / 2n) {
      throw new IllegalArgumentException('lowestDiscernibleValue must be <= Long.MAX_VALUE / 2');
    }
    if (highestTrackableValue < 2n * lowestDiscernibleValue) {
      throw new IllegalArgumentException('highestTrackableValue must be >= 2 * lowestDiscernibleValue');
    }
    if ((numberOfSignificantValueDigits < 0) || (numberOfSignificantValueDigits > 5)) {
      throw new IllegalArgumentException('numberOfSignificantValueDigits must be between 0 and 5');
    }
    this.autoResize = false;
    this.normalizingIndexOffset = 0;
    this.integerToDoubleValueConversionRatio = 1.0;
    this.doubleToIntegerValueConversionRatio = 1.0;
    this.wordSizeInBytes = 8;
    this.init(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits);
    this.tag = null;
    this.startTimeStampMsec = 0n;
    this.endTimeStampMsec = 0n;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;
    this.counts = new BigInt64Array(this.countsArrayLength);
    this.countsF = new Float64Array(this.countsArrayLength);
    this.totalCount = 0n;
    if (singleArgForm) this.autoResize = true;
    this.percentileIterator = new PercentileIterator(this, 1);
    this.recordedValuesIterator = new RecordedValuesIterator(this);
  }

  init(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    this.lowestDiscernibleValue = lowestDiscernibleValue;
    this.highestTrackableValue = highestTrackableValue;
    this.numberOfSignificantValueDigits = numberOfSignificantValueDigits;

    const largestValueWithSingleUnitResolution = 2 * Math.pow(10, numberOfSignificantValueDigits);

    this.unitMagnitude = BigInt(Math.floor(Math.log(Number(lowestDiscernibleValue)) / Math.log(2)));
    // Java: unitMagnitudeMask = (1 << unitMagnitude) - 1; is int arithmetic (shift wraps
    // mod 32, subtraction wraps to int) that is then sign-extended into the long field.
    this.unitMagnitudeMask = BigInt((((1 << Number(this.unitMagnitude)) - 1) | 0));

    const subBucketCountMagnitude = Math.ceil(Math.log(largestValueWithSingleUnitResolution) / Math.log(2));
    this.subBucketCountMagnitude = subBucketCountMagnitude;
    this.subBucketHalfCountMagnitude = subBucketCountMagnitude - 1;
    this.subBucketCount = 1 << subBucketCountMagnitude;
    this.subBucketHalfCount = this.subBucketCount / 2;
    this.subBucketMask = BigInt(this.subBucketCount - 1) << this.unitMagnitude;

    if (subBucketCountMagnitude + Number(this.unitMagnitude) > 62) {
      throw new IllegalArgumentException(
        'Cannot represent numberOfSignificantValueDigits worth of values beyond lowestDiscernibleValue');
    }

    this.establishSize(highestTrackableValue);
    this.leadingZeroCountBase = 64 - Number(this.unitMagnitude) - subBucketCountMagnitude;
  }

  establishSize(newHighestTrackableValue) {
    this.countsArrayLength = this.determineArrayLengthNeeded(newHighestTrackableValue);
    this.bucketCount = this.getBucketsNeededToCoverValue(newHighestTrackableValue);
    this.highestTrackableValue = newHighestTrackableValue;
  }

  determineArrayLengthNeeded(highestTrackableValue) {
    if (highestTrackableValue < 2n * this.lowestDiscernibleValue) {
      throw new IllegalArgumentException('highestTrackableValue (' + highestTrackableValue +
        ') cannot be < (2 * lowestDiscernibleValue)');
    }
    return this.getLengthForNumberOfBuckets(this.getBucketsNeededToCoverValue(highestTrackableValue));
  }

  getLengthForNumberOfBuckets(numberOfBuckets) {
    return (numberOfBuckets + 1) * this.subBucketHalfCount;
  }

  getBucketsNeededToCoverValue(value) {
    let smallestUntrackableValue = BigInt(this.subBucketCount) << this.unitMagnitude;
    let bucketsNeeded = 1;
    while (smallestUntrackableValue <= value) {
      if (smallestUntrackableValue > LONG_MAX / 2n) {
        return bucketsNeeded + 1;
      }
      smallestUntrackableValue <<= 1n;
      bucketsNeeded++;
    }
    return bucketsNeeded;
  }

  // --- counts array access ---
  normalizeIndex(index) {
    if (this.normalizingIndexOffset === 0) return index;
    if ((index > this.countsArrayLength) || (index < 0)) {
      throw new ArrayIndexOutOfBoundsException('index out of covered value range');
    }
    let normalizedIndex = index - this.normalizingIndexOffset;
    if (normalizedIndex < 0) {
      normalizedIndex += this.countsArrayLength;
    } else if (normalizedIndex >= this.countsArrayLength) {
      normalizedIndex -= this.countsArrayLength;
    }
    return normalizedIndex;
  }

  // Java array access on the counts array: out of bounds access throws
  // ArrayIndexOutOfBoundsException carrying the index, exactly like counts[index]
  // on a long[].
  rawGet(i) {
    if ((i >= this.counts.length) || (i < 0)) {
      throw new ArrayIndexOutOfBoundsException(String(i));
    }
    return this.counts[i];
  }

  rawSet(i, v) {
    if ((i >= this.counts.length) || (i < 0)) {
      throw new ArrayIndexOutOfBoundsException(String(i));
    }
    this.counts[i] = v;
    this.countsF[i] = Number(v);
  }

  getCountAtIndex(index) {
    return this.rawGet(this.normalizeIndex(index));
  }

  getCountAtNormalizedIndex(index) {
    return this.rawGet(index);
  }

  setCountAtIndex(index, value) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    this.rawSet(this.normalizeIndex(index), v);
  }

  setCountAtNormalizedIndex(index, value) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    this.rawSet(index, v);
  }

  incrementCountAtIndex(index) {
    const i = this.normalizeIndex(index);
    const v = BigInt.asIntN(64, this.rawGet(i) + 1n);
    this.rawSet(i, v);
  }

  addToCountAtIndex(index, value) {
    const i = this.normalizeIndex(index);
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    this.rawSet(i, BigInt.asIntN(64, this.rawGet(i) + v));
  }

  clearCounts() {
    this.counts.fill(0n);
    this.countsF.fill(0);
    this.totalCount = 0n;
  }

  setTotalCount(v) { this.totalCount = typeof v === 'bigint' ? v : BigInt(v); }
  getTotalCount() { return this.totalCount; }
  addToTotalCount(v) {
    this.totalCount = BigInt.asIntN(64, this.totalCount + (typeof v === 'bigint' ? v : BigInt(v)));
  }
  incrementTotalCount() { this.totalCount += 1n; }

  // --- value mapping ---
  getBucketIndex(value) {
    const mask = this.subBucketMask;
    if (typeof value === 'bigint') {
      return this.leadingZeroCountBase - numberOfLeadingZeros(BigInt.asUintN(64, value | mask));
    }
    if (value < 0x40000000 && Number(mask) < 0x40000000) {
      const orVal = (value | Number(mask)) >>> 0;
      return this.leadingZeroCountBase - (32 - Math.clz32(orVal));
    }
    const orVal = orWithMask(value, mask);
    return this.leadingZeroCountBase - numberOfLeadingZeros(orVal);
  }

  getSubBucketIndex(value, bucketIndex) {
    const shift = bucketIndex + Number(this.unitMagnitude);
    if (typeof value === 'bigint') {
      return Number(BigInt.asUintN(64, value) >> BigInt(shift));
    }
    return Math.floor(value / Math.pow(2, shift));
  }

  countsArrayIndex(value) {
    if (typeof value === 'bigint') {
      if (value < 0n) {
        throw new ArrayIndexOutOfBoundsException('Histogram recorded value cannot be negative.');
      }
    } else if (value < 0) {
      throw new ArrayIndexOutOfBoundsException('Histogram recorded value cannot be negative.');
    }
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    return this.countsArrayIndexFromPair(bucketIndex, subBucketIndex);
  }

  countsArrayIndexFromPair(bucketIndex, subBucketIndex) {
    const bucketBaseIndex = (bucketIndex + 1) << this.subBucketHalfCountMagnitude;
    const offsetInBucket = subBucketIndex - this.subBucketHalfCount;
    return bucketBaseIndex + offsetInBucket;
  }

  valueFromIndexPair(bucketIndex, subBucketIndex) {
    return BigInt(subBucketIndex) << (BigInt(bucketIndex) + this.unitMagnitude);
  }

  valueFromIndexBig(index) {
    let bucketIndex = (index >> this.subBucketHalfCountMagnitude) - 1;
    let subBucketIndex = (index & (this.subBucketHalfCount - 1)) + this.subBucketHalfCount;
    if (bucketIndex < 0) {
      subBucketIndex -= this.subBucketHalfCount;
      bucketIndex = 0;
    }
    return this.valueFromIndexPair(bucketIndex, subBucketIndex);
  }

  valueFromIndexNum(index) {
    let bucketIndex = (index >> this.subBucketHalfCountMagnitude) - 1;
    let subBucketIndex = (index & (this.subBucketHalfCount - 1)) + this.subBucketHalfCount;
    if (bucketIndex < 0) {
      subBucketIndex -= this.subBucketHalfCount;
      bucketIndex = 0;
    }
    return subBucketIndex * Math.pow(2, bucketIndex + Number(this.unitMagnitude));
  }

  // --- equivalent value ranges ---
  sizeOfEquivalentValueRange(value) {
    const bucketIndex = this.getBucketIndex(value);
    // Java: 1L << (unitMagnitude + bucketIndex) -- long shift wraps mod 64.
    return BigInt.asIntN(64, 1n << BigInt((Number(this.unitMagnitude) + bucketIndex) & 63));
  }

  lowestEquivalentValue(value) {
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    if (typeof value === 'bigint') {
      return this.valueFromIndexPair(bucketIndex, subBucketIndex);
    }
    return subBucketIndex * Math.pow(2, bucketIndex + Number(this.unitMagnitude));
  }

  nextNonEquivalentValue(value) {
    return BigInt.asIntN(64, this.lowestEquivalentValue(value) + this.sizeOfEquivalentValueRange(value));
  }

  highestEquivalentValue(value) {
    return this.nextNonEquivalentValue(value) - 1n;
  }

  medianEquivalentValue(value) {
    return BigInt.asIntN(64, this.lowestEquivalentValue(value) +
      BigInt.asIntN(64, this.sizeOfEquivalentValueRange(value) >> 1n));
  }

  // --- min/max tracking ---
  updatedMaxValue(value) {
    const internalValue = BigInt.asIntN(64, value | this.unitMagnitudeMask);
    if (internalValue > this.maxValue) {
      this.maxValue = internalValue;
    }
  }

  resetMaxValue(maxValue) {
    this.maxValue = BigInt.asIntN(64, (typeof maxValue === 'bigint' ? maxValue : BigInt(maxValue)) |
      this.unitMagnitudeMask);
  }

  updateMinNonZeroValue(value) {
    const mask = this.unitMagnitudeMask;
    if (value <= mask) {
      return; // Unit-equivalent to 0.
    }
    const internalValue = BigInt.asIntN(64, value & ~mask);
    if (internalValue < this.minNonZeroValue) {
      this.minNonZeroValue = internalValue;
    }
  }

  resetMinNonZeroValue(minNonZeroValue) {
    if (minNonZeroValue === LONG_MAX) {
      this.minNonZeroValue = LONG_MAX;
      return;
    }
    this.minNonZeroValue = BigInt.asIntN(64,
      (typeof minNonZeroValue === 'bigint' ? minNonZeroValue : BigInt(minNonZeroValue)) & ~this.unitMagnitudeMask);
  }

  updateMinAndMax(value) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    if (v > this.maxValue) this.updatedMaxValue(v);
    if ((v < this.minNonZeroValue) && (v !== 0n)) this.updateMinNonZeroValue(v);
  }

  getMaxValue() {
    if (this.maxValue === 0n) return 0n;
    return this.highestEquivalentValue(this.maxValue);
  }

  getMinValue() {
    if ((this.getCountAtIndex(0) > 0n) || (this.getTotalCount() === 0n)) {
      return 0n;
    }
    return this.getMinNonZeroValue();
  }

  getMinNonZeroValue() {
    return (this.minNonZeroValue === LONG_MAX) ? LONG_MAX : this.lowestEquivalentValue(this.minNonZeroValue);
  }

  establishInternalTackingValues(lengthToCover) {
    if (lengthToCover === undefined) lengthToCover = this.countsArrayLength;
    this.resetMaxValue(0);
    this.resetMinNonZeroValue(LONG_MAX);
    let maxIndex = -1;
    let minNonZeroIndex = -1;
    let observedTotalCount = 0n;
    for (let index = 0; index < lengthToCover; index++) {
      const countAtIndex = this.getCountAtIndex(index);
      if (countAtIndex > 0n) {
        observedTotalCount = BigInt.asIntN(64, observedTotalCount + countAtIndex);
        maxIndex = index;
        if ((minNonZeroIndex === -1) && (index !== 0)) {
          minNonZeroIndex = index;
        }
      }
    }
    if (maxIndex >= 0) {
      this.updatedMaxValue(this.highestEquivalentValue(this.valueFromIndexBig(maxIndex)));
    }
    if (minNonZeroIndex >= 0) {
      this.updateMinNonZeroValue(this.valueFromIndexBig(minNonZeroIndex));
    }
    this.setTotalCount(observedTotalCount);
  }

  // --- recording ---
  recordValue(value) {
    this.recordSingleValue(value);
  }

  recordSingleValue(value) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    const countsIndex = this.countsArrayIndex(v);
    try {
      this.incrementCountAtIndex(countsIndex);
    } catch (ex) {
      if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException' ||
          ex.name === 'java.lang.IndexOutOfBoundsException') {
        this.handleRecordException(1n, v, ex);
      } else {
        throw ex;
      }
    }
    this.updateMinAndMax(v);
    this.incrementTotalCount();
  }

  recordValueWithCount(value, count) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    const c = typeof count === 'bigint' ? count : BigInt(Math.trunc(count));
    this.recordCountAtValue(c, v);
  }

  recordCountAtValue(count, value) {
    const countsIndex = this.countsArrayIndex(value);
    try {
      this.addToCountAtIndex(countsIndex, count);
    } catch (ex) {
      if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException' ||
          ex.name === 'java.lang.IndexOutOfBoundsException') {
        this.handleRecordException(count, value, ex);
      } else {
        throw ex;
      }
    }
    this.updateMinAndMax(value);
    this.addToTotalCount(count);
  }

  handleRecordException(count, value, ex) {
    if (!this.autoResize) {
      throw new ArrayIndexOutOfBoundsException('value ' + value +
        ' outside of histogram covered range. Caused by: ' + ex);
    }
    this.resize(value);
    const countsIndex = this.countsArrayIndex(value);
    this.addToCountAtIndex(countsIndex, count);
    this.highestTrackableValue = this.highestEquivalentValue(this.valueFromIndexBig(this.countsArrayLength - 1));
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    const e = typeof expectedIntervalBetweenValueSamples === 'bigint'
      ? expectedIntervalBetweenValueSamples : BigInt(Math.trunc(expectedIntervalBetweenValueSamples));
    this.recordSingleValue(v);
    if (e <= 0n) return;
    for (let missingValue = v - e; missingValue >= e; missingValue -= e) {
      this.recordSingleValue(missingValue);
    }
  }

  recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
    const v = typeof value === 'bigint' ? value : BigInt(Math.trunc(value));
    const c = typeof count === 'bigint' ? count : BigInt(Math.trunc(count));
    const e = typeof expectedIntervalBetweenValueSamples === 'bigint'
      ? expectedIntervalBetweenValueSamples : BigInt(Math.trunc(expectedIntervalBetweenValueSamples));
    this.recordCountAtValue(c, v);
    if (e <= 0n) return;
    for (let missingValue = v - e; missingValue >= e; missingValue -= e) {
      this.recordCountAtValue(c, missingValue);
    }
  }

  // Package-internal support for converting and recording double values into
  // integer histograms:
  recordConvertedDoubleValue(value) {
    const integerValue = doubleToLong(value * this.doubleToIntegerValueConversionRatio);
    this.recordValue(integerValue);
  }

  recordConvertedDoubleValueWithCount(value, count) {
    const integerValue = doubleToLong(value * this.doubleToIntegerValueConversionRatio);
    this.recordCountAtValue(typeof count === 'bigint' ? count : BigInt(count), integerValue);
  }

  getCountAtValue(value) {
    const index = Math.min(Math.max(0, this.countsArrayIndex(value)), this.countsArrayLength - 1);
    return this.getCountAtIndex(index);
  }

  // --- add / subtract ---
  add(otherHistogram) {
    const highestRecordableValue = this.highestEquivalentValue(this.valueFromIndexBig(this.countsArrayLength - 1));
    const otherMaxValue = otherHistogram.getMaxValue();
    if (highestRecordableValue < otherMaxValue) {
      if (!this.autoResize) {
        throw new ArrayIndexOutOfBoundsException(
          "The other histogram includes values that do not fit in this histogram's range.");
      }
      this.resize(otherMaxValue);
    }
    if ((this.bucketCount === otherHistogram.bucketCount) &&
        (this.subBucketCount === otherHistogram.subBucketCount) &&
        (this.unitMagnitude === otherHistogram.unitMagnitude) &&
        (this.normalizingIndexOffset === otherHistogram.normalizingIndexOffset)) {
      let observedOtherTotalCount = 0n;
      for (let i = 0; i < otherHistogram.countsArrayLength; i++) {
        const otherCount = otherHistogram.getCountAtIndex(i);
        if (otherCount > 0n) {
          this.addToCountAtIndex(i, otherCount);
          observedOtherTotalCount = BigInt.asIntN(64, observedOtherTotalCount + otherCount);
        }
      }
      this.setTotalCount(BigInt.asIntN(64, this.getTotalCount() + observedOtherTotalCount));
      const a = this.getMaxValue();
      const b = otherHistogram.getMaxValue();
      this.updatedMaxValue(a > b ? a : b);
      const c = this.getMinNonZeroValue();
      const d = otherHistogram.getMinNonZeroValue();
      this.updateMinNonZeroValue(c < d ? c : d);
    } else {
      const otherMaxIndex = otherHistogram.countsArrayIndex(otherHistogram.getMaxValue());
      const otherCount = otherHistogram.getCountAtIndex(otherMaxIndex);
      this.recordValueWithCount(otherHistogram.valueFromIndexBig(otherMaxIndex), otherCount);
      for (let i = 0; i < otherMaxIndex; i++) {
        const oc = otherHistogram.getCountAtIndex(i);
        if (oc > 0n) {
          this.recordValueWithCount(otherHistogram.valueFromIndexBig(i), oc);
        }
      }
    }
    this.startTimeStampMsec = this.startTimeStampMsec < otherHistogram.startTimeStampMsec
      ? this.startTimeStampMsec : otherHistogram.startTimeStampMsec;
    this.endTimeStampMsec = this.endTimeStampMsec > otherHistogram.endTimeStampMsec
      ? this.endTimeStampMsec : otherHistogram.endTimeStampMsec;
  }

  subtract(otherHistogram) {
    if (this.highestEquivalentValue(otherHistogram.getMaxValue()) >
        this.highestEquivalentValue(this.valueFromIndexBig(this.countsArrayLength - 1))) {
      throw new IllegalArgumentException(
        "The other histogram includes values that do not fit in this histogram's range.");
    }
    for (let i = 0; i < otherHistogram.countsArrayLength; i++) {
      const otherCount = otherHistogram.counts[i];
      if (otherCount > 0n) {
        const otherValue = otherHistogram.valueFromIndexBig(i);
        const countAtValue = this.getCountAtValue(otherValue);
        if (countAtValue < otherCount) {
          throw new IllegalArgumentException('otherHistogram count (' + otherCount + ') at value ' +
            otherValue + ' is larger than this one\'s (' + countAtValue + ')');
        }
        this.recordValueWithCount(otherValue, BigInt.asIntN(64, -otherCount));
      }
    }
    if ((this.getCountAtValue(this.getMaxValue()) <= 0n) ||
        (this.getCountAtValue(this.getMinNonZeroValue()) <= 0n)) {
      this.establishInternalTackingValues();
    }
  }

  addWhileCorrectingForCoordinatedOmission(otherHistogram, expectedIntervalBetweenValueSamples) {
    const iter = otherHistogram.recordedValuesIterator;
    iter.reset();
    while (iter.hasNext()) {
      const v = iter.next();
      this.recordValueWithCountAndExpectedInterval(v.getValueIteratedTo(),
        v.getCountAtValueIteratedTo(), expectedIntervalBetweenValueSamples);
    }
  }

  // --- resize ---
  resize(newHighestTrackableValue) {
    const oldNormalizedZeroIndex = this.normalizeIndex(0);
    this.establishSize(newHighestTrackableValue);
    const oldLength = this.counts.length;
    const countsDelta = this.countsArrayLength - oldLength;
    const newCounts = new BigInt64Array(this.countsArrayLength);
    const newCountsF = new Float64Array(this.countsArrayLength);
    newCounts.set(this.counts);
    newCountsF.set(this.countsF);
    this.counts = newCounts;
    this.countsF = newCountsF;
    if (oldNormalizedZeroIndex !== 0) {
      const newNormalizedZeroIndex = oldNormalizedZeroIndex + countsDelta;
      const lengthToCopy = (this.countsArrayLength - countsDelta) - oldNormalizedZeroIndex;
      for (let i = lengthToCopy - 1; i >= 0; i--) {
        const v = this.counts[oldNormalizedZeroIndex + i];
        this.counts[newNormalizedZeroIndex + i] = v;
        this.countsF[newNormalizedZeroIndex + i] = Number(v);
      }
      for (let i = oldNormalizedZeroIndex; i < newNormalizedZeroIndex; i++) {
        this.counts[i] = 0n;
        this.countsF[i] = 0;
      }
    }
  }

  // --- reset / copy ---
  reset() {
    this.clearCounts();
    this.resetMaxValue(0);
    this.resetMinNonZeroValue(LONG_MAX);
    this.normalizingIndexOffset = 0;
    this.startTimeStampMsec = LONG_MAX;
    this.endTimeStampMsec = 0n;
    this.tag = null;
  }

  copy() {
    const copy = new Histogram(this.lowestDiscernibleValue, this.highestTrackableValue,
      this.numberOfSignificantValueDigits);
    copy.autoResize = this.autoResize;
    copy.startTimeStampMsec = this.startTimeStampMsec;
    copy.endTimeStampMsec = this.endTimeStampMsec;
    copy.tag = this.tag;
    copy.add(this);
    return copy;
  }

  copyCorrectedForCoordinatedOmission(expectedIntervalBetweenValueSamples) {
    const copy = new Histogram(this.lowestDiscernibleValue, this.highestTrackableValue,
      this.numberOfSignificantValueDigits);
    copy.autoResize = this.autoResize;
    copy.startTimeStampMsec = this.startTimeStampMsec;
    copy.endTimeStampMsec = this.endTimeStampMsec;
    copy.tag = this.tag;
    copy.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    return copy;
  }

  copyInto(targetHistogram) {
    targetHistogram.reset();
    targetHistogram.add(this);
    targetHistogram.startTimeStampMsec = this.startTimeStampMsec;
    targetHistogram.endTimeStampMsec = this.endTimeStampMsec;
  }

  copyIntoCorrectedForCoordinatedOmission(targetHistogram, expectedIntervalBetweenValueSamples) {
    targetHistogram.reset();
    targetHistogram.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    targetHistogram.startTimeStampMsec = this.startTimeStampMsec;
    targetHistogram.endTimeStampMsec = this.endTimeStampMsec;
  }

  // --- shifts (DoubleHistogram support) ---
  shiftNormalizingIndexByOffset(offsetToAdd, lowestHalfBucketPopulated) {
    const shiftAmount = offsetToAdd;
    const zeroValueCount = this.getCountAtIndex(0);
    this.setCountAtIndex(0, 0n);
    const preShiftZeroIndex = this.normalizeIndex(0);
    this.setNormalizingIndexOffset(this.normalizingIndexOffset + shiftAmount);
    if (lowestHalfBucketPopulated) {
      if (shiftAmount <= 0) {
        throw new ArrayIndexOutOfBoundsException(
          'Attempt to right-shift with already-recorded value counts that would underflow and lose precision');
      }
      this.shiftLowestHalfBucketContentsLeft(shiftAmount, preShiftZeroIndex);
    }
    this.setCountAtIndex(0, zeroValueCount);
  }

  shiftLowestHalfBucketContentsLeft(shiftAmount, preShiftZeroIndex) {
    const numberOfBinaryOrdersOfMagnitude = shiftAmount >> this.subBucketHalfCountMagnitude;
    for (let fromIndex = 1; fromIndex < this.subBucketHalfCount; fromIndex++) {
      const toValue = BigInt.asIntN(64,
        this.valueFromIndexBig(fromIndex) << BigInt(numberOfBinaryOrdersOfMagnitude));
      const toIndex = this.countsArrayIndex(toValue);
      const countAtFromIndex = this.getCountAtNormalizedIndex(fromIndex + preShiftZeroIndex);
      this.setCountAtIndex(toIndex, countAtFromIndex);
      this.setCountAtNormalizedIndex(fromIndex + preShiftZeroIndex, 0n);
    }
  }

  shiftValuesLeft(numberOfBinaryOrdersOfMagnitude) {
    if (numberOfBinaryOrdersOfMagnitude < 0) {
      throw new IllegalArgumentException('Cannot shift by a negative number of magnitudes');
    }
    if (numberOfBinaryOrdersOfMagnitude === 0) return;
    if (this.getTotalCount() === this.getCountAtIndex(0)) return;

    const shiftAmount = numberOfBinaryOrdersOfMagnitude << this.subBucketHalfCountMagnitude;
    const maxValueIndex = this.countsArrayIndex(this.getMaxValue());
    if (maxValueIndex >= (this.countsArrayLength - shiftAmount)) {
      throw new ArrayIndexOutOfBoundsException('Operation would overflow, would discard recorded value counts');
    }

    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;

    // Java: (minNonZeroValueBeforeShift < (subBucketHalfCount << unitMagnitude)) with
    // int shift (wraps mod 32) and int-to-long sign extension:
    const lowestHalfBucketPopulated =
      minNonZeroValueBeforeShift < BigInt(((this.subBucketHalfCount << Number(this.unitMagnitude)) | 0));
    this.shiftNormalizingIndexByOffset(shiftAmount, lowestHalfBucketPopulated);
    this.updateMinAndMax(BigInt.asIntN(64, maxValueBeforeShift << BigInt(numberOfBinaryOrdersOfMagnitude)));
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(BigInt.asIntN(64,
        minNonZeroValueBeforeShift << BigInt(numberOfBinaryOrdersOfMagnitude)));
    }
  }

  shiftValuesRight(numberOfBinaryOrdersOfMagnitude) {
    if (numberOfBinaryOrdersOfMagnitude < 0) {
      throw new IllegalArgumentException('Cannot shift by a negative number of magnitudes');
    }
    if (numberOfBinaryOrdersOfMagnitude === 0) return;
    if (this.getTotalCount() === this.getCountAtIndex(0)) return;

    const shiftAmount = this.subBucketHalfCount * numberOfBinaryOrdersOfMagnitude;
    const minNonZeroValueIndex = this.countsArrayIndex(this.getMinNonZeroValue());
    if (minNonZeroValueIndex < shiftAmount + this.subBucketHalfCount) {
      throw new ArrayIndexOutOfBoundsException(
        'Operation would underflow and lose precision of already recorded value counts');
    }

    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;

    this.shiftNormalizingIndexByOffset(-shiftAmount, false);
    this.updateMinAndMax(BigInt.asIntN(64, maxValueBeforeShift >> BigInt(numberOfBinaryOrdersOfMagnitude)));
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(BigInt.asIntN(64,
        minNonZeroValueBeforeShift >> BigInt(numberOfBinaryOrdersOfMagnitude)));
    }
  }

  setNormalizingIndexOffset(newNormalizingIndexOffset) {
    this.normalizingIndexOffset = newNormalizingIndexOffset;
  }

  setAutoResize(autoResize) { this.autoResize = autoResize; }
  isAutoResize() { return this.autoResize; }

  getStartTimeStamp() { return this.startTimeStampMsec; }
  setStartTimeStamp(t) { this.startTimeStampMsec = t; }
  getEndTimeStamp() { return this.endTimeStampMsec; }
  setEndTimeStamp(t) { this.endTimeStampMsec = t; }
  getTag() { return this.tag; }
  setTag(tag) { this.tag = tag; }
  getMaxValueAsDouble() { return Number(this.getMaxValue()); }

  nonConcurrentSetIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio) {
    this.integerToDoubleValueConversionRatio = integerToDoubleValueConversionRatio;
    this.doubleToIntegerValueConversionRatio = 1.0 / integerToDoubleValueConversionRatio;
  }

  setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio) {
    this.nonConcurrentSetIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
  }

  // --- stats ---
  getMean() {
    if (this.getTotalCount() === 0n) return 0.0;
    const iter = this.recordedValuesIterator;
    iter.reset();
    let totalValue = 0;
    while (iter.hasNext()) {
      const iterationValue = iter.next();
      totalValue += Number(this.medianEquivalentValue(iterationValue.getValueIteratedTo())) *
        Number(iterationValue.getCountAtValueIteratedTo());
    }
    return (totalValue * 1.0) / Number(this.getTotalCount());
  }

  getStdDeviation() {
    if (this.getTotalCount() === 0n) return 0.0;
    const mean = this.getMean();
    let geometricDeviationTotal = 0.0;
    const iter = this.recordedValuesIterator;
    iter.reset();
    while (iter.hasNext()) {
      const iterationValue = iter.next();
      const deviation = (Number(this.medianEquivalentValue(iterationValue.getValueIteratedTo())) * 1.0) - mean;
      geometricDeviationTotal += (deviation * deviation) * Number(iterationValue.getCountAddedInThisIterationStep());
    }
    return Math.sqrt(geometricDeviationTotal / Number(this.getTotalCount()));
  }

  getValueAtPercentile(percentile) {
    const requestedPercentile = Math.min(Math.max(nextAfter(percentile, -Infinity), 0.0), 100.0);
    const fpCountAtPercentile = (requestedPercentile * Number(this.getTotalCount())) / 100.0;
    let countAtPercentile = doubleToLong(Math.ceil(fpCountAtPercentile));
    if (countAtPercentile < 1n) countAtPercentile = 1n;
    let totalToCurrentIndex = 0n;
    for (let i = 0; i < this.countsArrayLength; i++) {
      totalToCurrentIndex = BigInt.asIntN(64, totalToCurrentIndex + this.getCountAtIndex(i));
      if (totalToCurrentIndex >= countAtPercentile) {
        const valueAtIndex = this.valueFromIndexBig(i);
        return (percentile === 0.0)
          ? this.lowestEquivalentValue(valueAtIndex)
          : this.highestEquivalentValue(valueAtIndex);
      }
    }
    return 0n;
  }

  // --- encoding ---
  getEncodingCookie() {
    return V2EncodingCookieBase | 0x10;
  }

  getCompressedEncodingCookie() {
    return V2CompressedEncodingCookieBase | 0x10;
  }

  getNeededByteBufferCapacity(relevantLength) {
    const len = relevantLength === undefined ? this.countsArrayLength : relevantLength;
    return (len * V2maxWordSizeInBytes) + ENCODING_HEADER_SIZE;
  }

  getNeededV0PayloadByteBufferCapacity(relevantLength) {
    return (relevantLength * this.wordSizeInBytes);
  }

  encodeIntoByteBuffer(buffer) {
    const maxValue = this.getMaxValue();
    const relevantLength = this.countsArrayIndex(maxValue) + 1;
    if (buffer.capacity < this.getNeededByteBufferCapacity(relevantLength)) {
      throw new ArrayIndexOutOfBoundsException('buffer does not have capacity for ' +
        this.getNeededByteBufferCapacity(relevantLength) + ' bytes');
    }
    const initialPosition = buffer.position;
    buffer.putInt(this.getEncodingCookie());
    buffer.putInt(0); // Placeholder for payload length in bytes.
    buffer.putInt(this.normalizingIndexOffset);
    buffer.putInt(this.numberOfSignificantValueDigits);
    buffer.putLong(this.lowestDiscernibleValue);
    buffer.putLong(this.highestTrackableValue);
    buffer.putDouble(this.integerToDoubleValueConversionRatio);
    const payloadStartPosition = buffer.position;
    this.fillBufferFromCountsArray(buffer);
    buffer.putIntAt(initialPosition + 4, buffer.position - payloadStartPosition);
    return buffer.position - initialPosition;
  }

  fillBufferFromCountsArray(buffer) {
    const countsLimit = this.countsArrayIndex(this.maxValue) + 1;
    let srcIndex = 0;
    while (srcIndex < countsLimit) {
      const count = this.counts[this.normalizeIndex(srcIndex++)];
      if (count < 0n) {
        throw new RuntimeException('Cannot encode histogram containing negative counts (' + count +
          ') at index ' + srcIndex + ', corresponding the value range [' +
          this.lowestEquivalentValue(this.valueFromIndexBig(srcIndex)) + ',' +
          this.nextNonEquivalentValue(this.valueFromIndexBig(srcIndex)) + ')');
      }
      let zerosCount = 0;
      if (count === 0n) {
        zerosCount = 1;
        while ((srcIndex < countsLimit) && (this.counts[this.normalizeIndex(srcIndex)] === 0n)) {
          zerosCount++;
          srcIndex++;
        }
      }
      if (zerosCount > 1) {
        zigZagPut(buffer, BigInt.asIntN(64, BigInt(-zerosCount)));
      } else {
        zigZagPut(buffer, count);
      }
    }
  }

  encodeIntoCompressedByteBuffer(targetBuffer) {
    const neededCapacity = this.getNeededByteBufferCapacity(this.countsArrayLength);
    const intermediate = new ByteBuffer(neededCapacity);
    const initialTargetPosition = targetBuffer.position;
    const uncompressedLength = this.encodeIntoByteBuffer(intermediate);
    targetBuffer.putInt(this.getCompressedEncodingCookie());
    targetBuffer.putInt(0); // placeholder for compressed contents length
    const compressed = deflate(intermediate.buf.subarray(0, uncompressedLength));
    let compressedDataLength = compressed.length;
    const maxLen = targetBuffer.capacity - (initialTargetPosition + 8);
    if (compressedDataLength > maxLen) {
      compressedDataLength = maxLen;
    }
    compressed.copy(targetBuffer.buf, initialTargetPosition + 8, 0, compressedDataLength);
    targetBuffer.putIntAt(initialTargetPosition + 4, compressedDataLength);
    const bytesWritten = compressedDataLength + 8;
    targetBuffer.position = initialTargetPosition + bytesWritten;
    return bytesWritten;
  }

  fillCountsArrayFromSourceBuffer(sourceBuffer, lengthInBytes, wordSizeInBytes) {
    if ((wordSizeInBytes !== 2) && (wordSizeInBytes !== 4) &&
        (wordSizeInBytes !== 8) && (wordSizeInBytes !== V2maxWordSizeInBytes)) {
      throw new IllegalArgumentException('word size must be 2, 4, 8, or V2maxWordSizeInBytes (' +
        V2maxWordSizeInBytes + ') bytes');
    }
    const maxAllowableCountInHistigram = (this.wordSizeInBytes === 2) ? 32767n
      : ((this.wordSizeInBytes === 4) ? 0x7fffffffn : LONG_MAX);

    let dstIndex = 0;
    const endPosition = sourceBuffer.position + lengthInBytes;
    while (sourceBuffer.position < endPosition) {
      let count;
      let zerosCount = 0;
      if (wordSizeInBytes === V2maxWordSizeInBytes) {
        count = zigZagGet(sourceBuffer);
        if (count < 0n) {
          const zc = -count;
          if (zc > 0x7fffffffn) {
            throw new IllegalArgumentException(
              'An encoded zero count of > Integer.MAX_VALUE was encountered in the source');
          }
          zerosCount = Number(zc);
        }
      } else {
        count = (wordSizeInBytes === 2) ? BigInt(sourceBuffer.getShort())
          : ((wordSizeInBytes === 4) ? BigInt(sourceBuffer.getInt()) : sourceBuffer.getLong());
      }
      if (count > maxAllowableCountInHistigram) {
        throw new IllegalArgumentException(
          'An encoded count (' + count + ') does not fit in the Histogram\'s (' +
          this.wordSizeInBytes + ' bytes) was encountered in the source');
      }
      if (zerosCount > 0) {
        dstIndex += zerosCount;
      } else {
        this.setCountAtIndex(dstIndex++, count);
      }
    }
    return dstIndex;
  }

  // Java's AbstractHistogram.outputPercentileDistribution (the free function
  // of the same name below holds the implementation):
  outputPercentileDistribution(out, percentileTicksPerHalfDistance,
    outputValueUnitScalingRatio, useCsvFormat) {
    outputPercentileDistribution(this, out, percentileTicksPerHalfDistance,
      outputValueUnitScalingRatio, useCsvFormat);
  }
}

// Number | mask for large values (mask has a contiguous run of 1 bits).
function orWithMask(value, mask) {
  const v = BigInt(Math.trunc(value));
  const m = BigInt.asUintN(64, mask);
  return BigInt.asUintN(64, v | m);
}

// ---------------------------------------------------------------------------
// Iterators
// ---------------------------------------------------------------------------
export class HistogramIterationValue {
  constructor() { this.reset(); }

  reset() {
    this.valueIteratedTo = 0n;
    this.valueIteratedFrom = 0n;
    this.countAtValueIteratedTo = 0n;
    this.countAddedInThisIterationStep = 0n;
    this.totalCountToThisValue = 0n;
    this.totalValueToThisValue = 0n;
    this.percentile = 0.0;
    this.percentileLevelIteratedTo = 0.0;
    this.integerToDoubleValueConversionRatio = 1.0;
  }

  set(valueIteratedTo, valueIteratedFrom, countAtValueIteratedTo, countInThisIterationStep,
      totalCountToThisValue, totalValueToThisValue, percentile, percentileLevelIteratedTo,
      integerToDoubleValueConversionRatio) {
    this.valueIteratedTo = valueIteratedTo;
    this.valueIteratedFrom = valueIteratedFrom;
    this.countAtValueIteratedTo = countAtValueIteratedTo;
    this.countAddedInThisIterationStep = countInThisIterationStep;
    this.totalCountToThisValue = totalCountToThisValue;
    this.totalValueToThisValue = totalValueToThisValue;
    this.percentile = percentile;
    this.percentileLevelIteratedTo = percentileLevelIteratedTo;
    this.integerToDoubleValueConversionRatio = integerToDoubleValueConversionRatio;
  }

  getValueIteratedTo() { return this.valueIteratedTo; }
  getValueIteratedFrom() { return this.valueIteratedFrom; }
  getCountAtValueIteratedTo() { return this.countAtValueIteratedTo; }
  getCountAddedInThisIterationStep() { return this.countAddedInThisIterationStep; }
  getTotalCountToThisValue() { return this.totalCountToThisValue; }
  getTotalValueToThisValue() { return this.totalValueToThisValue; }
  getPercentile() { return this.percentile; }
  getPercentileLevelIteratedTo() { return this.percentileLevelIteratedTo; }
}

class AbstractHistogramIterator {
  constructor() {
    this.currentIterationValue = new HistogramIterationValue();
  }

  resetIterator(histogram) {
    this.histogram = histogram;
    this.arrayTotalCount = histogram.getTotalCount();
    this.integerToDoubleValueConversionRatio = histogram.integerToDoubleValueConversionRatio;
    this.currentIndex = 0;
    this.currentValueAtIndex = 0n;
    this.nextValueAtIndex = BigInt.asIntN(64, 1n << histogram.unitMagnitude);
    this.prevValueIteratedTo = 0n;
    this.totalCountToPrevIndex = 0n;
    this.totalCountToCurrentIndex = 0n;
    this.totalValueToCurrentIndex = 0n;
    this.countAtThisValue = 0n;
    this.freshSubBucket = true;
    this.currentIterationValue.reset();
  }

  hasNext() {
    return (this.totalCountToCurrentIndex < this.arrayTotalCount);
  }

  next() {
    while (!this.exhaustedSubBuckets()) {
      this.countAtThisValue = this.histogram.counts[this.histogram.normalizeIndex(this.currentIndex)];
      if (this.freshSubBucket) {
        this.totalCountToCurrentIndex = BigInt.asIntN(64, this.totalCountToCurrentIndex + this.countAtThisValue);
        const highest = this.histogram.highestEquivalentValue(this.currentValueAtIndex);
        this.totalValueToCurrentIndex = BigInt.asIntN(64, this.totalValueToCurrentIndex +
          BigInt.asIntN(64, this.countAtThisValue * highest));
        this.freshSubBucket = false;
      }
      if (this.reachedIterationLevel()) {
        const valueIteratedTo = this.getValueIteratedTo();
        this.currentIterationValue.set(valueIteratedTo, this.prevValueIteratedTo, this.countAtThisValue,
          BigInt.asIntN(64, this.totalCountToCurrentIndex - this.totalCountToPrevIndex),
          this.totalCountToCurrentIndex, this.totalValueToCurrentIndex,
          ((100.0 * Number(this.totalCountToCurrentIndex)) / Number(this.arrayTotalCount)),
          this.getPercentileIteratedTo(), this.integerToDoubleValueConversionRatio);
        this.prevValueIteratedTo = valueIteratedTo;
        this.totalCountToPrevIndex = this.totalCountToCurrentIndex;
        this.incrementIterationLevel();
        return this.currentIterationValue;
      }
      this.incrementSubBucket();
    }
    throw new Error('java.util.NoSuchElementException');
  }

  exhaustedSubBuckets() {
    return (this.currentIndex >= this.histogram.countsArrayLength);
  }

  incrementSubBucket() {
    this.freshSubBucket = true;
    this.currentIndex++;
    this.currentValueAtIndex = this.histogram.valueFromIndexBig(this.currentIndex);
    this.nextValueAtIndex = this.histogram.valueFromIndexBig(this.currentIndex + 1);
  }

  getPercentileIteratedTo() {
    return (100.0 * Number(this.totalCountToCurrentIndex)) / Number(this.arrayTotalCount);
  }

  getPercentileIteratedFrom() {
    return (100.0 * Number(this.totalCountToPrevIndex)) / Number(this.arrayTotalCount);
  }

  getValueIteratedTo() {
    return this.histogram.highestEquivalentValue(this.currentValueAtIndex);
  }
}

export class PercentileIterator extends AbstractHistogramIterator {
  constructor(histogram, percentileTicksPerHalfDistance) {
    super();
    this.reset(histogram, percentileTicksPerHalfDistance);
  }

  reset(histogram, percentileTicksPerHalfDistance) {
    if (percentileTicksPerHalfDistance === undefined) {
      percentileTicksPerHalfDistance = histogram;
      histogram = this.histogram;
    }
    this.resetIterator(histogram);
    this.percentileTicksPerHalfDistance = percentileTicksPerHalfDistance;
    this.percentileLevelToIterateTo = 0.0;
    this.percentileLevelToIterateFrom = 0.0;
    this.reachedLastRecordedValue = false;
  }

  hasNext() {
    if (super.hasNext()) return true;
    if (!this.reachedLastRecordedValue && (this.arrayTotalCount > 0n)) {
      this.percentileLevelToIterateTo = 100.0;
      this.reachedLastRecordedValue = true;
      return true;
    }
    return false;
  }

  incrementIterationLevel() {
    this.percentileLevelToIterateFrom = this.percentileLevelToIterateTo;
    const percentileReportingTicks = this.percentileTicksPerHalfDistance *
      Math.pow(2, Math.floor(Math.log(100.0 / (100.0 - (this.percentileLevelToIterateTo))) / Math.log(2)) + 1);
    this.percentileLevelToIterateTo += 100.0 / percentileReportingTicks;
  }

  reachedIterationLevel() {
    if (this.countAtThisValue === 0n) return false;
    const currentPercentile = (100.0 * Number(this.totalCountToCurrentIndex)) / Number(this.arrayTotalCount);
    return (currentPercentile >= this.percentileLevelToIterateTo);
  }

  getPercentileIteratedTo() { return this.percentileLevelToIterateTo; }
  getPercentileIteratedFrom() { return this.percentileLevelToIterateFrom; }
}

export class RecordedValuesIterator extends AbstractHistogramIterator {
  constructor(histogram) {
    super();
    this.reset(histogram);
  }

  reset(histogram) {
    if (histogram === undefined) histogram = this.histogram;
    this.resetIterator(histogram);
    this.visitedIndex = -1;
  }

  incrementIterationLevel() {
    this.visitedIndex = this.currentIndex;
  }

  reachedIterationLevel() {
    const currentCount = this.histogram.counts[this.histogram.normalizeIndex(this.currentIndex)];
    return (currentCount !== 0n) && (this.visitedIndex !== this.currentIndex);
  }
}

// ---------------------------------------------------------------------------
// Textual percentile distribution output (AbstractHistogram).
// ---------------------------------------------------------------------------
export function outputPercentileDistribution(histogram, out, percentileTicksPerHalfDistance,
    outputValueUnitScalingRatio, useCsvFormat) {
  if (useCsvFormat) {
    out.write(format('"Value","Percentile","TotalCount","1/(1-Percentile)"\n', []));
  } else {
    out.write(format('%12s %14s %10s %14s\n\n', ['Value', 'Percentile', 'TotalCount', '1/(1-Percentile)']));
  }

  const iterator = histogram.percentileIterator;
  iterator.reset(percentileTicksPerHalfDistance);

  let percentileFormatString;
  let lastLinePercentileFormatString;
  if (useCsvFormat) {
    percentileFormatString = '%.' + histogram.numberOfSignificantValueDigits + 'f,%.12f,%d,%.2f\n';
    lastLinePercentileFormatString = '%.' + histogram.numberOfSignificantValueDigits + 'f,%.12f,%d,Infinity\n';
  } else {
    percentileFormatString = '%12.' + histogram.numberOfSignificantValueDigits + 'f %2.12f %10d %14.2f\n';
    lastLinePercentileFormatString = '%12.' + histogram.numberOfSignificantValueDigits + 'f %2.12f %10d\n';
  }

  while (iterator.hasNext()) {
    const iterationValue = iterator.next();
    if (iterationValue.getPercentileLevelIteratedTo() !== 100.0) {
      out.write(format(percentileFormatString, [
        Number(iterationValue.getValueIteratedTo()) / outputValueUnitScalingRatio,
        iterationValue.getPercentileLevelIteratedTo() / 100.0,
        iterationValue.getTotalCountToThisValue(),
        1 / (1.0 - (iterationValue.getPercentileLevelIteratedTo() / 100.0)),
      ]));
    } else {
      out.write(format(lastLinePercentileFormatString, [
        Number(iterationValue.getValueIteratedTo()) / outputValueUnitScalingRatio,
        iterationValue.getPercentileLevelIteratedTo() / 100.0,
        iterationValue.getTotalCountToThisValue(),
      ]));
    }
  }

  if (!useCsvFormat) {
    const mean = histogram.getMean() / outputValueUnitScalingRatio;
    const stdDeviation = histogram.getStdDeviation() / outputValueUnitScalingRatio;
    out.write(format('#[Mean    = %12.' + histogram.numberOfSignificantValueDigits +
      'f, StdDeviation   = %12.' + histogram.numberOfSignificantValueDigits + 'f]\n', [mean, stdDeviation]));
    out.write(format('#[Max     = %12.' + histogram.numberOfSignificantValueDigits +
      'f, Total count    = %12d]\n',
      [Number(histogram.getMaxValue()) / outputValueUnitScalingRatio, histogram.getTotalCount()]));
    out.write(format('#[Buckets = %12d, SubBuckets     = %12d]\n', [histogram.bucketCount, histogram.subBucketCount]));
  }
}
