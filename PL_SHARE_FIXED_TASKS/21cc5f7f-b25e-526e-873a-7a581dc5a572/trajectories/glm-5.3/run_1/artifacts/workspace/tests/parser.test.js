// Unit tests of the color parser, ported from the tests in `src/parser.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Color } from '../src/color.js';
import { parseColor } from '../src/parser.js';

/**
 * @param {number} r
 * @param {number} g
 * @param {number} b
 */
function rgb(r, g, b) {
  return Color.fromRgb(r, g, b);
}

/**
 * @param {number} r
 * @param {number} g
 * @param {number} b
 * @param {number} a
 */
function rgba(r, g, b, a) {
  return Color.fromRgba(r, g, b, a);
}

/**
 * Compare the parsed color with the expected one.
 *
 * @param {string} input
 * @param {Color} expected
 */
function assertParsesTo(input, expected) {
  const actual = parseColor(input);
  assert.ok(actual !== null, `could not parse ${JSON.stringify(input)}`);
  assert.ok(
    actual.equals(expected),
    `parsing ${JSON.stringify(input)}: expected ${expected.toString()}, got ${actual.toString()}`,
  );
}

/**
 * @param {string} input
 */
function assertDoesNotParse(input) {
  const actual = parseColor(input);
  assert.equal(actual, null, `unexpectedly parsed ${JSON.stringify(input)}`);
}

test('parse rgb hex syntax', () => {
  assertParsesTo('f09', rgb(255, 0, 153));
  assertParsesTo('#f09', rgb(255, 0, 153));
  assertParsesTo('#F09', rgb(255, 0, 153));

  assertParsesTo('#ff0099', rgb(255, 0, 153));
  assertParsesTo('#FF0099', rgb(255, 0, 153));
  assertParsesTo('ff0099', rgb(255, 0, 153));

  assertParsesTo('57A6CE', rgb(87, 166, 206));
  assertParsesTo('  #ff0077  ', rgb(255, 0, 119));

  assertDoesNotParse('#1');
  assertDoesNotParse('#12');
  assertDoesNotParse('#12345');
  assertDoesNotParse('#1234567');
  assertDoesNotParse('#hh0033');
  assertDoesNotParse('#h03');
});

test('parse rgb functional syntax', () => {
  assertParsesTo('rgb(255,0,153)', rgb(255, 0, 153));
  assertParsesTo('rgb(255, 0, 153)', rgb(255, 0, 153));
  assertParsesTo('rgb( 255 , 0 , 153 )', rgb(255, 0, 153));
  assertParsesTo('rgb(255, 0, 153.0)', rgb(255, 0, 153));
  assertParsesTo('rgb(255 0 153)', rgb(255, 0, 153));

  assertParsesTo('  rgb( 255  ,  8  ,  119 )  ', rgb(255, 8, 119));

  assertParsesTo('rgb(    255      0      119)', rgb(255, 0, 119));

  assertParsesTo('rgb(100%,0%,60%)', rgb(255, 0, 153));
  assertParsesTo('rgb(100%, 0%, 60%)', rgb(255, 0, 153));
  assertParsesTo('rgb( 100% , 0% , 60% )', rgb(255, 0, 153));
  assertParsesTo('rgb(100% 0% 60%)', rgb(255, 0, 153));

  assertParsesTo('rgb(1e2, .5e1, .5e0)', rgb(100, 5, 1));
  assertParsesTo('rgb(55% 0% 60%)', rgb(140, 0, 153));
  assertParsesTo('rgb(55.5% 0% 60%)', rgb(142, 0, 153));
  assertParsesTo('rgb(256,0,0)', rgb(255, 0, 0));
  assertParsesTo('rgb(100%,100%,-45%)', rgb(255, 255, 0));

  assertDoesNotParse('rgb(255,0)');
  assertDoesNotParse('rgb(255,0,0');
  assertDoesNotParse('rgb (256,0,0)');
  assertDoesNotParse('rgb(100%,0,0)');
  assertDoesNotParse('rgb(2550119)');
});

test('parse rgb standalone syntax', () => {
  assertParsesTo('  rgb( 255  ,  8  ,  119 )  ', rgb(255, 8, 119));

  assertParsesTo('255,0,153', rgb(255, 0, 153));
  assertParsesTo('255, 0, 153', rgb(255, 0, 153));
  assertParsesTo('  255  ,  0  ,  153   ', rgb(255, 0, 153));
  assertParsesTo('255 0 153', rgb(255, 0, 153));
  assertParsesTo('255 0 153.0', rgb(255, 0, 153));

  assertParsesTo('1,2,3', rgb(1, 2, 3));
});

