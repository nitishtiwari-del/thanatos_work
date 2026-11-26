// Unit tests of the small helper modules, ported from the tests in
// `src/types.rs` and the helpers of `src/helper.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Hue } from '../src/types.js';
import { Fraction } from '../src/color.js';
import { interpolateAngle, maxPrecision, modPositive } from '../src/helper.js';

test('mod positive', () => {
  assert.ok(Math.abs(0.5 - modPositive(2.9, 2.4)) < 1e-12);
  assert.ok(Math.abs(1.7 - modPositive(-0.3, 2.0)) < 1e-12);
});

test('hue clipping', () => {
  assert.equal(43.0, new Hue(43.0).value());
  assert.equal(13.0, new Hue(373.0).value());
  assert.equal(300.0, new Hue(-60.0).value());
  assert.equal(360.0, new Hue(360.0).value());
});

test('interpolate', () => {
  assert.equal(0.0, interpolateAngle(0.0, 90.0, new Fraction(0.0).value));
  assert.equal(45.0, interpolateAngle(0.0, 90.0, new Fraction(0.5).value));
  assert.equal(90.0, interpolateAngle(0.0, 90.0, new Fraction(1.0).value));
  assert.equal(90.0, interpolateAngle(0.0, 90.0, new Fraction(1.1).value));
});

test('interpolate angle', () => {
  assert.equal(15.0, interpolateAngle(0.0, 30.0, new Fraction(0.5).value));
  assert.equal(20.0, interpolateAngle(0.0, 100.0, new Fraction(0.2).value));
  assert.equal(0.0, interpolateAngle(10.0, 350.0, new Fraction(0.5).value));
  assert.equal(0.0, interpolateAngle(350.0, 10.0, new Fraction(0.5).value));
});

test('max precision', () => {
  assert.equal('0.5', maxPrecision(0.5));
  assert.equal('0.51', maxPrecision(0.51));
  assert.equal('0.512', maxPrecision(0.512));
  assert.equal('0.512', maxPrecision(0.5124));
  assert.equal('0.513', maxPrecision(0.5125));
});
