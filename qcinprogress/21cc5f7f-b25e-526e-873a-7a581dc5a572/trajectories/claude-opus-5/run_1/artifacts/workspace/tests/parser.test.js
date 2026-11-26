// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Color, Format } from '../src/index.js';
import { parseColor } from '../src/parser.js';
import { assertColorEqual } from './helpers.js';

/**
 * @param {string} input
 * @param {Color} expected
 */
function assertParses(input, expected) {
  const parsed = parseColor(input);
  assert.ok(parsed !== null, `expected ${input} to parse`);
  assertColorEqual(parsed, expected, `${input} parsed as ${parsed.toRGBHexString(true)}`);
}

/**
 * @param {string} input
 */
function assertRejects(input) {
  assert.equal(parseColor(input), null, `expected ${input} to be rejected`);
}

const rgb = Color.fromRGB;
const rgba = Color.fromRGBA;

test('hexadecimal syntax', () => {
  assertParses('f09', rgb(255, 0, 153));
  assertParses('#f09', rgb(255, 0, 153));
  assertParses('#F09', rgb(255, 0, 153));

  assertParses('#ff0099', rgb(255, 0, 153));
  assertParses('#FF0099', rgb(255, 0, 153));
  assertParses('ff0099', rgb(255, 0, 153));

  assertParses('57A6CE', rgb(87, 166, 206));
  assertParses('  #ff0077  ', rgb(255, 0, 119));

  assertRejects('#1');
  assertRejects('#12');
  assertRejects('#12345');
  assertRejects('#1234567');
  assertRejects('#hh0033');
  assertRejects('#h03');
});

test('functional RGB syntax', () => {
  assertParses('rgb(255,0,153)', rgb(255, 0, 153));
  assertParses('rgb(255, 0, 153)', rgb(255, 0, 153));
  assertParses('rgb( 255 , 0 , 153 )', rgb(255, 0, 153));
  assertParses('rgb(255, 0, 153.0)', rgb(255, 0, 153));
  assertParses('rgb(255 0 153)', rgb(255, 0, 153));

  assertParses('  rgb( 255  ,  8  ,  119 )  ', rgb(255, 8, 119));

  assertParses('rgb(100%,0%,49.8%)', rgb(255, 0, 127));
  assertParses('rgb(100%,0%,60%)', rgb(255, 0, 153));
  assertParses('rgb(100%,0%,46.7%)', rgb(255, 0, 119));
  assertParses('rgb(1%,21.2%,46.7%)', rgb(3, 54, 119));
  assertParses('rgb(255 0 119)', rgb(255, 0, 119));
  assertParses('rgb(    255      0      119)', rgb(255, 0, 119));

  assertParses('rgb(100% 0% 60%)', rgb(255, 0, 153));
  assertParses('rgb( 100% , 0% , 60% )', rgb(255, 0, 153));

  assertParses('rgb(1e2, .5e1, .5e0)', rgb(100, 5, 1));
  assertParses('rgb(55% 0% 60%)', rgb(140, 0, 153));
  assertParses('rgb(55.5% 0% 60%)', rgb(142, 0, 153));
  assertParses('rgb(256,0,0)', rgb(255, 0, 0));
  assertParses('rgb(100%,100%,-45%)', rgb(255, 255, 0));

  assertRejects('rgb(255,0)');
  assertRejects('rgb(255,0,0');
  assertRejects('rgb (256,0,0)');
  assertRejects('rgb(100%,0,0)');
  assertRejects('rgb(2550119)');
});

test('standalone RGB syntax', () => {
  assertParses('255,0,153', rgb(255, 0, 153));
  assertParses('255, 0, 153', rgb(255, 0, 153));
  assertParses('  255  ,  0  ,  153   ', rgb(255, 0, 153));
  assertParses('255 0 153', rgb(255, 0, 153));
  assertParses('255 0 153.0', rgb(255, 0, 153));
  assertParses('1,2,3', rgb(1, 2, 3));
});

test('HSL syntax', () => {
  assertParses('hsl(280,20%,50%)', Color.fromHSL(280, 0.2, 0.5));
  assertParses('hsl(280deg,20%,50%)', Color.fromHSL(280, 0.2, 0.5));
  assertParses('hsl(280°,20%,50%)', Color.fromHSL(280, 0.2, 0.5));
  assertParses('hsl(280.33001,12.3%,45.6%)', Color.fromHSL(280.33, 0.123, 0.456));
  assertParses('hsl(  280 , 20% , 50%)', Color.fromHSL(280, 0.2, 0.5));
  assertParses('hsl(270 60% 70%)', Color.fromHSL(270, 0.6, 0.7));
  assertParses('hsl(-140°,20%,50%)', Color.fromHSL(-140, 0.2, 0.5));

  assertParses('hsl(100grad,20%,50%)', Color.fromHSL(90, 0.2, 0.5));
  assertParses('hsl(1.5708rad,20%,50%)', Color.fromHSL(90.05, 0.2, 0.5));
  assertParses('hsl(0.25turn,20%,50%)', Color.fromHSL(90, 0.2, 0.5));
  assertParses('hsl(50grad,20%,50%)', Color.fromHSL(45, 0.2, 0.5));
  assertParses('hsl(0.7854rad,20%,50%)', Color.fromHSL(45, 0.2, 0.5));
  assertParses('hsl(0.125turn,20%,50%)', Color.fromHSL(45, 0.2, 0.5));

  assertRejects('hsl(280,20%,50)');
  assertRejects('hsl(280,20,50%)');
  assertRejects('hsl(280%,20%,50%)');
  assertRejects('hsl(280,20%)');
});