test('parse hsl syntax', () => {
  assertParsesTo('hsl(280,20%,50%)', Color.fromHsl(280.0, 0.2, 0.5));
  assertParsesTo('hsl(280deg,20%,50%)', Color.fromHsl(280.0, 0.2, 0.5));
  assertParsesTo('hsl(280°,20%,50%)', Color.fromHsl(280.0, 0.2, 0.5));
  assertParsesTo('hsl(280.33001,12.3%,45.6%)', Color.fromHsl(280.33, 0.123, 0.456));
  assertParsesTo('hsl(  280 , 20% , 50%)', Color.fromHsl(280.0, 0.2, 0.5));
  assertParsesTo('hsl(270 60% 70%)', Color.fromHsl(270.0, 0.6, 0.7));

  assertParsesTo('hsl(-140°,20%,50%)', Color.fromHsl(-140.0, 0.2, 0.5));

  assertParsesTo('hsl(100grad,20%,50%)', Color.fromHsl(90.0, 0.2, 0.5));
  assertParsesTo('hsl(1.5708rad,20%,50%)', Color.fromHsl(90.05, 0.2, 0.5));
  assertParsesTo('hsl(0.25turn,20%,50%)', Color.fromHsl(90.0, 0.2, 0.5));
  assertParsesTo('hsl(50grad,20%,50%)', Color.fromHsl(45.0, 0.2, 0.5));
  assertParsesTo('hsl(0.7854rad,20%,50%)', Color.fromHsl(45.0, 0.2, 0.5));
  assertParsesTo('hsl(0.125turn,20%,50%)', Color.fromHsl(45.0, 0.2, 0.5));

  assertDoesNotParse('hsl(280,20%,50)');
  assertDoesNotParse('hsl(280,20,50%)');
  assertDoesNotParse('hsl(280%,20%,50%)');
  assertDoesNotParse('hsl(280,20%)');
});

test('parse hsv syntax', () => {
  assertParsesTo('hsv(280,20%,50%)', Color.fromHsv(280.0, 0.2, 0.5));
  assertParsesTo('hsv(280deg,20%,50%)', Color.fromHsv(280.0, 0.2, 0.5));
  assertParsesTo('hsv(280°,20%,50%)', Color.fromHsv(280.0, 0.2, 0.5));
  assertParsesTo('hsv(280.33001,12.3%,45.6%)', Color.fromHsv(280.33, 0.123, 0.456));
  assertParsesTo('hsv(  280 , 20% , 50%)', Color.fromHsv(280.0, 0.2, 0.5));
  assertParsesTo('hsv(270 60% 70%)', Color.fromHsv(270.0, 0.6, 0.7));

  assertParsesTo('hsv(-140°,20%,50%)', Color.fromHsv(-140.0, 0.2, 0.5));

  assertParsesTo('hsv(100grad,20%,50%)', Color.fromHsv(90.0, 0.2, 0.5));
  assertParsesTo('hsv(1.5708rad,20%,50%)', Color.fromHsv(90.05, 0.2, 0.5));
  assertParsesTo('hsv(0.25turn,20%,50%)', Color.fromHsv(90.0, 0.2, 0.5));
  assertParsesTo('hsv(50grad,20%,50%)', Color.fromHsv(45.0, 0.2, 0.5));
  assertParsesTo('hsv(0.7854rad,20%,50%)', Color.fromHsv(45.0, 0.2, 0.5));
  assertParsesTo('hsv(0.125turn,20%,50%)', Color.fromHsv(45.0, 0.2, 0.5));

  assertDoesNotParse('hsv(280,20%,50)');
  assertDoesNotParse('hsv(280,20,50%)');
  assertDoesNotParse('hsv(280%,20%,50%)');
  assertDoesNotParse('hsv(280,20%)');
});

test('parse gray syntax', () => {
  assertParsesTo('gray(0.2)', Color.graytone(0.2));
  assertParsesTo('gray(0.0)', Color.black());
  assertParsesTo('gray(0)', Color.black());
  assertParsesTo('gray(1.0)', Color.white());
  assertParsesTo('gray(1)', Color.white());
  assertParsesTo('gray(7.3)', Color.white());

  assertParsesTo('gray(.32)', Color.graytone(0.32));

  assertParsesTo('  gray(  0.41   ) ', Color.graytone(0.41));

  assertParsesTo('gray(20%)', Color.graytone(0.2));
  assertParsesTo('gray(0%)', Color.black());
  assertParsesTo('gray(0.0%)', Color.black());
  assertParsesTo('gray(100%)', Color.white());
  assertParsesTo('gray(50%)', Color.graytone(0.5));

  assertDoesNotParse('gray(-1)');
  assertDoesNotParse('gray(-1%)');
  assertDoesNotParse('gray(-4.%)');
});

