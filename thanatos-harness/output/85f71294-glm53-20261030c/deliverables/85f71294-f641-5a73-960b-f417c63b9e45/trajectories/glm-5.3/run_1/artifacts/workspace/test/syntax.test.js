/* The syntax of eva's expressions: how a line is cleaned up, the tokens the
 * lexer reads, and the kind and details of every Syntax and Parser error.
 */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { FunctionContext, evalExpr, formatFixed } from '../src/index.js';

const degree = new FunctionContext();

/// The answer of a line rounded to ten decimal places, the way the tests of
/// eva's library compared it, or the kind and details of the error.
function evaluate(input, { prevAns = null, ctx = degree, fix = 10 } = {}) {
  try {
    return { ok: Number(formatFixed(evalExpr(ctx, fix, input, prevAns), fix)) };
  } catch (error) {
    if (error.kind === 'Math' || error.kind === 'Help') {
      return { err: error.kind };
    }
    return { err: [error.kind, error.details] };
  }
}

const rounded = (value) => Number(formatFixed(value, 10));

test('a line is trimmed with Rust White_Space and stripped of spaces', () => {
  assert.deepEqual(evaluate('  1 + 1  '), { ok: 2 });
  assert.deepEqual(evaluate('\t1 + 1\n'), { ok: 2 });
  assert.deepEqual(evaluate('\u000b1 + 1\u000c'), { ok: 2 });
  assert.deepEqual(evaluate('\u00851 + 1\u00a0'), { ok: 2 });
  assert.deepEqual(evaluate('\u16801 + 1\u2028'), { ok: 2 });
  assert.deepEqual(evaluate('\u202f1 + 1\u3000'), { ok: 2 });
  // Only the plain space is removed inside the expression.
  assert.deepEqual(evaluate('1 2'), { ok: 12 });
  assert.deepEqual(evaluate('1\u00a02'), { err: ['Syntax', "Unexpected token: '\u00a0'"] });
  assert.deepEqual(evaluate('1\t2'), { err: ['Syntax', "Unexpected token: '\t'"] });
  assert.deepEqual(evaluate('1\u30002'), { err: ['Syntax', "Unexpected token: '\u3000'"] });
});

test('help and the empty expression', () => {
  assert.deepEqual(evaluate('help'), { err: 'Help' });
  assert.deepEqual(evaluate('  help  '), { err: 'Help' });
  assert.deepEqual(evaluate('h elp'), { err: 'Help' });
  assert.deepEqual(evaluate(''), { ok: 0 });
  assert.deepEqual(evaluate('   '), { ok: 0 });
});

