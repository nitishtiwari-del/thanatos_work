/* The arithmetic of eva's expressions: the function and constant tables, the
 * three angle units, the IEEE `pow` the power operator uses, the rounding of
 * the result, and the errors that arithmetic runs into.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  AngleUnit,
  CONSTANTS,
  FUNCTIONS,
  OPERATORS,
  FunctionContext,
  apply,
  evalExpr,
  formatFixed,
  operate,
} from '../src/index.js';

const degree = new FunctionContext();
const radian = new FunctionContext(AngleUnit.Radian);
const gradian = new FunctionContext(AngleUnit.Gradian);

/// The answer of a line at a given number of decimal places.
function evaluate(input, { ctx = degree, fix = 10, prevAns = null } = {}) {
  try {
    return { ok: Number(formatFixed(evalExpr(ctx, fix, input, prevAns), fix)) };
  } catch (error) {
    return { err: error.kind === 'Math' ? error.mathError : error };
  }
}

const rounded = (value, fix = 10) => Number(formatFixed(value, fix));

test('the constant table', () => {
  assert.deepEqual([...CONSTANTS.keys()].sort(), ['e', 'pi']);
  assert.equal(CONSTANTS.get('e').value, Math.E);
  assert.equal(CONSTANTS.get('pi').value, Math.PI);
  assert.deepEqual(evaluate('pi'), { ok: rounded(Math.PI) });
  assert.deepEqual(evaluate('e'), { ok: rounded(Math.E) });
});

test('the function table', () => {
  assert.deepEqual(
    [...FUNCTIONS.keys()].sort(),
    [
      'abs', 'acos', 'acot', 'acsc', 'asec', 'asin', 'atan', 'ceil', 'cos', 'cosh', 'cot', 'csc',
      'deg', 'exp', 'exp2', 'floor', 'ln', 'log', 'log10', 'log2', 'nroot', 'rad', 'round', 'sec',
      'sin', 'sinh', 'sqrt', 'tan', 'tanh',
    ],
  );
  for (const [name, token] of FUNCTIONS) {
    assert.ok(name === token.token, `the function ${name} knows its own name`);
    assert.equal(token.arity, name === 'log' || name === 'nroot' ? 2 : 1);
  }
  // Applying a function token directly works the same as calling it.
  assert.equal(apply('sqrt', degree, [16]), 4);
  assert.equal(apply('log', degree, [8, 2]), 3);
});

test('the operator table', () => {
  assert.deepEqual([...OPERATORS.keys()].sort(), ['!', '%', '*', '+', '-', '/', '^']);
  for (const [letter, token] of OPERATORS) {
    assert.equal(letter, token.token);
    assert.ok(token.precedence >= 2 && token.precedence <= 4);
    assert.equal(typeof token.isLeftAssociative, 'boolean');
  }
  assert.equal(OPERATORS.get('^').precedence, 4);
  assert.equal(OPERATORS.get('^').isLeftAssociative, false);
  assert.equal(OPERATORS.get('*').precedence, 3);
  assert.equal(OPERATORS.get('+').precedence, 2);
  assert.equal(operate('*', 2, 3), 6);
  assert.equal(operate('^', 2, 3), 8);
});

test('one argument functions', () => {
  assert.deepEqual(evaluate('sqrt(16)'), { ok: 4 });
  assert.deepEqual(evaluate('abs(-3)'), { ok: 3 });
  assert.deepEqual(evaluate('ceil(1.2)'), { ok: 2 });
  assert.deepEqual(evaluate('floor(1.8)'), { ok: 1 });
  assert.deepEqual(evaluate('exp(0)'), { ok: 1 });
  assert.deepEqual(evaluate('ln(1)'), { ok: 0 });
  assert.deepEqual(evaluate('log2(1024)'), { ok: 10 });
  assert.deepEqual(evaluate('log10(1000)'), { ok: 3 });
  assert.deepEqual(evaluate('exp2(8)'), { ok: 256 });
  assert.deepEqual(evaluate('sinh(0)'), { ok: 0 });
  assert.deepEqual(evaluate('cosh(0)'), { ok: 1 });
  assert.deepEqual(evaluate('tanh(0)'), { ok: 0 });
  assert.deepEqual(evaluate('rad(180)'), { ok: rounded(Math.PI) });
  assert.deepEqual(evaluate('deg(pi)'), { ok: 180 });
});

test('round rounds half away from zero', () => {
  assert.deepEqual(evaluate('round(0.5)'), { ok: 1 });
  assert.deepEqual(evaluate('round(1.5)'), { ok: 2 });
  assert.deepEqual(evaluate('round(2.5)'), { ok: 3 });
  assert.deepEqual(evaluate('round(-0.5)'), { ok: -1 });
  assert.deepEqual(evaluate('round(-1.5)'), { ok: -2 });
  assert.deepEqual(evaluate('round(2.4)'), { ok: 2 });
  assert.deepEqual(evaluate('round(0.5)+round(2.4)'), { ok: 3 });
});

test('the inverse trigonometric functions answer in radians', () => {
  assert.deepEqual(evaluate('asin(1)'), { ok: rounded(Math.PI / 2) });
  assert.deepEqual(evaluate('acos(1)'), { ok: 0 });
  assert.deepEqual(evaluate('atan(1)'), { ok: rounded(Math.PI / 4) });
  assert.deepEqual(evaluate('acsc(1)'), { ok: rounded(Math.PI / 2) });
  assert.deepEqual(evaluate('asec(1)'), { ok: 0 });
  assert.deepEqual(evaluate('acot(1)'), { ok: rounded(Math.PI / 4) });
  assert.deepEqual(evaluate('deg(asin(1) + acos(1))'), { ok: 90 });
  // They do so whatever the angle unit is.
  assert.deepEqual(evaluate('asin(1)', { ctx: gradian }), { ok: rounded(Math.PI / 2) });
  assert.deepEqual(evaluate('asin(1)', { ctx: radian }), { ok: rounded(Math.PI / 2) });
});

test('the angle units of the trigonometric functions', () => {
  assert.deepEqual(evaluate('sin(30)'), { ok: 0.5 });
  assert.deepEqual(evaluate('cos(60)'), { ok: 0.5 });
  assert.deepEqual(evaluate('tan(45)'), { ok: 1 });
  assert.deepEqual(evaluate('csc(30)'), { ok: 2 });
  assert.deepEqual(evaluate('sec(60)'), { ok: 2 });
  assert.deepEqual(evaluate('cot(45)'), { ok: 1 });
  // In radians the argument is used as it is.
  assert.deepEqual(evaluate('sin(30)', { ctx: radian }), { ok: rounded(Math.sin(30)) });
  assert.deepEqual(evaluate('tan(pi/2)', { ctx: radian }), {
    ok: rounded(Math.tan(Math.PI / 2)),
  });
  assert.deepEqual(evaluate('cos(0)', { ctx: radian }), { ok: 1 });
  // In gradians the angle is x times the double nearest to pi / 200.
  const gradians = (x) => x * (Math.PI / 200);
  assert.deepEqual(evaluate('sin(100)', { ctx: gradian }), { ok: rounded(Math.sin(gradians(100))) });
  assert.deepEqual(evaluate('tan(50)', { ctx: gradian }), { ok: rounded(Math.tan(gradians(50))) });
  assert.deepEqual(evaluate('cos(200)', { ctx: gradian }), { ok: rounded(Math.cos(gradians(200))) });
  assert.deepEqual(evaluate('cot(50)', { ctx: gradian }), { ok: rounded(1 / Math.tan(gradians(50))) });
  // The hyperbolic functions take no unit.
  assert.deepEqual(evaluate('sinh(1)', { ctx: gradian }), { ok: rounded(Math.sinh(1)) });
  assert.deepEqual(evaluate('cosh(1)', { ctx: radian }), { ok: rounded(Math.cosh(1)) });
  assert.deepEqual(evaluate('rad(200)', { ctx: gradian }), { ok: rounded(200 * (Math.PI / 180)) });
  assert.deepEqual(evaluate('deg(100)', { ctx: gradian }), { ok: rounded(100 * (180 / Math.PI)) });
});

test('the two argument functions', () => {
  assert.deepEqual(evaluate('nroot(27,3)'), { ok: 3 });
  assert.deepEqual(evaluate('nroot(16,4)'), { ok: 2 });
  assert.deepEqual(evaluate('log(8,2)'), { ok: 3 });
  assert.deepEqual(evaluate('log(1000,10)'), { ok: 3 });
  assert.deepEqual(evaluate('log(2^16,4)'), { ok: 8 });
  assert.deepEqual(evaluate('nroot(2+2,4+e^2)'), { ok: 1.1294396449 });
});

test('the power operator follows the C library', () => {
  // 1 to any power is 1, including NaN and the infinities.
  assert.equal(operate('^', 1, NaN), 1);
  assert.equal(operate('^', -1, Infinity), 1);
  assert.equal(operate('^', -1, -Infinity), 1);
  assert.deepEqual(evaluate('nroot(1,0)'), { ok: 1 });
  assert.deepEqual(evaluate('nroot(-1,0)'), { ok: 1 });
  // A division by zero is reported before the power is taken.
  assert.deepEqual(evaluate('1^(0/0)'), { err: 'DivideByZero' });
  assert.deepEqual(evaluate('2^10'), { ok: 1024 });
  assert.deepEqual(evaluate('2^-1'), { ok: 0.5 });
  assert.deepEqual(evaluate('2^0.5'), { ok: rounded(Math.SQRT2) });
  // The power operator is right associative.
  assert.deepEqual(evaluate('2^3^2'), { ok: 512 });
});

test('division by zero', () => {
  assert.deepEqual(evaluate('1/0'), { err: 'DivideByZero' });
  assert.deepEqual(evaluate('1/(1-1)'), { err: 'DivideByZero' });
  assert.deepEqual(evaluate('0/0'), { err: 'DivideByZero' });
  assert.deepEqual(evaluate('1%0'), { err: 'TooLarge' });
  assert.deepEqual(evaluate('_/0', { prevAns: 1 }), { err: 'DivideByZero' });
});

test('out of bounds results', () => {
  assert.deepEqual(evaluate('ln(-1)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('sqrt(-1)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('asin(2)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('log(1,1)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('exp(1000)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('exp2(10000)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('csc(0)'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('nroot(-1,2)'), { err: 'OutOfBounds' });
});

test('too large results', () => {
  assert.deepEqual(evaluate('2^10000'), { err: 'TooLarge' });
  assert.deepEqual(evaluate('(2^1023)*2'), { err: 'TooLarge' });
  // `1e308` is 1 * e^308, not a power of ten, so it is a modest number.
  assert.deepEqual(evaluate('1e308'), { ok: 837.2308031654 });
  assert.deepEqual(evaluate('200!'), { err: 'TooLarge' });
  assert.deepEqual(evaluate('-200!'), { err: 'OutOfBounds' });
  // The factorial of 171 and more is refused at once.
  assert.deepEqual(evaluate('171!'), { err: 'TooLarge' });
  assert.deepEqual(evaluate('1000000000000000!'), { err: 'TooLarge' });
  assert.deepEqual(evaluate('100000000000000000000!'), { err: 'TooLarge' });
  // A negative or fractional factorial is out of bounds.
  assert.deepEqual(evaluate('(-1)!'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('0.5!'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('1.5!'), { err: 'OutOfBounds' });
  assert.deepEqual(evaluate('-1!'), { err: 'OutOfBounds' });
  // The largest factorial that still fits.
  assert.deepEqual(evaluate('170!'), { ok: 7.257415615307994e306 });
});

test('the result is rounded to the given number of decimals', () => {
  assert.deepEqual(evaluate('1/3', { fix: 1 }), { ok: 0.3 });
  assert.deepEqual(evaluate('1/3', { fix: 2 }), { ok: 0.33 });
  assert.deepEqual(evaluate('1/3', { fix: 3 }), { ok: 0.333 });
  assert.deepEqual(evaluate('1/3', { fix: 10 }), { ok: 0.3333333333 });
  assert.deepEqual(evaluate('1/3', { fix: 20 }), { ok: 0.33333333333333331 });
  // Half away from zero.
  assert.deepEqual(evaluate('0.05', { fix: 1 }), { ok: 0.1 });
  assert.deepEqual(evaluate('-0.05', { fix: 1 }), { ok: -0.1 });
  // Rounding can produce a negative zero.
  assert.ok(Object.is(evaluate('-0.0001', { fix: 2 }).ok, -0));
  assert.ok(!Object.is(evaluate('0.0001', { fix: 2 }).ok, -0));
  assert.ok(Object.is(evaluate('-0', { fix: 2 }).ok, -0));
  assert.ok(Object.is(evaluate('0', { fix: 2 }).ok, 0));
});

test('the arithmetic of the operators', () => {
  assert.deepEqual(evaluate('6*2 + 3 + 12 -3'), { ok: 24 });
  assert.deepEqual(evaluate('1.2816 + 1 + 1.2816/1.2'), { ok: 3.3496 });
  assert.deepEqual(evaluate('2(3)'), { ok: 6 });
  assert.deepEqual(evaluate('1 / (1 + e^-7)'), { ok: 0.9990889488 });
  assert.deepEqual(evaluate('7%4'), { ok: 3 });
  assert.deepEqual(evaluate('-7%4'), { ok: -3 });
  assert.deepEqual(evaluate('7%-4'), { ok: 3 });
});
