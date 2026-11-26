/**
 * Port of HdrHistogram 2.1.12's `AbstractHistogram` and `Histogram`.
 *
 * Java `long` values are held in Numbers. Every value a histogram tracks is a
 * sub-bucket index shifted left, so it has at most 19 significant bits and is
 * therefore exact as a double whatever its magnitude; the bit operations Java
 * performs on those values are reproduced exactly by the helpers below.
 */

import {
  ArrayIndexOutOfBoundsException,
  IllegalArgumentException,
  IndexOutOfBoundsException,
  NegativeArraySizeException,
} from '../java/exceptions.js';
import { format } from '../java/format.js';
import { longToString } from '../java/numbers.js';
import { ByteBuffer } from '../java/bytebuffer.js';
import { printBase64Binary } from '../java/base64.js';
import * as encoding from './encoding.js';
import { PercentileIterator, RecordedValuesIterator } from './iterators.js';

/** `Long.MAX_VALUE`; as a double this is 2^63, which compares consistently. */
const LONG_MAX = 9223372036854775807;

const ENCODING_HEADER_SIZE = 40;
const V0_ENCODING_HEADER_SIZE = 32;
const V0_ENCODING_COOKIE_BASE = 0x1c849308;
const V0_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849309;
const V1_ENCODING_COOKIE_BASE = 0x1c849301;
const V1_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849302;
const V2_ENCODING_COOKIE_BASE = 0x1c849303;
const V2_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849304;
const V2_MAX_WORD_SIZE_IN_BYTES = 9;
const INTEGER_MAX_VALUE = 2147483647;
const SHORT_MAX_VALUE = 32767;

const cookieBase = (cookie) => cookie & ~0xf0;

function wordSizeInBytesFromCookie(cookie) {
  if (
    cookieBase(cookie) === V2_ENCODING_COOKIE_BASE ||
    cookieBase(cookie) === V2_COMPRESSED_ENCODING_COOKIE_BASE
  ) {
    return V2_MAX_WORD_SIZE_IN_BYTES;
  }
  return ((cookie & 0xf0) >> 4) & 0xe;
}

/** `64 - Long.numberOfLeadingZeros(value)` for a value held in a Number. */
function bitLength(value) {
  if (value < 0) return 64;
  if (value < 1) return 0;
  let exponent = Math.floor(Math.log2(value));
  if (2 ** exponent > value) exponent -= 1;
  else if (2 ** (exponent + 1) <= value) exponent += 1;
  return exponent + 1;
}

