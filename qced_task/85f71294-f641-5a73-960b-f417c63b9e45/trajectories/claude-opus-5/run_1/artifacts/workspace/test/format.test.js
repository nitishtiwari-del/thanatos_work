/* Number formatting, the result line in every base and the help text. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { MathError, displayF64, formatFixed } from '../src/index.js';
import { format } from '../src/fmt.js';
import { failure } from './helpers.js';

const MAX_DIGITS = `17976931348623157${'0'.repeat(292)}`;

const HELP_TEXT = [
  'Constants',
  '       e      pi',
  '',
  'Functions',
  '     abs    acos    acot    acsc    asec    asin    atan    ceil     cos',
  '    cosh     cot     csc     deg     exp    exp2   floor      ln     log',
  '   log10    log2   nroot     rad   round     sec     sin    sinh    sqrt',
  '     tan    tanh',
  '',
  'Operators',
  '! % * + - / ^',
  '',
].join('\n');

test('formatFixed writes the exact decimal value', () => {
  assert.equal(formatFixed(0.1, 20), '0.10000000000000000555');
  assert.equal(formatFixed(0.5, 10), '0.5000000000');
  assert.equal(formatFixed(1 / 3, 10), '0.3333333333');
  assert.equal(formatFixed(2, 1), '2.0');
  assert.equal(formatFixed(1e21, 2), '1000000000000000000000.00');
  assert.equal(formatFixed(51090942171709440000, 1), '51090942171709440000.0');
  assert.equal(formatFixed(1 / 3, 20), '0.33333333333333331483');
  assert.equal(formatFixed(Math.pow(2, -10), 15), '0.000976562500000');
  const largest = formatFixed(Number.MAX_VALUE, 1);
  assert.equal(largest.length, 311, 'every digit of the double is written');
  assert.ok(largest.startsWith('17976931348623157081'), largest.slice(0, 30));
  assert.ok(largest.endsWith('24858368.0'), largest.slice(-20));
});

test('formatFixed rounds half to even on the exact value', () => {
  assert.equal(formatFixed(0.5, 0), '0');
  assert.equal(formatFixed(1.5, 0), '2');
  assert.equal(formatFixed(2.5, 0), '2');
  assert.equal(formatFixed(3.5, 0), '4');
  assert.equal(formatFixed(0.125, 2), '0.12');
  assert.equal(formatFixed(0.375, 2), '0.38');
  assert.equal(formatFixed(0.015, 2), '0.01');
  assert.equal(formatFixed(0.025, 2), '0.03');
  assert.equal(formatFixed(0.005, 2), '0.01');
});

test('formatFixed keeps the sign of a negative zero', () => {
  assert.equal(formatFixed(-0, 2), '-0.00');
  assert.equal(formatFixed(-0.0001, 2), '-0.00');
  assert.equal(formatFixed(-1.5, 1), '-1.5');
});

test('displayF64 writes the shortest decimal without an exponent', () => {
  assert.equal(displayF64(0), '0');
  assert.equal(displayF64(-0), '-0');
  assert.equal(displayF64(7), '7');
  assert.equal(displayF64(12345.5), '12345.5');
  assert.equal(displayF64(0.1), '0.1');
  assert.equal(displayF64(1 / 3), '0.3333333333333333');
  assert.equal(displayF64(-2.5), '-2.5');
  assert.equal(displayF64(1e21), `1${'0'.repeat(21)}`);
  assert.equal(displayF64(1e-10), '0.0000000001');
  assert.equal(displayF64(5e-324), `0.${'0'.repeat(323)}5`);
  assert.equal(displayF64(Number.MAX_VALUE), MAX_DIGITS);
  assert.equal(displayF64(51090942171709440000), '51090942171709440000');
});

test('displayF64 of the values that are not numbers', () => {
  assert.equal(displayF64(Infinity), 'inf');
  assert.equal(displayF64(-Infinity), '-inf');
  assert.equal(displayF64(NaN), 'NaN');
});

test('a result that is not finite', () => {
  assert.equal(format(10, 10, Infinity), 'inf');
  assert.equal(format(10, 10, -Infinity), '-inf');
  assert.equal(format(10, 10, NaN), 'nan');
  assert.equal(format(16, 10, Infinity), 'inf');
  assert.equal(format(2, 4, NaN), 'nan');
});

test('base ten groups the digits in threes', () => {
  assert.equal(format(10, 10, 2), '2.0000000000');
  assert.equal(format(10, 2, 0), '0.00');
  assert.equal(format(10, 1, 100), '100.0');
  assert.equal(format(10, 1, 1000), '1,000.0');
  assert.equal(format(10, 10, 1234567.5), '1,234,567.5000000000');
  assert.equal(format(10, 2, 1000000), '1,000,000.00');
  assert.equal(format(10, 2, -1234.5), '-1,234.50');
  assert.equal(format(10, 2, -0.0001), '-0.00');
  assert.equal(format(10, 1, Number.MAX_VALUE).slice(0, 22), '179,769,313,486,231,57');
  assert.equal(format(10, 4, 0.5), '0.5000');
});

test('the other bases pad the digits and keep the commas', () => {
  assert.equal(format(16, 10, 255), ' ,   ,   , FF.0');
  assert.equal(format(2, 10, 5), ' ,   ,   ,101.0');
  assert.equal(format(16, 10, -255.5), ' ,   ,   ,-FF.8');
  assert.equal(format(8, 10, 8), ' ,   ,   , 10.0');
  assert.equal(format(36, 2, 35), ' ,   ,   ,  Z.0');
  assert.equal(format(2, 4, 0.5), ' ,   ,   ,  0.1');
  assert.equal(format(2, 2, 2.75), ' ,   ,   , 10.11');
  assert.equal(format(16, 3, 4095), ' ,   ,   ,FFF.0');
  assert.equal(format(16, 4, 1048576), ' ,   ,100,000.0');
});

test('base one can only show values below one', () => {
  assert.equal(format(1, 10, 0.5), ' ,   ,   ,  0.0000000000');
  assert.equal(format(1, 4, -0.5), ' ,   ,   , -0.0000');
  assert.equal(format(1, 10, 0), ' ,   ,   ,  0.0');
  for (const value of [1, -1, 2, 1.5, 1000]) {
    assert.throws(
      () => format(1, 10, value),
      (error) => {
        assert.equal(error.kind, 'Math');
        assert.equal(error.mathError, MathError.UnknownBase);
        assert.equal(String(error), 'Base too large! Accepted ranges: 0 - 36');
        return true;
      },
      `base one cannot show ${value}`,
    );
  }
});

test('the base one limit uses the rounded value', () => {
  assert.equal(format(1, 4, 0.999), ' ,   ,   ,  0.0000');
  assert.throws(() => format(1, 2, 0.999), (error) => error.mathError === MathError.UnknownBase);
  assert.equal(format(1, 2, 0.994), ' ,   ,   ,  0.00');
});

test('the help text lists the names in order', () => {
  const error = failure('help', 0);
  assert.equal(error.kind, 'Help');
  assert.equal(String(error), HELP_TEXT);
});
