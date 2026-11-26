'use strict';

// Tests for the behaviour this port has to reproduce exactly: Java number
// printing and parsing, Scanner tokenizing, histogram encoding and the log
// file text of the meter.

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');

const { doubleToString, parseDouble, parseLong } = require('../src/java/lang');
const { format } = require('../src/java/format');
const { dateToString } = require('../src/java/time');
const { Scanner, LOG_DELIMITER } = require('../src/java/scanner');
const { Histogram } = require('../src/hdr/histogram');
const { ByteBuffer } = require('../src/hdr/bytebuffer');
const { printBase64Binary, parseBase64Binary } = require('../src/hdr/encoding');
const { HiccupMeterConfiguration } = require('../src/index');

const METER = path.join(__dirname, '..', 'bin', 'jhiccup-meter.js');
const PROCESSOR = path.join(__dirname, '..', 'bin', 'jhiccup-log-processor.js');

test('Double.toString layout', () => {
  assert.strictEqual(doubleToString(1.0), '1.0');
  assert.strictEqual(doubleToString(0.5), '0.5');
  assert.strictEqual(doubleToString(1000000.0), '1000000.0');
  assert.strictEqual(doubleToString(1e7), '1.0E7');
  assert.strictEqual(doubleToString(0.001), '0.001');
  assert.strictEqual(doubleToString(1e-4), '1.0E-4');
  assert.strictEqual(doubleToString(-0), '-0.0');
  assert.strictEqual(doubleToString(Infinity), 'Infinity');
});

test('Double.parseDouble accepts what Java accepts', () => {
  assert.strictEqual(parseDouble(' 5 '), 5);
  assert.strictEqual(parseDouble('1d'), 1);
  assert.strictEqual(parseDouble('0x1.8p3'), 12);
  assert.strictEqual(parseDouble('1e400'), Infinity);
  assert.throws(() => parseDouble('abc'), { javaMessage: 'For input string: "abc"' });
  assert.throws(() => parseDouble('  '), { javaMessage: 'empty String' });
});

test('Long.parseLong keeps full precision', () => {
  assert.strictEqual(parseLong('9223372036854775807'), 9223372036854775807n);
  assert.throws(() => parseLong('9223372036854775808'),
    { javaMessage: 'For input string: "9223372036854775808"' });
});

test('Formatter rounds the shortest decimal representation half up', () => {
  assert.strictEqual(format('%.2f', 1.005), '1.01');
  assert.strictEqual(format('%.3f', -0.0625), '-0.063');
  assert.strictEqual(format('%12.2f|', 0.5), '        0.50|');
  assert.strictEqual(format('%.3f', Infinity), 'Infinity');
  assert.strictEqual(format('%4.3f: I:%d', 1.5, 7n), '1.500: I:7');
});

test('Date.toString uses the Java layout', () => {
  assert.match(dateToString(0), /^Thu Jan 01 00:00:00 \S+ 1970$/);
});

test('Scanner yields the tokens java.util.Scanner yields', () => {
  const scanner = new Scanner('1.5 2,,3\nx', LOG_DELIMITER);
  assert.strictEqual(scanner.nextDouble(), 1.5);
  assert.strictEqual(scanner.next(), '2');
  assert.strictEqual(scanner.next(), '');
  assert.strictEqual(scanner.next(), '3');
  assert.strictEqual(scanner.nextLine(), '');
  assert.ok(scanner.hasNextLine());
  assert.strictEqual(scanner.next(), 'x');
  assert.throws(() => scanner.nextLine(), { javaMessage: 'No line found' });
});

test('histogram payloads survive a round trip', () => {
  const histogram = new Histogram(1, 2592000000000000n, 2);
  histogram.recordValueWithExpectedInterval(5000000n, 1000000n);
  const buffer = ByteBuffer.allocate(histogram.getNeededByteBufferCapacity());
  const length = histogram.encodeIntoCompressedByteBuffer(buffer, 9);
  const text = printBase64Binary(buffer.array().subarray(0, length));
  const decoded = Histogram.decodeFromCompressedByteBuffer(
    ByteBuffer.wrap(parseBase64Binary(text)), 0,
  );
  assert.strictEqual(decoded.getTotalCount(), histogram.getTotalCount());
  assert.strictEqual(decoded.getMaxValue(), histogram.getMaxValue());
  assert.strictEqual(decoded.getMean(), histogram.getMean());
});

test('the base64 decoder is as strict as java.util.Base64', () => {
  assert.throws(() => parseBase64Binary('A'),
    { javaMessage: 'Input byte[] should at least have 2 bytes for base64 bytes' });
  assert.throws(() => parseBase64Binary('A-BC'),
    { javaMessage: 'Illegal base64 character 2d' });
});

test('an invalid command line is a configuration error', () => {
  const config = new HiccupMeterConfiguration(['-i', 'abc'], 'log');
  assert.ok(config.error);
  assert.match(config.errorMessage, /java\.lang\.NumberFormatException/);
});

test('the meter logs an input file and the processor reads it back', () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'jhiccup-test-'));
  const input = path.join(directory, 'input.txt');
  const log = path.join(directory, 'test.hlog');
  fs.writeFileSync(input, '1000 2.5\n2000 1.0\n3000 15.3\n7000 4.0\n');

  execFileSync(process.execPath, [METER, '-f', input, '-l', log, '-r', '1']);
  const lines = fs.readFileSync(log, 'utf8').split('\n');
  assert.strictEqual(lines[0], '#[Logged with jHiccup version 2.0.11-SNAPSHOT]');
  assert.strictEqual(lines[1], '#[Histogram log format version 1.3]');
  assert.match(lines[2], /^#\[Data read from input file ".*input\.txt" at .*\]$/);
  assert.strictEqual(lines[3],
    '"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"');
  assert.match(lines[4], /^0\.000,5\.000,15\.335,HIST/);
  assert.match(lines[5], /^5\.000,5\.000,4\.014,HIST/);

  const report = execFileSync(process.execPath, [PROCESSOR, '-i', log], { encoding: 'utf8' });
  assert.match(report, /#\[Max {5}= {8}15\.34, Total count {4}= {11}22\]/);

  fs.rmSync(directory, { recursive: true, force: true });
});
