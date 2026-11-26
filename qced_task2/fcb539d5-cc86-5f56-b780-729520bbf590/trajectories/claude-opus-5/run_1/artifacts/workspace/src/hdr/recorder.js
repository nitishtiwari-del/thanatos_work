/**
 * Port of HdrHistogram 2.1.12's `SingleWriterRecorder`. The phaser that
 * coordinates the recording and sampling threads in Java is unnecessary on
 * Node's single thread, so only the histogram swapping remains.
 */

import { Histogram } from './histogram.js';

class SingleWriterRecorder {
  constructor(lowestDiscernibleValue, highestTrackableValue, numberOfSignificantValueDigits) {
    this.activeHistogram = new Histogram(
      lowestDiscernibleValue,
      highestTrackableValue,
      numberOfSignificantValueDigits,
    );
    this.inactiveHistogram = null;
    this.activeHistogram.setStartTimeStamp(Date.now());
  }

  recordValue(value) {
    this.activeHistogram.recordValue(value);
  }

  recordValueWithCount(value, count) {
    this.activeHistogram.recordValueWithCount(value, count);
  }

  recordValueWithExpectedInterval(value, expectedIntervalBetweenValueSamples) {
    this.activeHistogram.recordValueWithExpectedInterval(
      value,
      expectedIntervalBetweenValueSamples,
    );
  }

  getIntervalHistogram(histogramToRecycle = null) {
    this.inactiveHistogram = histogramToRecycle;
    this.#performIntervalSample();
    const sampledHistogram = this.inactiveHistogram;
    this.inactiveHistogram = null;
    return sampledHistogram;
  }

  reset() {
    this.#performIntervalSample();
    this.#performIntervalSample();
  }

  #performIntervalSample() {
    if (this.inactiveHistogram === null) {
      this.inactiveHistogram = Histogram.like(this.activeHistogram);
    }
    this.inactiveHistogram.reset();
    const temp = this.inactiveHistogram;
    this.inactiveHistogram = this.activeHistogram;
    this.activeHistogram = temp;
    const now = Date.now();
    this.activeHistogram.setStartTimeStamp(now);
    this.inactiveHistogram.setEndTimeStamp(now);
  }
}

export { SingleWriterRecorder };