test('HSV syntax', () => {
  assertParses('hsv(280,20%,50%)', Color.fromHSV(280, 0.2, 0.5));
  assertParses('hsv(280deg,20%,50%)', Color.fromHSV(280, 0.2, 0.5));
  assertParses('hsv(280°,20%,50%)', Color.fromHSV(280, 0.2, 0.5));
  assertParses('hsv(280.33001,12.3%,45.6%)', Color.fromHSV(280.33, 0.123, 0.456));
  assertParses('hsv(  280 , 20% , 50%)', Color.fromHSV(280, 0.2, 0.5));
  assertParses('hsv(270 60% 70%)', Color.fromHSV(270, 0.6, 0.7));
  assertParses('hsv(-140°,20%,50%)', Color.fromHSV(-140, 0.2, 0.5));

  assertParses('hsv(100grad,20%,50%)', Color.fromHSV(90, 0.2, 0.5));
  assertParses('hsv(1.5708rad,20%,50%)', Color.fromHSV(90.05, 0.2, 0.5));
  assertParses('hsv(0.25turn,20%,50%)', Color.fromHSV(90, 0.2, 0.5));

  assertRejects('hsv(280,20%,50)');
  assertRejects('hsv(280,20,50%)');
  assertRejects('hsv(280%,20%,50%)');
  assertRejects('hsv(280,20%)');
});

test('gray syntax', () => {
  assertParses('gray(0.2)', Color.graytone(0.2));
  assertParses('gray(0.0)', Color.black());
  assertParses('gray(0)', Color.black());
  assertParses('gray(1.0)', Color.white());
  assertParses('gray(1)', Color.white());
  assertParses('gray(7.3)', Color.white());
  assertParses('gray(.32)', Color.graytone(0.32));
  assertParses('  gray(  0.41   ) ', Color.graytone(0.41));

  assertParses('gray(20%)', Color.graytone(0.2));
  assertParses('gray(0%)', Color.black());
  assertParses('gray(0.0%)', Color.black());
  assertParses('gray(100%)', Color.white());
  assertParses('gray(50%)', Color.graytone(0.5));

  assertRejects('gray(-1)');
  assertRejects('gray(-1%)');
  assertRejects('gray(-4.%)');
});

test('Lab syntax', () => {
  assertParses('Lab(12.43,-35.5,43.4)', Color.fromLab(12.43, -35.5, 43.4, 1));
  assertParses('lab(15,-23,43,0.5)', Color.fromLab(15, -23, 43, 0.5));
  assertParses('CIELab(15,23,-43)', Color.fromLab(15, 23, -43, 1));
  assertParses('CIELab(15,35.5,-43.4)', Color.fromLab(15, 35.5, -43.4, 1));
  assertParses('cieLab(15,-35.5,-43.4,0.4)', Color.fromLab(15, -35.5, -43.4, 0.4));
  assertParses('Lab(        15,  23,-43   )', Color.fromLab(15, 23, -43, 1));
  assertParses('CieLab(15,-35.5,-43.4,0.4)', Color.fromLab(15, -35.5, -43.4, 0.4));
});

test('OkLab syntax', () => {
  assertParses('okLab(12.43,-35.5,43.4)', Color.fromOkLab(12.43, -35.5, 43.4, 1));
  assertParses('OKlab(15,-23,43,0.5)', Color.fromOkLab(15, -23, 43, 0.5));
  assertParses('OkLab(15,23,-43)', Color.fromOkLab(15, 23, -43, 1));
  assertParses('oKLab(15,35.5,-43.4)', Color.fromOkLab(15, 35.5, -43.4, 1));
  assertParses('okLab(15,-35.5,-43.4,0.4)', Color.fromOkLab(15, -35.5, -43.4, 0.4));
  assertParses('OKLab(        15,  23,-43   )', Color.fromOkLab(15, 23, -43, 1));
});

test('LCh syntax', () => {
  assertParses('Lch(12.43,-35.5,43.4)', Color.fromLCh(12.43, -35.5, 43.4, 1));
  assertParses('lch(15,-23,43,0.5)', Color.fromLCh(15, -23, 43, 0.5));
  assertParses('CIELch(15,23,-43)', Color.fromLCh(15, 23, -43, 1));
  assertParses('cieLch(15,-35.5,-43.4,0.4)', Color.fromLCh(15, -35.5, -43.4, 0.4));
  assertParses('Lch(        15,  23,-43   )', Color.fromLCh(15, 23, -43, 1));

  assertParses('lch(15,-23,43)', Color.fromLCh(15, -23, 43, 1));
  assertParses('lch(15,-23,43°)', Color.fromLCh(15, -23, 43, 1));
  assertParses('lch(15,-23,43deg)', Color.fromLCh(15, -23, 43, 1));

  assertRejects('lch(15%,-23,43)');
});

