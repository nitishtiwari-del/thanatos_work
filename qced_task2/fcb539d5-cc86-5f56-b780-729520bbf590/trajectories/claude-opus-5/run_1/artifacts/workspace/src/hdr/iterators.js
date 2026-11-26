/**
 * Port of HdrHistogram 2.1.12's histogram iterators. Values and counts are
 * held in Numbers, which represent every `long` the histograms in a jHiccup
 * log can hold exactly.
 */

import {
  ConcurrentModificationException,
  NoSuchElementException,
} from '../java/exceptions.js';

class HistogramIterationValue {
  constructor() {
    this.reset();
  }

  reset() {
    this.valueIteratedTo = 0;
    this.valueIteratedFrom = 0;
    this.countAtValueIteratedTo = 0;
    this.countAddedInThisIterationStep = 0;
    this.totalCountToThisValue = 0;
    this.totalValueToThisValue = 0;
    this.percentile = 0.0;
    this.percentileLevelIteratedTo = 0.0;
  }

  set(
    valueIteratedTo,
    valueIteratedFrom,
    countAtValueIteratedTo,
    countInThisIterationStep,
    totalCountToThisValue,
    totalValueToThisValue,
    percentile,
    percentileLevelIteratedTo,
    integerToDoubleValueConversionRatio,
  ) {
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
}

class AbstractHistogramIterator {
  resetIterator(histogram) {
    this.histogram = histogram;
    this.arrayTotalCount = histogram.getTotalCount();
    this.integerToDoubleValueConversionRatio = histogram.integerToDoubleValueConversionRatio;
    this.currentIndex = 0;
    this.currentValueAtIndex = 0;
    this.nextValueAtIndex = 2 ** histogram.unitMagnitude;
    this.prevValueIteratedTo = 0;
    this.totalCountToPrevIndex = 0;
    this.totalCountToCurrentIndex = 0;
    this.totalValueToCurrentIndex = 0;
    this.countAtThisValue = 0;
    this.freshSubBucket = true;
    if (this.currentIterationValue === undefined) {
      this.currentIterationValue = new HistogramIterationValue();
    } else {
      this.currentIterationValue.reset();
    }
  }

  hasNext() {
    if (this.histogram.getTotalCount() !== this.arrayTotalCount) {
      throw new ConcurrentModificationException();
    }
    return this.totalCountToCurrentIndex < this.arrayTotalCount;
  }

  next() {
    while (!this.#exhaustedSubBuckets()) {
      this.countAtThisValue = this.histogram.getCountAtIndex(this.currentIndex);
      if (this.freshSubBucket) {
        this.totalCountToCurrentIndex += this.countAtThisValue;
        this.totalValueToCurrentIndex +=
          this.countAtThisValue * this.histogram.highestEquivalentValue(this.currentValueAtIndex);
        this.freshSubBucket = false;
      }
      if (this.reachedIterationLevel()) {
        const valueIteratedTo = this.getValueIteratedTo();
        this.currentIterationValue.set(
          valueIteratedTo,
          this.prevValueIteratedTo,
          this.countAtThisValue,
          this.totalCountToCurrentIndex - this.totalCountToPrevIndex,
          this.totalCountToCurrentIndex,
          this.totalValueToCurrentIndex,
          (100.0 * this.totalCountToCurrentIndex) / this.arrayTotalCount,
          this.getPercentileIteratedTo(),
          this.integerToDoubleValueConversionRatio,
        );
        this.prevValueIteratedTo = valueIteratedTo;
        this.totalCountToPrevIndex = this.totalCountToCurrentIndex;
        this.incrementIterationLevel();
        if (this.histogram.getTotalCount() !== this.arrayTotalCount) {
          throw new ConcurrentModificationException();
        }
        return this.currentIterationValue;
      }
      this.incrementSubBucket();
    }
    if (
      this.histogram.getTotalCount() !== this.arrayTotalCount ||
      this.totalCountToCurrentIndex > this.arrayTotalCount
    ) {
      throw new ConcurrentModificationException();
    }
    throw new NoSuchElementException();
  }

  getPercentileIteratedTo() {
    return (100.0 * this.totalCountToCurrentIndex) / this.arrayTotalCount;
  }

  getValueIteratedTo() {
    return this.histogram.highestEquivalentValue(this.currentValueAtIndex);
  }

  #exhaustedSubBuckets() {
    return this.currentIndex >= this.histogram.countsArrayLength;
  }

  incrementSubBucket() {
    this.freshSubBucket = true;
    this.currentIndex++;
    this.currentValueAtIndex = this.histogram.valueFromIndex(this.currentIndex);
    this.nextValueAtIndex = this.histogram.valueFromIndex(this.currentIndex + 1);
  }

  *[Symbol.iterator]() {
    while (this.hasNext()) yield this.next();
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
    if (super.hasNext()) return true;
    if (!this.reachedLastRecordedValue && this.arrayTotalCount > 0) {
      this.percentileLevelToIterateTo = 100.0;
      this.reachedLastRecordedValue = true;
      return true;
    }
    return false;
  }

  incrementIterationLevel() {
    this.percentileLevelToIterateFrom = this.percentileLevelToIterateTo;
    const percentileReportingTicks =
      this.percentileTicksPerHalfDistance *
      2 **
        (Math.trunc(
          Math.log(100.0 / (100.0 - this.percentileLevelToIterateTo)) / Math.log(2),
        ) +
          1);
    this.percentileLevelToIterateTo += 100.0 / percentileReportingTicks;
  }

  reachedIterationLevel() {
    if (this.countAtThisValue === 0) return false;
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

export {
  HistogramIterationValue,
  AbstractHistogramIterator,
  PercentileIterator,
  RecordedValuesIterator,
};
