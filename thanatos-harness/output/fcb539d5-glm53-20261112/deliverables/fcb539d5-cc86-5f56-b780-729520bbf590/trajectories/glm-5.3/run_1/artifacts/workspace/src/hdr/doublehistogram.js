'use strict';

// Port of HdrHistogram 2.1.12's DoubleHistogram (long counts variant, with the
// internal integer histogram being our Histogram).

import {
  IllegalArgumentException, IllegalStateException, ArrayIndexOutOfBoundsException,
  numberOfLeadingZeros, doubleToLong,
} from '../java/longmath.js';
import { Histogram } from './histogram.js';
import { ulp } from '../java/jdouble.js';

export const DHIST_encodingCookie = 0x0c72124e;
export const DHIST_compressedEncodingCookie = 0x0c72124f;

export function isDoubleHistogramCookie(cookie) {
  return cookie === DHIST_compressedEncodingCookie || cookie === DHIST_encodingCookie;
}
export function isCompressedDoubleHistogramCookie(cookie) {
  return cookie === DHIST_compressedEncodingCookie;
}
export function isNonCompressedDoubleHistogramCookie(cookie) {
  return cookie === DHIST_encodingCookie;
}

let highestAllowedValueEver = (() => {
  let value = 1.0;
  while (value < Number.MAX_VALUE / 4.0) {
    value *= 2;
  }
  return value;
})();

function findContainingBinaryOrderOfMagnitude(longNumber) {
  return 64 - numberOfLeadingZeros(longNumber);
}

function findContainingBinaryOrderOfMagnitudeDouble(doubleNumber) {
  const longNumber = doubleToLong(Math.ceil(doubleNumber));
  return findContainingBinaryOrderOfMagnitude(longNumber);
}

export class DoubleHistogram {
  constructor(highestToLowestValueRatio, numberOfSignificantValueDigits, internalCountsHistogram) {
    let singleArgForm = false;
    if (numberOfSignificantValueDigits === undefined && internalCountsHistogram === undefined &&
        Number.isInteger(highestToLowestValueRatio)) {
      // Emulates Java's DoubleHistogram(int numberOfSignificantValueDigits) constructor:
      singleArgForm = true;
      numberOfSignificantValueDigits = highestToLowestValueRatio;
      highestToLowestValueRatio = 2n;
    }
    if (typeof highestToLowestValueRatio === 'number') highestToLowestValueRatio = BigInt(highestToLowestValueRatio);
    if (highestToLowestValueRatio < 2n) {
      throw new IllegalArgumentException('highestToLowestValueRatio must be >= 2');
    }
    if ((Number(highestToLowestValueRatio) * Math.pow(10.0, numberOfSignificantValueDigits)) >= Math.pow(2, 61)) {
      throw new IllegalArgumentException(
        'highestToLowestValueRatio * (10^numberOfSignificantValueDigits) must be < (1L << 61)');
    }
    this.autoResize = false;

    if (internalCountsHistogram) {
      const integerValueRange = deriveIntegerValueRange(highestToLowestValueRatio, numberOfSignificantValueDigits);
      if ((internalCountsHistogram.lowestDiscernibleValue !== 1n) ||
          (internalCountsHistogram.highestTrackableValue !== integerValueRange - 1n) ||
          internalCountsHistogram.numberOfSignificantValueDigits !== numberOfSignificantValueDigits) {
        throw new IllegalStateException('integer values histogram does not match stated parameters.');
      }
      this.integerValuesHistogram = internalCountsHistogram;
      const initialLowestValueInAutoRange =
        internalCountsHistogram.integerToDoubleValueConversionRatio * internalCountsHistogram.subBucketHalfCount;
      this.init(highestToLowestValueRatio, initialLowestValueInAutoRange, internalCountsHistogram);
    } else {
      const integerValueRange = deriveIntegerValueRange(highestToLowestValueRatio, numberOfSignificantValueDigits);
      const valuesHistogram = new Histogram(1n, integerValueRange - 1n, numberOfSignificantValueDigits);
      const initialLowestValueInAutoRange = Math.pow(2.0, 800);
      this.init(highestToLowestValueRatio, initialLowestValueInAutoRange, valuesHistogram);
    }
    if (singleArgForm) this.autoResize = true;
  }

  setAutoResizeForSingleArg() { this.autoResize = true; }

