// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Brush, Mode, Style, ansiStyle, fromAnsi8Bit, toAnsi8Bit } from '../src/ansi.js';
import { Color } from '../src/index.js';
import { assertColorEqual } from './helpers.js';

test('the lower 16 ANSI colors', () => {
  assertColorEqual(fromAnsi8Bit(0), Color.black());
  assertColorEqual(fromAnsi8Bit(9), Color.red());
  assertColorEqual(fromAnsi8Bit(15), Color.white());
});

test('the ANSI color cube', () => {
  assertColorEqual(fromAnsi8Bit(16), Color.black());
  assertColorEqual(fromAnsi8Bit(17), Color.fromRGB(0, 0, 95));
  assertColorEqual(fromAnsi8Bit(72), Color.fromRGB(95, 175, 135));
  assertColorEqual(fromAnsi8Bit(221), Color.fromRGB(255, 215, 95));
  assertColorEqual(fromAnsi8Bit(231), Color.white());
});

test('the ANSI grayscale ramp', () => {
  assertColorEqual(fromAnsi8Bit(232), Color.fromRGB(8, 8, 8));
  assertColorEqual(fromAnsi8Bit(242), Color.fromRGB(108, 108, 108));
  assertColorEqual(fromAnsi8Bit(255), Color.fromRGB(238, 238, 238));
});

test('approximating the lower 16 colors', () => {
  assert.equal(toAnsi8Bit(Color.black()), 16);
  assert.equal(toAnsi8Bit(Color.white()), 231);

  assert.equal(toAnsi8Bit(Color.red()), 196);
  assert.equal(toAnsi8Bit(Color.green()), 28);
  assert.equal(toAnsi8Bit(Color.blue()), 21);

  assert.equal(toAnsi8Bit(Color.lime()), 46);
  assert.equal(toAnsi8Bit(Color.yellow()), 226);
  assert.equal(toAnsi8Bit(Color.fuchsia()), 201);
  assert.equal(toAnsi8Bit(Color.aqua()), 51);
  assert.equal(toAnsi8Bit(Color.gray()), 244);

  assert.equal(toAnsi8Bit(Color.black().lighten(0.01)), 16);
});

test('approximating cube colors', () => {
  assert.equal(toAnsi8Bit(Color.fromRGB(95, 175, 135)), 72);
  assert.equal(toAnsi8Bit(Color.fromRGB(255, 215, 95)), 221);
});

test('approximating grays', () => {
  assert.equal(toAnsi8Bit(Color.fromRGB(8, 8, 8)), 232);
  assert.equal(toAnsi8Bit(Color.fromRGB(108, 108, 108)), 242);
  assert.equal(toAnsi8Bit(Color.fromRGB(238, 238, 238)), 255);
});

test('escape sequences', () => {
  assert.equal(new Style().escapeSequence(Mode.TrueColor), '\x1b[0m');

  assert.equal(ansiStyle(Color.red()).escapeSequence(Mode.TrueColor), '\x1b[38;2;255;0;0m');
  assert.equal(ansiStyle(Color.red()).escapeSequence(Mode.Ansi8Bit), '\x1b[38;5;196m');

  assert.equal(
    ansiStyle(Color.red())
      .on(Color.blue())
      .bold(true)
      .italic(true)
      .underline(true)
      .escapeSequence(Mode.TrueColor),
    '\x1b[38;2;255;0;0;48;2;0;0;255;1;3;4m',
  );
});

test('painting with a brush', () => {
  const ansi = Brush.fromMode(Mode.TrueColor);
  assert.equal(
    ansi.paint('hello', ansiStyle(Color.red()).bold(true)),
    '\x1b[38;2;255;0;0;1mhello\x1b[0m',
  );

  const off = Brush.fromMode(null);
  assert.equal(off.paint('hello', ansiStyle(Color.red())), 'hello');
});

test('the color mode is taken from the environment only for a terminal', () => {
  assert.equal(Brush.fromEnvironment(false, { COLORTERM: 'truecolor' }).mode, null);
  assert.equal(Brush.fromEnvironment(true, { COLORTERM: 'truecolor' }).mode, Mode.TrueColor);
  assert.equal(Brush.fromEnvironment(true, { COLORTERM: 'xyz' }).mode, Mode.Ansi8Bit);
  assert.equal(Brush.fromEnvironment(true, { NO_COLOR: '1' }).mode, null);
  assert.equal(Brush.fromEnvironment(true, { PASTEL_COLOR_MODE: '8bit' }).mode, Mode.Ansi8Bit);
});
