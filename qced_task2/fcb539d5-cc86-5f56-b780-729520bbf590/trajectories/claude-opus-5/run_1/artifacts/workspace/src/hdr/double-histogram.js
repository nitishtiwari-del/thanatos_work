/**
 * Port of HdrHistogram 2.1.12's `DoubleHistogram`: a double-valued histogram
 * backed by an auto-shifting integer `Histogram`.
 */

import {
  ArrayIndexOutOfBoundsException,
  IllegalArgumentException,
  IllegalStateException,
} from '../java/exceptions.js';
import { doubleToString } from '../java/numbers.js';
import { ByteBuffer } from '../java/bytebuffer.js';
import { printBase64Binary } from '../java/base64.js';
import { Histogram, bitLength } from './histogram.js';
import { RecordedValuesIterator } from './iterators.js';

const DHIST_ENCODING_COOKIE = 0x0c72124e;
const DHIST_COMPRESSED_ENCODING_COOKIE = 0x0c72124f;

/** The largest power of two below `Double.MAX_VALUE / 4`. */
const HIGHEST_ALLOWED_VALUE_EVER = (() => {
  let value = 1.0;
  while (value < Number.MAX_VALUE / 4.0) value *= 2;
  return value;
})();

/** `Math.ulp(double)`. */
function ulp(value) {
  if (Number.isNaN(value)) return NaN;
  if (!Number.isFinite(value)) return Infinity;
  const magnitude = Math.abs(value);
  if (magnitude === 0) return Number.MIN_VALUE;
  const buffer = new DataView(new ArrayBuffer(8));
  buffer.setFloat64(0, magnitude);
  buffer.setBigUint64(0, buffer.getBigUint64(0) + 1n);
  return buffer.getFloat64(0) - magnitude;
}

function findContainingBinaryOrderOfMagnitudeLong(longNumber) {
  return bitLength(longNumber);
}

function findContainingBinaryOrderOfMagnitudeDouble(doubleNumber) {
  return findContainingBinaryOrderOfMagnitudeLong(Math.ceil(doubleNumber));
}

function numberOfSubbuckets(numberOfSignificantValueDigits) {
  const largestValueWithSingleUnitResolution = 2 * Math.trunc(10 ** numberOfSignificantValueDigits);
  const subBucketCountMagnitude = Math.ceil(
    Math.log(largestValueWithSingleUnitResolution) / Math.log(2),
  );
  return 2 ** subBucketCountMagnitude;
}

