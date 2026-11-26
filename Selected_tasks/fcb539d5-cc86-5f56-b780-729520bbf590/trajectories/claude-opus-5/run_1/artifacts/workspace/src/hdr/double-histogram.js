'use strict';

// A port of HdrHistogram 2.1.12's DoubleHistogram: a Histogram of integer
// values plus an auto-ranging double conversion ratio. Only the parts the
// histogram log processor needs (decoding, accumulating and reporting) are
// ported; jHiccup itself never writes DoubleHistogram logs.

const { Histogram } = require('./histogram');
const { RecordedValuesIterator } = require('./iterators');
const { toLong, numberOfLeadingZeros, doubleToLong } = require('../java/lang');
const {
  illegalArgumentException,
  illegalStateException,
  arrayIndexOutOfBoundsException,
  isJavaThrowable,
} = require('../java/throwable');

const DHIST_ENCODING_COOKIE = 0x0c72124e;
const DHIST_COMPRESSED_ENCODING_COOKIE = 0x0c72124f;

const HIGHEST_ALLOWED_VALUE_EVER = (() => {
  let value = 1.0;
  while (value < Number.MAX_VALUE / 4.0) {
    value *= 2;
  }
  return value;
})();

/** Math.ulp(double) */
function ulp(value) {
  if (Number.isNaN(value)) {
    return NaN;
  }
  const magnitude = Math.abs(value);
  if (magnitude === Infinity) {
    return Infinity;
  }
  if (magnitude === 0) {
    return Number.MIN_VALUE;
  }
  if (magnitude === Number.MAX_VALUE) {
    return Math.pow(2, 971);
  }
  const view = new DataView(new ArrayBuffer(8));
  view.setFloat64(0, magnitude);
  view.setBigUint64(0, view.getBigUint64(0) + 1n);
  return view.getFloat64(0) - magnitude;
}

function findContainingBinaryOrderOfMagnitudeLong(longNumber) {
  return 64 - numberOfLeadingZeros(longNumber);
}

function findContainingBinaryOrderOfMagnitude(doubleNumber) {
  return findContainingBinaryOrderOfMagnitudeLong(doubleToLong(Math.ceil(doubleNumber)));
}

class DoubleHistogram {
  constructor(highestToLowestValueRatio, numberOfSignificantValueDigits,
    internalCountsHistogram = null, mimicInternalModel = false) {
    const ratio = BigInt(highestToLowestValueRatio);
    if (ratio < 2n) {
      throw illegalArgumentException('highestToLowestValueRatio must be >= 2');
    }
    if (Number(ratio) * Math.pow(10.0, numberOfSignificantValueDigits) >= Number(1n << 61n)) {
      throw illegalArgumentException(
        'highestToLowestValueRatio * (10^numberOfSignificantValueDigits) must be < (1L << 61)',
      );
    }
    this.autoResize = false;
    const integerValueRange = deriveIntegerValueRange(ratio, numberOfSignificantValueDigits);

    let valuesHistogram;
    let initialLowestValueInAutoRange;
    if (internalCountsHistogram === null) {
      valuesHistogram = new Histogram(1n, integerValueRange - 1n, numberOfSignificantValueDigits);
      initialLowestValueInAutoRange = Math.pow(2.0, 800);
    } else if (mimicInternalModel) {
      valuesHistogram = Histogram.like(internalCountsHistogram);
      initialLowestValueInAutoRange = Math.pow(2.0, 800);
    } else {
      if (internalCountsHistogram.getLowestDiscernibleValue() !== 1n
        || internalCountsHistogram.getHighestTrackableValue() !== integerValueRange - 1n
        || internalCountsHistogram.getNumberOfSignificantValueDigits()
          !== numberOfSignificantValueDigits) {
        throw illegalStateException('integer values histogram does not match stated parameters.');
      }
      valuesHistogram = internalCountsHistogram;
      initialLowestValueInAutoRange = internalCountsHistogram
        .getIntegerToDoubleValueConversionRatio() * internalCountsHistogram.subBucketHalfCount;
    }
    this.init(ratio, initialLowestValueInAutoRange, valuesHistogram);
  }

  /** new DoubleHistogram(numberOfSignificantValueDigits): auto-resizing. */
  static withSignificantDigits(numberOfSignificantValueDigits) {
    const histogram = new DoubleHistogram(2, numberOfSignificantValueDigits);
    histogram.setAutoResize(true);
    return histogram;
  }