  init(configuredHighestToLowestValueRatio, lowestTrackableUnitValue, integerValuesHistogram) {
    this.configuredHighestToLowestValueRatio = configuredHighestToLowestValueRatio;
    this.integerValuesHistogram = integerValuesHistogram;
    const internalHighestToLowestValueRatio =
      deriveInternalHighestToLowestValueRatio(configuredHighestToLowestValueRatio);
    this.setTrackableValueRange(lowestTrackableUnitValue,
      lowestTrackableUnitValue * Number(internalHighestToLowestValueRatio));
  }

  setTrackableValueRange(lowestValueInAutoRange, highestValueInAutoRange) {
    this.currentLowestValueInAutoRange = lowestValueInAutoRange;
    this.currentHighestValueLimitInAutoRange = highestValueInAutoRange;
    const integerToDoubleValueConversionRatio = lowestValueInAutoRange / this.getLowestTrackingIntegerValue();
    this.integerValuesHistogram.setIntegerToDoubleValueConversionRatio(integerToDoubleValueConversionRatio);
  }

  getLowestTrackingIntegerValue() {
    return this.integerValuesHistogram.subBucketHalfCount;
  }

  getIntegerToDoubleValueConversionRatio() {
    return this.integerValuesHistogram.integerToDoubleValueConversionRatio;
  }

  getDoubleToIntegerValueConversionRatio() {
    return this.integerValuesHistogram.doubleToIntegerValueConversionRatio;
  }

  setAutoResize(autoResize) { this.autoResize = autoResize; }

  recordValue(value) {
    this.recordSingleValue(value);
  }

