'use strict';

// Ports of AbstractHistogramIterator and the two iterators the log processor
// and the percentile output rely on.

const { noSuchElementException } = require('../java/throwable');
const { toLong, doubleToLong } = require('../java/lang');

class HistogramIterationValue {
  constructor() {
    this.reset();
  }

  reset() {
    this.valueIteratedTo = 0n;
    this.valueIteratedFrom = 0n;
    this.countAtValueIteratedTo = 0;
    this.countAddedInThisIterationStep = 0;
    this.totalCountToThisValue = 0;
    this.totalValueToThisValue = 0n;
    this.percentile = 0.0;
    this.percentileLevelIteratedTo = 0.0;
  }

  set(valueIteratedTo, valueIteratedFrom, countAtValueIteratedTo, countInThisIterationStep,
    totalCountToThisValue, totalValueToThisValue, percentile, percentileLevelIteratedTo) {
    this.valueIteratedTo = valueIteratedTo;
    this.valueIteratedFrom = valueIteratedFrom;
    this.countAtValueIteratedTo = countAtValueIteratedTo;
    this.countAddedInThisIterationStep = countInThisIterationStep;
    this.totalCountToThisValue = totalCountToThisValue;
    this.totalValueToThisValue = totalValueToThisValue;
    this.percentile = percentile;
    this.percentileLevelIteratedTo = percentileLevelIteratedTo;
  }
}

class AbstractHistogramIterator {
  resetIterator(histogram) {
    this.histogram = histogram;
    this.arrayTotalCount = histogram.getTotalCount();
    this.currentIndex = 0;
    this.currentValueAtIndex = 0n;
    this.nextValueAtIndex = 1n << BigInt(histogram.unitMagnitude);
    this.prevValueIteratedTo = 0n;
    this.totalCountToPrevIndex = 0;
    this.totalCountToCurrentIndex = 0;
    this.totalValueToCurrentIndex = 0n;
    this.countAtThisValue = 0;
    this.freshSubBucket = true;
    if (this.currentIterationValue === undefined) {
      this.currentIterationValue = new HistogramIterationValue();
    }
    this.currentIterationValue.reset();
  }

  hasNext() {
    return this.totalCountToCurrentIndex < this.arrayTotalCount;
  }

  next() {
    while (!this.exhaustedSubBuckets()) {
      this.countAtThisValue = this.histogram.getCountAtIndex(this.currentIndex);
      if (this.freshSubBucket) { // Don't add unless we've incremented since last bucket...
        this.totalCountToCurrentIndex += this.countAtThisValue;
        if (this.countAtThisValue !== 0) {
          this.totalValueToCurrentIndex = toLong(this.totalValueToCurrentIndex
            + BigInt(Math.trunc(this.countAtThisValue))
            * this.histogram.highestEquivalentValue(this.currentValueAtIndex));
        }
        this.freshSubBucket = false;
      }
      if (this.reachedIterationLevel()) {
        const valueIteratedTo = this.getValueIteratedTo();
        this.currentIterationValue.set(valueIteratedTo, this.prevValueIteratedTo,
          this.countAtThisValue, this.totalCountToCurrentIndex - this.totalCountToPrevIndex,
          this.totalCountToCurrentIndex, this.totalValueToCurrentIndex,
          (100.0 * this.totalCountToCurrentIndex) / this.arrayTotalCount,
          this.getPercentileIteratedTo());
        this.prevValueIteratedTo = valueIteratedTo;
        this.totalCountToPrevIndex = this.totalCountToCurrentIndex;
        this.incrementIterationLevel();
        return this.currentIterationValue;
      }
      this.incrementSubBucket();
    }
    throw noSuchElementException();
  }

  getPercentileIteratedTo() {
    return (100.0 * this.totalCountToCurrentIndex) / this.arrayTotalCount;
  }

  getValueIteratedTo() {
    return this.histogram.highestEquivalentValue(this.currentValueAtIndex);
  }

  exhaustedSubBuckets() {
    return this.currentIndex >= this.histogram.countsArrayLength;
  }

  incrementSubBucket() {
    this.freshSubBucket = true;
    this.currentIndex++;
    this.currentValueAtIndex = this.histogram.valueFromIndex(this.currentIndex);
    this.nextValueAtIndex = this.histogram.valueFromIndex(this.currentIndex + 1);
  }
}

class PercentileIterator extends AbstractHistogramIterator {
  constructor(histogram, percentileTicksPerHalfDistance) {
    super();
    this.reset(percentileTicksPerHalfDistance, histogram);
  }

  reset(percentileTicksPerHalfDistance, histogram = this.histogram) {
    this.resetIterator(histogram);
    this.percentileTicksPerHalfDistance = percentileTicksPerHalfDistance;
    this.percentileLevelToIterateTo = 0.0;
    this.percentileLevelToIterateFrom = 0.0;
    this.reachedLastRecordedValue = false;
  }

  hasNext() {
    if (super.hasNext()) {
      return true;
    }
    if (!this.reachedLastRecordedValue && this.arrayTotalCount > 0) {
      this.percentileLevelToIterateTo = 100.0;
      this.reachedLastRecordedValue = true;
      return true;
    }
    return false;
  }

  incrementIterationLevel() {
    this.percentileLevelToIterateFrom = this.percentileLevelToIterateTo;
    // Computed with the long overflow behaviour of the original, which turns
    // the step at the 100% level into an infinite one.
    const halfDistance = doubleToLong(
      Math.log(100.0 / (100.0 - this.percentileLevelToIterateTo)) / Math.log(2),
    );
    const reportingTicks = toLong(BigInt(this.percentileTicksPerHalfDistance)
      * doubleToLong(Math.pow(2, Number(toLong(halfDistance + 1n)))));
    this.percentileLevelToIterateTo += 100.0 / Number(reportingTicks);
  }

  reachedIterationLevel() {
    if (this.countAtThisValue === 0) {
      return false;
    }
    const currentPercentile = (100.0 * this.totalCountToCurrentIndex) / this.arrayTotalCount;
    return currentPercentile >= this.percentileLevelToIterateTo;
  }

  getPercentileIteratedTo() {
    return this.percentileLevelToIterateTo;
  }
}

class RecordedValuesIterator extends AbstractHistogramIterator {
  constructor(histogram) {
    super();
    this.reset(histogram);
  }

  reset(histogram = this.histogram) {
    this.resetIterator(histogram);
    this.visitedIndex = -1;
  }

  incrementIterationLevel() {
    this.visitedIndex = this.currentIndex;
  }

  reachedIterationLevel() {
    const currentCount = this.histogram.getCountAtIndex(this.currentIndex);
    return currentCount !== 0 && this.visitedIndex !== this.currentIndex;
  }
}

module.exports = { HistogramIterationValue, PercentileIterator, RecordedValuesIterator };
