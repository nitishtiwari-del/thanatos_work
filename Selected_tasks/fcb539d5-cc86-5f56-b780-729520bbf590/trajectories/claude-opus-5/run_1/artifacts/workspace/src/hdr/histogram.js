'use strict';

// A port of HdrHistogram 2.1.12's AbstractHistogram/Histogram.
//
// Recorded values are Java longs and are therefore kept as BigInt: a histogram
// can track values up to 2^62 and the original's output (for instance the
// highest equivalent value of a bucket) is exact to the last digit. Counts are
// kept as doubles, which represent every count below 2^53 exactly.

const { ByteBuffer } = require('./bytebuffer');
const {
  ZigZagEncoding, deflate, Inflater,
} = require('./encoding');
const { PercentileIterator, RecordedValuesIterator } = require('./iterators');
const {
  LONG_MAX, toLong, toUnsignedLong, numberOfLeadingZeros, doubleToLong,
} = require('../java/lang');
const {
  illegalArgumentException,
  arrayIndexOutOfBoundsException,
} = require('../java/throwable');

const ENCODING_HEADER_SIZE = 40;
const V0_ENCODING_HEADER_SIZE = 32;

const V0_ENCODING_COOKIE_BASE = 0x1c849308;
const V0_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849309;
const V1_ENCODING_COOKIE_BASE = 0x1c849301;
const V1_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849302;
const V2_ENCODING_COOKIE_BASE = 0x1c849303;
const V2_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849304;
const V2_MAX_WORD_SIZE_IN_BYTES = 9;

const INT_MAX_VALUE = 2147483647;

const cookieBase = (cookie) => cookie & ~0xf0;

function wordSizeInBytesFromCookie(cookie) {
  if (cookieBase(cookie) === V2_ENCODING_COOKIE_BASE
    || cookieBase(cookie) === V2_COMPRESSED_ENCODING_COOKIE_BASE) {
    return V2_MAX_WORD_SIZE_IN_BYTES;
  }
  const sizeByte = (cookie & 0xf0) >> 4;
  return sizeByte & 0xe;
}

