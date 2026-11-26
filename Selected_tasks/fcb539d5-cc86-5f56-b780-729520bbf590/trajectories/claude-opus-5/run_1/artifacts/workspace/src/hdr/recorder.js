'use strict';

// A port of HdrHistogram 2.1.12's SingleWriterRecorder. The phaser based
// coordination of the original is not needed here: a Node.js process records
// and samples from the same thread.

const { Histogram } = require('./histogram');

class SingleWriterRecorder {
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    this.activeHistogram = new Histogram(lowestDiscernibleValue, highestTrackableValue,
      numberOfSignificantValueDigits);
    this.inactiveHistogram = null;
    this.activeHistogram.setStartTimeStamp(BigInt(Date.now()));
  }

  recordValue(value) {
    this.activeHistogram.recordValue(value);
  }

  recordValueWithCount(value, count) {
    this.activeHistogram.recordValueWithCount(value, count);
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.activeHistogram.recordValueWithExpectedInterval(value,
      expectedIntervalBetweenValueSamples);
  }

  getIntervalHistogram(histogramToRecycle = null) {
    this.inactiveHistogram = histogramToRecycle;
    this.performIntervalSample();
    const sampledHistogram = this.inactiveHistogram;
    this.inactiveHistogram = null;
    return sampledHistogram;
  }

  getIntervalHistogramInto(targetHistogram) {
    this.performIntervalSample();
    this.inactiveHistogram.copyInto(targetHistogram);
  }

  reset() {
    // The currently inactive histogram is reset on each flip, so flipping twice
    // resets both.
    this.performIntervalSample();
    this.performIntervalSample();
  }

  performIntervalSample() {
    if (this.inactiveHistogram === null) {
      this.inactiveHistogram = Histogram.like(this.activeHistogram);
    }
    this.inactiveHistogram.reset();
    const temporaryHistogram = this.inactiveHistogram;
    this.inactiveHistogram = this.activeHistogram;
    this.activeHistogram = temporaryHistogram;
    const now = BigInt(Date.now());
    this.activeHistogram.setStartTimeStamp(now);
    this.inactiveHistogram.setEndTimeStamp(now);
  }
}

module.exports = { SingleWriterRecorder };