test('OkLCh syntax', () => {
  assertParses('oklch(0.1243,0.0355,43.4)', Color.fromOkLCh(0.1243, 0.0355, 43.4, 1));
  assertParses('OKlch(0.15,0.023,43,0.5)', Color.fromOkLCh(0.15, 0.023, 43, 0.5));
  assertParses('OkLch(0.15,0.023,43)', Color.fromOkLCh(0.15, 0.023, 43, 1));
  assertParses('okLch(0.15,0.0355,43.4,0.4)', Color.fromOkLCh(0.15, 0.0355, 43.4, 0.4));
  assertParses('OKLch(        0.15,  23,43   )', Color.fromOkLCh(0.15, 23, 43, 1));
});

test('ANSI 8-bit syntax', () => {
  assertParses('ansi_8bit(0)', Color.black());
  assertParses('ansi_8bit(9)', Color.red());
  assertParses('ansi_8bit(15)', Color.white());
  assertParses('ansi_8bit(221)', rgb(255, 215, 95));
  assertParses('ansi_8bit(231)', Color.white());
  assertParses('ansi_8bit(232)', rgb(8, 8, 8));
  assertParses('ansi_8bit(255)', rgb(238, 238, 238));

  // whitespace
  assertParses('  ansi_8bit( 0 )  ', Color.black());
  assertParses('ansi_8bit(  9  )', Color.red());

  // case insensitive
  assertParses('ANSI_8BIT(0)', Color.black());
  assertParses('Ansi_8bit(0)', Color.black());
  assertParses('Ansi_8Bit(0)', Color.black());

  // out of range
  assertRejects('ansi_8bit(256)');
  assertRejects('ansi_8bit(-1)');

  // invalid syntax
  assertRejects('ansi_8bit()');
  assertRejects('ansi_8bit(0');
});

test('named colors', () => {
  assertParses('black', Color.black());
  assertParses('blue', Color.blue());
  assertParses('Blue', Color.blue());
  assertParses('BLUE', Color.blue());
  assertParses('deeppink', rgb(255, 20, 147));
  assertRejects('whatever');
  assertRejects('red blue');
});

test('alpha channels', () => {
  assertParses('ff0000ff', rgba(255, 0, 0, 1));
  assertParses('#ff0000ff', rgba(255, 0, 0, 1));

  assertParses('rgb(10,0,0,1)', rgba(10, 0, 0, 1));
  assertParses('rgb(10,0,0, 1)', rgba(10, 0, 0, 1));
  assertParses('rgba(10,0,0,1)', rgba(10, 0, 0, 1));
  assertParses('rgba(10,0,0,1.0)', rgba(10, 0, 0, 1));

  assertParses('hsl(10,50%,50%,1)', Color.fromHSLA(10, 0.5, 0.5, 1));
  assertParses('hsla(10,50%,50%,1.0)', Color.fromHSLA(10, 0.5, 0.5, 1));

  assertParses('lab(10,30,50,1)', Color.fromLab(10, 30, 50, 1));
  assertParses('lab(10,30,50,1.0)', Color.fromLab(10, 30, 50, 1));

  assertParses('rgba(10,0,0,0.5)', rgba(10, 0, 0, 0.5));
  assertParses('rgba(10,0,0,50%)', rgba(10, 0, 0, 0.5));
  assertParses('rgba(10,0,0,0.33)', rgba(10, 0, 0, 0.33));
  assertParses('rgba(10,0,0,33%)', rgba(10, 0, 0, 0.33));

  // Hexadecimal alpha does not line up nicely with decimal precision, so
  // compare the rounded representation instead.
  assert.equal(
    /** @type {Color} */ (parseColor('0a000080')).toRGBFloatString(Format.Spaces),
    rgba(10, 0, 0, 0.502).toRGBFloatString(Format.Spaces),
  );
  assert.equal(
    /** @type {Color} */ (parseColor('0a000054')).toRGBFloatString(Format.Spaces),
    rgba(10, 0, 0, 0.329).toRGBFloatString(Format.Spaces),
  );
});

test('non-finite components', () => {
  // `nan` and `inf` are accepted by the underlying float parser, and the
  // resulting components are clamped to the edge of the gamut.
  assertParses('rgb(nan,nan,nan)', Color.white());
  assertParses('rgb(inf,inf,inf)', Color.white());

  // A sign is only recognised in front of an ordinary number, and `infinity`
  // only ever contributes its first three characters.
  assertRejects('rgb(-inf,0,0)');
  assertRejects('rgb(infinity,infinity,infinity)');

  // The exponent of a float is parsed with a cut, which aborts the whole
  // alternation instead of trying the next notation.
  assertRejects('rgb(1e,0,0)');
});