  recordSingleValue(value) {
    let throwCount = 0;
    while (true) {
      if ((value < this.currentLowestValueInAutoRange) || (value >= this.currentHighestValueLimitInAutoRange)) {
        this.autoAdjustRangeForValue(value);
      }
      try {
        this.integerValuesHistogram.recordConvertedDoubleValue(value);
        return;
      } catch (ex) {
        if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException') {
          if (++throwCount > 64) {
            throw new ArrayIndexOutOfBoundsException(
              'BUG: Unexpected non-transient AIOOB Exception caused by:\n' + ex);
          }
        } else {
          throw ex;
        }
      }
    }
  }

  recordValueWithCount(value, count) {
    this.recordCountAtValue(count, value);
  }

  recordCountAtValue(count, value) {
    let throwCount = 0;
    while (true) {
      if ((value < this.currentLowestValueInAutoRange) || (value >= this.currentHighestValueLimitInAutoRange)) {
        this.autoAdjustRangeForValue(value);
      }
      try {
        this.integerValuesHistogram.recordConvertedDoubleValueWithCount(value, count);
        return;
      } catch (ex) {
        if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException') {
          if (++throwCount > 64) {
            throw new ArrayIndexOutOfBoundsException(
              'BUG: Unexpected non-transient AIOOB Exception caused by:\n' + ex);
          }
        } else {
          throw ex;
        }
      }
    }
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.recordValueWithCountAndExpectedInterval(value, 1n, expectedIntervalBetweenValueSamples);
  }

  recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
    this.recordCountAtValue(count, value);
    if (expectedIntervalBetweenValueSamples <= 0) return;
    for (let missingValue = value - expectedIntervalBetweenValueSamples;
         missingValue >= expectedIntervalBetweenValueSamples;
         missingValue -= expectedIntervalBetweenValueSamples) {
      this.recordCountAtValue(count, missingValue);
    }
  }

  autoAdjustRangeForValue(value) {
    if (value === 0.0) return;
    this.autoAdjustRangeForValueSlowPath(value);
  }

  autoAdjustRangeForValueSlowPath(value) {
    try {
      if (value < this.currentLowestValueInAutoRange) {
        if (value < 0.0) {
          throw new ArrayIndexOutOfBoundsException('Negative values cannot be recorded');
        }
        do {
          const shiftAmount = this.findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil(this.currentLowestValueInAutoRange / value) - 1.0);
          this.shiftCoveredRangeToTheRight(shiftAmount);
        } while (value < this.currentLowestValueInAutoRange);
      } else if (value >= this.currentHighestValueLimitInAutoRange) {
        if (value > highestAllowedValueEver) {
          throw new ArrayIndexOutOfBoundsException(
            'Values above ' + highestAllowedValueEver + ' cannot be recorded');
        }
        do {
          const shiftAmount = this.findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil((value + ulp(value)) / this.currentHighestValueLimitInAutoRange) - 1.0);
          this.shiftCoveredRangeToTheLeft(shiftAmount);
        } while (value >= this.currentHighestValueLimitInAutoRange);
      }
    } catch (ex) {
      if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException') {
        throw new ArrayIndexOutOfBoundsException('The value ' + value +
          ' is out of bounds for histogram, current covered range [' +
          this.currentLowestValueInAutoRange + ', ' + this.currentHighestValueLimitInAutoRange +
          ') cannot be extended any further.\n' +
          'Caused by: ' + ex);
      }
      throw ex;
    }
  }

  shiftCoveredRangeToTheRight(numberOfBinaryOrdersOfMagnitude) {
    let newLowestValueInAutoRange = this.currentLowestValueInAutoRange;
    let newHighestValueLimitInAutoRange = this.currentHighestValueLimitInAutoRange;
    try {
      const shiftMultiplier = 1.0 / Math.pow(2, numberOfBinaryOrdersOfMagnitude);
      this.currentHighestValueLimitInAutoRange *= shiftMultiplier;
      const newIntegerToDoubleValueConversionRatio =
        this.getIntegerToDoubleValueConversionRatio() * shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude,
            newIntegerToDoubleValueConversionRatio);
        } catch (ex) {
          if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException') {
            this.handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, ex);
            newHighestValueLimitInAutoRange /= shiftMultiplier;
            this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude,
              newIntegerToDoubleValueConversionRatio);
          } else {
            throw ex;
          }
        }
      }
      newLowestValueInAutoRange *= shiftMultiplier;
      newHighestValueLimitInAutoRange *= shiftMultiplier;
    } finally {
      this.setTrackableValueRange(newLowestValueInAutoRange, newHighestValueLimitInAutoRange);
    }
  }

  shiftCoveredRangeToTheLeft(numberOfBinaryOrdersOfMagnitude) {
    let newLowestValueInAutoRange = this.currentLowestValueInAutoRange;
    let newHighestValueLimitInAutoRange = this.currentHighestValueLimitInAutoRange;
    try {
      const shiftMultiplier = 1.0 * Math.pow(2, numberOfBinaryOrdersOfMagnitude);
      const newIntegerToDoubleValueConversionRatio =
        this.getIntegerToDoubleValueConversionRatio() * shiftMultiplier;
      this.currentLowestValueInAutoRange *= shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesRight(numberOfBinaryOrdersOfMagnitude,
            newIntegerToDoubleValueConversionRatio);
          newLowestValueInAutoRange *= shiftMultiplier;
          newHighestValueLimitInAutoRange *= shiftMultiplier;
        } catch (ex) {
          if (ex.name === 'java.lang.ArrayIndexOutOfBoundsException') {
            this.handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, ex);
            newLowestValueInAutoRange /= shiftMultiplier;
          } else {
            throw ex;
          }
        }
      }
      newLowestValueInAutoRange *= shiftMultiplier;
      newHighestValueLimitInAutoRange *= shiftMultiplier;
    } finally {
      this.setTrackableValueRange(newLowestValueInAutoRange, newHighestValueLimitInAutoRange);
    }
  }

  handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, ex) {
    if (!this.autoResize) {
      throw new ArrayIndexOutOfBoundsException('Value outside of histogram covered range.\nCaused by: ' + ex);
    }
    const highestTrackableValue = this.integerValuesHistogram.highestTrackableValue;
    const currentContainingOrderOfMagnitude =
      findContainingBinaryOrderOfMagnitude(highestTrackableValue);
    const newContainingOrderOfMagnitude = numberOfBinaryOrdersOfMagnitude + currentContainingOrderOfMagnitude;
    if (newContainingOrderOfMagnitude > 63) {
      throw new ArrayIndexOutOfBoundsException(
        'Cannot resize histogram covered range beyond (1L << 63) / (1L << ' +
        this.integerValuesHistogram.subBucketHalfCountMagnitude + ') - 1.\n' +
        'Caused by: ' + ex);
    }
    const newHighestTrackableValue = BigInt.asIntN(64, (1n << BigInt(newContainingOrderOfMagnitude)) - 1n);
    this.integerValuesHistogram.resize(newHighestTrackableValue);
    this.integerValuesHistogram.highestTrackableValue = newHighestTrackableValue;
    this.configuredHighestToLowestValueRatio = BigInt.asIntN(64,
      this.configuredHighestToLowestValueRatio << BigInt(numberOfBinaryOrdersOfMagnitude));
  }

  findCappedContainingBinaryOrderOfMagnitude(doubleNumber) {
    if (doubleNumber > Number(this.configuredHighestToLowestValueRatio)) {
      return Math.floor(Math.log(Number(this.configuredHighestToLowestValueRatio)) / Math.log(2));
    }
    if (doubleNumber > Math.pow(2.0, 50)) {
      return 50;
    }
    return findContainingBinaryOrderOfMagnitudeDouble(doubleNumber);
  }

  reset() {
    this.integerValuesHistogram.reset();
    const initialLowestValueInAutoRange = Math.pow(2.0, 800);
    this.init(this.configuredHighestToLowestValueRatio, initialLowestValueInAutoRange,
      this.integerValuesHistogram);
  }

  copy() {
    const target = new DoubleHistogram(this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits());
    target.setTrackableValueRange(this.currentLowestValueInAutoRange, this.currentHighestValueLimitInAutoRange);
    this.integerValuesHistogram.copyInto(target.integerValuesHistogram);
    return target;
  }

  copyCorrectedForCoordinatedOmission(expectedIntervalBetweenValueSamples) {
    const target = new DoubleHistogram(this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits());
    target.setTrackableValueRange(this.currentLowestValueInAutoRange, this.currentHighestValueLimitInAutoRange);
    target.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    return target;
  }

  copyInto(targetHistogram) {
    targetHistogram.reset();
    targetHistogram.add(this);
    targetHistogram.setStartTimeStamp(this.integerValuesHistogram.startTimeStampMsec);
    targetHistogram.setEndTimeStamp(this.integerValuesHistogram.endTimeStampMsec);
  }

  copyIntoCorrectedForCoordinatedOmission(targetHistogram, expectedIntervalBetweenValueSamples) {
    targetHistogram.reset();
    targetHistogram.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    targetHistogram.setStartTimeStamp(this.integerValuesHistogram.startTimeStampMsec);
    targetHistogram.setEndTimeStamp(this.integerValuesHistogram.endTimeStampMsec);
  }

  add(fromHistogram) {
    const arrayLength = fromHistogram.integerValuesHistogram.countsArrayLength;
    const fromIntegerHistogram = fromHistogram.integerValuesHistogram;
    for (let i = 0; i < arrayLength; i++) {
      const count = fromIntegerHistogram.getCountAtIndex(i);
      if (count > 0n) {
        this.recordValueWithCount(
          Number(fromIntegerHistogram.valueFromIndexBig(i)) *
            fromHistogram.getIntegerToDoubleValueConversionRatio(),
          count);
      }
    }
  }

  addWhileCorrectingForCoordinatedOmission(fromHistogram, expectedIntervalBetweenValueSamples) {
    const iter = fromHistogram.integerValuesHistogram.recordedValuesIterator;
    iter.reset();
    while (iter.hasNext()) {
      const v = iter.next();
      this.recordValueWithCountAndExpectedInterval(
        Number(v.getValueIteratedTo()) * this.getIntegerToDoubleValueConversionRatio(),
        v.getCountAtValueIteratedTo(), expectedIntervalBetweenValueSamples);
    }
  }

  subtract(otherHistogram) {
    const arrayLength = otherHistogram.integerValuesHistogram.countsArrayLength;
    const otherIntegerHistogram = otherHistogram.integerValuesHistogram;
    for (let i = 0; i < arrayLength; i++) {
      const otherCount = otherIntegerHistogram.getCountAtIndex(i);
      if (otherCount > 0n) {
        const otherValue = Number(otherIntegerHistogram.valueFromIndexBig(i)) *
          otherHistogram.getIntegerToDoubleValueConversionRatio();
        if (this.getCountAtValue(otherValue) < otherCount) {
          throw new IllegalArgumentException('otherHistogram count (' + otherCount + ') at value ' +
            otherValue + " is larger than this one's (" + this.getCountAtValue(otherValue) + ')');
        }
        this.recordValueWithCount(otherValue, BigInt.asIntN(64, -otherCount));
      }
    }
  }

  getNumberOfSignificantValueDigits() { return this.integerValuesHistogram.numberOfSignificantValueDigits; }
  getNeededByteBufferCapacity() { return this.integerValuesHistogram.getNeededByteBufferCapacity(); }
  getTotalCount() { return this.integerValuesHistogram.getTotalCount(); }
  getMinValue() { return Number(this.integerValuesHistogram.getMinValue()) * this.getIntegerToDoubleValueConversionRatio(); }
  getMaxValue() { return Number(this.integerValuesHistogram.getMaxValue()) * this.getIntegerToDoubleValueConversionRatio(); }
  getMinNonZeroValue() {
    return Number(this.integerValuesHistogram.getMinNonZeroValue()) * this.getIntegerToDoubleValueConversionRatio();
  }
  getMaxValueAsDouble() { return this.getMaxValue(); }
  getMean() { return this.integerValuesHistogram.getMean() * this.getIntegerToDoubleValueConversionRatio(); }
  getStdDeviation() {
    return this.integerValuesHistogram.getStdDeviation() * this.getIntegerToDoubleValueConversionRatio();
  }
  getValueAtPercentile(percentile) {
    return Number(this.integerValuesHistogram.getValueAtPercentile(percentile)) *
      this.getIntegerToDoubleValueConversionRatio();
  }
  getPercentileAtOrBelowValue(value) {
    return this.integerValuesHistogram.getPercentileAtOrBelowValue(
      doubleToLong(value * this.getDoubleToIntegerValueConversionRatio()));
  }
  getCountAtValue(value) {
    const integerValue = doubleToLong(value * this.getDoubleToIntegerValueConversionRatio());
    return this.integerValuesHistogram.getCountAtValue(integerValue);
  }
  getCountBetweenValues(lowValue, highValue) {
    const lowIntegerValue = doubleToLong(lowValue * this.getDoubleToIntegerValueConversionRatio());
    const highIntegerValue = doubleToLong(highValue * this.getDoubleToIntegerValueConversionRatio());
    return this.integerValuesHistogram.getCountBetweenValues(lowIntegerValue, highIntegerValue);
  }
  getStartTimeStamp() { return this.integerValuesHistogram.startTimeStampMsec; }
  getEndTimeStamp() { return this.integerValuesHistogram.endTimeStampMsec; }
  setStartTimeStamp(t) { this.integerValuesHistogram.startTimeStampMsec = t; }
  setEndTimeStamp(t) { this.integerValuesHistogram.endTimeStampMsec = t; }
  getTag() { return this.integerValuesHistogram.tag; }
  setTag(tag) { this.integerValuesHistogram.tag = tag; }

  outputPercentileDistribution(out, percentileTicksPerHalfDistance, outputValueUnitScalingRatio, useCsvFormat) {
    this.integerValuesHistogram.outputPercentileDistribution(out, percentileTicksPerHalfDistance,
      outputValueUnitScalingRatio / this.getIntegerToDoubleValueConversionRatio(), useCsvFormat);
  }

  encodeIntoByteBuffer(buffer) {
    const maxValue = this.integerValuesHistogram.getMaxValue();
    const relevantLength = this.integerValuesHistogram.getLengthForNumberOfBuckets(
      this.integerValuesHistogram.getBucketsNeededToCoverValue(maxValue));
    if (buffer.capacity < this.integerValuesHistogram.getNeededByteBufferCapacity(relevantLength)) {
      throw new ArrayIndexOutOfBoundsException('buffer does not have capacity for ' +
        this.integerValuesHistogram.getNeededByteBufferCapacity(relevantLength) + ' bytes');
    }
    buffer.putInt(DHIST_encodingCookie);
    buffer.putInt(this.getNumberOfSignificantValueDigits());
    buffer.putLong(this.configuredHighestToLowestValueRatio);
    return this.integerValuesHistogram.encodeIntoByteBuffer(buffer) + 16;
  }

  encodeIntoCompressedByteBuffer(targetBuffer) {
    targetBuffer.putInt(DHIST_compressedEncodingCookie);
    targetBuffer.putInt(this.getNumberOfSignificantValueDigits());
    targetBuffer.putLong(this.configuredHighestToLowestValueRatio);
    return this.integerValuesHistogram.encodeIntoCompressedByteBuffer(targetBuffer) + 16;
  }
}

function deriveInternalHighestToLowestValueRatio(externalHighestToLowestValueRatio) {
  return BigInt.asIntN(64, 1n <<
    BigInt(findContainingBinaryOrderOfMagnitude(externalHighestToLowestValueRatio) + 1));
}

function deriveIntegerValueRange(externalHighestToLowestValueRatio, numberOfSignificantValueDigits) {
  const internalHighestToLowestValueRatio =
    deriveInternalHighestToLowestValueRatio(externalHighestToLowestValueRatio);
  const lowestTackingIntegerValue = numberOfSubbuckets(numberOfSignificantValueDigits) / 2;
  const integerValueRange = BigInt(lowestTackingIntegerValue) * internalHighestToLowestValueRatio;
  return integerValueRange;
}

function numberOfSubbuckets(numberOfSignificantValueDigits) {
  const largestValueWithSingleUnitResolution = 2 * Math.pow(10, numberOfSignificantValueDigits);
  const subBucketCountMagnitude = Math.ceil(Math.log(largestValueWithSingleUnitResolution) / Math.log(2));
  const subBucketCount = Math.pow(2, subBucketCountMagnitude);
  return subBucketCount;
}