class Histogram {
  /**
   * `new Histogram(lowestDiscernibleValue, highestTrackableValue, digits)`.
   * Use the static factories for HdrHistogram's other constructor forms.
   */
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    if (lowestDiscernibleValue < 1) {
      throw new IllegalArgumentException('lowestDiscernibleValue must be >= 1');
    }
    if (lowestDiscernibleValue > LONG_MAX / 2) {
      throw new IllegalArgumentException('lowestDiscernibleValue must be <= Long.MAX_VALUE / 2');
    }
    if (highestTrackableValue < 2 * lowestDiscernibleValue) {
      throw new IllegalArgumentException('highestTrackableValue must be >= 2 * lowestDiscernibleValue');
    }
    if (numberOfSignificantValueDigits < 0 || numberOfSignificantValueDigits > 5) {
      throw new IllegalArgumentException('numberOfSignificantValueDigits must be between 0 and 5');
    }
    this.autoResize = false;
    this.startTimeStampMsec = LONG_MAX;
    this.endTimeStampMsec = 0;
    this.tag = null;
    this.wordSizeInBytes = 8;
    this.totalCount = 0;
    this.normalizingIndexOffset = 0;
    this.maxValue = 0;
    this.minNonZeroValue = LONG_MAX;
    this.init(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits, 1.0, 0);
    this.counts = Histogram.#allocateCounts(this.countsArrayLength);
  }

  /** `new Histogram(numberOfSignificantValueDigits)`: auto-resizing. */
  static withSignificantDigits(numberOfSignificantValueDigits) {
    const histogram = new Histogram(1, 2, numberOfSignificantValueDigits);
    histogram.autoResize = true;
    return histogram;
  }

  /** `new Histogram(AbstractHistogram source)`: same range, no contents. */
  static like(source) {
    const histogram = new Histogram(
      source.lowestDiscernibleValue,
      source.highestTrackableValue,
      source.numberOfSignificantValueDigits,
    );
    histogram.startTimeStampMsec = source.startTimeStampMsec;
    histogram.endTimeStampMsec = source.endTimeStampMsec;
    histogram.autoResize = source.autoResize;
    return histogram;
  }

  static #allocateCounts(length) {
    if (length < 0) throw new NegativeArraySizeException(String(length));
    return new Float64Array(length);
  }

  init(
    lowestDiscernibleValue,
    highestTrackableValue,
    numberOfSignificantValueDigits,
    integerToDoubleValueConversionRatio,
    normalizingIndexOffset,
  ) {
    this.lowestDiscernibleValue = lowestDiscernibleValue;
    this.highestTrackableValue = highestTrackableValue;
    this.numberOfSignificantValueDigits = numberOfSignificantValueDigits;
    this.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
    if (normalizingIndexOffset !== 0) this.normalizingIndexOffset = normalizingIndexOffset;

    const largestValueWithSingleUnitResolution = 2 * Math.trunc(10 ** numberOfSignificantValueDigits);
    this.unitMagnitude = Math.trunc(Math.log(lowestDiscernibleValue) / Math.log(2));
    // Java computes this mask with int arithmetic, which JS `<<` matches.
    this.unitMagnitudeMask = (1 << this.unitMagnitude) - 1;

    const subBucketCountMagnitude = Math.ceil(
      Math.log(largestValueWithSingleUnitResolution) / Math.log(2),
    );
    this.subBucketHalfCountMagnitude = subBucketCountMagnitude - 1;
    this.subBucketCount = 2 ** subBucketCountMagnitude;
    this.subBucketHalfCount = this.subBucketCount / 2;
    this.subBucketCountMagnitude = subBucketCountMagnitude;
    this.subBucketMask = (this.subBucketCount - 1) * 2 ** this.unitMagnitude;

    if (subBucketCountMagnitude + this.unitMagnitude > 62) {
      throw new IllegalArgumentException(
        'Cannot represent numberOfSignificantValueDigits worth of values beyond lowestDiscernibleValue',
      );
    }

    this.establishSize(highestTrackableValue);
    this.leadingZeroCountBase = 64 - this.unitMagnitude - subBucketCountMagnitude;
    this.percentileIterator = new PercentileIterator(this, 1);
    this.recordedValuesIterator = new RecordedValuesIterator(this);
  }

  establishSize(newHighestTrackableValue) {
    this.countsArrayLength = this.determineArrayLengthNeeded(newHighestTrackableValue);
    this.bucketCount = this.getBucketsNeededToCoverValue(newHighestTrackableValue);
    this.highestTrackableValue = newHighestTrackableValue;
  }

  determineArrayLengthNeeded(highestTrackableValue) {
    if (highestTrackableValue < 2 * this.lowestDiscernibleValue) {
      throw new IllegalArgumentException(
        `highestTrackableValue (${longToString(highestTrackableValue)}) cannot be < (2 * lowestDiscernibleValue)`,
      );
    }
    return this.getLengthForNumberOfBuckets(this.getBucketsNeededToCoverValue(highestTrackableValue));
  }

  getBucketsNeededToCoverValue(value) {
    let smallestUntrackableValue = this.subBucketCount * 2 ** this.unitMagnitude;
    let bucketsNeeded = 1;
    while (smallestUntrackableValue <= value) {
      if (smallestUntrackableValue > LONG_MAX / 2) return bucketsNeeded + 1;
      smallestUntrackableValue *= 2;
      bucketsNeeded++;
    }
    return bucketsNeeded;
  }

  getLengthForNumberOfBuckets(numberOfBuckets) {
    return Math.imul(numberOfBuckets + 1, this.subBucketHalfCount);
  }

  setIntegerToDoubleValueConversionRatio(ratio) {
    this.integerToDoubleValueConversionRatio = ratio;
    this.doubleToIntegerValueConversionRatio = 1.0 / ratio;
  }

  isAutoResize() {
    return this.autoResize;
  }

  setAutoResize(autoResize) {
    this.autoResize = autoResize;
  }

  //
  // Counts array access
  //

  normalizeIndex(index, normalizingIndexOffset, arrayLength) {
    if (normalizingIndexOffset === 0) return index;
    if (index > arrayLength || index < 0) {
      throw new ArrayIndexOutOfBoundsException('index out of covered value range');
    }
    let normalizedIndex = index - normalizingIndexOffset;
    if (normalizedIndex < 0) normalizedIndex += arrayLength;
    else if (normalizedIndex >= arrayLength) normalizedIndex -= arrayLength;
    return normalizedIndex;
  }

  #checkedIndex(index) {
    const normalized = this.normalizeIndex(index, this.normalizingIndexOffset, this.countsArrayLength);
    if (normalized < 0 || normalized >= this.counts.length) {
      throw new ArrayIndexOutOfBoundsException(String(normalized));
    }
    return normalized;
  }

  getCountAtIndex(index) {
    return this.counts[this.#checkedIndex(index)];
  }

  getCountAtNormalizedIndex(index) {
    return this.counts[index];
  }

  incrementCountAtIndex(index) {
    this.counts[this.#checkedIndex(index)]++;
  }

  addToCountAtIndex(index, value) {
    this.counts[this.#checkedIndex(index)] += value;
  }

  setCountAtIndex(index, value) {
    this.counts[this.#checkedIndex(index)] = value;
  }

  setCountAtNormalizedIndex(index, value) {
    this.counts[index] = value;
  }

  clearCounts() {
    this.counts.fill(0);
    this.totalCount = 0;
  }

  getTotalCount() {
    return this.totalCount;
  }

  resize(newHighestTrackableValue) {
    const oldNormalizedZeroIndex = this.normalizeIndex(
      0,
      this.normalizingIndexOffset,
      this.countsArrayLength,
    );
    this.establishSize(newHighestTrackableValue);
    const countsDelta = this.countsArrayLength - this.counts.length;
    const resized = Histogram.#allocateCounts(this.countsArrayLength);
    resized.set(this.counts.subarray(0, Math.min(this.counts.length, this.countsArrayLength)));
    this.counts = resized;
    if (oldNormalizedZeroIndex !== 0) {
      const newNormalizedZeroIndex = oldNormalizedZeroIndex + countsDelta;
      const lengthToCopy = this.countsArrayLength - countsDelta - oldNormalizedZeroIndex;
      this.counts.copyWithin(
        newNormalizedZeroIndex,
        oldNormalizedZeroIndex,
        oldNormalizedZeroIndex + lengthToCopy,
      );
      this.counts.fill(0, oldNormalizedZeroIndex, newNormalizedZeroIndex);
    }
  }

  //
  // Value recording
  //

  #updatedMaxValue(value) {
    const internalValue = this.#orUnitMagnitudeMask(value);
    if (internalValue > this.maxValue) this.maxValue = internalValue;
  }

  #resetMaxValue(maxValue) {
    this.maxValue = this.#orUnitMagnitudeMask(maxValue);
  }

  #updateMinNonZeroValue(value) {
    if (value <= this.unitMagnitudeMask) return;
    const internalValue = this.#clearUnitMagnitudeMask(value);
    if (internalValue < this.minNonZeroValue) this.minNonZeroValue = internalValue;
  }

  #resetMinNonZeroValue(minNonZeroValue) {
    this.minNonZeroValue =
      minNonZeroValue === LONG_MAX ? minNonZeroValue : this.#clearUnitMagnitudeMask(minNonZeroValue);
  }

  /** `value | unitMagnitudeMask`, where the mask is always 2^k - 1. */
  #orUnitMagnitudeMask(value) {
    const unit = this.unitMagnitudeMask + 1;
    if (unit === 1 || value < 0) return value;
    return Math.floor(value / unit) * unit + this.unitMagnitudeMask;
  }

  /** `value & ~unitMagnitudeMask`. */
  #clearUnitMagnitudeMask(value) {
    const unit = this.unitMagnitudeMask + 1;
    if (unit === 1 || value < 0) return value;
    return Math.floor(value / unit) * unit;
  }

  updateMinAndMax(value) {
    if (value > this.maxValue) this.#updatedMaxValue(value);
    if (value < this.minNonZeroValue && value !== 0) this.#updateMinNonZeroValue(value);
  }

  #handleRecordException(count, value, e) {
    if (!this.autoResize) {
      throw new ArrayIndexOutOfBoundsException(
        `value ${longToString(value)} outside of histogram covered range. Caused by: ${e.toString()}`,
      );
    }
    this.resize(value);
    this.addToCountAtIndex(this.countsArrayIndex(value), count);
    this.highestTrackableValue = this.highestEquivalentValue(
      this.valueFromIndex(this.countsArrayLength - 1),
    );
  }

  #recordCountAtValue(count, value) {
    const countsIndex = this.countsArrayIndex(value);
    try {
      this.addToCountAtIndex(countsIndex, count);
    } catch (e) {
      if (!(e instanceof IndexOutOfBoundsException)) throw e;
      this.#handleRecordException(count, value, e);
    }
    this.updateMinAndMax(value);
    this.totalCount += count;
  }

  #recordSingleValue(value) {
    const countsIndex = this.countsArrayIndex(value);
    try {
      this.incrementCountAtIndex(countsIndex);
    } catch (e) {
      if (!(e instanceof IndexOutOfBoundsException)) throw e;
      this.#handleRecordException(1, value, e);
    }
    this.updateMinAndMax(value);
    this.totalCount++;
  }

  recordValue(value) {
    this.#recordSingleValue(value);
  }

  recordValueWithCount(value, count) {
    this.#recordCountAtValue(count, value);
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.#recordSingleValue(value);
    if (expectedIntervalBetweenValueSamples <= 0) return;
    for (
      let missingValue = value - expectedIntervalBetweenValueSamples;
      missingValue >= expectedIntervalBetweenValueSamples;
      missingValue -= expectedIntervalBetweenValueSamples
    ) {
      this.#recordSingleValue(missingValue);
    }
  }

  recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
    this.#recordCountAtValue(count, value);
    if (expectedIntervalBetweenValueSamples <= 0) return;
    for (
      let missingValue = value - expectedIntervalBetweenValueSamples;
      missingValue >= expectedIntervalBetweenValueSamples;
      missingValue -= expectedIntervalBetweenValueSamples
    ) {
      this.#recordCountAtValue(count, missingValue);
    }
  }

  recordConvertedDoubleValue(value) {
    this.recordValue(Math.trunc(value * this.doubleToIntegerValueConversionRatio));
  }

  recordConvertedDoubleValueWithCount(value, count) {
    this.#recordCountAtValue(count, Math.trunc(value * this.doubleToIntegerValueConversionRatio));
  }

  reset() {
    this.clearCounts();
    this.#resetMaxValue(0);
    this.#resetMinNonZeroValue(LONG_MAX);
    this.normalizingIndexOffset = 0;
    this.startTimeStampMsec = LONG_MAX;
    this.endTimeStampMsec = 0;
    this.tag = null;
  }

  copy() {
    const copy = Histogram.like(this);
    copy.add(this);
    return copy;
  }

  copyCorrectedForCoordinatedOmission(expectedIntervalBetweenValueSamples) {
    const copy = Histogram.like(this);
    copy.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    return copy;
  }

  copyInto(targetHistogram) {
    targetHistogram.reset();
    targetHistogram.add(this);
    targetHistogram.setStartTimeStamp(this.startTimeStampMsec);
    targetHistogram.setEndTimeStamp(this.endTimeStampMsec);
  }

  add(otherHistogram) {
    const highestRecordableValue = this.highestEquivalentValue(
      this.valueFromIndex(this.countsArrayLength - 1),
    );
    if (highestRecordableValue < otherHistogram.getMaxValue()) {
      if (!this.isAutoResize()) {
        throw new ArrayIndexOutOfBoundsException(
          "The other histogram includes values that do not fit in this histogram's range.",
        );
      }
      this.resize(otherHistogram.getMaxValue());
    }
    if (
      this.bucketCount === otherHistogram.bucketCount &&
      this.subBucketCount === otherHistogram.subBucketCount &&
      this.unitMagnitude === otherHistogram.unitMagnitude &&
      this.normalizingIndexOffset === otherHistogram.normalizingIndexOffset
    ) {
      let observedOtherTotalCount = 0;
      for (let i = 0; i < otherHistogram.countsArrayLength; i++) {
        const otherCount = otherHistogram.getCountAtIndex(i);
        if (otherCount > 0) {
          this.addToCountAtIndex(i, otherCount);
          observedOtherTotalCount += otherCount;
        }
      }
      this.totalCount += observedOtherTotalCount;
      this.#updatedMaxValue(Math.max(this.getMaxValue(), otherHistogram.getMaxValue()));
      this.#updateMinNonZeroValue(
        Math.min(this.getMinNonZeroValue(), otherHistogram.getMinNonZeroValue()),
      );
    } else {
      const otherMaxIndex = otherHistogram.countsArrayIndex(otherHistogram.getMaxValue());
      let otherCount = otherHistogram.getCountAtIndex(otherMaxIndex);
      this.recordValueWithCount(otherHistogram.valueFromIndex(otherMaxIndex), otherCount);
      for (let i = 0; i < otherMaxIndex; i++) {
        otherCount = otherHistogram.getCountAtIndex(i);
        if (otherCount > 0) {
          this.recordValueWithCount(otherHistogram.valueFromIndex(i), otherCount);
        }
      }
    }
    this.setStartTimeStamp(Math.min(this.startTimeStampMsec, otherHistogram.startTimeStampMsec));
    this.setEndTimeStamp(Math.max(this.endTimeStampMsec, otherHistogram.endTimeStampMsec));
  }

  subtract(otherHistogram) {
    if (
      this.highestEquivalentValue(otherHistogram.getMaxValue()) >
      this.highestEquivalentValue(this.valueFromIndex(this.countsArrayLength - 1))
    ) {
      throw new IllegalArgumentException(
        "The other histogram includes values that do not fit in this histogram's range.",
      );
    }
    for (let i = 0; i < otherHistogram.countsArrayLength; i++) {
      const otherCount = otherHistogram.getCountAtIndex(i);
      if (otherCount > 0) {
        const otherValue = otherHistogram.valueFromIndex(i);
        if (this.getCountAtValue(otherValue) < otherCount) {
          throw new IllegalArgumentException(
            `otherHistogram count (${longToString(otherCount)}) at value ${longToString(otherValue)}` +
              ` is larger than this one's (${longToString(this.getCountAtValue(otherValue))})`,
          );
        }
        this.recordValueWithCount(otherValue, -otherCount);
      }
    }
    if (this.getCountAtValue(this.getMaxValue()) <= 0 || this.getCountAtValue(this.getMinNonZeroValue()) <= 0) {
      this.establishInternalTackingValues(this.countsArrayLength);
    }
  }

  addWhileCorrectingForCoordinatedOmission(otherHistogram, expectedIntervalBetweenValueSamples) {
    for (const v of new RecordedValuesIterator(otherHistogram)) {
      this.recordValueWithCountAndExpectedInterval(
        v.valueIteratedTo,
        v.countAtValueIteratedTo,
        expectedIntervalBetweenValueSamples,
      );
    }
  }

  shiftValuesLeft(numberOfBinaryOrdersOfMagnitude) {
    if (numberOfBinaryOrdersOfMagnitude < 0) {
      throw new IllegalArgumentException('Cannot shift by a negative number of magnitudes');
    }
    if (numberOfBinaryOrdersOfMagnitude === 0) return;
    if (this.getTotalCount() === this.getCountAtIndex(0)) return;
    const shiftAmount = numberOfBinaryOrdersOfMagnitude * this.subBucketHalfCount;
    const maxValueIndex = this.countsArrayIndex(this.getMaxValue());
    if (maxValueIndex >= this.countsArrayLength - shiftAmount) {
      throw new ArrayIndexOutOfBoundsException(
        'Operation would overflow, would discard recorded value counts',
      );
    }
    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0;
    this.minNonZeroValue = LONG_MAX;
    const lowestHalfBucketPopulated =
      minNonZeroValueBeforeShift < this.subBucketHalfCount * 2 ** this.unitMagnitude;
    this.#nonConcurrentNormalizingIndexShift(shiftAmount, lowestHalfBucketPopulated);
    this.updateMinAndMax(maxValueBeforeShift * 2 ** numberOfBinaryOrdersOfMagnitude);
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(minNonZeroValueBeforeShift * 2 ** numberOfBinaryOrdersOfMagnitude);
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
        'Operation would underflow and lose precision of already recorded value counts',
      );
    }
    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0;
    this.minNonZeroValue = LONG_MAX;
    this.#nonConcurrentNormalizingIndexShift(-shiftAmount, false);
    this.updateMinAndMax(Math.floor(maxValueBeforeShift / 2 ** numberOfBinaryOrdersOfMagnitude));
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(
        Math.floor(minNonZeroValueBeforeShift / 2 ** numberOfBinaryOrdersOfMagnitude),
      );
    }
  }

  #nonConcurrentNormalizingIndexShift(shiftAmount, lowestHalfBucketPopulated) {
    const zeroValueCount = this.getCountAtIndex(0);
    this.setCountAtIndex(0, 0);
    const preShiftZeroIndex = this.normalizeIndex(
      0,
      this.normalizingIndexOffset,
      this.countsArrayLength,
    );
    this.normalizingIndexOffset += shiftAmount;
    if (lowestHalfBucketPopulated) {
      if (shiftAmount <= 0) {
        throw new ArrayIndexOutOfBoundsException(
          'Attempt to right-shift with already-recorded value counts that would underflow and lose precision',
        );
      }
      this.#shiftLowestHalfBucketContentsLeft(shiftAmount, preShiftZeroIndex);
    }
    this.setCountAtIndex(0, zeroValueCount);
  }

  #shiftLowestHalfBucketContentsLeft(shiftAmount, preShiftZeroIndex) {
    const numberOfBinaryOrdersOfMagnitude = shiftAmount / this.subBucketHalfCount;
    for (let fromIndex = 1; fromIndex < this.subBucketHalfCount; fromIndex++) {
      const toValue = this.valueFromIndex(fromIndex) * 2 ** numberOfBinaryOrdersOfMagnitude;
      const toIndex = this.countsArrayIndex(toValue);
      const countAtFromIndex = this.getCountAtNormalizedIndex(fromIndex + preShiftZeroIndex);
      this.setCountAtIndex(toIndex, countAtFromIndex);
      this.setCountAtNormalizedIndex(fromIndex + preShiftZeroIndex, 0);
    }
  }

  //
  // Value / index arithmetic
  //

  countsArrayIndex(value) {
    if (value < 0) {
      throw new ArrayIndexOutOfBoundsException('Histogram recorded value cannot be negative.');
    }
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    const bucketBaseIndex = (bucketIndex + 1) * this.subBucketHalfCount;
    return bucketBaseIndex + (subBucketIndex - this.subBucketHalfCount);
  }

  getBucketIndex(value) {
    const length = Math.max(bitLength(value), this.subBucketCountMagnitude + this.unitMagnitude);
    return length - this.subBucketCountMagnitude - this.unitMagnitude;
  }

  getSubBucketIndex(value, bucketIndex) {
    return Math.floor(value / 2 ** (bucketIndex + this.unitMagnitude));
  }

  valueFromIndex(index) {
    let bucketIndex = Math.floor(index / this.subBucketHalfCount) - 1;
    let subBucketIndex = (index % this.subBucketHalfCount) + this.subBucketHalfCount;
    if (bucketIndex < 0) {
      subBucketIndex -= this.subBucketHalfCount;
      bucketIndex = 0;
    }
    return subBucketIndex * 2 ** (bucketIndex + this.unitMagnitude);
  }

  sizeOfEquivalentValueRange(value) {
    return 2 ** (this.unitMagnitude + this.getBucketIndex(value));
  }

  lowestEquivalentValue(value) {
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    return subBucketIndex * 2 ** (bucketIndex + this.unitMagnitude);
  }

  highestEquivalentValue(value) {
    return this.nextNonEquivalentValue(value) - 1;
  }

  medianEquivalentValue(value) {
    return this.lowestEquivalentValue(value) + Math.floor(this.sizeOfEquivalentValueRange(value) / 2);
  }

  nextNonEquivalentValue(value) {
    return this.lowestEquivalentValue(value) + this.sizeOfEquivalentValueRange(value);
  }

  //
  // Statistics
  //

  getLowestDiscernibleValue() {
    return this.lowestDiscernibleValue;
  }

  getHighestTrackableValue() {
    return this.highestTrackableValue;
  }

  getNumberOfSignificantValueDigits() {
    return this.numberOfSignificantValueDigits;
  }

  getStartTimeStamp() {
    return this.startTimeStampMsec;
  }

  setStartTimeStamp(timeStampMsec) {
    this.startTimeStampMsec = timeStampMsec;
  }

  getEndTimeStamp() {
    return this.endTimeStampMsec;
  }

  setEndTimeStamp(timeStampMsec) {
    this.endTimeStampMsec = timeStampMsec;
  }

  getTag() {
    return this.tag;
  }

  setTag(tag) {
    this.tag = tag;
  }

  getMinValue() {
    if (this.getCountAtIndex(0) > 0 || this.getTotalCount() === 0) return 0;
    return this.getMinNonZeroValue();
  }

  getMaxValue() {
    return this.maxValue === 0 ? 0 : this.highestEquivalentValue(this.maxValue);
  }

  getMinNonZeroValue() {
    return this.minNonZeroValue === LONG_MAX ? LONG_MAX : this.lowestEquivalentValue(this.minNonZeroValue);
  }

  getMaxValueAsDouble() {
    return this.getMaxValue();
  }

  getMean() {
    if (this.getTotalCount() === 0) return 0.0;
    this.recordedValuesIterator.reset();
    let totalValue = 0;
    while (this.recordedValuesIterator.hasNext()) {
      const iterationValue = this.recordedValuesIterator.next();
      totalValue +=
        this.medianEquivalentValue(iterationValue.valueIteratedTo) *
        iterationValue.countAtValueIteratedTo;
    }
    return (totalValue * 1.0) / this.getTotalCount();
  }

  getStdDeviation() {
    if (this.getTotalCount() === 0) return 0.0;
    const mean = this.getMean();
    let geometricDeviationTotal = 0.0;
    this.recordedValuesIterator.reset();
    while (this.recordedValuesIterator.hasNext()) {
      const iterationValue = this.recordedValuesIterator.next();
      const deviation = this.medianEquivalentValue(iterationValue.valueIteratedTo) * 1.0 - mean;
      geometricDeviationTotal +=
        deviation * deviation * iterationValue.countAddedInThisIterationStep;
    }
    return Math.sqrt(geometricDeviationTotal / this.getTotalCount());
  }

  getValueAtPercentile(percentile) {
    const requestedPercentile = Math.min(
      Math.max(nextAfterNegativeInfinity(percentile), 0.0),
      100.0,
    );
    const fpCountAtPercentile = (requestedPercentile * this.getTotalCount()) / 100.0;
    const countAtPercentile = Math.max(Math.ceil(fpCountAtPercentile), 1);
    let totalToCurrentIndex = 0;
    for (let i = 0; i < this.countsArrayLength; i++) {
      totalToCurrentIndex += this.getCountAtIndex(i);
      if (totalToCurrentIndex >= countAtPercentile) {
        const valueAtIndex = this.valueFromIndex(i);
        return percentile === 0.0
          ? this.lowestEquivalentValue(valueAtIndex)
          : this.highestEquivalentValue(valueAtIndex);
      }
    }
    return 0;
  }

  getPercentileAtOrBelowValue(value) {
    if (this.getTotalCount() === 0) return 100.0;
    const targetIndex = Math.min(this.countsArrayIndex(value), this.countsArrayLength - 1);
    let totalToCurrentIndex = 0;
    for (let i = 0; i <= targetIndex; i++) totalToCurrentIndex += this.getCountAtIndex(i);
    return (100.0 * totalToCurrentIndex) / this.getTotalCount();
  }

  getCountBetweenValues(lowValue, highValue) {
    const lowIndex = Math.max(0, this.countsArrayIndex(lowValue));
    const highIndex = Math.min(this.countsArrayIndex(highValue), this.countsArrayLength - 1);
    let count = 0;
    for (let i = lowIndex; i <= highIndex; i++) count += this.getCountAtIndex(i);
    return count;
  }

  getCountAtValue(value) {
    const index = Math.min(Math.max(0, this.countsArrayIndex(value)), this.countsArrayLength - 1);
    return this.getCountAtIndex(index);
  }

  establishInternalTackingValues(lengthToCover) {
    this.#resetMaxValue(0);
    this.#resetMinNonZeroValue(LONG_MAX);
    let maxIndex = -1;
    let minNonZeroIndex = -1;
    let observedTotalCount = 0;
    for (let index = 0; index < lengthToCover; index++) {
      const countAtIndex = this.getCountAtIndex(index);
      if (countAtIndex > 0) {
        observedTotalCount += countAtIndex;
        maxIndex = index;
        if (minNonZeroIndex === -1 && index !== 0) minNonZeroIndex = index;
      }
    }
    if (maxIndex >= 0) {
      this.#updatedMaxValue(this.highestEquivalentValue(this.valueFromIndex(maxIndex)));
    }
    if (minNonZeroIndex >= 0) {
      this.#updateMinNonZeroValue(this.valueFromIndex(minNonZeroIndex));
    }
    this.totalCount = observedTotalCount;
  }

  /** `AbstractHistogram.outputPercentileDistribution`. */
  outputPercentileDistribution(
    printStream,
    percentileTicksPerHalfDistance,
    outputValueUnitScalingRatio,
    useCsvFormat,
  ) {
    if (useCsvFormat) {
      printStream.print('"Value","Percentile","TotalCount","1/(1-Percentile)"\n');
    } else {
      printStream.print(
        format('%12s %14s %10s %14s\n\n', 'Value', 'Percentile', 'TotalCount', '1/(1-Percentile)'),
      );
    }
    const iterator = this.percentileIterator;
    iterator.reset(percentileTicksPerHalfDistance);
    const digits = this.numberOfSignificantValueDigits;
    let percentileFormatString;
    let lastLinePercentileFormatString;
    if (useCsvFormat) {
      percentileFormatString = `%.${digits}f,%.12f,%d,%.2f\n`;
      lastLinePercentileFormatString = `%.${digits}f,%.12f,%d,Infinity\n`;
    } else {
      percentileFormatString = `%12.${digits}f %2.12f %10d %14.2f\n`;
      lastLinePercentileFormatString = `%12.${digits}f %2.12f %10d\n`;
    }
    while (iterator.hasNext()) {
      const v = iterator.next();
      if (v.percentileLevelIteratedTo !== 100.0) {
        printStream.print(
          format(
            percentileFormatString,
            v.valueIteratedTo / outputValueUnitScalingRatio,
            v.percentileLevelIteratedTo / 100.0,
            v.totalCountToThisValue,
            1 / (1.0 - v.percentileLevelIteratedTo / 100.0),
          ),
        );
      } else {
        printStream.print(
          format(
            lastLinePercentileFormatString,
            v.valueIteratedTo / outputValueUnitScalingRatio,
            v.percentileLevelIteratedTo / 100.0,
            v.totalCountToThisValue,
          ),
        );
      }
    }
    if (!useCsvFormat) {
      const mean = this.getMean() / outputValueUnitScalingRatio;
      const stdDeviation = this.getStdDeviation() / outputValueUnitScalingRatio;
      printStream.print(
        format(
          `#[Mean    = %12.${digits}f, StdDeviation   = %12.${digits}f]\n`,
          mean,
          stdDeviation,
        ),
      );
      printStream.print(
        format(
          `#[Max     = %12.${digits}f, Total count    = %12d]\n`,
          this.getMaxValue() / outputValueUnitScalingRatio,
          this.getTotalCount(),
        ),
      );
      printStream.print(
        format('#[Buckets = %12d, SubBuckets     = %12d]\n', this.bucketCount, this.subBucketCount),
      );
    }
  }

  //
  // Encoding / decoding
  //

  getNeededByteBufferCapacity(relevantLength = this.countsArrayLength) {
    return relevantLength * V2_MAX_WORD_SIZE_IN_BYTES + ENCODING_HEADER_SIZE;
  }

  getNeededV0PayloadByteBufferCapacity(relevantLength) {
    return relevantLength * this.wordSizeInBytes;
  }

  encodeIntoByteBuffer(buffer) {
    const maxValue = this.getMaxValue();
    const relevantLength = this.countsArrayIndex(maxValue) + 1;
    if (buffer.capacity < this.getNeededByteBufferCapacity(relevantLength)) {
      throw new ArrayIndexOutOfBoundsException(
        `buffer does not have capacity for ${this.getNeededByteBufferCapacity(relevantLength)} bytes`,
      );
    }
    const initialPosition = buffer.position;
    buffer.putInt(V2_ENCODING_COOKIE_BASE | 0x10);
    buffer.putInt(0);
    buffer.putInt(this.normalizingIndexOffset);
    buffer.putInt(this.numberOfSignificantValueDigits);
    buffer.putLong(this.lowestDiscernibleValue);
    buffer.putLong(this.highestTrackableValue);
    buffer.putDouble(this.integerToDoubleValueConversionRatio);
    const payloadStartPosition = buffer.position;
    this.#fillBufferFromCountsArray(buffer);
    buffer.putInt(initialPosition + 4, buffer.position - payloadStartPosition);
    return buffer.position - initialPosition;
  }

  #fillBufferFromCountsArray(buffer) {
    const countsLimit = this.countsArrayIndex(this.maxValue) + 1;
    let srcIndex = 0;
    while (srcIndex < countsLimit) {
      const count = this.getCountAtIndex(srcIndex++);
      if (count < 0) {
        throw new Error(`Cannot encode histogram containing negative counts (${count})`);
      }
      let zerosCount = 0;
      if (count === 0) {
        zerosCount = 1;
        while (srcIndex < countsLimit && this.getCountAtIndex(srcIndex) === 0) {
          zerosCount++;
          srcIndex++;
        }
      }
      encoding.putLong(buffer, zerosCount > 1 ? -zerosCount : count);
    }
  }

  encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel) {
    const neededCapacity = this.getNeededByteBufferCapacity(this.countsArrayLength);
    const intermediate = ByteBuffer.allocate(neededCapacity);
    const initialTargetPosition = targetBuffer.position;
    const uncompressedLength = this.encodeIntoByteBuffer(intermediate);
    targetBuffer.putInt(V2_COMPRESSED_ENCODING_COOKIE_BASE | 0x10);
    targetBuffer.putInt(0);
    const compressed = encoding.deflate(
      intermediate.array.subarray(0, uncompressedLength),
      compressionLevel,
    );
    // Deflater.deflate() only writes what fits in the target array.
    const room = targetBuffer.array.length - (initialTargetPosition + 8);
    const compressedDataLength = Math.min(compressed.length, Math.max(room, 0));
    targetBuffer.array.set(
      compressed.subarray(0, compressedDataLength),
      initialTargetPosition + 8,
    );
    targetBuffer.putInt(initialTargetPosition + 4, compressedDataLength);
    const bytesWritten = compressedDataLength + 8;
    targetBuffer.position = initialTargetPosition + bytesWritten;
    return bytesWritten;
  }

  /** `Histogram.decodeFromCompressedByteBuffer`. */
  static decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue) {
    const initialTargetPosition = buffer.position;
    const cookie = buffer.getInt();
    let headerSize;
    if (
      cookieBase(cookie) === V2_COMPRESSED_ENCODING_COOKIE_BASE ||
      cookieBase(cookie) === V1_COMPRESSED_ENCODING_COOKIE_BASE
    ) {
      headerSize = ENCODING_HEADER_SIZE;
    } else if (cookieBase(cookie) === V0_COMPRESSED_ENCODING_COOKIE_BASE) {
      headerSize = V0_ENCODING_HEADER_SIZE;
    } else {
      throw new IllegalArgumentException('The buffer does not contain a compressed Histogram');
    }
    const lengthOfCompressedContents = buffer.getInt();
    const compressedOffset = initialTargetPosition + 8;
    // Inflater.setInput(byte[], off, len) bounds-checks its arguments.
    if (
      lengthOfCompressedContents < 0 ||
      compressedOffset > buffer.array.length - lengthOfCompressedContents
    ) {
      throw new ArrayIndexOutOfBoundsException();
    }
    const compressed = buffer.array.subarray(
      compressedOffset,
      compressedOffset + lengthOfCompressedContents,
    );
    const decompressed = encoding.inflate(compressed);
    const headerBuffer = ByteBuffer.allocate(headerSize);
    headerBuffer.array.set(decompressed.subarray(0, Math.min(headerSize, decompressed.length)));
    const decompressor = { data: decompressed, offset: Math.min(headerSize, decompressed.length) };
    return Histogram.#decodeFromByteBuffer(headerBuffer, minBarForHighestTrackableValue, decompressor);
  }

  /** `Histogram.decodeFromByteBuffer`. */
  static decodeFromByteBuffer(buffer, minBarForHighestTrackableValue) {
    return Histogram.#decodeFromByteBuffer(buffer, minBarForHighestTrackableValue, null);
  }

  static #decodeFromByteBuffer(buffer, minBarForHighestTrackableValue, decompressor) {
    const cookie = buffer.getInt();
    let payloadLengthInBytes;
    let normalizingIndexOffset;
    let numberOfSignificantValueDigits;
    let lowestTrackableUnitValue;
    let highestTrackableValue;
    let integerToDoubleValueConversionRatio;
    if (
      cookieBase(cookie) === V2_ENCODING_COOKIE_BASE ||
      cookieBase(cookie) === V1_ENCODING_COOKIE_BASE
    ) {
      if (
        cookieBase(cookie) === V2_ENCODING_COOKIE_BASE &&
        wordSizeInBytesFromCookie(cookie) !== V2_MAX_WORD_SIZE_IN_BYTES
      ) {
        throw new IllegalArgumentException(
          'The buffer does not contain a Histogram (no valid cookie found)',
        );
      }
      payloadLengthInBytes = buffer.getInt();
      normalizingIndexOffset = buffer.getInt();
      numberOfSignificantValueDigits = buffer.getInt();
      lowestTrackableUnitValue = buffer.getLong();
      highestTrackableValue = buffer.getLong();
      integerToDoubleValueConversionRatio = buffer.getDouble();
    } else if (cookieBase(cookie) === V0_ENCODING_COOKIE_BASE) {
      numberOfSignificantValueDigits = buffer.getInt();
      lowestTrackableUnitValue = buffer.getLong();
      highestTrackableValue = buffer.getLong();
      buffer.getLong();
      payloadLengthInBytes = INTEGER_MAX_VALUE;
      integerToDoubleValueConversionRatio = 1.0;
      normalizingIndexOffset = 0;
    } else {
      throw new IllegalArgumentException(
        'The buffer does not contain a Histogram (no valid cookie found)',
      );
    }
    highestTrackableValue = Math.max(highestTrackableValue, minBarForHighestTrackableValue);

    let histogram;
    try {
      histogram = new Histogram(
        lowestTrackableUnitValue,
        highestTrackableValue,
        numberOfSignificantValueDigits,
      );
    } catch {
      // Java constructs the histogram reflectively and reports the failure as
      // an IllegalArgumentException wrapping an InvocationTargetException.
      throw new IllegalArgumentException('java.lang.reflect.InvocationTargetException');
    }
    histogram.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
    histogram.normalizingIndexOffset = normalizingIndexOffset;
    histogram.setAutoResize(true);

    const expectedCapacity = Math.min(
      histogram.getNeededV0PayloadByteBufferCapacity(histogram.countsArrayLength),
      payloadLengthInBytes,
    );
    let payloadBuffer;
    if (decompressor === null) {
      if (expectedCapacity > buffer.remaining()) {
        throw new IllegalArgumentException('The buffer does not contain the full Histogram payload');
      }
      payloadBuffer = buffer;
    } else {
      payloadBuffer = ByteBuffer.allocate(expectedCapacity);
      const available = decompressor.data.subarray(
        decompressor.offset,
        decompressor.offset + expectedCapacity,
      );
      payloadBuffer.array.set(available);
      if (payloadLengthInBytes !== INTEGER_MAX_VALUE && available.length < payloadLengthInBytes) {
        throw new IllegalArgumentException('The buffer does not contain the indicated payload amount');
      }
    }
    const filledLength = histogram.#fillCountsArrayFromSourceBuffer(
      payloadBuffer,
      expectedCapacity,
      wordSizeInBytesFromCookie(cookie),
    );
    histogram.establishInternalTackingValues(filledLength);
    return histogram;
  }

  #fillCountsArrayFromSourceBuffer(sourceBuffer, lengthInBytes, wordSizeInBytes) {
    if (
      wordSizeInBytes !== 2 &&
      wordSizeInBytes !== 4 &&
      wordSizeInBytes !== 8 &&
      wordSizeInBytes !== V2_MAX_WORD_SIZE_IN_BYTES
    ) {
      throw new IllegalArgumentException(
        `word size must be 2, 4, 8, or V2maxWordSizeInBytes (${V2_MAX_WORD_SIZE_IN_BYTES}) bytes`,
      );
    }
    const maxAllowableCountInHistigram =
      this.wordSizeInBytes === 2 ? SHORT_MAX_VALUE : this.wordSizeInBytes === 4 ? INTEGER_MAX_VALUE : LONG_MAX;
    let dstIndex = 0;
    const endPosition = sourceBuffer.position + lengthInBytes;
    while (sourceBuffer.position < endPosition) {
      let count;
      let zerosCount = 0;
      if (wordSizeInBytes === V2_MAX_WORD_SIZE_IN_BYTES) {
        const decoded = encoding.getLong(sourceBuffer);
        count = Number(decoded);
        if (decoded < 0n) {
          const zc = -decoded;
          if (zc > BigInt(INTEGER_MAX_VALUE)) {
            throw new IllegalArgumentException(
              'An encoded zero count of > Integer.MAX_VALUE was encountered in the source',
            );
          }
          zerosCount = Number(zc);
        }
      } else if (wordSizeInBytes === 2) {
        count = readShort(sourceBuffer);
      } else if (wordSizeInBytes === 4) {
        count = sourceBuffer.getInt();
      } else {
        count = sourceBuffer.getLong();
      }
      if (count > maxAllowableCountInHistigram) {
        throw new IllegalArgumentException(
          `An encoded count (${longToString(count)}) does not fit in the Histogram's (${this.wordSizeInBytes} bytes) was encountered in the source`,
        );
      }
      if (zerosCount > 0) {
        dstIndex += zerosCount;
      } else {
        this.setCountAtIndex(dstIndex++, count);
      }
    }
    return dstIndex;
  }

  /** The compressed, base64-encoded form the log format stores. */
  toBase64CompressedString(compressionLevel) {
    const targetBuffer = ByteBuffer.allocate(this.getNeededByteBufferCapacity());
    const compressedLength = this.encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel);
    return printBase64Binary(targetBuffer.array.subarray(0, compressedLength));
  }
}

/** `ByteBuffer.getShort()`: a big-endian signed 16-bit value. */
function readShort(buffer) {
  const high = buffer.get() & 0xff;
  const low = buffer.get() & 0xff;
  return (((high << 8) | low) << 16) >> 16;
}

/** `Math.nextAfter(value, Double.NEGATIVE_INFINITY)`. */
function nextAfterNegativeInfinity(value) {
  if (Number.isNaN(value) || value === -Infinity) return value;
  if (value === 0) return -Number.MIN_VALUE;
  const buffer = new DataView(new ArrayBuffer(8));
  buffer.setFloat64(0, value);
  let bits = buffer.getBigUint64(0);
  bits += value > 0 ? -1n : 1n;
  buffer.setBigUint64(0, bits);
  return buffer.getFloat64(0);
}

export { Histogram, LONG_MAX, bitLength, nextAfterNegativeInfinity, cookieBase, wordSizeInBytesFromCookie, ENCODING_HEADER_SIZE };
