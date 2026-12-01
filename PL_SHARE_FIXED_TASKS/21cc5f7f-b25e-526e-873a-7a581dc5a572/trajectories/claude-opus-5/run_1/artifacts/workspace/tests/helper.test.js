// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Fraction, interpolateAngle, modPositive } from '../src/helper.js';
import { displayFloat, fixedFloat, maxPrecision, parseFloatStrict, parseUsize, round } from '../src/number.js';
import { Hue } from '../src/types.js';
import { assertRelativeEqual } from './helpers.js';

test('modulo is always positive', () => {
  assertRelativeEqual(modPositive(2.9, 2.4), 0.5);
  assertRelativeEqual(modPositive(-0.3, 2), 1.7);
});

test('hue is clipped to [0, 360]', () => {
  assert.equal(Hue.from(43).value(), 43);
  assert.equal(Hue.from(373).value(), 13);
  assert.equal(Hue.from(-60).value(), 300);
  assert.equal(Hue.from(360).value(), 360);
});

test('interpolation', () => {
  assert.equal(interpolateAngle(0, 90, Fraction.from(0)), 0);
  assert.equal(interpolateAngle(0, 90, Fraction.from(0.5)), 45);
  assert.equal(interpolateAngle(0, 90, Fraction.from(1)), 90);
  assert.equal(interpolateAngle(0, 90, Fraction.from(1.1)), 90);
});

test('angle interpolation takes the shortest path', () => {
  assert.equal(interpolateAngle(0, 30, Fraction.from(0.5)), 15);
  assert.equal(interpolateAngle(0, 100, Fraction.from(0.2)), 20);
  assert.equal(interpolateAngle(10, 350, Fraction.from(0.5)), 0);
  assert.equal(interpolateAngle(350, 10, Fraction.from(0.5)), 0);
});

test('maximum precision drops trailing zeroes', () => {
  assert.equal(maxPrecision(3, 0.5), '0.5');
  assert.equal(maxPrecision(3, 0.51), '0.51');
  assert.equal(maxPrecision(3, 0.512), '0.512');
  assert.equal(maxPrecision(3, 0.5124), '0.512');
  assert.equal(maxPrecision(3, 0.5125), '0.513');
});

test('floats are displayed without an exponent', () => {
  assert.equal(displayFloat(0), '0');
  assert.equal(displayFloat(-0), '-0');
  assert.equal(displayFloat(1), '1');
  assert.equal(displayFloat(-2.5), '-2.5');
  assert.equal(displayFloat(1e21), '1000000000000000000000');
  assert.equal(displayFloat(1e-7), '0.0000001');
  assert.equal(displayFloat(Infinity), 'inf');
  assert.equal(displayFloat(-Infinity), '-inf');
  assert.equal(displayFloat(NaN), 'NaN');
});

test('fixed precision rounds halves to even', () => {
  assert.equal(fixedFloat(0.5, 0), '0');
  assert.equal(fixedFloat(1.5, 0), '2');
  assert.equal(fixedFloat(2.5, 0), '2');
  assert.equal(fixedFloat(3.5, 0), '4');
  assert.equal(fixedFloat(0.25, 1), '0.2');
  assert.equal(fixedFloat(0.75, 1), '0.8');
  assert.equal(fixedFloat(-0.0001, 0), '-0');
  assert.equal(fixedFloat(1, 3), '1.000');
  assert.equal(fixedFloat(Infinity, 2), 'inf');
  assert.equal(fixedFloat(NaN, 2), 'NaN');
});

test('rounding goes away from zero', () => {
  assert.equal(round(0.5), 1);
  assert.equal(round(-0.5), -1);
  assert.equal(round(2.5), 3);
  assert.equal(round(-2.5), -3);
});

test('float parsing follows the Rust grammar', () => {
  assert.equal(parseFloatStrict('0.5'), 0.5);
  assert.equal(parseFloatStrict('.5'), 0.5);
  assert.equal(parseFloatStrict('5.'), 5);
  assert.equal(parseFloatStrict('+1e3'), 1000);
  assert.equal(parseFloatStrict('inf'), Infinity);
  assert.equal(parseFloatStrict('-INFINITY'), -Infinity);
  assert.ok(Number.isNaN(/** @type {number} */ (parseFloatStrict('NaN'))));
  assert.equal(parseFloatStrict(''), null);
  assert.equal(parseFloatStrict('1e'), null);
  assert.equal(parseFloatStrict('0x10'), null);
  assert.equal(parseFloatStrict('1_0'), null);
  assert.equal(parseFloatStrict(' 5'), null);
});

test('count parsing follows the Rust grammar', () => {
  assert.equal(parseUsize('10'), 10);
  assert.equal(parseUsize('+10'), 10);
  assert.equal(parseUsize('007'), 7);
  assert.equal(parseUsize('-1'), null);
  assert.equal(parseUsize('1.0'), null);
  assert.equal(parseUsize(''), null);
  assert.equal(parseUsize('18446744073709551616'), null);
});
