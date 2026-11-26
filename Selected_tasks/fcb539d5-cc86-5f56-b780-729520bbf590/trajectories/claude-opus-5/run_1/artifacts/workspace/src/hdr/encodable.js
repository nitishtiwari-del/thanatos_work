'use strict';

// EncodableHistogram.decodeFromCompressedByteBuffer(): decodes either flavour
// of histogram, depending on the cookie the payload starts with.

const { Histogram } = require('./histogram');
const { DoubleHistogram } = require('./double-histogram');

function decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue) {
  const cookie = buffer.getIntAt(buffer.position);
  if (DoubleHistogram.isDoubleHistogramCookie(cookie)) {
    return DoubleHistogram.decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
  }
  return Histogram.decodeFromCompressedByteBuffer(buffer, minBarForHighestTrackableValue);
}

module.exports = { decodeFromCompressedByteBuffer };