  init(configuredHighestToLowestValueRatio, lowestTrackableUnitValue, integerValuesHistogram) {
    this.configuredHighestToLowestValueRatio = configuredHighestToLowestValueRatio;
    this.integerValuesHistogram = integerValuesHistogram;
    const internalHighestToLowestValueRatio = deriveInternalHighestToLowestValueRatio(
      configuredHighestToLowestValueRatio,
    );
    this.setTrackableValueRange(lowestTrackableUnitValue,
      lowestTrackableUnitValue * Number(internalHighestToLowestValueRatio));
  }

  setTrackableValueRange(lowestValueInAutoRange, highestValueInAutoRange) {
    this.currentLowestValueInAutoRange = lowestValueInAutoRange;
    this.currentHighestValueLimitInAutoRange = highestValueInAutoRange;
    this.integerValuesHistogram.setIntegerToDoubleValueConversionRatio(
      lowestValueInAutoRange / Number(this.getLowestTrackingIntegerValue()),
    );
  }

  getLowestTrackingIntegerValue() {
    return this.integerValuesHistogram.subBucketHalfCount;
  }

  getIntegerToDoubleValueConversionRatio() {
    return this.integerValuesHistogram.integerToDoubleValueConversionRatio;
  }

  getDoubleToIntegerValueConversionRatio() {
    return this.integerValuesHistogram.getDoubleToIntegerValueConversionRatio();
  }

  getNumberOfSignificantValueDigits() {
    return this.integerValuesHistogram.numberOfSignificantValueDigits;
  }

  getHighestToLowestValueRatio() {
    return this.configuredHighestToLowestValueRatio;
  }

  isAutoResize() {
    return this.autoResize;
  }

  setAutoResize(autoResize) {
    this.autoResize = autoResize;
  }

  //
  // Recording
  //

  recordValue(value) {
    this.recordSingleValue(value);
  }

  recordValueWithCount(value, count) {
    this.recordCountAtValue(count, value);
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.recordValueWithCountAndExpectedInterval(value, 1, expectedIntervalBetweenValueSamples);
  }

  recordCountAtValue(count, value) {
    if (value < this.currentLowestValueInAutoRange
      || value >= this.currentHighestValueLimitInAutoRange) {
      this.autoAdjustRangeForValue(value);
    }
    this.integerValuesHistogram.recordConvertedDoubleValueWithCount(value, count);
  }

  recordSingleValue(value) {
    if (value < this.currentLowestValueInAutoRange
      || value >= this.currentHighestValueLimitInAutoRange) {
      this.autoAdjustRangeForValue(value);
    }
    this.integerValuesHistogram.recordConvertedDoubleValue(value);
  }

  recordValueWithCountAndExpectedInterval(value, count, expectedIntervalBetweenValueSamples) {
    this.recordCountAtValue(count, value);
    if (expectedIntervalBetweenValueSamples <= 0) {
      return;
    }
    for (let missingValue = value - expectedIntervalBetweenValueSamples;
      missingValue >= expectedIntervalBetweenValueSamples;
      missingValue -= expectedIntervalBetweenValueSamples) {
      this.recordCountAtValue(count, missingValue);
    }
  }

  autoAdjustRangeForValue(value) {
    if (value === 0.0) {
      return;
    }
    this.autoAdjustRangeForValueSlowPath(value);
  }