class Histogram {
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    const lowest = BigInt(lowestDiscernibleValue);
    const highest = BigInt(highestTrackableValue);
    if (lowest < 1n) {
      throw illegalArgumentException('lowestDiscernibleValue must be >= 1');
    }
    if (lowest > LONG_MAX / 2n) {
      throw illegalArgumentException('lowestDiscernibleValue must be <= Long.MAX_VALUE / 2');
    }
    if (highest < 2n * lowest) {
      throw illegalArgumentException('highestTrackableValue must be >= 2 * lowestDiscernibleValue');
    }
    if (numberOfSignificantValueDigits < 0 || numberOfSignificantValueDigits > 5) {
      throw illegalArgumentException('numberOfSignificantValueDigits must be between 0 and 5');
    }
    this.autoResize = false;
    this.startTimeStampMsec = LONG_MAX;
    this.endTimeStampMsec = 0n;
    this.tag = null;
    this.integerToDoubleValueConversionRatio = 1.0;
    this.doubleToIntegerValueConversionRatio = 1.0;
    this.normalizingIndexOffset = 0;
    this.totalCount = 0;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;
    this.wordSizeInBytes = 8;
    this.init(lowest, highest, numberOfSignificantValueDigits, 1.0, 0);
    this.counts = new Float64Array(this.countsArrayLength);
  }

  /** new Histogram(numberOfSignificantValueDigits): auto-resizing. */
  static withSignificantDigits(numberOfSignificantValueDigits) {
    const histogram = new Histogram(1, 2, numberOfSignificantValueDigits);
    histogram.setAutoResize(true);
    return histogram;
  }

  /** new Histogram(AbstractHistogram source): same range, no contents. */
  static like(source) {
    const histogram = new Histogram(source.lowestDiscernibleValue,
      source.highestTrackableValue, source.numberOfSignificantValueDigits);
    histogram.setStartTimeStamp(source.getStartTimeStamp());
    histogram.setEndTimeStamp(source.getEndTimeStamp());
    histogram.autoResize = source.autoResize;
    return histogram;
  }

  init(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits,
    integerToDoubleValueConversionRatio, normalizingIndexOffset) {
    this.lowestDiscernibleValue = lowestDiscernibleValue;
    this.highestTrackableValue = highestTrackableValue;
    this.numberOfSignificantValueDigits = numberOfSignificantValueDigits;
    this.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
    if (normalizingIndexOffset !== 0) {
      this.normalizingIndexOffset = normalizingIndexOffset;
    }
    const largestValueWithSingleUnitResolution = 2
      * Math.trunc(Math.pow(10, numberOfSignificantValueDigits));
    this.unitMagnitude = Math.trunc(Math.log(Number(lowestDiscernibleValue)) / Math.log(2));
    // (1 << unitMagnitude) - 1 is an int expression in the original.
    this.unitMagnitudeMask = BigInt(((1 << (this.unitMagnitude & 31)) | 0) - 1);
    const subBucketCountMagnitude = Math.ceil(
      Math.log(largestValueWithSingleUnitResolution) / Math.log(2),
    );
    this.subBucketHalfCountMagnitude = subBucketCountMagnitude - 1;
    this.subBucketCount = 1 << subBucketCountMagnitude;
    this.subBucketHalfCount = this.subBucketCount / 2;
    this.subBucketMask = toLong(BigInt(this.subBucketCount - 1) << BigInt(this.unitMagnitude));
    if (subBucketCountMagnitude + this.unitMagnitude > 62) {
      throw illegalArgumentException('Cannot represent numberOfSignificantValueDigits worth of values '
        + 'beyond lowestDiscernibleValue');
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
    if (highestTrackableValue < 2n * this.lowestDiscernibleValue) {
      throw illegalArgumentException(`highestTrackableValue (${highestTrackableValue})`
        + ' cannot be < (2 * lowestDiscernibleValue)');
    }
    return this.getLengthForNumberOfBuckets(
      this.getBucketsNeededToCoverValue(highestTrackableValue),
    );
  }

  getBucketsNeededToCoverValue(value) {
    let smallestUntrackableValue = toLong(BigInt(this.subBucketCount) << BigInt(this.unitMagnitude));
    let bucketsNeeded = 1;
    while (smallestUntrackableValue <= value) {
      if (smallestUntrackableValue > LONG_MAX / 2n) {
        return bucketsNeeded + 1;
      }
      smallestUntrackableValue = toLong(smallestUntrackableValue << 1n);
      bucketsNeeded++;
    }
    return bucketsNeeded;
  }

  getLengthForNumberOfBuckets(numberOfBuckets) {
    return ((numberOfBuckets + 1) * this.subBucketHalfCount) | 0;
  }

  setAutoResize(autoResize) {
    this.autoResize = autoResize;
  }

  isAutoResize() {
    return this.autoResize;
  }

  getIntegerToDoubleValueConversionRatio() {
    return this.integerToDoubleValueConversionRatio;
  }

  getDoubleToIntegerValueConversionRatio() {
    return this.doubleToIntegerValueConversionRatio;
  }

  setIntegerToDoubleValueConversionRatio(ratio) {
    this.integerToDoubleValueConversionRatio = ratio;
    this.doubleToIntegerValueConversionRatio = 1.0 / ratio;
  }

  getNumberOfSignificantValueDigits() {
    return this.numberOfSignificantValueDigits;
  }

  getLowestDiscernibleValue() {
    return this.lowestDiscernibleValue;
  }

  getHighestTrackableValue() {
    return this.highestTrackableValue;
  }

  getStartTimeStamp() {
    return this.startTimeStampMsec;
  }

  setStartTimeStamp(timeStampMsec) {
    this.startTimeStampMsec = BigInt(timeStampMsec);
  }

  getEndTimeStamp() {
    return this.endTimeStampMsec;
  }

  setEndTimeStamp(timeStampMsec) {
    this.endTimeStampMsec = BigInt(timeStampMsec);
  }

  getTag() {
    return this.tag;
  }

  setTag(tag) {
    this.tag = tag;
  }

  //
  // Counts array access
  //

  normalizeIndex(index, normalizingIndexOffset, arrayLength) {
    if (normalizingIndexOffset === 0) {
      return index;
    }
    if (index > arrayLength || index < 0) {
      throw arrayIndexOutOfBoundsException('index out of covered value range');
    }
    let normalizedIndex = index - normalizingIndexOffset;
    if (normalizedIndex < 0) {
      normalizedIndex += arrayLength;
    } else if (normalizedIndex >= arrayLength) {
      normalizedIndex -= arrayLength;
    }
    return normalizedIndex;
  }

  checkedIndex(index) {
    const normalized = this.normalizeIndex(index, this.normalizingIndexOffset,
      this.countsArrayLength);
    if (normalized < 0 || normalized >= this.counts.length) {
      throw arrayIndexOutOfBoundsException(String(normalized));
    }
    return normalized;
  }

  getCountAtIndex(index) {
    return this.counts[this.checkedIndex(index)];
  }

  getCountAtNormalizedIndex(index) {
    return this.counts[index];
  }

  incrementCountAtIndex(index) {
    this.counts[this.checkedIndex(index)]++;
  }

  addToCountAtIndex(index, count) {
    this.counts[this.checkedIndex(index)] += count;
  }

  setCountAtIndex(index, count) {
    this.counts[this.checkedIndex(index)] = count;
  }

  setCountAtNormalizedIndex(index, count) {
    this.counts[index] = count;
  }

  getTotalCount() {
    return this.totalCount;
  }

  setTotalCount(totalCount) {
    this.totalCount = totalCount;
  }

  addToTotalCount(count) {
    this.totalCount += count;
  }

  clearCounts() {
    this.counts.fill(0);
    this.totalCount = 0;
  }

  //
  // Value <-> index mapping
  //

  getBucketIndex(value) {
    return this.leadingZeroCountBase - numberOfLeadingZeros(toLong(value | this.subBucketMask));
  }

  getSubBucketIndex(value, bucketIndex) {
    const shift = BigInt((bucketIndex + this.unitMagnitude) & 63);
    return Number(BigInt.asIntN(32, toUnsignedLong(value) >> shift));
  }

  countsArrayIndex(value) {
    if (value < 0n) {
      throw arrayIndexOutOfBoundsException('Histogram recorded value cannot be negative.');
    }
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    return this.countsArrayIndexOf(bucketIndex, subBucketIndex);
  }

  countsArrayIndexOf(bucketIndex, subBucketIndex) {
    const bucketBaseIndex = ((bucketIndex + 1) << this.subBucketHalfCountMagnitude) | 0;
    const offsetInBucket = (subBucketIndex - this.subBucketHalfCount) | 0;
    return (bucketBaseIndex + offsetInBucket) | 0;
  }

  valueFromIndexes(bucketIndex, subBucketIndex) {
    return toLong(BigInt(subBucketIndex) << BigInt((bucketIndex + this.unitMagnitude) & 63));
  }

  valueFromIndex(index) {
    let bucketIndex = (index >> this.subBucketHalfCountMagnitude) - 1;
    let subBucketIndex = (index & (this.subBucketHalfCount - 1)) + this.subBucketHalfCount;
    if (bucketIndex < 0) {
      subBucketIndex -= this.subBucketHalfCount;
      bucketIndex = 0;
    }
    return this.valueFromIndexes(bucketIndex, subBucketIndex);
  }

  sizeOfEquivalentValueRange(value) {
    const bucketIndex = this.getBucketIndex(value);
    return toLong(1n << BigInt((this.unitMagnitude + bucketIndex) & 63));
  }

  lowestEquivalentValue(value) {
    const bucketIndex = this.getBucketIndex(value);
    const subBucketIndex = this.getSubBucketIndex(value, bucketIndex);
    return this.valueFromIndexes(bucketIndex, subBucketIndex);
  }

  highestEquivalentValue(value) {
    return toLong(this.nextNonEquivalentValue(value) - 1n);
  }

  medianEquivalentValue(value) {
    return toLong(this.lowestEquivalentValue(value)
      + (this.sizeOfEquivalentValueRange(value) >> 1n));
  }

  nextNonEquivalentValue(value) {
    return toLong(this.lowestEquivalentValue(value) + this.sizeOfEquivalentValueRange(value));
  }

  valuesAreEquivalent(value1, value2) {
    return this.lowestEquivalentValue(value1) === this.lowestEquivalentValue(value2);
  }

  //
  // Recording
  //

  updatedMaxValue(value) {
    const internalValue = toLong(value | this.unitMagnitudeMask);
    if (internalValue > this.maxValue) {
      this.maxValue = internalValue;
    }
  }

  resetMaxValue(maxValue) {
    this.maxValue = toLong(maxValue | this.unitMagnitudeMask);
  }

  updateMinNonZeroValue(value) {
    if (value <= this.unitMagnitudeMask) {
      return;
    }
    const internalValue = toLong(value & ~this.unitMagnitudeMask);
    if (internalValue < this.minNonZeroValue) {
      this.minNonZeroValue = internalValue;
    }
  }

  resetMinNonZeroValue(minNonZeroValue) {
    this.minNonZeroValue = minNonZeroValue === LONG_MAX
      ? minNonZeroValue
      : toLong(minNonZeroValue & ~this.unitMagnitudeMask);
  }

  updateMinAndMax(value) {
    if (value > this.maxValue) {
      this.updatedMaxValue(value);
    }
    if (value < this.minNonZeroValue && value !== 0n) {
      this.updateMinNonZeroValue(value);
    }
  }

  recordValue(value) {
    this.recordSingleValue(BigInt(value));
  }

  recordValueWithCount(value, count) {
    this.recordCountAtValue(count, BigInt(value));
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.recordSingleValueWithExpectedInterval(BigInt(value),
      BigInt(expectedIntervalBetweenValueSamples));
  }

  recordConvertedDoubleValue(value) {
    this.recordValue(doubleToLong(value * this.doubleToIntegerValueConversionRatio));
  }

  recordConvertedDoubleValueWithCount(value, count) {
    this.recordCountAtValue(count, doubleToLong(value * this.doubleToIntegerValueConversionRatio));
  }

  recordCountAtValue(count, value) {
    const countsIndex = this.countsArrayIndex(value);
    try {
      this.addToCountAtIndex(countsIndex, count);
    } catch (error) {
      this.handleRecordException(count, value, error);
    }
    this.updateMinAndMax(value);
    this.addToTotalCount(count);
  }

  recordSingleValue(value) {
    const countsIndex = this.countsArrayIndex(value);
    try {
      this.incrementCountAtIndex(countsIndex);
    } catch (error) {
      this.handleRecordException(1, value, error);
    }
    this.updateMinAndMax(value);
    this.totalCount++;
  }

  handleRecordException(count, value, error) {
    if (!error.isInstanceOf || !error.isInstanceOf('java.lang.IndexOutOfBoundsException')) {
      throw error;
    }
    if (!this.autoResize) {
      throw arrayIndexOutOfBoundsException(`value ${value} outside of histogram covered range.`
        + ` Caused by: ${error}`);
    }
    this.resize(value);
    this.addToCountAtIndex(this.countsArrayIndex(value), count);
    this.highestTrackableValue = this.highestEquivalentValue(
      this.valueFromIndex(this.countsArrayLength - 1),
    );
  }

  recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
    this.recordCountAtValue(count, value);
    if (expectedIntervalBetweenValueSamples <= 0n) {
      return;
    }
    for (let missingValue = toLong(value - expectedIntervalBetweenValueSamples);
      missingValue >= expectedIntervalBetweenValueSamples;
      missingValue = toLong(missingValue - expectedIntervalBetweenValueSamples)) {
      this.recordCountAtValue(count, missingValue);
    }
  }

  recordSingleValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.recordSingleValue(value);
    if (expectedIntervalBetweenValueSamples <= 0n) {
      return;
    }
    for (let missingValue = toLong(value - expectedIntervalBetweenValueSamples);
      missingValue >= expectedIntervalBetweenValueSamples;
      missingValue = toLong(missingValue - expectedIntervalBetweenValueSamples)) {
      this.recordSingleValue(missingValue);
    }
  }

  reset() {
    this.clearCounts();
    this.resetMaxValue(0n);
    this.resetMinNonZeroValue(LONG_MAX);
    this.normalizingIndexOffset = 0;
    this.startTimeStampMsec = LONG_MAX;
    this.endTimeStampMsec = 0n;
    this.tag = null;
  }

  resize(newHighestTrackableValue) {
    const oldNormalizedZeroIndex = this.normalizeIndex(0, this.normalizingIndexOffset,
      this.countsArrayLength);
    this.establishSize(newHighestTrackableValue);
    const countsDelta = this.countsArrayLength - this.counts.length;
    const resized = new Float64Array(this.countsArrayLength);
    resized.set(this.counts.subarray(0, Math.min(this.counts.length, this.countsArrayLength)));
    this.counts = resized;
    if (oldNormalizedZeroIndex !== 0) {
      const newNormalizedZeroIndex = oldNormalizedZeroIndex + countsDelta;
      const lengthToCopy = (this.countsArrayLength - countsDelta) - oldNormalizedZeroIndex;
      this.counts.set(
        this.counts.subarray(oldNormalizedZeroIndex, oldNormalizedZeroIndex + lengthToCopy),
        newNormalizedZeroIndex,
      );
      this.counts.fill(0, oldNormalizedZeroIndex, newNormalizedZeroIndex);
    }
  }

  //
  // Copy, add and subtract
  //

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
        throw arrayIndexOutOfBoundsException(
          "The other histogram includes values that do not fit in this histogram's range.",
        );
      }
      this.resize(otherHistogram.getMaxValue());
    }
    if (this.bucketCount === otherHistogram.bucketCount
      && this.subBucketCount === otherHistogram.subBucketCount
      && this.unitMagnitude === otherHistogram.unitMagnitude
      && this.normalizingIndexOffset === otherHistogram.normalizingIndexOffset) {
      let observedOtherTotalCount = 0;
      for (let index = 0; index < otherHistogram.countsArrayLength; index++) {
        const otherCount = otherHistogram.getCountAtIndex(index);
        if (otherCount > 0) {
          this.addToCountAtIndex(index, otherCount);
          observedOtherTotalCount += otherCount;
        }
      }
      this.setTotalCount(this.getTotalCount() + observedOtherTotalCount);
      this.updatedMaxValue(maxBigInt(this.getMaxValue(), otherHistogram.getMaxValue()));
      this.updateMinNonZeroValue(
        minBigInt(this.getMinNonZeroValue(), otherHistogram.getMinNonZeroValue()),
      );
    } else {
      const otherMaxIndex = otherHistogram.countsArrayIndex(otherHistogram.getMaxValue());
      let otherCount = otherHistogram.getCountAtIndex(otherMaxIndex);
      this.recordValueWithCount(otherHistogram.valueFromIndex(otherMaxIndex), otherCount);
      for (let index = 0; index < otherMaxIndex; index++) {
        otherCount = otherHistogram.getCountAtIndex(index);
        if (otherCount > 0) {
          this.recordValueWithCount(otherHistogram.valueFromIndex(index), otherCount);
        }
      }
    }
    this.setStartTimeStamp(minBigInt(this.startTimeStampMsec, otherHistogram.startTimeStampMsec));
    this.setEndTimeStamp(maxBigInt(this.endTimeStampMsec, otherHistogram.endTimeStampMsec));
  }

  subtract(otherHistogram) {
    if (this.highestEquivalentValue(otherHistogram.getMaxValue())
      > this.highestEquivalentValue(this.valueFromIndex(this.countsArrayLength - 1))) {
      throw illegalArgumentException(
        "The other histogram includes values that do not fit in this histogram's range.",
      );
    }
    for (let index = 0; index < otherHistogram.countsArrayLength; index++) {
      const otherCount = otherHistogram.getCountAtIndex(index);
      if (otherCount > 0) {
        const otherValue = otherHistogram.valueFromIndex(index);
        if (this.getCountAtValue(otherValue) < otherCount) {
          throw illegalArgumentException(`otherHistogram count (${otherCount}) at value `
            + `${otherValue} is larger than this one's (${this.getCountAtValue(otherValue)})`);
        }
        this.recordValueWithCount(otherValue, -otherCount);
      }
    }
    if (this.getCountAtValue(this.getMaxValue()) <= 0
      || this.getCountAtValue(this.getMinNonZeroValue()) <= 0) {
      this.establishInternalTackingValues();
    }
  }

  addWhileCorrectingForCoordinatedOmission(otherHistogram, expectedIntervalBetweenValueSamples) {
    const iterator = new RecordedValuesIterator(otherHistogram);
    while (iterator.hasNext()) {
      const value = iterator.next();
      this.recordValueWithCountAndExpectedInterval(value.valueIteratedTo,
        value.countAtValueIteratedTo, expectedIntervalBetweenValueSamples);
    }
  }

  //
  // Shifting (used by DoubleHistogram auto-ranging)
  //

  shiftValuesLeft(numberOfBinaryOrdersOfMagnitude, newIntegerToDoubleValueConversionRatio) {
    if (numberOfBinaryOrdersOfMagnitude < 0) {
      throw illegalArgumentException('Cannot shift by a negative number of magnitudes');
    }
    if (numberOfBinaryOrdersOfMagnitude === 0) {
      return;
    }
    if (this.getTotalCount() === this.getCountAtIndex(0)) {
      return;
    }
    const shiftAmount = (numberOfBinaryOrdersOfMagnitude << this.subBucketHalfCountMagnitude) | 0;
    const maxValueIndex = this.countsArrayIndex(this.getMaxValue());
    if (maxValueIndex >= this.countsArrayLength - shiftAmount) {
      throw arrayIndexOutOfBoundsException(
        'Operation would overflow, would discard recorded value counts',
      );
    }
    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;
    const lowestHalfBucketPopulated = minNonZeroValueBeforeShift
      < toLong(BigInt(this.subBucketHalfCount) << BigInt(this.unitMagnitude));
    this.shiftNormalizingIndexByOffset(shiftAmount, lowestHalfBucketPopulated,
      newIntegerToDoubleValueConversionRatio);
    const magnitude = BigInt(numberOfBinaryOrdersOfMagnitude);
    this.updateMinAndMax(toLong(maxValueBeforeShift << magnitude));
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(toLong(minNonZeroValueBeforeShift << magnitude));
    }
  }

  shiftValuesRight(numberOfBinaryOrdersOfMagnitude, newIntegerToDoubleValueConversionRatio) {
    if (numberOfBinaryOrdersOfMagnitude < 0) {
      throw illegalArgumentException('Cannot shift by a negative number of magnitudes');
    }
    if (numberOfBinaryOrdersOfMagnitude === 0) {
      return;
    }
    if (this.getTotalCount() === this.getCountAtIndex(0)) {
      return;
    }
    const shiftAmount = this.subBucketHalfCount * numberOfBinaryOrdersOfMagnitude;
    const minNonZeroValueIndex = this.countsArrayIndex(this.getMinNonZeroValue());
    if (minNonZeroValueIndex < shiftAmount + this.subBucketHalfCount) {
      throw arrayIndexOutOfBoundsException(
        'Operation would underflow and lose precision of already recorded value counts',
      );
    }
    const maxValueBeforeShift = this.maxValue;
    const minNonZeroValueBeforeShift = this.minNonZeroValue;
    this.maxValue = 0n;
    this.minNonZeroValue = LONG_MAX;
    this.shiftNormalizingIndexByOffset(-shiftAmount, false,
      newIntegerToDoubleValueConversionRatio);
    const magnitude = BigInt(numberOfBinaryOrdersOfMagnitude);
    this.updateMinAndMax(maxValueBeforeShift >> magnitude);
    if (minNonZeroValueBeforeShift < LONG_MAX) {
      this.updateMinAndMax(minNonZeroValueBeforeShift >> magnitude);
    }
  }

  shiftNormalizingIndexByOffset(offsetToAdd, lowestHalfBucketPopulated) {
    const zeroValueCount = this.getCountAtIndex(0);
    this.setCountAtIndex(0, 0);
    const preShiftZeroIndex = this.normalizeIndex(0, this.normalizingIndexOffset,
      this.countsArrayLength);
    this.normalizingIndexOffset += offsetToAdd;
    if (lowestHalfBucketPopulated) {
      if (offsetToAdd <= 0) {
        throw arrayIndexOutOfBoundsException('Attempt to right-shift with already-recorded value '
          + 'counts that would underflow and lose precision');
      }
      this.shiftLowestHalfBucketContentsLeft(offsetToAdd, preShiftZeroIndex);
    }
    this.setCountAtIndex(0, zeroValueCount);
  }

  shiftLowestHalfBucketContentsLeft(shiftAmount, preShiftZeroIndex) {
    const numberOfBinaryOrdersOfMagnitude = BigInt(shiftAmount >> this.subBucketHalfCountMagnitude);
    for (let fromIndex = 1; fromIndex < this.subBucketHalfCount; fromIndex++) {
      const toValue = toLong(this.valueFromIndex(fromIndex) << numberOfBinaryOrdersOfMagnitude);
      const toIndex = this.countsArrayIndex(toValue);
      const countAtFromIndex = this.getCountAtNormalizedIndex(fromIndex + preShiftZeroIndex);
      this.setCountAtIndex(toIndex, countAtFromIndex);
      this.setCountAtNormalizedIndex(fromIndex + preShiftZeroIndex, 0);
    }
  }

  //
  // Data access
  //

  getMinValue() {
    if (this.getCountAtIndex(0) > 0 || this.getTotalCount() === 0) {
      return 0n;
    }
    return this.getMinNonZeroValue();
  }

  getMaxValue() {
    return this.maxValue === 0n ? 0n : this.highestEquivalentValue(this.maxValue);
  }

  getMinNonZeroValue() {
    return this.minNonZeroValue === LONG_MAX
      ? LONG_MAX
      : this.lowestEquivalentValue(this.minNonZeroValue);
  }

  getMaxValueAsDouble() {
    return Number(this.getMaxValue());
  }

  getMean() {
    if (this.getTotalCount() === 0) {
      return 0.0;
    }
    this.recordedValuesIterator.reset();
    let totalValue = 0;
    while (this.recordedValuesIterator.hasNext()) {
      const iterationValue = this.recordedValuesIterator.next();
      totalValue += Number(this.medianEquivalentValue(iterationValue.valueIteratedTo))
        * iterationValue.countAtValueIteratedTo;
    }
    return (totalValue * 1.0) / this.getTotalCount();
  }

  getStdDeviation() {
    if (this.getTotalCount() === 0) {
      return 0.0;
    }
    const mean = this.getMean();
    let geometricDeviationTotal = 0.0;
    this.recordedValuesIterator.reset();
    while (this.recordedValuesIterator.hasNext()) {
      const iterationValue = this.recordedValuesIterator.next();
      const deviation = Number(this.medianEquivalentValue(iterationValue.valueIteratedTo)) * 1.0
        - mean;
      geometricDeviationTotal += (deviation * deviation)
        * iterationValue.countAddedInThisIterationStep;
    }
    return Math.sqrt(geometricDeviationTotal / this.getTotalCount());
  }

  getValueAtPercentile(percentile) {
    // Truncate to 0..100%, and remove 1 ulp to avoid roundoff overruns into the
    // next bucket when we subsequently round up to the nearest integer:
    const requestedPercentile = Math.min(Math.max(nextAfterNegative(percentile), 0.0), 100.0);
    // Derive the count at the requested percentile, rounded up so that the
    // largest value the requested percentile of values is <= is included.
    const fpCountAtPercentile = (requestedPercentile * this.getTotalCount()) / 100.0;
    // The (long) cast of the original, which turns NaN into 0 and saturates.
    const countAtPercentile = Math.max(Number(doubleToLong(Math.ceil(fpCountAtPercentile))), 1);
    let totalToCurrentIndex = 0;
    for (let index = 0; index < this.countsArrayLength; index++) {
      totalToCurrentIndex += this.getCountAtIndex(index);
      if (totalToCurrentIndex >= countAtPercentile) {
        const valueAtIndex = this.valueFromIndex(index);
        return percentile === 0.0
          ? this.lowestEquivalentValue(valueAtIndex)
          : this.highestEquivalentValue(valueAtIndex);
      }
    }
    return 0n;
  }

  getPercentileAtOrBelowValue(value) {
    if (this.getTotalCount() === 0) {
      return 100.0;
    }
    const targetIndex = Math.min(this.countsArrayIndex(value), this.countsArrayLength - 1);
    let totalToCurrentIndex = 0;
    for (let index = 0; index <= targetIndex; index++) {
      totalToCurrentIndex += this.getCountAtIndex(index);
    }
    return (100.0 * totalToCurrentIndex) / this.getTotalCount();
  }

  getCountBetweenValues(lowValue, highValue) {
    const lowIndex = Math.max(0, this.countsArrayIndex(lowValue));
    const highIndex = Math.min(this.countsArrayIndex(highValue), this.countsArrayLength - 1);
    let count = 0;
    for (let index = lowIndex; index <= highIndex; index++) {
      count += this.getCountAtIndex(index);
    }
    return count;
  }

  getCountAtValue(value) {
    const index = Math.min(Math.max(0, this.countsArrayIndex(value)), this.countsArrayLength - 1);
    return this.getCountAtIndex(index);
  }

  establishInternalTackingValues(lengthToCover = this.countsArrayLength) {
    this.resetMaxValue(0n);
    this.resetMinNonZeroValue(LONG_MAX);
    let maxIndex = -1;
    let minNonZeroIndex = -1;
    let observedTotalCount = 0;
    for (let index = 0; index < lengthToCover; index++) {
      const countAtIndex = this.getCountAtIndex(index);
      if (countAtIndex > 0) {
        observedTotalCount += countAtIndex;
        maxIndex = index;
        if (minNonZeroIndex === -1 && index !== 0) {
          minNonZeroIndex = index;
        }
      }
    }
    if (maxIndex >= 0) {
      this.updatedMaxValue(this.highestEquivalentValue(this.valueFromIndex(maxIndex)));
    }
    if (minNonZeroIndex >= 0) {
      this.updateMinNonZeroValue(this.valueFromIndex(minNonZeroIndex));
    }
    this.setTotalCount(observedTotalCount);
  }

  //
  // Percentile output
  //

  outputPercentileDistribution(printStream, percentileTicksPerHalfDistance = 5,
    outputValueUnitScalingRatio = 1000000.0, useCsvFormat = false) {
    if (useCsvFormat) {
      printStream.format('"Value","Percentile","TotalCount","1/(1-Percentile)"\n');
    } else {
      printStream.format('%12s %14s %10s %14s\n\n', 'Value', 'Percentile', 'TotalCount',
        '1/(1-Percentile)');
    }
    const iterator = this.percentileIterator;
    iterator.reset(percentileTicksPerHalfDistance);
    const digits = this.numberOfSignificantValueDigits;
    const percentileFormatString = useCsvFormat
      ? `%.${digits}f,%.12f,%d,%.2f\n`
      : `%12.${digits}f %2.12f %10d %14.2f\n`;
    const lastLinePercentileFormatString = useCsvFormat
      ? `%.${digits}f,%.12f,%d,Infinity\n`
      : `%12.${digits}f %2.12f %10d\n`;

    while (iterator.hasNext()) {
      const iterationValue = iterator.next();
      const value = Number(iterationValue.valueIteratedTo) / outputValueUnitScalingRatio;
      const percentile = iterationValue.percentileLevelIteratedTo / 100.0;
      if (iterationValue.percentileLevelIteratedTo !== 100.0) {
        printStream.format(percentileFormatString, value, percentile,
          iterationValue.totalCountToThisValue, 1 / (1.0 - percentile));
      } else {
        printStream.format(lastLinePercentileFormatString, value, percentile,
          iterationValue.totalCountToThisValue);
      }
    }

    if (!useCsvFormat) {
      const mean = this.getMean() / outputValueUnitScalingRatio;
      const stdDeviation = this.getStdDeviation() / outputValueUnitScalingRatio;
      printStream.format(`#[Mean    = %12.${digits}f, StdDeviation   = %12.${digits}f]\n`,
        mean, stdDeviation);
      printStream.format(`#[Max     = %12.${digits}f, Total count    = %12d]\n`,
        Number(this.getMaxValue()) / outputValueUnitScalingRatio, this.getTotalCount());
      printStream.format('#[Buckets = %12d, SubBuckets     = %12d]\n',
        this.bucketCount, this.subBucketCount);
    }
  }

  //
  // Encoding and decoding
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
      throw arrayIndexOutOfBoundsException('buffer does not have capacity for '
        + `${this.getNeededByteBufferCapacity(relevantLength)} bytes`);
    }
    const initialPosition = buffer.position;
    buffer.putInt(V2_ENCODING_COOKIE_BASE | 0x10);
    buffer.putInt(0);
    buffer.putInt(this.normalizingIndexOffset);
    buffer.putInt(this.numberOfSignificantValueDigits);
    buffer.putLong(this.lowestDiscernibleValue);
    buffer.putLong(this.highestTrackableValue);
    buffer.putDouble(this.getIntegerToDoubleValueConversionRatio());
    const payloadStartPosition = buffer.position;
    this.fillBufferFromCountsArray(buffer);
    buffer.putIntAt(initialPosition + 4, buffer.position - payloadStartPosition);
    return buffer.position - initialPosition;
  }

  fillBufferFromCountsArray(buffer) {
    const countsLimit = this.countsArrayIndex(this.maxValue) + 1;
    let srcIndex = 0;
    while (srcIndex < countsLimit) {
      const count = this.getCountAtIndex(srcIndex++);
      let zerosCount = 0;
      if (count === 0) {
        zerosCount = 1;
        while (srcIndex < countsLimit && this.getCountAtIndex(srcIndex) === 0) {
          zerosCount++;
          srcIndex++;
        }
      }
      if (zerosCount > 1) {
        ZigZagEncoding.putLong(buffer, BigInt(-zerosCount));
      } else {
        ZigZagEncoding.putLong(buffer, BigInt(count));
      }
    }
  }

  encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel) {
    const neededCapacity = this.getNeededByteBufferCapacity(this.countsArrayLength);
    if (this.intermediateUncompressedByteBuffer === undefined
      || this.intermediateUncompressedByteBuffer === null
      || this.intermediateUncompressedByteBuffer.capacity < neededCapacity) {
      this.intermediateUncompressedByteBuffer = ByteBuffer.allocate(neededCapacity);
    }
    this.intermediateUncompressedByteBuffer.clear();
    const initialTargetPosition = targetBuffer.position;
    const uncompressedLength = this.encodeIntoByteBuffer(this.intermediateUncompressedByteBuffer);
    targetBuffer.putInt(V2_COMPRESSED_ENCODING_COOKIE_BASE | 0x10);
    targetBuffer.putInt(0);
    const compressed = deflate(
      this.intermediateUncompressedByteBuffer.array().subarray(0, uncompressedLength),
      compressionLevel,
    );
    const compressedTargetOffset = initialTargetPosition + 8;
    const compressedDataLength = Math.min(compressed.length,
      targetBuffer.array().length - compressedTargetOffset);
    targetBuffer.array().set(compressed.subarray(0, compressedDataLength), compressedTargetOffset);
    targetBuffer.putIntAt(initialTargetPosition + 4, compressedDataLength);
    const bytesWritten = compressedDataLength + 8;
    targetBuffer.position = initialTargetPosition + bytesWritten;
    return bytesWritten;
  }

  static decodeFromByteBuffer(buffer, minBarForHighestTrackableValue, decompressor = null) {
    const cookie = buffer.getInt();
    let payloadLengthInBytes;
    let normalizingIndexOffset;
    let numberOfSignificantValueDigits;
    let lowestTrackableUnitValue;
    let highestTrackableValue;
    let integerToDoubleValueConversionRatio;

    if (cookieBase(cookie) === V2_ENCODING_COOKIE_BASE
      || cookieBase(cookie) === V1_ENCODING_COOKIE_BASE) {
      if (cookieBase(cookie) === V2_ENCODING_COOKIE_BASE
        && wordSizeInBytesFromCookie(cookie) !== V2_MAX_WORD_SIZE_IN_BYTES) {
        throw illegalArgumentException(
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
      payloadLengthInBytes = INT_MAX_VALUE;
      integerToDoubleValueConversionRatio = 1.0;
      normalizingIndexOffset = 0;
    } else {
      throw illegalArgumentException(
        'The buffer does not contain a Histogram (no valid cookie found)',
      );
    }
    highestTrackableValue = maxBigInt(highestTrackableValue,
      BigInt(minBarForHighestTrackableValue));

    let histogram;
    try {
      histogram = new Histogram(lowestTrackableUnitValue, highestTrackableValue,
        numberOfSignificantValueDigits);
    } catch (error) {
      // The original constructs the histogram reflectively, so a rejected
      // parameter surfaces as the InvocationTargetException it wraps.
      throw illegalArgumentException('java.lang.reflect.InvocationTargetException');
    }
    histogram.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
    histogram.normalizingIndexOffset = normalizingIndexOffset;
    histogram.setAutoResize(true);

    const expectedCapacity = Math.min(
      histogram.getNeededV0PayloadByteBufferCapacity(histogram.countsArrayLength),
      payloadLengthInBytes,
    );
    let payLoadSourceBuffer;
    if (decompressor === null) {
      if (expectedCapacity > buffer.remaining()) {
        throw illegalArgumentException('The buffer does not contain the full Histogram payload');
      }
      payLoadSourceBuffer = buffer;
    } else {
      payLoadSourceBuffer = ByteBuffer.allocate(expectedCapacity);
      const decompressedByteCount = decompressor.inflate(payLoadSourceBuffer.array());
      if (payloadLengthInBytes !== INT_MAX_VALUE && decompressedByteCount < payloadLengthInBytes) {
        throw illegalArgumentException('The buffer does not contain the indicated payload amount');
      }
    }
    const filledLength = histogram.fillCountsArrayFromSourceBuffer(payLoadSourceBuffer,
      expectedCapacity, wordSizeInBytesFromCookie(cookie));
    histogram.establishInternalTackingValues(filledLength);
    return histogram;
  }

  fillCountsArrayFromSourceBuffer(sourceBuffer, lengthInBytes, wordSizeInBytes) {
    if (wordSizeInBytes !== 2 && wordSizeInBytes !== 4 && wordSizeInBytes !== 8
      && wordSizeInBytes !== V2_MAX_WORD_SIZE_IN_BYTES) {
      throw illegalArgumentException('word size must be 2, 4, 8, or V2maxWordSizeInBytes ('
        + `${V2_MAX_WORD_SIZE_IN_BYTES}) bytes`);
    }
    // Only 8 byte word (Histogram) instances exist here, so the original's
    // "encoded count does not fit" check can never trigger.
    let dstIndex = 0;
    const endPosition = sourceBuffer.position + lengthInBytes;
    while (sourceBuffer.position < endPosition) {
      let count;
      let zerosCount = 0;
      if (wordSizeInBytes === V2_MAX_WORD_SIZE_IN_BYTES) {
        count = ZigZagEncoding.getLong(sourceBuffer);
        if (count < 0n) {
          const zeroCount = -count;
          if (zeroCount > BigInt(INT_MAX_VALUE)) {
            throw illegalArgumentException(
              'An encoded zero count of > Integer.MAX_VALUE was encountered in the source',
            );
          }
          zerosCount = Number(zeroCount);
        }
      } else if (wordSizeInBytes === 2) {
        sourceBuffer.requireRemaining(2);
        count = BigInt(sourceBuffer.view.getInt16(sourceBuffer.position, false));
        sourceBuffer.position += 2;
      } else if (wordSizeInBytes === 4) {
        count = BigInt(sourceBuffer.getInt());
      } else {
        count = sourceBuffer.getLong();
      }
      if (zerosCount > 0) {
        dstIndex += zerosCount;
      } else {
        this.setCountAtIndex(dstIndex++, Number(count));
      }
    }
    return dstIndex;
  }

  static decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue) {
    const initialTargetPosition = buffer.position;
    const cookie = buffer.getInt();
    let headerSize;
    if (cookieBase(cookie) === V2_COMPRESSED_ENCODING_COOKIE_BASE
      || cookieBase(cookie) === V1_COMPRESSED_ENCODING_COOKIE_BASE) {
      headerSize = ENCODING_HEADER_SIZE;
    } else if (cookieBase(cookie) === V0_COMPRESSED_ENCODING_COOKIE_BASE) {
      headerSize = V0_ENCODING_HEADER_SIZE;
    } else {
      throw illegalArgumentException('The buffer does not contain a compressed Histogram');
    }
    const lengthOfCompressedContents = buffer.getInt();
    const decompressor = new Inflater(buffer.array(), initialTargetPosition + 8,
      lengthOfCompressedContents);
    const headerBuffer = ByteBuffer.allocate(headerSize);
    decompressor.inflate(headerBuffer.array());
    return Histogram.decodeFromByteBuffer(headerBuffer, minBarForHighestTrackableValue,
      decompressor);
  }
}

function minBigInt(first, second) {
  return first < second ? first : second;
}

function maxBigInt(first, second) {
  return first > second ? first : second;
}

/** Math.nextAfter(value, Double.NEGATIVE_INFINITY) */
function nextAfterNegative(value) {
  if (Number.isNaN(value) || value === -Infinity) {
    return value;
  }
  if (value === 0) {
    return -Number.MIN_VALUE;
  }
  const buffer = new DataView(new ArrayBuffer(8));
  buffer.setFloat64(0, value);
  const bits = buffer.getBigUint64(0);
  buffer.setBigUint64(0, value > 0 ? bits - 1n : bits + 1n);
  return buffer.getFloat64(0);
}

module.exports = { Histogram };