class DoubleHistogram {
  /**
   * `new DoubleHistogram(highestToLowestValueRatio, digits)`, optionally
   * adopting an already decoded integer counts histogram.
   */
  constructor(highestToLowestValueRatio, numberOfSignificantValueDigits, internalCountsHistogram = null, mimicInternalModel = false) {
    if (highestToLowestValueRatio < 2) {
      throw new IllegalArgumentException('highestToLowestValueRatio must be >= 2');
    }
    if (highestToLowestValueRatio * 10.0 ** numberOfSignificantValueDigits >= 2 ** 61) {
      throw new IllegalArgumentException(
        'highestToLowestValueRatio * (10^numberOfSignificantValueDigits) must be < (1L << 61)',
      );
    }
    this.autoResize = false;
    const integerValueRange = DoubleHistogram.#deriveIntegerValueRange(
      highestToLowestValueRatio,
      numberOfSignificantValueDigits,
    );
    let valuesHistogram;
    let initialLowestValueInAutoRange;
    if (internalCountsHistogram === null) {
      valuesHistogram = new Histogram(1, integerValueRange - 1, numberOfSignificantValueDigits);
      initialLowestValueInAutoRange = 2.0 ** 800;
    } else if (mimicInternalModel) {
      valuesHistogram = Histogram.like(internalCountsHistogram);
      initialLowestValueInAutoRange = 2.0 ** 800;
    } else {
      if (
        internalCountsHistogram.getLowestDiscernibleValue() !== 1 ||
        internalCountsHistogram.getHighestTrackableValue() !== integerValueRange - 1 ||
        internalCountsHistogram.getNumberOfSignificantValueDigits() !== numberOfSignificantValueDigits
      ) {
        throw new IllegalStateException('integer values histogram does not match stated parameters.');
      }
      valuesHistogram = internalCountsHistogram;
      initialLowestValueInAutoRange =
        internalCountsHistogram.integerToDoubleValueConversionRatio *
        internalCountsHistogram.subBucketHalfCount;
    }
    this.#init(highestToLowestValueRatio, initialLowestValueInAutoRange, valuesHistogram);
  }

  /** `new DoubleHistogram(numberOfSignificantValueDigits)`: auto-resizing. */
  static withSignificantDigits(numberOfSignificantValueDigits) {
    const histogram = new DoubleHistogram(2, numberOfSignificantValueDigits);
    histogram.setAutoResize(true);
    return histogram;
  }

  #init(configuredHighestToLowestValueRatio, lowestTrackableUnitValue, integerValuesHistogram) {
    this.configuredHighestToLowestValueRatio = configuredHighestToLowestValueRatio;
    this.integerValuesHistogram = integerValuesHistogram;
    const internalHighestToLowestValueRatio = DoubleHistogram.#deriveInternalHighestToLowestValueRatio(
      configuredHighestToLowestValueRatio,
    );
    this.#setTrackableValueRange(
      lowestTrackableUnitValue,
      lowestTrackableUnitValue * internalHighestToLowestValueRatio,
    );
  }

  #setTrackableValueRange(lowestValueInAutoRange, highestValueInAutoRange) {
    this.currentLowestValueInAutoRange = lowestValueInAutoRange;
    this.currentHighestValueLimitInAutoRange = highestValueInAutoRange;
    this.integerValuesHistogram.setIntegerToDoubleValueConversionRatio(
      lowestValueInAutoRange / this.integerValuesHistogram.subBucketHalfCount,
    );
  }

  static #deriveInternalHighestToLowestValueRatio(externalHighestToLowestValueRatio) {
    return 2 ** (findContainingBinaryOrderOfMagnitudeLong(externalHighestToLowestValueRatio) + 1);
  }

  static #deriveIntegerValueRange(externalHighestToLowestValueRatio, numberOfSignificantValueDigits) {
    const internalHighestToLowestValueRatio =
      DoubleHistogram.#deriveInternalHighestToLowestValueRatio(externalHighestToLowestValueRatio);
    const lowestTackingIntegerValue = numberOfSubbuckets(numberOfSignificantValueDigits) / 2;
    return lowestTackingIntegerValue * internalHighestToLowestValueRatio;
  }

  #findCappedContainingBinaryOrderOfMagnitude(doubleNumber) {
    if (doubleNumber > this.configuredHighestToLowestValueRatio) {
      return Math.trunc(Math.log(this.configuredHighestToLowestValueRatio) / Math.log(2));
    }
    if (doubleNumber > 2.0 ** 50) return 50;
    return findContainingBinaryOrderOfMagnitudeDouble(doubleNumber);
  }

  isAutoResize() {
    return this.autoResize;
  }

  setAutoResize(autoResize) {
    this.autoResize = autoResize;
  }

  getIntegerToDoubleValueConversionRatio() {
    return this.integerValuesHistogram.integerToDoubleValueConversionRatio;
  }

  getDoubleToIntegerValueConversionRatio() {
    return this.integerValuesHistogram.doubleToIntegerValueConversionRatio;
  }

  //
  // Recording
  //

  recordValue(value) {
    this.#recordSingleValue(value);
  }

  recordValueWithCount(value, count) {
    this.#recordCountAtValue(count, value);
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.#recordValueWithCountAndExpectedInterval(value, 1, expectedIntervalBetweenValueSamples);
  }

  #recordCountAtValue(count, value) {
    let throwCount = 0;
    for (;;) {
      if (value < this.currentLowestValueInAutoRange || value >= this.currentHighestValueLimitInAutoRange) {
        this.#autoAdjustRangeForValue(value);
      }
      try {
        this.integerValuesHistogram.recordConvertedDoubleValueWithCount(value, count);
        return;
      } catch (e) {
        if (!(e instanceof ArrayIndexOutOfBoundsException)) throw e;
        if (++throwCount > 64) {
          throw new ArrayIndexOutOfBoundsException(
            `BUG: Unexpected non-transient AIOOB Exception caused by:\n${e.toString()}`,
          );
        }
      }
    }
  }

  #recordSingleValue(value) {
    let throwCount = 0;
    for (;;) {
      if (value < this.currentLowestValueInAutoRange || value >= this.currentHighestValueLimitInAutoRange) {
        this.#autoAdjustRangeForValue(value);
      }
      try {
        this.integerValuesHistogram.recordConvertedDoubleValue(value);
        return;
      } catch (e) {
        if (!(e instanceof ArrayIndexOutOfBoundsException)) throw e;
        if (++throwCount > 64) {
          throw new ArrayIndexOutOfBoundsException(
            `BUG: Unexpected non-transient AIOOB Exception caused by:\n${e.toString()}`,
          );
        }
      }
    }
  }

  #recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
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

  #autoAdjustRangeForValue(value) {
    if (value === 0.0) return;
    this.#autoAdjustRangeForValueSlowPath(value);
  }

  #autoAdjustRangeForValueSlowPath(value) {
    try {
      if (value < this.currentLowestValueInAutoRange) {
        if (value < 0.0) {
          throw new ArrayIndexOutOfBoundsException('Negative values cannot be recorded');
        }
        do {
          const shiftAmount = this.#findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil(this.currentLowestValueInAutoRange / value) - 1.0,
          );
          this.#shiftCoveredRangeToTheRight(shiftAmount);
        } while (value < this.currentLowestValueInAutoRange);
      } else if (value >= this.currentHighestValueLimitInAutoRange) {
        if (value > HIGHEST_ALLOWED_VALUE_EVER) {
          throw new ArrayIndexOutOfBoundsException(
            `Values above ${doubleToString(HIGHEST_ALLOWED_VALUE_EVER)} cannot be recorded`,
          );
        }
        do {
          const shiftAmount = this.#findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil((value + ulp(value)) / this.currentHighestValueLimitInAutoRange) - 1.0,
          );
          this.#shiftCoveredRangeToTheLeft(shiftAmount);
        } while (value >= this.currentHighestValueLimitInAutoRange);
      }
    } catch (e) {
      if (!(e instanceof ArrayIndexOutOfBoundsException)) throw e;
      throw new ArrayIndexOutOfBoundsException(
        `The value ${doubleToString(value)} is out of bounds for histogram, current covered range [` +
          `${doubleToString(this.currentLowestValueInAutoRange)}, ` +
          `${doubleToString(this.currentHighestValueLimitInAutoRange)}` +
          ') cannot be extended any further.\n' +
          `Caused by: ${e.toString()}`,
      );
    }
  }

  #shiftCoveredRangeToTheRight(numberOfBinaryOrdersOfMagnitude) {
    let newLowestValueInAutoRange = this.currentLowestValueInAutoRange;
    let newHighestValueLimitInAutoRange = this.currentHighestValueLimitInAutoRange;
    try {
      const shiftMultiplier = 1.0 / 2 ** numberOfBinaryOrdersOfMagnitude;
      this.currentHighestValueLimitInAutoRange *= shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude);
        } catch (e) {
          if (!(e instanceof ArrayIndexOutOfBoundsException)) throw e;
          this.#handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, e);
          newHighestValueLimitInAutoRange /= shiftMultiplier;
          this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude);
        }
      }
      newLowestValueInAutoRange *= shiftMultiplier;
      newHighestValueLimitInAutoRange *= shiftMultiplier;
    } finally {
      this.#setTrackableValueRange(newLowestValueInAutoRange, newHighestValueLimitInAutoRange);
    }
  }

  #shiftCoveredRangeToTheLeft(numberOfBinaryOrdersOfMagnitude) {
    let newLowestValueInAutoRange = this.currentLowestValueInAutoRange;
    let newHighestValueLimitInAutoRange = this.currentHighestValueLimitInAutoRange;
    try {
      const shiftMultiplier = 1.0 * 2 ** numberOfBinaryOrdersOfMagnitude;
      this.currentLowestValueInAutoRange *= shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesRight(numberOfBinaryOrdersOfMagnitude);
          newLowestValueInAutoRange *= shiftMultiplier;
          newHighestValueLimitInAutoRange *= shiftMultiplier;
        } catch (e) {
          if (!(e instanceof ArrayIndexOutOfBoundsException)) throw e;
          this.#handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, e);
          newLowestValueInAutoRange /= shiftMultiplier;
        }
      }
      newLowestValueInAutoRange *= shiftMultiplier;
      newHighestValueLimitInAutoRange *= shiftMultiplier;
    } finally {
      this.#setTrackableValueRange(newLowestValueInAutoRange, newHighestValueLimitInAutoRange);
    }
  }

  #handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, e) {
    if (!this.autoResize) {
      throw new ArrayIndexOutOfBoundsException(
        `Value outside of histogram covered range.\nCaused by: ${e.toString()}`,
      );
    }
    const highestTrackableValue = this.integerValuesHistogram.getHighestTrackableValue();
    const currentContainingOrderOfMagnitude =
      findContainingBinaryOrderOfMagnitudeLong(highestTrackableValue);
    const newContainingOrderOfMagnitude =
      numberOfBinaryOrdersOfMagnitude + currentContainingOrderOfMagnitude;
    if (newContainingOrderOfMagnitude > 63) {
      throw new ArrayIndexOutOfBoundsException(
        'Cannot resize histogram covered range beyond (1L << 63) / (1L << ' +
          `${this.integerValuesHistogram.subBucketHalfCountMagnitude}) - 1.\n` +
          `Caused by: ${e.toString()}`,
      );
    }
    const newHighestTrackableValue = 2 ** newContainingOrderOfMagnitude - 1;
    this.integerValuesHistogram.resize(newHighestTrackableValue);
    this.integerValuesHistogram.highestTrackableValue = newHighestTrackableValue;
    this.configuredHighestToLowestValueRatio *= 2 ** numberOfBinaryOrdersOfMagnitude;
  }

  //
  // Aggregation
  //

  reset() {
    this.integerValuesHistogram.reset();
    this.#init(this.configuredHighestToLowestValueRatio, 2.0 ** 800, this.integerValuesHistogram);
  }

  copy() {
    const target = new DoubleHistogram(
      this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits(),
    );
    target.#setTrackableValueRange(
      this.currentLowestValueInAutoRange,
      this.currentHighestValueLimitInAutoRange,
    );
    this.integerValuesHistogram.copyInto(target.integerValuesHistogram);
    return target;
  }

  copyCorrectedForCoordinatedOmission(expectedIntervalBetweenValueSamples) {
    const target = new DoubleHistogram(
      this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits(),
    );
    target.#setTrackableValueRange(
      this.currentLowestValueInAutoRange,
      this.currentHighestValueLimitInAutoRange,
    );
    target.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    return target;
  }

  copyInto(target) {
    target.reset();
    target.add(this);
    target.setStartTimeStamp(this.integerValuesHistogram.startTimeStampMsec);
    target.setEndTimeStamp(this.integerValuesHistogram.endTimeStampMsec);
  }

  add(fromHistogram) {
    const arrayLength = fromHistogram.integerValuesHistogram.countsArrayLength;
    const fromIntegerHistogram = fromHistogram.integerValuesHistogram;
    for (let i = 0; i < arrayLength; i++) {
      const count = fromIntegerHistogram.getCountAtIndex(i);
      if (count > 0) {
        this.recordValueWithCount(
          fromIntegerHistogram.valueFromIndex(i) * fromHistogram.getIntegerToDoubleValueConversionRatio(),
          count,
        );
      }
    }
  }

  addWhileCorrectingForCoordinatedOmission(fromHistogram, expectedIntervalBetweenValueSamples) {
    for (const v of new RecordedValuesIterator(fromHistogram.integerValuesHistogram)) {
      this.#recordValueWithCountAndExpectedInterval(
        v.valueIteratedTo * this.getIntegerToDoubleValueConversionRatio(),
        v.countAtValueIteratedTo,
        expectedIntervalBetweenValueSamples,
      );
    }
  }

  subtract(otherHistogram) {
    const arrayLength = otherHistogram.integerValuesHistogram.countsArrayLength;
    const otherIntegerHistogram = otherHistogram.integerValuesHistogram;
    for (let i = 0; i < arrayLength; i++) {
      const otherCount = otherIntegerHistogram.getCountAtIndex(i);
      if (otherCount > 0) {
        const otherValue =
          otherIntegerHistogram.valueFromIndex(i) * otherHistogram.getIntegerToDoubleValueConversionRatio();
        if (this.getCountAtValue(otherValue) < otherCount) {
          throw new IllegalArgumentException(
            `otherHistogram count (${otherCount}) at value ${doubleToString(otherValue)}` +
              ` is larger than this one's (${this.getCountAtValue(otherValue)})`,
          );
        }
        this.recordValueWithCount(otherValue, -otherCount);
      }
    }
  }

  //
  // Statistics
  //

  getTotalCount() {
    return this.integerValuesHistogram.getTotalCount();
  }

  getNumberOfSignificantValueDigits() {
    return this.integerValuesHistogram.numberOfSignificantValueDigits;
  }

  getHighestToLowestValueRatio() {
    return this.configuredHighestToLowestValueRatio;
  }

  getStartTimeStamp() {
    return this.integerValuesHistogram.getStartTimeStamp();
  }

  setStartTimeStamp(timeStampMsec) {
    this.integerValuesHistogram.setStartTimeStamp(timeStampMsec);
  }

  getEndTimeStamp() {
    return this.integerValuesHistogram.getEndTimeStamp();
  }

  setEndTimeStamp(timeStampMsec) {
    this.integerValuesHistogram.setEndTimeStamp(timeStampMsec);
  }

  getTag() {
    return this.integerValuesHistogram.getTag();
  }

  setTag(tag) {
    this.integerValuesHistogram.setTag(tag);
  }

  getMaxValue() {
    return this.integerValuesHistogram.getMaxValue() * this.getIntegerToDoubleValueConversionRatio();
  }

  getMaxValueAsDouble() {
    return this.getMaxValue();
  }

  getValueAtPercentile(percentile) {
    return (
      this.integerValuesHistogram.getValueAtPercentile(percentile) *
      this.getIntegerToDoubleValueConversionRatio()
    );
  }

  getCountAtValue(value) {
    return this.integerValuesHistogram.getCountAtValue(
      Math.trunc(value * this.getDoubleToIntegerValueConversionRatio()),
    );
  }

  outputPercentileDistribution(
    printStream,
    percentileTicksPerHalfDistance,
    outputValueUnitScalingRatio,
    useCsvFormat,
  ) {
    this.integerValuesHistogram.outputPercentileDistribution(
      printStream,
      percentileTicksPerHalfDistance,
      outputValueUnitScalingRatio / this.getIntegerToDoubleValueConversionRatio(),
      useCsvFormat,
    );
  }

  //
  // Encoding / decoding
  //

  getNeededByteBufferCapacity() {
    return this.integerValuesHistogram.getNeededByteBufferCapacity();
  }

  encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel) {
    targetBuffer.putInt(DHIST_COMPRESSED_ENCODING_COOKIE);
    targetBuffer.putInt(this.getNumberOfSignificantValueDigits());
    targetBuffer.putLong(this.configuredHighestToLowestValueRatio);
    return (
      this.integerValuesHistogram.encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel) + 16
    );
  }

  /** The compressed, base64-encoded form the log format stores. */
  toBase64CompressedString(compressionLevel) {
    const targetBuffer = ByteBuffer.allocate(this.getNeededByteBufferCapacity() + 16);
    const compressedLength = this.encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel);
    return printBase64Binary(targetBuffer.array.subarray(0, compressedLength));
  }

  static isDoubleHistogramCookie(cookie) {
    return cookie === DHIST_ENCODING_COOKIE || cookie === DHIST_COMPRESSED_ENCODING_COOKIE;
  }

  static decodeFromCompressedByteBuffer(buffer, minBarForHighestToLowestValueRatio) {
    const cookie = buffer.getInt();
    if (cookie !== DHIST_COMPRESSED_ENCODING_COOKIE) {
      throw new IllegalArgumentException('The buffer does not contain a compressed DoubleHistogram');
    }
    const numberOfSignificantValueDigits = buffer.getInt();
    const configuredHighestToLowestValueRatio = buffer.getLong();
    const valuesHistogram = Histogram.decodeFromCompressedByteBuffer(
      buffer,
      minBarForHighestToLowestValueRatio,
    );
    try {
      const histogram = new DoubleHistogram(
        configuredHighestToLowestValueRatio,
        numberOfSignificantValueDigits,
        valuesHistogram,
      );
      histogram.setAutoResize(true);
      return histogram;
    } catch {
      throw new IllegalStateException(
        'Unable to construct DoubleHistogram of type class' +
          ' org.jhiccup.internal.hdrhistogram.DoubleHistogram',
      );
    }
  }
}

export { DoubleHistogram };
