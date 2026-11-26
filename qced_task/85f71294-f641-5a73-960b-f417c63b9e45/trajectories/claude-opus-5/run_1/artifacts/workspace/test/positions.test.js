/* The place in the input every syntax and parser error points at. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { AngleUnit } from '../src/index.js';
import { evaluate, failure } from './helpers.js';

function positionOf(input, prevAns = null, options = {}) {
  return failure(input, prevAns, options).position;
}

test('the examples of the brief', () => {
  assert.equal(positionOf('1)+2)', 0), 2);
  assert.equal(positionOf('  1 ) + 2)', 0), 5);
  assert.equal(positionOf('12$', 0), 3);
  assert.equal(positionOf('log(2,,3)', 0), 6);
});

test('the position is one based', () => {
  assert.equal(positionOf('$', 0), 1);
  assert.equal(positionOf('1$', 0), 2);
  assert.equal(positionOf('12$', 0), 3);
});

test('the unknown character is the one being read', () => {
  assert.equal(positionOf('1+#', 0), 3);
  assert.equal(positionOf('sin(1)&', 0), 7);
  assert.equal(positionOf('sin2', 0), 4);
  assert.equal(positionOf('log10100', 0), 6);
  assert.equal(positionOf('x1', 0), 2);
  assert.equal(positionOf('1+x1', 0), 4);
  assert.equal(positionOf('foo(1)', 0), 4, 'an unknown function is found at its parenthesis');
});

test('the previous answer errors point at the underscore', () => {
  assert.equal(positionOf('_', null), 1);
  assert.equal(positionOf('1+_', null), 3);
  assert.equal(positionOf('x_', 1), 2);
  assert.equal(positionOf('sin_', 1), 4);
});

test('positions count code points before trimming and space removal', () => {
  assert.equal(positionOf(' 12$', 0), 4);
  assert.equal(positionOf('\t\t12$', 0), 5);
  assert.equal(positionOf('1 2 $', 0), 5);
  assert.equal(positionOf('log(2, ,3)', 0), 6);
  assert.equal(positionOf('😀+1', 0), 1);
  assert.equal(positionOf('1+😀', 0), 3, 'a character outside the basic plane counts once');
  assert.equal(positionOf('  1+😀', 0), 5);
});

test('white space inside the expression is reported where it stands', () => {
  assert.equal(positionOf('1\t2', 0), 2);
  assert.equal(positionOf('1\u00a02', 0), 2);
  assert.equal(positionOf('1 \u30002', 0), 3);
});

test('a mismatched parenthesis points at the first unmatched one', () => {
  assert.equal(positionOf('1)+2)', 0), 2);
  assert.equal(positionOf('(1+2))', 0), 6);
  assert.equal(positionOf(')', 0), 1);
  assert.equal(positionOf('((1))))', 0), 6);
  assert.equal(positionOf(')(', 0), 1);
  assert.equal(positionOf('1,2', 0), 2);
  assert.equal(positionOf('sin(1),2', 0), 7);
  assert.equal(positionOf('1+(2^16, 4)', 0), 11, 'the closing parenthesis is where it fails');
});

test('an empty argument points at the comma before it', () => {
  assert.equal(positionOf('log(2,,3)', 0), 6);
  assert.equal(positionOf('nroot(1,,2)', 0), 8);
  assert.equal(positionOf('log(1,,,2)', 0), 6);
});

test('an operator without operands points at the operator', () => {
  assert.equal(positionOf('2+', 0), 2);
  assert.equal(positionOf('*2', 0), 1);
  assert.equal(positionOf('1(', 0), 2);
  assert.equal(positionOf('2*', 0), 2);
});

test('a function without arguments points at its parenthesis', () => {
  assert.equal(positionOf('nroot(23)', 0), 6);
  assert.equal(positionOf('log(2)', 0), 4);
  assert.equal(positionOf('sin()', 0), 4);
  assert.equal(positionOf('nroot(1+1)', 0), 6);
});

test('errors found after the whole input point one past its end', () => {
  assert.equal(positionOf('abc', 0), 4);
  assert.equal(positionOf('(1+1,2+2)', 0), 10);
  assert.equal(positionOf('nroot(23,3,4)', 0), 14);
  assert.equal(positionOf('log(1+(2^16, 4)', 0), 16);
  assert.equal(positionOf('1.2.3', 0), 6);
  assert.equal(positionOf('abc ', 0), 5, 'the end is counted before trimming');
  assert.equal(positionOf(' abc', 0), 5);
});

test('math and help errors carry no position', () => {
  assert.equal(positionOf('1/0', 0), null);
  assert.equal(positionOf('ln(-1)', 0), null);
  assert.equal(positionOf('171!', 0), null);
  assert.equal(positionOf('help', 0), null);
  assert.equal(positionOf(' help ', 0), null);
});

test('positions do not depend on the angle unit or the number of decimals', () => {
  for (const angleUnit of [AngleUnit.Degree, AngleUnit.Radian, AngleUnit.Gradian]) {
    for (const fix of [1, 10, 64]) {
      assert.equal(positionOf('12$', 0, { angleUnit, fix }), 3);
      assert.equal(positionOf('log(2,,3)', 0, { angleUnit, fix }), 6);
    }
  }
});

test('an input that does not fail has a value, not a position', () => {
  assert.equal(evaluate('1 + 1', 0), 2);
  assert.equal(evaluate(' (2 ) ', 0), 2);
  assert.equal(evaluate('log(8,2)', 0), 3);
});
