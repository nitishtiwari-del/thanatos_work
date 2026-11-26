/* The error positions of section 5 item 5: the 1-based place, in Unicode code
 * points of the input as given to `evalExpr`, of the character whose reading
 * produced the error, or one place past the last character for the errors
 * found only after the whole input was read.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { AngleUnit, FunctionContext, evalExpr } from '../src/index.js';

const degree = new FunctionContext();
const radian = new FunctionContext(AngleUnit.Radian);
const gradian = new FunctionContext(AngleUnit.Gradian);

/// The error a line runs into, as its kind, details and position.
function errorOf(input, { ctx = degree, fix = 10, prevAns = null } = {}) {
  try {
    evalExpr(ctx, fix, input, prevAns);
    return null;
  } catch (error) {
    if (error.kind === 'Math' || error.kind === 'Help') {
      return [error.kind, null];
    }
    return [error.kind, error.details, error.position];
  }
}

const syntax = (details) => ['Syntax', details];
const parser = (details) => ['Parser', details];

test('the examples of the brief', () => {
  assert.deepEqual(errorOf('1)+2)'), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf('  1 ) + 2)'), [...syntax('Mismatched parentheses!'), 5]);
  assert.deepEqual(errorOf('12$'), [...syntax("Unexpected token: '$'"), 3]);
  assert.deepEqual(errorOf('log(2,,3)'), [...syntax('Empty argument'), 6]);
});

test('mismatched parentheses', () => {
  // The closing parenthesis with no opening one before it.
  assert.deepEqual(errorOf('1)'), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf(')'), [...syntax('Mismatched parentheses!'), 1]);
  assert.deepEqual(errorOf('(1))'), [...syntax('Mismatched parentheses!'), 4]);
  assert.deepEqual(errorOf(')(('), [...syntax('Mismatched parentheses!'), 1]);
  assert.deepEqual(errorOf('1))'), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf('sin(30))'), [...syntax('Mismatched parentheses!'), 8]);
  // Inside the input, after spaces were removed.
  assert.deepEqual(errorOf('1 )'), [...syntax('Mismatched parentheses!'), 3]);
  assert.deepEqual(errorOf('(1 + 1))'), [...syntax('Mismatched parentheses!'), 8]);
  // Trimming and space removal move the place of the offending parenthesis.
  assert.deepEqual(errorOf('\t1)'), [...syntax('Mismatched parentheses!'), 3]);
  assert.deepEqual(errorOf('\u00a0(1))'), [...syntax('Mismatched parentheses!'), 5]);
  assert.deepEqual(errorOf('1+(2)'), null);
});

test('the errors the lexer reads', () => {
  assert.deepEqual(errorOf('$'), [...syntax("Unexpected token: '$'"), 1]);
  assert.deepEqual(errorOf('1$'), [...syntax("Unexpected token: '$'"), 2]);
  assert.deepEqual(errorOf('sin(30)$'), [...syntax("Unexpected token: '$'"), 8]);
  assert.deepEqual(errorOf('sin(30)&'), [...syntax("Unexpected token: '&'"), 8]);
  assert.deepEqual(errorOf('1\u00a02'), [...syntax("Unexpected token: '\u00a0'"), 2]);
  assert.deepEqual(errorOf('1\t2'), [...syntax("Unexpected token: '\t'"), 2]);
  // An unknown function is named at its opening parenthesis.
  assert.deepEqual(errorOf('foo(1)'), [...syntax("Unknown function 'foo'"), 4]);
  assert.deepEqual(errorOf('pi(2)'), [...syntax("Unknown function 'pi'"), 3]);
  // A function that never got its parentheses is named at the character that
  // gave up its name.
  assert.deepEqual(errorOf('sin30'), [...syntax("Function 'sin' expected parentheses"), 4]);
  assert.deepEqual(errorOf('log9'), [...syntax("Function 'log' expected parentheses"), 4]);
  assert.deepEqual(errorOf('logx(1)'), [...syntax("Unknown function 'logx'"), 5]);
  assert.deepEqual(errorOf('1a2'), [...syntax("Unexpected character 'a2'"), 3]);
  assert.deepEqual(errorOf('e1a'), [...parser('Too many operators, too few operands'), 3]);
});

test('the previous answer', () => {
  assert.deepEqual(errorOf('_'), [...syntax('No previous answer!'), 1]);
  assert.deepEqual(errorOf('1+_'), [...syntax('No previous answer!'), 3]);
  assert.deepEqual(errorOf(' 1 + _'), [...syntax('No previous answer!'), 6]);
  assert.deepEqual(errorOf('sin(_)'), [...syntax('No previous answer!'), 5]);
  assert.deepEqual(errorOf('1 _ 2'), [...syntax('No previous answer!'), 3]);
});

test('empty arguments and commas', () => {
  assert.deepEqual(errorOf('log(1,,3)'), [...syntax('Empty argument'), 6]);
  assert.deepEqual(errorOf('log(1 , , 3)'), [...syntax('Empty argument'), 7]);
  assert.deepEqual(errorOf('nroot(1,,3)'), [...syntax('Empty argument'), 8]);
  assert.deepEqual(errorOf('log(2,,3)'), [...syntax('Empty argument'), 6]);
  // A comma outside a function has no parenthesis to stop at.
  assert.deepEqual(errorOf('1,2'), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf('(1+1,2+2)'), [
    ...parser('Too many operators, too few operands'),
    10,
  ]);
});

test('errors found after the whole input was read', () => {
  assert.deepEqual(errorOf('1+'), [...parser('Too many operators, too few operands'), 2]);
  assert.deepEqual(errorOf('1 1 '), null);
  assert.deepEqual(errorOf('1+1 \n'), null);
  assert.deepEqual(errorOf('()+'), [...parser('Too many operators, too few operands'), 3]);
  assert.deepEqual(errorOf('()'), [...parser('Too many operators, too few operands'), 3]);
  assert.deepEqual(errorOf('nroot(1,2,3)'), [
    ...parser('Too many operators, too few operands'),
    13,
  ]);
  assert.deepEqual(errorOf('nroot(23,3,4)'), [
    ...parser('Too many operators, too few operands'),
    14,
  ]);
  assert.deepEqual(errorOf('3!2'), [...parser('Too many operators, too few operands'), 4]);
  // A missing closing parenthesis the input is given ends after its last character.
  assert.deepEqual(errorOf('log(1+(2^16, 4)'), [...syntax('Mismatched parentheses!'), 16]);
  assert.deepEqual(errorOf('(1+1'), null);
});

test('errors while the tokens are evaluated', () => {
  // An operator with no operand is named at the operator.
  assert.deepEqual(errorOf('1+*'), [...parser('Too many operators, too few operands'), 3]);
  assert.deepEqual(errorOf('*1'), [...parser('Too many operators, too few operands'), 1]);
  assert.deepEqual(errorOf('1+*2'), [...parser('Too many operators, too few operands'), 2]);
  assert.deepEqual(errorOf('nroot(0,-1)'), [
    ...parser('To few arguments for function, need 2'),
    6,
  ]);
  assert.deepEqual(errorOf('nroot(23)'), [...parser('To few arguments for function, need 2'), 6]);
  assert.deepEqual(errorOf('log(1)'), [...parser('To few arguments for function, need 2'), 4]);
});

test('math errors and help carry no position', () => {
  assert.deepEqual(errorOf('1/0'), ['Math', null]);
  assert.deepEqual(errorOf('ln(-1)'), ['Math', null]);
  assert.deepEqual(errorOf('171!'), ['Math', null]);
  assert.deepEqual(errorOf('help'), ['Help', null]);
  assert.deepEqual(errorOf(' help '), ['Help', null]);
});

test('positions are counted in Unicode code points', () => {
  // Characters outside the Basic Multilingual Plane are one code point, not
  // two UTF-16 units, and are unknown tokens of their own.
  assert.deepEqual(errorOf('\u{1d7d9}$'), [...syntax("Unexpected token: '\u{1d7d9}'"), 1]);
  assert.deepEqual(errorOf('\u{1d7d9}\u{1d7d9}$'), [...syntax("Unexpected token: '\u{1d7d9}'"), 1]);
  assert.deepEqual(errorOf('1\u{1d7d9}$'), [...syntax("Unexpected token: '\u{1d7d9}'"), 2]);
  assert.deepEqual(errorOf('1+\u{1d7d9}'), [...syntax("Unexpected token: '\u{1d7d9}'"), 3]);
  // Combining marks are code points of their own.
  assert.deepEqual(errorOf('1\u0301$'), [...syntax("Unexpected token: '\u0301'"), 2]);
});

test('positions do not depend on the settings', () => {
  const input = 'log(2,,3)';
  assert.deepEqual(errorOf(input, { fix: 1 }), [...syntax('Empty argument'), 6]);
  assert.deepEqual(errorOf(input, { fix: 64 }), [...syntax('Empty argument'), 6]);
  assert.deepEqual(errorOf('1)', { ctx: radian }), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf('1)', { ctx: gradian }), [...syntax('Mismatched parentheses!'), 2]);
  assert.deepEqual(errorOf('_', { prevAns: 0 }), null);
});
