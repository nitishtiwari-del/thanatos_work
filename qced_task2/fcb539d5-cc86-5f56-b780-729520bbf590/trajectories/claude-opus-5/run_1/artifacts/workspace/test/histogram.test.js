/** Tests for the ported HdrHistogram encoding, decoding and reporting. */

import assert from 'node:assert/strict';
import { test, describe } from 'node:test';
import zlib from 'node:zlib';

import { ByteBuffer } from '../src/java/bytebuffer.js';
import { printBase64Binary } from '../src/java/base64.js';
import { Histogram } from '../src/hdr/histogram.js';
import { DoubleHistogram } from '../src/hdr/double-histogram.js';
import { HistogramLogReader } from '../src/hdr/log-reader.js';

const V0_ENCODING_COOKIE_BASE = 0x1c849308;
const V0_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849309;
const V1_ENCODING_COOKIE_BASE = 0x1c849301;
const V1_COMPRESSED_ENCODING_COOKIE_BASE = 0x1c849302;

function filledHistogram() {
  const histogram = new Histogram(1, 3600000000000, 3);
  for (let value = 1; value <= 1000; value++) histogram.recordValue(value * 1000);
  return histogram;
}

/** Encodes a histogram's counts in the pre-V2 fixed word size payload forms. */
function legacyCompressedPayload(histogram, version, wordSizeInBytes) {
  const relevantLength = histogram.countsArrayIndex(histogram.getMaxValue()) + 1;
  const payload = ByteBuffer.allocate(relevantLength * wordSizeInBytes);
  for (let i = 0; i < relevantLength; i++) {
    const count = histogram.getCountAtIndex(i);
    if (wordSizeInBytes === 2) {
      payload.put(count >> 8);
      payload.put(count);
    } else if (wordSizeInBytes === 4) {
      payload.putInt(count);
    } else {
      payload.putLong(count);
    }
  }
  const headerSize = version === 0 ? 32 : 40;
  const header = ByteBuffer.allocate(headerSize);
  if (version === 0) {
    header.putInt(V0_ENCODING_COOKIE_BASE | (wordSizeInBytes << 4));
    header.putInt(histogram.numberOfSignificantValueDigits);
    header.putLong(histogram.lowestDiscernibleValue);
    header.putLong(histogram.highestTrackableValue);
    header.putLong(histogram.getTotalCount());
  } else {
    header.putInt(V1_ENCODING_COOKIE_BASE | (wordSizeInBytes << 4));
    header.putInt(payload.capacity);
    header.putInt(0);
    header.putInt(histogram.numberOfSignificantValueDigits);
    header.putLong(histogram.lowestDiscernibleValue);
    header.putLong(histogram.highestTrackableValue);
    header.putDouble(1.0);
  }
  const compressed = zlib.deflateSync(Buffer.concat([header.array, payload.array]), { level: 9 });
  const result = ByteBuffer.allocate(8 + compressed.length);
  result.putInt(
    (version === 0 ? V0_COMPRESSED_ENCODING_COOKIE_BASE : V1_COMPRESSED_ENCODING_COOKIE_BASE) |
      (wordSizeInBytes << 4),
  );
  result.putInt(compressed.length);
  result.array.set(compressed, 8);
  return printBase64Binary(result.array);
}

function logWith(payload) {
  return (
    '#[Histogram log format version 1.3]\n' +
    '#[StartTime: 1500000000.000 (seconds since epoch), x]\n' +
    '"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"\n' +
    `0.000,1.000,1.000,${payload}\n`
  );
}

function readSingleHistogram(text) {
  return new HistogramLogReader(text).nextIntervalHistogram(0.0, Number.MAX_VALUE);
}

describe('Histogram', () => {
  test('records with the configured precision', () => {
    const histogram = filledHistogram();
    assert.equal(histogram.getTotalCount(), 1000);
    assert.equal(histogram.getValueAtPercentile(50.0), 500223);
    assert.equal(histogram.getMaxValue(), 1000447);
  });

  test('reports a percentile distribution in the HdrHistogram layout', () => {
    const lines = [];
    const histogram = new Histogram(1, 1000, 2);
    for (let value = 1; value <= 10; value++) histogram.recordValue(value);
    histogram.outputPercentileDistribution({ print: (text) => lines.push(text) }, 5, 1.0, false);
    const output = lines.join('');
    assert.ok(output.startsWith('       Value     Percentile TotalCount 1/(1-Percentile)\n\n'));
    assert.ok(output.includes('       10.00 1.000000000000         10\n'));
    assert.ok(output.includes('#[Mean    =         5.50, StdDeviation   =         2.87]\n'));
    assert.ok(output.includes('#[Max     =        10.00, Total count    =           10]\n'));
    assert.ok(output.includes('#[Buckets =            3, SubBuckets     =          256]\n'));
  });

  test('round trips through the V2 compressed encoding', () => {
    const histogram = filledHistogram();
    const decoded = readSingleHistogram(logWith(histogram.toBase64CompressedString(9)));
    assert.equal(decoded.getTotalCount(), histogram.getTotalCount());
    assert.equal(decoded.getMaxValue(), histogram.getMaxValue());
    assert.equal(decoded.getValueAtPercentile(99.9), histogram.getValueAtPercentile(99.9));
  });

  test('decodes the V1 payloads of every word size', () => {
    const histogram = filledHistogram();
    for (const wordSizeInBytes of [2, 4, 8]) {
      const decoded = readSingleHistogram(
        logWith(legacyCompressedPayload(histogram, 1, wordSizeInBytes)),
      );
      assert.equal(decoded.getTotalCount(), histogram.getTotalCount(), `word size ${wordSizeInBytes}`);
      assert.equal(decoded.getMaxValue(), histogram.getMaxValue(), `word size ${wordSizeInBytes}`);
    }
  });

  test('decodes V0 payloads of the long word size', () => {
    const histogram = filledHistogram();
    const decoded = readSingleHistogram(logWith(legacyCompressedPayload(histogram, 0, 8)));
    assert.equal(decoded.getTotalCount(), histogram.getTotalCount());
    assert.equal(decoded.getMaxValue(), histogram.getMaxValue());
  });

  test('rejects a payload without a valid cookie', () => {
    assert.throws(
      () => readSingleHistogram(logWith('AAAAAAAAAAAAAAAA')),
      (e) => e.toString().includes('does not contain a compressed Histogram'),
    );
  });
});

describe('DoubleHistogram', () => {
  test('round trips through its compressed encoding', () => {
    const histogram = DoubleHistogram.withSignificantDigits(3);
    for (let value = 1; value <= 100; value++) histogram.recordValue(value * 1.5);
    const decoded = readSingleHistogram(logWith(histogram.toBase64CompressedString(9)));
    assert.ok(decoded instanceof DoubleHistogram);
    assert.equal(decoded.getTotalCount(), 100);
    assert.equal(decoded.getValueAtPercentile(50.0), histogram.getValueAtPercentile(50.0));
    assert.equal(decoded.getMaxValue(), histogram.getMaxValue());
  });
});