  autoAdjustRangeForValueSlowPath(value) {
    try {
      if (value < this.currentLowestValueInAutoRange) {
        if (value < 0.0) {
          throw arrayIndexOutOfBoundsException('Negative values cannot be recorded');
        }
        do {
          const shiftAmount = this.findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil(this.currentLowestValueInAutoRange / value) - 1.0,
          );
          this.shiftCoveredRangeToTheRight(shiftAmount);
        } while (value < this.currentLowestValueInAutoRange);
      } else if (value >= this.currentHighestValueLimitInAutoRange) {
        if (value > HIGHEST_ALLOWED_VALUE_EVER) {
          throw arrayIndexOutOfBoundsException(
            `Values above ${HIGHEST_ALLOWED_VALUE_EVER} cannot be recorded`,
          );
        }
        do {
          const shiftAmount = this.findCappedContainingBinaryOrderOfMagnitude(
            Math.ceil((value + ulp(value)) / this.currentHighestValueLimitInAutoRange) - 1.0,
          );
          this.shiftCoveredRangeToTheLeft(shiftAmount);
        } while (value >= this.currentHighestValueLimitInAutoRange);
      }
    } catch (error) {
      if (!isJavaThrowable(error, 'java.lang.ArrayIndexOutOfBoundsException')) {
        throw error;
      }
      throw arrayIndexOutOfBoundsException(`The value ${value}`
        + ' is out of bounds for histogram, current covered range ['
        + `${this.currentLowestValueInAutoRange}, ${this.currentHighestValueLimitInAutoRange}`
        + ') cannot be extended any further.\n'
        + `Caused by: ${error}`);
    }
  }

  findCappedContainingBinaryOrderOfMagnitude(doubleNumber) {
    if (doubleNumber > Number(this.configuredHighestToLowestValueRatio)) {
      return Math.trunc(Math.log(Number(this.configuredHighestToLowestValueRatio)) / Math.log(2));
    }
    if (doubleNumber > Math.pow(2.0, 50)) {
      return 50;
    }
    return findContainingBinaryOrderOfMagnitude(doubleNumber);
  }

  shiftCoveredRangeToTheRight(numberOfBinaryOrdersOfMagnitude) {
    let newLowestValueInAutoRange = this.currentLowestValueInAutoRange;
    let newHighestValueLimitInAutoRange = this.currentHighestValueLimitInAutoRange;
    try {
      const shiftMultiplier = 1.0 / Number(1n << BigInt(numberOfBinaryOrdersOfMagnitude));
      this.currentHighestValueLimitInAutoRange *= shiftMultiplier;
      const newIntegerToDoubleValueConversionRatio = this.getIntegerToDoubleValueConversionRatio()
        * shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude,
            newIntegerToDoubleValueConversionRatio);
        } catch (error) {
          if (!isJavaThrowable(error, 'java.lang.ArrayIndexOutOfBoundsException')) {
            throw error;
          }
          this.handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, error);
          newHighestValueLimitInAutoRange /= shiftMultiplier;
          this.integerValuesHistogram.shiftValuesLeft(numberOfBinaryOrdersOfMagnitude,
            newIntegerToDoubleValueConversionRatio);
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
      const shiftMultiplier = 1.0 * Number(1n << BigInt(numberOfBinaryOrdersOfMagnitude));
      const newIntegerToDoubleValueConversionRatio = this.getIntegerToDoubleValueConversionRatio()
        * shiftMultiplier;
      this.currentLowestValueInAutoRange *= shiftMultiplier;
      if (this.getTotalCount() > this.integerValuesHistogram.getCountAtIndex(0)) {
        try {
          this.integerValuesHistogram.shiftValuesRight(numberOfBinaryOrdersOfMagnitude,
            newIntegerToDoubleValueConversionRatio);
          newLowestValueInAutoRange *= shiftMultiplier;
          newHighestValueLimitInAutoRange *= shiftMultiplier;
        } catch (error) {
          if (!isJavaThrowable(error, 'java.lang.ArrayIndexOutOfBoundsException')) {
            throw error;
          }
          this.handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, error);
          newLowestValueInAutoRange /= shiftMultiplier;
        }
      }
      newLowestValueInAutoRange *= shiftMultiplier;
      newHighestValueLimitInAutoRange *= shiftMultiplier;
    } finally {
      this.setTrackableValueRange(newLowestValueInAutoRange, newHighestValueLimitInAutoRange);
    }
  }

  handleShiftValuesException(numberOfBinaryOrdersOfMagnitude, cause) {
    if (!this.autoResize) {
      throw arrayIndexOutOfBoundsException('Value outside of histogram covered range.\nCaused by: '
        + `${cause}`);
    }
    const highestTrackableValue = this.integerValuesHistogram.getHighestTrackableValue();
    const currentContainingOrderOfMagnitude = findContainingBinaryOrderOfMagnitudeLong(
      highestTrackableValue,
    );
    const newContainingOrderOfMagnitude = numberOfBinaryOrdersOfMagnitude
      + currentContainingOrderOfMagnitude;
    if (newContainingOrderOfMagnitude > 63) {
      throw arrayIndexOutOfBoundsException(
        'Cannot resize histogram covered range beyond (1L << 63) / (1L << '
        + `${this.integerValuesHistogram.subBucketHalfCountMagnitude}) - 1.\n`
        + `Caused by: ${cause}`,
      );
    }
    const newHighestTrackableValue = toLong((1n << BigInt(newContainingOrderOfMagnitude)) - 1n);
    this.integerValuesHistogram.resize(newHighestTrackableValue);
    this.integerValuesHistogram.highestTrackableValue = newHighestTrackableValue;
    this.configuredHighestToLowestValueRatio = toLong(
      this.configuredHighestToLowestValueRatio << BigInt(numberOfBinaryOrdersOfMagnitude),
    );
  }

  //
  // Clearing and copying
  //

  reset() {
    this.integerValuesHistogram.reset();
    this.init(this.configuredHighestToLowestValueRatio, Math.pow(2.0, 800),
      this.integerValuesHistogram);
  }

  copy() {
    const target = new DoubleHistogram(this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits());
    target.setTrackableValueRange(this.currentLowestValueInAutoRange,
      this.currentHighestValueLimitInAutoRange);
    this.integerValuesHistogram.copyInto(target.integerValuesHistogram);
    return target;
  }

  copyCorrectedForCoordinatedOmission(expectedIntervalBetweenValueSamples) {
    const target = new DoubleHistogram(this.configuredHighestToLowestValueRatio,
      this.getNumberOfSignificantValueDigits());
    target.setTrackableValueRange(this.currentLowestValueInAutoRange,
      this.currentHighestValueLimitInAutoRange);
    target.addWhileCorrectingForCoordinatedOmission(this, expectedIntervalBetweenValueSamples);
    return target;
  }

  add(fromHistogram) {
    const arrayLength = fromHistogram.integerValuesHistogram.countsArrayLength;
    const fromIntegerHistogram = fromHistogram.integerValuesHistogram;
    for (let index = 0; index < arrayLength; index++) {
      const count = fromIntegerHistogram.getCountAtIndex(index);
      if (count > 0) {
        this.recordValueWithCount(
          Number(fromIntegerHistogram.valueFromIndex(index))
            * fromHistogram.getIntegerToDoubleValueConversionRatio(),
          count,
        );
      }
    }
  }

  addWhileCorrectingForCoordinatedOmission(fromHistogram, expectedIntervalBetweenValueSamples) {
    const iterator = new RecordedValuesIterator(fromHistogram.integerValuesHistogram);
    while (iterator.hasNext()) {
      const value = iterator.next();
      this.recordValueWithCountAndExpectedInterval(
        Number(value.valueIteratedTo) * this.getIntegerToDoubleValueConversionRatio(),
        value.countAtValueIteratedTo, expectedIntervalBetweenValueSamples,
      );
    }
  }

  subtract(otherHistogram) {
    const arrayLength = otherHistogram.integerValuesHistogram.countsArrayLength;
    const otherIntegerHistogram = otherHistogram.integerValuesHistogram;
    for (let index = 0; index < arrayLength; index++) {
      const otherCount = otherIntegerHistogram.getCountAtIndex(index);
      if (otherCount > 0) {
        const otherValue = Number(otherIntegerHistogram.valueFromIndex(index))
          * otherHistogram.getIntegerToDoubleValueConversionRatio();
        if (this.getCountAtValue(otherValue) < otherCount) {
          throw illegalArgumentException(`otherHistogram count (${otherCount}) at value `
            + `${otherValue} is larger than this one's (${this.getCountAtValue(otherValue)})`);
        }
        this.recordValueWithCount(otherValue, -otherCount);
      }
    }
  }

  //
  // Data access
  //

  getTotalCount() {
    return this.integerValuesHistogram.getTotalCount();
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

  getMinValue() {
    return Number(this.integerValuesHistogram.getMinValue())
      * this.getIntegerToDoubleValueConversionRatio();
  }

  getMaxValue() {
    return Number(this.integerValuesHistogram.getMaxValue())
      * this.getIntegerToDoubleValueConversionRatio();
  }

  getMaxValueAsDouble() {
    return this.getMaxValue();
  }

  getMean() {
    return this.integerValuesHistogram.getMean() * this.getIntegerToDoubleValueConversionRatio();
  }

  getValueAtPercentile(percentile) {
    return Number(this.integerValuesHistogram.getValueAtPercentile(percentile))
      * this.getIntegerToDoubleValueConversionRatio();
  }

  getCountAtValue(value) {
    return this.integerValuesHistogram.getCountAtValue(
      doubleToLong(value * this.getDoubleToIntegerValueConversionRatio()),
    );
  }

  getNeededByteBufferCapacity() {
    return this.integerValuesHistogram.getNeededByteBufferCapacity();
  }

  outputPercentileDistribution(printStream, percentileTicksPerHalfDistance,
    outputValueUnitScalingRatio, useCsvFormat = false) {
    this.integerValuesHistogram.outputPercentileDistribution(printStream,
      percentileTicksPerHalfDistance,
      outputValueUnitScalingRatio / this.getIntegerToDoubleValueConversionRatio(),
      useCsvFormat);
  }

  //
  // Encoding and decoding
  //

  encodeIntoCompressedByteBuffer(targetBuffer, compressionLevel) {
    targetBuffer.putInt(DHIST_COMPRESSED_ENCODING_COOKIE);
    targetBuffer.putInt(this.getNumberOfSignificantValueDigits());
    targetBuffer.putLong(this.configuredHighestToLowestValueRatio);
    return this.integerValuesHistogram.encodeIntoCompressedByteBuffer(targetBuffer,
      compressionLevel) + 16;
  }

  static isDoubleHistogramCookie(cookie) {
    return cookie === DHIST_COMPRESSED_ENCODING_COOKIE || cookie === DHIST_ENCODING_COOKIE;
  }

  static constructHistogramFromBuffer(cookie, buffer, minBarForHighestToLowestValueRatio) {
    const numberOfSignificantValueDigits = buffer.getInt();
    const configuredHighestToLowestValueRatio = buffer.getLong();
    let valuesHistogram;
    if (cookie === DHIST_ENCODING_COOKIE) {
      valuesHistogram = Histogram.decodeFromByteBuffer(buffer,
        minBarForHighestToLowestValueRatio);
    } else if (cookie === DHIST_COMPRESSED_ENCODING_COOKIE) {
      valuesHistogram = Histogram.decodeFromCompressedByteBuffer(buffer,
        minBarForHighestToLowestValueRatio);
    } else {
      throw illegalArgumentException('The buffer does not contain a DoubleHistogram');
    }
    let histogram;
    try {
      histogram = new DoubleHistogram(configuredHighestToLowestValueRatio,
        numberOfSignificantValueDigits, valuesHistogram);
    } catch (error) {
      // The original constructs the histogram reflectively and reports any
      // constructor failure as this IllegalStateException. The class name is the
      // relocated one of the jHiccup distribution.
      throw illegalStateException('Unable to construct DoubleHistogram of type class '
        + 'org.jhiccup.internal.hdrhistogram.DoubleHistogram');
    }
    histogram.setAutoResize(true);
    return histogram;
  }

  static decodeFromCompressedByteBuffer(buffer, minBarForHighestToLowestValueRatio) {
    const cookie = buffer.getInt();
    if (cookie !== DHIST_COMPRESSED_ENCODING_COOKIE) {
      throw illegalArgumentException(
        'The buffer does not contain a compressed DoubleHistogram',
      );
    }
    return DoubleHistogram.constructHistogramFromBuffer(cookie, buffer,
      minBarForHighestToLowestValueRatio);
  }
}

function deriveInternalHighestToLowestValueRatio(externalHighestToLowestValueRatio) {
  return toLong(1n << BigInt(
    findContainingBinaryOrderOfMagnitudeLong(externalHighestToLowestValueRatio) + 1,
  ));
}

function deriveIntegerValueRange(externalHighestToLowestValueRatio,
  numberOfSignificantValueDigits) {
  const internalHighestToLowestValueRatio = deriveInternalHighestToLowestValueRatio(
    externalHighestToLowestValueRatio,
  );
  const lowestTrackingIntegerValue = BigInt(
    numberOfSubbuckets(numberOfSignificantValueDigits) / 2,
  );
  return toLong(lowestTrackingIntegerValue * internalHighestToLowestValueRatio);
}

/** AbstractHistogram.numberOfSubbuckets(int) */
function numberOfSubbuckets(numberOfSignificantValueDigits) {
  const largestValueWithSingleUnitResolution = 2
    * Math.trunc(Math.pow(10, numberOfSignificantValueDigits));
  const subBucketCountMagnitude = Math.ceil(
    Math.log(largestValueWithSingleUnitResolution) / Math.log(2),
  );
  return Math.trunc(Math.pow(2, subBucketCountMagnitude));
}

module.exports = { DoubleHistogram };
