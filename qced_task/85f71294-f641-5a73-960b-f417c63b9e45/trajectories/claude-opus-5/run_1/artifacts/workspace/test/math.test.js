/* The function and constant tables, the angle units, the operator results,
 * the math errors and the rounding of a result. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { AngleUnit, MathError } from '../src/index.js';
import { evaluate, failure } from './helpers.js';

function mathError(input, prevAns = null, options = {}) {
  const error = failure(input, prevAns, options);
  assert.equal(error.kind, 'Math', `${JSON.stringify(input)} should be a math error`);
  return error.mathError;
}

const DEGREE = { angleUnit: AngleUnit.Degree };
const RADIAN = { angleUnit: AngleUnit.Radian };
const GRADIAN = { angleUnit: AngleUnit.Gradian };

test('the constants', () => {
  assert.equal(evaluate('e', 0), 2.7182818285);
  assert.equal(evaluate('pi', 0), 3.1415926536);
});

test('the one argument functions', () => {
  assert.equal(evaluate('sin(30)', 0), 0.5);
  assert.equal(evaluate('cos(60)', 0), 0.5);
  assert.equal(evaluate('tan(45)', 0), 1);
  assert.equal(evaluate('csc(30)', 0), 2);
  assert.equal(evaluate('sec(60)', 0), 2);
  assert.equal(evaluate('cot(45)', 0), 1);
  assert.equal(evaluate('sinh(0)', 0), 0);
  assert.equal(evaluate('cosh(0)', 0), 1);
  assert.equal(evaluate('tanh(0)', 0), 0);
  assert.equal(evaluate('ln(e)', 0), 1);
  assert.equal(evaluate('log2(1024)', 0), 10);
  assert.equal(evaluate('log10(1000)', 0), 3);
  assert.equal(evaluate('sqrt(16)', 0), 4);
  assert.equal(evaluate('ceil(1.2)', 0), 2);
  assert.equal(evaluate('floor(1.8)', 0), 1);
  assert.equal(evaluate('rad(180)', 0), 3.1415926536);
  assert.equal(evaluate('deg(pi)', 0), 180);
  assert.equal(evaluate('abs(-3)', 0), 3);
  assert.equal(evaluate('abs(3)', 0), 3);
  assert.equal(evaluate('asin(1)', 0), 1.5707963268);
  assert.equal(evaluate('acos(0)', 0), 1.5707963268);
  assert.equal(evaluate('atan(1)', 0), 0.7853981634);
  assert.equal(evaluate('acsc(1)', 0), 1.5707963268);
  assert.equal(evaluate('asec(1)', 0), 0);
  assert.equal(evaluate('acot(1)', 0), 0.7853981634);
  assert.equal(evaluate('exp(0)', 0), 1);
  assert.equal(evaluate('exp(3)', 0), 20.0855369232);
  assert.equal(evaluate('exp2(8)', 0), 256);
  assert.equal(evaluate('round(2.4)', 0), 2);
});

test('the two argument functions', () => {
  assert.equal(evaluate('log(8,2)', 0), 3);
  assert.equal(evaluate('log(2^16,4)', 0), 8);
  assert.equal(evaluate('nroot(27,3)', 0), 3);
  assert.equal(evaluate('nroot(16,4)', 0), 2);
});

test('degrees are the default angle unit', () => {
  assert.equal(evaluate('sin(90)', 0, DEGREE), 1);
  assert.equal(evaluate('sin(90)', 0), 1);
  assert.equal(evaluate('cos(180)', 0), -1);
  assert.equal(evaluate('tan(45)', 0), 1);
});

test('radians are used when asked for', () => {
  assert.equal(evaluate('sin(pi/2)', 0, RADIAN), 1);
  assert.equal(evaluate('cos(pi)', 0, RADIAN), -1);
  assert.equal(evaluate('tan(pi/4)', 0, RADIAN), 1);
  assert.equal(evaluate('csc(pi/2)', 0, RADIAN), 1);
  assert.equal(evaluate('sec(0)', 0, RADIAN), 1);
  assert.equal(evaluate('cot(pi/4)', 0, RADIAN), 1);
});

test('gradians are used when asked for', () => {
  assert.equal(evaluate('sin(100)', 0, GRADIAN), 1);
  assert.equal(evaluate('tan(50)', 0, GRADIAN), 1);
  assert.equal(evaluate('cos(200)', 0, GRADIAN), -1);
  assert.equal(evaluate('csc(100)', 0, GRADIAN), 1);
  assert.equal(evaluate('sec(200)', 0, GRADIAN), -1);
  assert.equal(evaluate('cot(50)', 0, GRADIAN), 1);
});

test('only the forward trigonometric functions use the angle unit', () => {
  for (const options of [DEGREE, RADIAN, GRADIAN]) {
    assert.equal(evaluate('asin(1)', 0, options), 1.5707963268);
    assert.equal(evaluate('acos(0)', 0, options), 1.5707963268);
    assert.equal(evaluate('atan(1)', 0, options), 0.7853981634);
    assert.equal(evaluate('rad(180)', 0, options), 3.1415926536);
    assert.equal(evaluate('deg(pi)', 0, options), 180);
    assert.equal(evaluate('sinh(1)', 0, options), 1.1752011936);
    assert.equal(evaluate('cosh(1)', 0, options), 1.5430806348);
    assert.equal(evaluate('tanh(1)', 0, options), 0.761594156);
  }
});

test('the binary operators', () => {
  assert.equal(evaluate('1+2', 0), 3);
  assert.equal(evaluate('5-7', 0), -2);
  assert.equal(evaluate('6*7', 0), 42);
  assert.equal(evaluate('7/2', 0), 3.5);
  assert.equal(evaluate('7%3', 0), 1);
  assert.equal(evaluate('-7%3', 0), -1, 'the remainder keeps the sign of the dividend');
  assert.equal(evaluate('2^10', 0), 1024);
  assert.equal(evaluate('4^0.5', 0), 2);
});

test('exponentiation follows IEEE pow', () => {
  assert.equal(evaluate('nroot(1,0)', 0), 1);
  assert.equal(evaluate('nroot(-1,0)', 0), 1);
  assert.equal(evaluate('0^0', 0), 1);
  assert.equal(evaluate('(-2)^3', 0), -8);
  assert.equal(
    mathError('(-8)^(1/3)', 0),
    MathError.TooLarge,
    'a root of a negative number is not a number',
  );
});

test('round goes away from zero on a half', () => {
  assert.equal(evaluate('round(0.5)', 0), 1);
  assert.equal(evaluate('round(-0.5)', 0), -1);
  assert.equal(evaluate('round(1.5)', 0), 2);
  assert.equal(evaluate('round(2.5)', 0), 3);
  assert.equal(evaluate('round(-2.5)', 0), -3);
  assert.equal(evaluate('round(2.4)', 0), 2);
  assert.equal(evaluate('round(-2.4)', 0), -2);
});

test('the factorial', () => {
  assert.equal(evaluate('0!', 0), 1);
  assert.equal(evaluate('1!', 0), 1);
  assert.equal(evaluate('5!', 0), 120);
  assert.equal(evaluate('20!', 0), 2432902008176640000);
  assert.equal(evaluate('21!', 0), 51090942171709440000);
  assert.equal(evaluate('170!', 0), 7.257415615307994e306);
});

test('a factorial that cannot be represented is too large', () => {
  assert.equal(mathError('171!', 0), MathError.TooLarge);
  assert.equal(mathError('1000!', 0), MathError.TooLarge);
  assert.equal(mathError('1000000000000000!', 0), MathError.TooLarge);
});

test('a factorial of a negative or fractional value is out of bounds', () => {
  assert.equal(mathError('-1!', 0), MathError.OutOfBounds);
  assert.equal(mathError('0.5!', 0), MathError.OutOfBounds);
  assert.equal(mathError('(-3)!', 0), MathError.OutOfBounds);
});

test('division by zero is its own error', () => {
  assert.equal(mathError('1/0', 0), MathError.DivideByZero);
  assert.equal(mathError('0/0', 0), MathError.DivideByZero);
  assert.equal(mathError('1/(2-2)', 0), MathError.DivideByZero);
});

test('an operator result that is not finite is too large', () => {
  assert.equal(mathError('2^10000', 0), MathError.TooLarge);
  assert.equal(mathError('1%0', 0), MathError.TooLarge);
  assert.equal(mathError('(2^1000)*(2^1000)', 0), MathError.TooLarge);
  assert.equal(mathError('(2^1023)*2', 0), MathError.TooLarge);
});

test('a function result that is not finite is out of bounds', () => {
  assert.equal(mathError('ln(-1)', 0), MathError.OutOfBounds);
  assert.equal(mathError('ln(0)', 0), MathError.OutOfBounds);
  assert.equal(mathError('sqrt(-1)', 0), MathError.OutOfBounds);
  assert.equal(mathError('asin(2)', 0), MathError.OutOfBounds);
  assert.equal(mathError('log10(0)', 0), MathError.OutOfBounds);
  assert.equal(mathError('exp(1000)', 0), MathError.OutOfBounds);
  assert.equal(mathError('cot(0)', 0), MathError.OutOfBounds);
});

test('the messages of the math errors', () => {
  assert.equal(String(failure('1/0', 0)), 'Math Error: Divide by zero error!');
  assert.equal(String(failure('ln(-1)', 0)), 'Domain Error: Out of bounds!');
  assert.equal(
    String(failure('171!', 0)),
    `Error: to large to process! Max value: 17976931348623157${'0'.repeat(292)}`,
  );
});

test('the result is rounded at the given number of decimals', () => {
  assert.equal(evaluate('1/3', 0), 0.3333333333);
  assert.equal(evaluate('1/3', 0, { fix: 2 }), 0.33);
  assert.equal(evaluate('2/3', 0, { fix: 2 }), 0.67);
  assert.equal(evaluate('1/3', 0, { fix: 20 }), 0.33333333333333331483);
  assert.equal(evaluate('0.005', 0, { fix: 2 }), 0.01);
  assert.equal(
    evaluate('0.015', 0, { fix: 2 }),
    0.01,
    'rounding uses the exact value of the double, which is below the half here',
  );
  assert.equal(evaluate('0.025', 0, { fix: 2 }), 0.03);
  assert.ok(Object.is(evaluate('-0.0001', 0, { fix: 2 }), -0), 'the sign survives rounding');
  assert.equal(evaluate('-0.0001', 0, { fix: 4 }), -0.0001);
});
