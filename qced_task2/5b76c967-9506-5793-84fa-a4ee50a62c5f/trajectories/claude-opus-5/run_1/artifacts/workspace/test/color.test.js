// The tests of `src/color.rs` of the original.

import assert from 'node:assert/strict';
import test from 'node:test';

import { ColorMode, ColorType, fromHexStr, getColorStyle, parseColor, rgb } from '../src/color.js';

test('from_hex_str_6chars', () => {
  const color = fromHexStr('4ec703');
  assert.deepEqual(rgb(0x4e, 0xc7, 0x03), color);
});

test('from_hex_str_3chars', () => {
  const color = fromHexStr('4ec');
  assert.deepEqual(rgb(0x44, 0xee, 0xcc), color);
});

test('from_hex_str_errors', () => {
  for (const input of ['', 'fffffff', '4e', 'ffggff', 'ff ']) {
    assert.throws(() => fromHexStr(input));
  }
});

test('fg_white', () => {
  const white = rgb(0xff, 0xff, 0xff);
  assert.equal(getColorStyle(white, ColorType.Foreground, ColorMode.BitDepth8), '38;5;231');
  assert.equal(
    getColorStyle(white, ColorType.Foreground, ColorMode.BitDepth24),
    '38;2;255;255;255'
  );
});

test('bg_black', () => {
  const black = rgb(0x00, 0x00, 0x00);
  assert.equal(getColorStyle(black, ColorType.Background, ColorMode.BitDepth8), '48;5;16');
  assert.equal(getColorStyle(black, ColorType.Background, ColorMode.BitDepth24), '48;2;0;0;0');
});

test('fg_red', () => {
  const red = rgb(0xff, 0x00, 0x00);
  assert.equal(getColorStyle(red, ColorType.Foreground, ColorMode.BitDepth8), '38;5;196');
  assert.equal(getColorStyle(red, ColorType.Foreground, ColorMode.BitDepth24), '38;2;255;0;0');
});

test('ansi_3bit', () => {
  assert.deepEqual({ kind: 'Ansi3Bit', code: 30 }, parseColor('ansi:black'));
  assert.deepEqual({ kind: 'Ansi3Bit', code: 32 }, parseColor('ansi:green'));
  assert.deepEqual({ kind: 'Ansi3Bit', code: 93 }, parseColor('ansi:bright_yellow'));
  assert.deepEqual({ kind: 'Ansi3Bit', code: 96 }, parseColor('ansi:bright_cyan'));
});