test('parse lab syntax', () => {
  assertParsesTo('Lab(12.43,-35.5,43.4)', Color.fromLab(12.43, -35.5, 43.4, 1.0));
  assertParsesTo('lab(15,-23,43,0.5)', Color.fromLab(15.0, -23.0, 43.0, 0.5));
  assertParsesTo('CIELab(15,23,-43)', Color.fromLab(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('CIELab(15,35.5,-43.4)', Color.fromLab(15.0, 35.5, -43.4, 1.0));
  assertParsesTo('cieLab(15,-35.5,-43.4,0.4)', Color.fromLab(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('Lab(        15,  23,-43   )', Color.fromLab(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('CieLab(15,-35.5,-43.4,0.4)', Color.fromLab(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('CIELab(        15,  23,-43   )', Color.fromLab(15.0, 23.0, -43.0, 1.0));
});

test('parse oklab syntax', () => {
  assertParsesTo('okLab(12.43,-35.5,43.4)', Color.fromOkLab(12.43, -35.5, 43.4, 1.0));
  assertParsesTo('OKlab(15,-23,43,0.5)', Color.fromOkLab(15.0, -23.0, 43.0, 0.5));
  assertParsesTo('OkLab(15,23,-43)', Color.fromOkLab(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('oKLab(15,35.5,-43.4)', Color.fromOkLab(15.0, 35.5, -43.4, 1.0));
  assertParsesTo('okLab(15,-35.5,-43.4,0.4)', Color.fromOkLab(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('OKLab(        15,  23,-43   )', Color.fromOkLab(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('OKLab(15,-35.5,-43.4,0.4)', Color.fromOkLab(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('OkLab(        15,  23,-43   )', Color.fromOkLab(15.0, 23.0, -43.0, 1.0));
});

test('parse lch syntax', () => {
  assertParsesTo('Lch(12.43,-35.5,43.4)', Color.fromLch(12.43, -35.5, 43.4, 1.0));
  assertParsesTo('lch(15,-23,43,0.5)', Color.fromLch(15.0, -23.0, 43.0, 0.5));
  assertParsesTo('CIELch(15,23,-43)', Color.fromLch(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('CIELch(15,35.5,-43.4)', Color.fromLch(15.0, 35.5, -43.4, 1.0));
  assertParsesTo('cieLch(15,-35.5,-43.4,0.4)', Color.fromLch(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('Lch(        15,  23,-43   )', Color.fromLch(15.0, 23.0, -43.0, 1.0));
  assertParsesTo('CieLch(15,-35.5,-43.4,0.4)', Color.fromLch(15.0, -35.5, -43.4, 0.4));
  assertParsesTo('CIELch(        15,  23,-43   )', Color.fromLch(15.0, 23.0, -43.0, 1.0));

  assertParsesTo('lch(15,-23,43)', Color.fromLch(15.0, -23.0, 43.0, 1.0));
  assertParsesTo('lch(15,-23,43°)', Color.fromLch(15.0, -23.0, 43.0, 1.0));
  assertParsesTo('lch(15,-23,43deg)', Color.fromLch(15.0, -23.0, 43.0, 1.0));

  assertDoesNotParse('lch(15%,-23,43)');
});

test('parse oklch syntax', () => {
  assertParsesTo('oklch(0.1243,0.0355,43.4)', Color.fromOkLch(0.1243, 0.0355, 43.4, 1.0));
  assertParsesTo('OKlch(0.15,0.023,43,0.5)', Color.fromOkLch(0.15, 0.023, 43.0, 0.5));
  assertParsesTo('OkLch(0.15,0.023,43)', Color.fromOkLch(0.15, 0.023, 43.0, 1.0));
  assertParsesTo('oKLch(0.15,0.0355,43.4)', Color.fromOkLch(0.15, 0.0355, 43.4, 1.0));
  assertParsesTo('okLch(0.15,0.0355,43.4,0.4)', Color.fromOkLch(0.15, 0.0355, 43.4, 0.4));
  assertParsesTo('OKLch(        0.15,  23,43   )', Color.fromOkLch(0.15, 23.0, 43.0, 1.0));
  assertParsesTo('OKLch(0.15,0.0355,43.4,0.4)', Color.fromOkLch(0.15, 0.0355, 43.4, 0.4));
  assertParsesTo('OkLch(        0.15,  0.02,43   )', Color.fromOkLch(0.15, 0.02, 43.0, 1.0));
});

test('parse ansi 8bit syntax', () => {
  assertParsesTo('ansi_8bit(0)', Color.black());
  assertParsesTo('ansi_8bit(9)', Color.red());
  assertParsesTo('ansi_8bit(15)', Color.white());
  assertParsesTo('ansi_8bit(221)', Color.fromRgb(255, 215, 95));
  assertParsesTo('ansi_8bit(231)', Color.white());
  assertParsesTo('ansi_8bit(232)', Color.fromRgb(8, 8, 8));
  assertParsesTo('ansi_8bit(255)', Color.fromRgb(238, 238, 238));

  // whitespace
  assertParsesTo('  ansi_8bit( 0 )  ', Color.black());
  assertParsesTo('ansi_8bit(  9  )', Color.red());

  // case insensitive
  assertParsesTo('ANSI_8BIT(0)', Color.black());
  assertParsesTo('Ansi_8bit(0)', Color.black());
  assertParsesTo('Ansi_8Bit(0)', Color.black());

  // out of range
  assertDoesNotParse('ansi_8bit(256)');
  assertDoesNotParse('ansi_8bit(-1)');

  // invalid syntax
  assertDoesNotParse('ansi_8bit()');
  assertDoesNotParse('ansi_8bit(0');
});

test('parse named syntax', () => {
  assertParsesTo('black', Color.black());
  assertParsesTo('blue', Color.blue());
  assertParsesTo('Blue', Color.blue());
  assertParsesTo('BLUE', Color.blue());
  assertParsesTo('deeppink', rgb(255, 20, 147));
  assertDoesNotParse('whatever');
  assertDoesNotParse('red blue');
});

test('parse alpha syntax', () => {
  // hex
  assertParsesTo('ff0000ff', rgba(255, 0, 0, 1.0));
  assertParsesTo('#ff0000ff', rgba(255, 0, 0, 1.0));

  // rgb/rgba
  assertParsesTo('rgb(10,0,0,1)', rgba(10, 0, 0, 1.0));
  assertParsesTo('rgb(10,0,0, 1)', rgba(10, 0, 0, 1.0));
  assertParsesTo('rgba(10,0,0,1)', rgba(10, 0, 0, 1.0));
  assertParsesTo('rgba(10,0,0, 1)', rgba(10, 0, 0, 1.0));
  assertParsesTo('rgba(10,0,0,1.0)', rgba(10, 0, 0, 1.0));
  assertParsesTo('rgba(10,0,0, 1.0)', rgba(10, 0, 0, 1.0));

  // hsl/hsla
  assertParsesTo('hsl(10,50%,50%,1)', Color.fromHsla(10.0, 0.5, 0.5, 1.0));
  assertParsesTo('hsl(10,50%,50%,1.0)', Color.fromHsla(10.0, 0.5, 0.5, 1.0));
  assertParsesTo('hsla(10,50%,50%,1)', Color.fromHsla(10.0, 0.5, 0.5, 1.0));
  assertParsesTo('hsla(10,50%,50%,1.0)', Color.fromHsla(10.0, 0.5, 0.5, 1.0));

  // lab
  assertParsesTo('lab(10,30,50,1)', Color.fromLab(10.0, 30.0, 50.0, 1.0));
  assertParsesTo('lab(10,30,50,1.0)', Color.fromLab(10.0, 30.0, 50.0, 1.0));

  // alpha parsing
  assertParsesTo('rgba(10,0,0,0.5)', rgba(10, 0, 0, 0.5));
  assertParsesTo('rgba(10,0,0,50%)', rgba(10, 0, 0, 0.5));
  assertParsesTo('rgba(10,0,0,0.33)', rgba(10, 0, 0, 0.33));
  assertParsesTo('rgba(10,0,0,33%)', rgba(10, 0, 0, 0.33));

  // The alpha of a hex string does not line up nicely with decimal precision,
  // so the values are compared with three decimal places.
  assert.equal(
    alphaString(parseColor('0a000080')),
    alphaString(rgba(10, 0, 0, 0.502)),
  );
  assert.equal(
    alphaString(parseColor('0a000054')),
    alphaString(rgba(10, 0, 0, 0.329)),
  );
});

/**
 * The alpha value rounded to three decimal places.
 *
 * @param {Color|null} color
 */
function alphaString(color) {
  assert.ok(color !== null);
  return color.alpha.toFixed(3);
}
