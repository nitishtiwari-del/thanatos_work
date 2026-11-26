// Ported from the tests in src/color.rs.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Color, ColorType } from '../src/color.js';

const ColorMode = { BitDepth24: 'BitDepth24', BitDepth8: 'BitDepth8' };

test('from_hex_str_6chars', () => {
  const color = Color.fromHexStr('4ec703');
  assert.ok(color.error === undefined);
  assert.deepEqual(color.value, Color.rgb(0x4e, 0xc7, 0x03));
});

test('from_hex_str_3chars', () => {
  const color = Color.fromHexStr('4ec');
  assert.ok(color.error === undefined);
  assert.deepEqual(color.value, Color.rgb(0x44, 0xee, 0xcc));
});

test('from_hex_str_errors', () => {
  assert.ok(Color.fromHexStr('').error !== undefined);
  assert.ok(Color.fromHexStr('fffffff').error !== undefined);
  assert.ok(Color.fromHexStr('4e').error !== undefined);
  assert.ok(Color.fromHexStr('ffggff').error !== undefined);
  assert.ok(Color.fromHexStr('ff ').error !== undefined);
});

test('fg_white', () => {
  const white = Color.rgb(0xff, 0xff, 0xff);
  const style8bit = white.getStyle(ColorType.Foreground, ColorMode.BitDepth8);
  assert.equal('38;5;231', style8bit);

  const style24bit = white.getStyle(ColorType.Foreground, ColorMode.BitDepth24);
  assert.equal('38;2;255;255;255', style24bit);
});

test('bg_black', () => {
  const black = Color.rgb(0x00, 0x00, 0x00);
  const style8bit = black.getStyle(ColorType.Background, ColorMode.BitDepth8);
  assert.equal('48;5;16', style8bit);

  const style24bit = black.getStyle(ColorType.Background, ColorMode.BitDepth24);
  assert.equal('48;2;0;0;0', style24bit);
});

test('fg_red', () => {
  const red = Color.rgb(0xff, 0x00, 0x00);
  const style8bit = red.getStyle(ColorType.Foreground, ColorMode.BitDepth8);
  assert.equal('38;5;196', style8bit);

  const style24bit = red.getStyle(ColorType.Foreground, ColorMode.BitDepth24);
  assert.equal('38;2;255;0;0', style24bit);
});

test('ansi_3bit', () => {
  assert.deepEqual(Color.ansi3Bit(30), Color.fromAnsiName('ansi:black').value);
  assert.deepEqual(Color.ansi3Bit(32), Color.fromAnsiName('ansi:green').value);
  assert.deepEqual(Color.ansi3Bit(93), Color.fromAnsiName('ansi:bright_yellow').value);
  assert.deepEqual(Color.ansi3Bit(96), Color.fromAnsiName('ansi:bright_cyan').value);
});