test('numbers and digit runs', () => {
  assert.deepEqual(evaluate('1.5'), { ok: 1.5 });
  assert.deepEqual(evaluate('.5'), { ok: 0.5 });
  assert.deepEqual(evaluate('5.'), { ok: 5 });
  assert.deepEqual(evaluate('007'), { ok: 7 });
  assert.deepEqual(evaluate('1.'), { ok: 1 });
  // A digit run that is not a number is no number at all.
  assert.deepEqual(evaluate('1.2.3'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('.'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('1..2'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('..'), { err: ['Parser', 'Too many operators, too few operands'] });
});

test('implicit multiplication', () => {
  assert.deepEqual(evaluate('2pi'), { ok: rounded(2 * Math.PI) });
  assert.deepEqual(evaluate('e2'), { ok: rounded(Math.E * 2) });
  assert.deepEqual(evaluate('2(3)'), { ok: 6 });
  assert.deepEqual(evaluate('(2)(3)'), { ok: 6 });
  assert.deepEqual(evaluate('2sin(30)'), { ok: 1 });
  assert.deepEqual(evaluate('3_', { prevAns: 0 }), { ok: 0 });
  assert.deepEqual(evaluate('pi(2)'), { err: ['Syntax', "Unknown function 'pi'"] });
  assert.deepEqual(evaluate('e(2)'), { err: ['Syntax', "Unknown function 'e'"] });
});

test('unary plus and minus', () => {
  assert.deepEqual(evaluate('-1'), { ok: -1 });
  assert.deepEqual(evaluate('+1'), { ok: 1 });
  assert.deepEqual(evaluate('1+-1'), { ok: 0 });
  assert.deepEqual(evaluate('1-+1'), { ok: 0 });
  assert.deepEqual(evaluate('--1'), { ok: 1 });
  assert.deepEqual(evaluate('-+1'), { ok: -1 });
  assert.deepEqual(evaluate('-pi'), { ok: -rounded(Math.PI) });
  // A unary sign binds tighter than the power operator.
  assert.deepEqual(evaluate('-1^2'), { ok: 1 });
  assert.deepEqual(evaluate('-2^2'), { ok: 4 });
  assert.deepEqual(evaluate('-2*3'), { ok: -6 });
  assert.deepEqual(evaluate('2^-2'), { ok: 0.25 });
});

test('the ** operator means ^', () => {
  assert.deepEqual(evaluate('2**3'), { ok: 8 });
  assert.deepEqual(evaluate('2 ** 3'), { ok: 8 });
  assert.deepEqual(evaluate('2**2**3'), { ok: 256 });
  // The * operator is left associative, so a third star has no operand.
  assert.deepEqual(evaluate('2***3'), { err: ['Parser', 'Too many operators, too few operands'] });
});

test('the postfix factorial', () => {
  assert.deepEqual(evaluate('5!'), { ok: 120 });
  assert.deepEqual(evaluate('0!'), { ok: 1 });
  assert.deepEqual(evaluate('3!'), { ok: 6 });
  assert.deepEqual(evaluate('3!2'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('!'), { err: ['Parser', 'Too many operators, too few operands'] });
});

test('operator precedence and associativity', () => {
  assert.deepEqual(evaluate('1+2*3'), { ok: 7 });
  assert.deepEqual(evaluate('(1+2)*3'), { ok: 9 });
  assert.deepEqual(evaluate('2*3^2'), { ok: 18 });
  assert.deepEqual(evaluate('2^3^2'), { ok: 512 });
  assert.deepEqual(evaluate('2^2*3'), { ok: 12 });
  assert.deepEqual(evaluate('10-3-2'), { ok: 5 });
  assert.deepEqual(evaluate('2*3%4'), { ok: 2 });
  assert.deepEqual(evaluate('1+2^3!'), { ok: 65 });
});

test('parentheses are balanced automatically', () => {
  assert.deepEqual(evaluate('(1+2'), { ok: 3 });
  assert.deepEqual(evaluate('sin(30'), { ok: 0.5 });
  assert.deepEqual(evaluate('((2)'), { ok: 2 });
  assert.deepEqual(evaluate('(((1 + 2 + 3) ^ 2 ) - 4)'), { ok: 32 });
  // More closing than opening ones are refused.
  assert.deepEqual(evaluate('1)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('1)+2)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('(1+1,2+2)'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('1+(2^16, 4)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('log(1+(2^16, 4)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('exp 2,3)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('exp,2,3)'), { err: ['Syntax', 'Mismatched parentheses!'] });
  assert.deepEqual(evaluate('log(2,,3)'), { err: ['Syntax', 'Empty argument'] });
  assert.deepEqual(evaluate('log(2,3,)'), { ok: 0.6309297536 });
});

test('functions need parentheses', () => {
  assert.deepEqual(evaluate('sin30'), { err: ['Syntax', "Function 'sin' expected parentheses"] });
  // `log1` is the start of a function name, so it only fails for lack of a number.
  assert.deepEqual(evaluate('log1'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('log10(100)'), { ok: 2 });
  assert.deepEqual(evaluate('logx'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('exp_', { prevAns: 1 }), {
    err: ['Syntax', "Function 'exp' expected parentheses"],
  });
  assert.deepEqual(evaluate('e_', { prevAns: 1 }), { err: ['Syntax', "Unexpected character 'e'"] });
  assert.deepEqual(evaluate('sin_', { prevAns: 1 }), {
    err: ['Syntax', "Function 'sin' expected parentheses"],
  });
});

test('unknown functions and unknown characters', () => {
  assert.deepEqual(evaluate('foo(1)'), { err: ['Syntax', "Unknown function 'foo'"] });
  assert.deepEqual(evaluate('$'), { err: ['Syntax', "Unexpected token: '$'"] });
  assert.deepEqual(evaluate('1$2'), { err: ['Syntax', "Unexpected token: '$'"] });
  assert.deepEqual(evaluate('@'), { err: ['Syntax', "Unexpected token: '@'"] });
  assert.deepEqual(evaluate('"'), { err: ['Syntax', "Unexpected token: '\"'"] });
  assert.deepEqual(evaluate('1&2'), { err: ['Syntax', "Unexpected token: '&'"] });
  assert.deepEqual(evaluate('sin(30)&'), { err: ['Syntax', "Unexpected token: '&'"] });
});

test('the previous answer', () => {
  assert.deepEqual(evaluate('_'), { err: ['Syntax', 'No previous answer!'] });
  assert.deepEqual(evaluate('_ + 1', { prevAns: 1 }), { ok: 2 });
  assert.deepEqual(evaluate('_+1'), { err: ['Syntax', 'No previous answer!'] });
  assert.deepEqual(evaluate('_5', { prevAns: 2 }), {
    err: ['Parser', 'Too many operators, too few operands'],
  });
  assert.deepEqual(evaluate('2_', { prevAns: 0 }), { ok: 0 });
});

test('parser errors', () => {
  assert.deepEqual(evaluate('1 1 '), { ok: 11 });
  assert.deepEqual(evaluate('+'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('*'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('1*'), { err: ['Parser', 'Too many operators, too few operands'] });
  assert.deepEqual(evaluate('nroot(23)'), { err: ['Parser', 'To few arguments for function, need 2'] });
  assert.deepEqual(evaluate('log(1)'), { err: ['Parser', 'To few arguments for function, need 2'] });
  assert.deepEqual(evaluate('nroot(23,3,4)'), {
    err: ['Parser', 'Too many operators, too few operands'],
  });
});
