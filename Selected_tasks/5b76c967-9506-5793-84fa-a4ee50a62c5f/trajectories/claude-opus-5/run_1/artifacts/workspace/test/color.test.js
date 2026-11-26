// Ported from the `tests` module of src/color.rs.

import assert from 'node:assert/strict';
import test from 'node:test';

import {
  BACKGROUND,
  BIT_DEPTH_24,
  BIT_DEPTH_8,
  FOREGROUND,
  ansi3bit,
  colorStyle,
  fromHexString,
  parseColor,
  rgb,
} from '../src/color.js';

test('from_hex_str_6chars', () => {
  const color = fromHexString('4ec703');
  assert.deepEqual(rgb(0x4e, 0xc7, 0x03), color);
});

test('from_hex_str_3chars', () => {
  const color = fromHexString('4ec');
  assert.deepEqual(rgb(0x44, 0xee, 0xcc), color);
});

test('from_hex_str_errors', () => {
  for (const text of ['', 'fffffff', '4e', 'ffggff', 'ff ']) {
    assert.throws(() => fromHexString(text));
  }
});

test('fg_white', () => {
  const white = rgb(0xff, 0xff, 0xff);
  assert.equal('38;5;231', colorStyle(white, FOREGROUND, BIT_DEPTH_8));
  assert.equal('38;2;255;255;255', colorStyle(white, FOREGROUND, BIT_DEPTH_24));
});

test('bg_black', () => {
  const black = rgb(0x00, 0x00, 0x00);
  assert.equal('48;5;16', colorStyle(black, BACKGROUND, BIT_DEPTH_8));
  assert.equal('48;2;0;0;0', colorStyle(black, BACKGROUND, BIT_DEPTH_24));
});

test('fg_red', () => {
  const red = rgb(0xff, 0x00, 0x00);
  assert.equal('38;5;196', colorStyle(red, FOREGROUND, BIT_DEPTH_8));
  assert.equal('38;2;255;0;0', colorStyle(red, FOREGROUND, BIT_DEPTH_24));
});

test('ansi_3bit', () => {
  assert.deepEqual(ansi3bit(30), parseColor('ansi:black'));
  assert.deepEqual(ansi3bit(32), parseColor('ansi:green'));
  assert.deepEqual(ansi3bit(93), parseColor('ansi:bright_yellow'));
  assert.deepEqual(ansi3bit(96), parseColor('ansi:bright_cyan'));
});
