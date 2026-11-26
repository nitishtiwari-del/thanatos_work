/* The lines eva prints for a result: the exact decimal value Rust's `{:.*}`
 * gives at the requested number of decimals, the base it is written in, and the
 * help text.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  CalcError,
  MathError,
  FunctionContext,
  displayF64,
  evalExpr,
  formatFixed,
} from '../src/index.js';
import { format } from '../src/fmt.js';

test('formatFixed is the exact value of the double', () => {
  assert.equal(formatFixed(0, 2), '0.00');
  assert.equal(formatFixed(-0, 2), '-0.00');
  assert.equal(formatFixed(-0.0001, 2), '-0.00');
  assert.equal(formatFixed(1, 10), '1.0000000000');
  assert.equal(formatFixed(1.5, 10), '1.5000000000');
  assert.equal(formatFixed(1 / 3, 10), '0.3333333333');
  assert.equal(formatFixed(2 / 3, 10), '0.6666666667');
  assert.equal(formatFixed(1 / 3, 2), '0.33');
  assert.equal(formatFixed(2 / 3, 2), '0.67');
  assert.equal(formatFixed(0.1, 30), '0.100000000000000005551115123126');
  assert.equal(formatFixed(1e-7, 20), '0.00000010000000000000');
  assert.equal(formatFixed(1234567.89, 10), '1234567.8899999999');
  assert.equal(formatFixed(100, 0), '100');
  assert.equal(formatFixed(1.5, 0), '2');
  assert.equal(formatFixed(2.5, 0), '2');
  assert.equal(formatFixed(-2.5, 0), '-2');
  // Half to even on the exact value, with no decimal point at zero decimals.
  assert.equal(formatFixed(0.125, 2), '0.12');
  assert.equal(formatFixed(0.135, 2), '0.14');
  assert.equal(formatFixed(0.95, 1), '0.9');
  assert.equal(formatFixed(0.99, 1), '1.0');
  // Never in exponent form, however big or small.
  assert.equal(formatFixed(1e21, 3), '1000000000000000000000.000');
  assert.equal(formatFixed(5e-324, 2), '0.00');
  assert.equal(formatFixed(5e-324, 340).startsWith(`0.${'0'.repeat(323)}`), true);
  // The sign of a negative zero is kept.
  assert.equal(formatFixed(-0, 3), '-0.000');
  // The exact value of f64::MAX, written out in full.
  assert.equal(
    formatFixed(Number.MAX_VALUE, 0).slice(0, 17),
    '17976931348623157',
  );
  assert.equal(formatFixed(Number.MAX_VALUE, 0).length, 309);
  // Values that are not numbers.
  assert.equal(formatFixed(Infinity, 3), 'inf');
  assert.equal(formatFixed(-Infinity, 3), '-inf');
  assert.equal(formatFixed(Number.NaN, 3), 'NaN');
});

test('displayF64 is the shortest form that reads back the same', () => {
  assert.equal(displayF64(0), '0');
  assert.equal(displayF64(-0), '-0');
  assert.equal(displayF64(1), '1');
  assert.equal(displayF64(1.5), '1.5');
  assert.equal(displayF64(0.5), '0.5');
  assert.equal(displayF64(100), '100');
  assert.equal(displayF64(1e21), '1000000000000000000000');
  assert.equal(displayF64(1e-7), '0.0000001');
  assert.equal(displayF64(1e16), '10000000000000000');
  assert.equal(displayF64(9007199254740992), '9007199254740992');
  assert.equal(displayF64(0.1), '0.1');
  assert.equal(displayF64(1234567.89), '1234567.89');
  assert.equal(displayF64(Number.MAX_VALUE), '17976931348623157' + '0'.repeat(292));
  assert.equal(displayF64(5e-324), `0.${'0'.repeat(323)}5`);
  assert.equal(displayF64(Infinity), 'inf');
  assert.equal(displayF64(-Infinity), '-inf');
  assert.equal(displayF64(Number.NaN), 'NaN');
  // Reading the result back gives the same double.
  for (const value of [0.1, 1e21, 5e-324, Number.MAX_VALUE, 1234567.89, -2.5]) {
    assert.equal(Number(displayF64(value)), value);
  }
});

test('the result line in base 10', () => {
  assert.equal(format(10, 10, 2), '2.0000000000');
  assert.equal(format(10, 10, 0.5), '0.5000000000');
  assert.equal(format(10, 10, 1 / 3), '0.3333333333');
  assert.equal(format(10, 10, 1234567.89), '1,234,567.8899999999');
  assert.equal(format(10, 1, 1 / 3), '0.3');
  assert.equal(format(10, 2, -0.0001), '-0.00');
  assert.equal(format(10, 10, 1024), '1,024.0000000000');
  assert.equal(format(10, 10, 1000000), '1,000,000.0000000000');
  // A comma never follows a leading minus directly.
  assert.equal(format(10, 10, -1234567), '-1,234,567.0000000000');
});

test('the result line in other bases', () => {
  assert.equal(format(16, 10, 255), ' ,   ,   , FF.0');
  assert.equal(format(2, 10, 5), ' ,   ,   ,101.0');
  assert.equal(format(1, 10, 0.5), ' ,   ,   ,  0.0000000000');
  assert.equal(format(36, 10, 1234), ' ,   ,   , YA.0');
  assert.equal(format(8, 10, 64), ' ,   ,   ,100.0');
  assert.equal(format(2, 1, 5), ' ,   ,   ,101.0');
  // A negative number keeps its sign in front of the digits.
  assert.equal(format(16, 10, -255), ' ,   ,   ,-FF.0');
  assert.equal(format(2, 10, -5), ' ,   ,  -,101.0');
  assert.equal(format(1, 10, -0.5), ' ,   ,   , -0.0000000000');
  // The fraction is written by multiplying until it ends or the fix runs out.
  assert.equal(format(16, 4, 0.5), ' ,   ,   ,  0.8');
  assert.equal(format(16, 4, 0.25), ' ,   ,   ,  0.4');
  assert.equal(format(10, 10, 255), '255.0000000000');
  // Larger numbers are not padded into their commas.
  assert.equal(format(16, 2, 65535), ' ,   ,  F,FFF.0');
  assert.equal(format(10, 10, 1234567890123), '1,234,567,890,123.0000000000');
});

test('base 1 refuses values of one or more', () => {
  assert.throws(() => format(1, 10, 1), (error) => {
    assert.ok(error instanceof CalcError);
    assert.equal(error.kind, 'Math');
    assert.equal(error.mathError, MathError.UnknownBase);
    assert.equal(error.position, null);
    assert.equal(error.toString(), 'Base too large! Accepted ranges: 0 - 36');
    return true;
  });
  assert.throws(() => format(1, 10, -1), /Base too large/);
  assert.throws(() => format(1, 10, 100), /Base too large/);
  assert.throws(() => format(1, 10, -100), /Base too large/);
  // Smaller values are written as before.
  assert.equal(format(1, 10, 0.5), ' ,   ,   ,  0.0000000000');
  assert.equal(format(1, 10, 0.9999999999), ' ,   ,   ,  0.0000000000');
  assert.equal(format(1, 2, 0.25), ' ,   ,   ,  0.00');
  // A negative zero is smaller than one.
  assert.equal(format(1, 10, -0), ' ,   ,   , -0.0');
});

test('results that are not numbers', () => {
  assert.equal(format(10, 10, Infinity), 'inf');
  assert.equal(format(10, 10, -Infinity), '-inf');
  assert.equal(format(10, 10, Number.NaN), 'nan');
  assert.equal(format(16, 10, Infinity), 'inf');
  assert.equal(format(1, 10, Number.NaN), 'nan');
});

const helpText = [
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

test('the help text', () => {
  let help;
  assert.throws(() => evalHelp(), (error) => {
    help = error;
    return error.kind === 'Help';
  });
  assert.equal(help.toString(), helpText);
  assert.equal(help.position, null);
  assert.equal(help.details, null);
});

function evalHelp() {
  evalExpr(new FunctionContext(), 10, 'help', null);
}


