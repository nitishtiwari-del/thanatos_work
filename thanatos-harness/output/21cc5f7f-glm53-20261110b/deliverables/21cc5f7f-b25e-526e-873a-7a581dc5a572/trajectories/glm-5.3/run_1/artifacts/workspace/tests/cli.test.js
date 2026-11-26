// Unit tests of the command-line interface helpers, ported from the behavior
// of the original's command-line library: the text wrapping of `--help`
// output and the "did you mean" suggestions of unknown arguments.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { displayWidth, didYouMean, jaro, wrapText, Command } from '../src/cli/clap.js';

test('display width', () => {
  assert.equal(0, displayWidth(''));
  assert.equal(6, displayWidth('pastel'));
  assert.equal(1, displayWidth('°'));
  assert.equal(1, displayWidth('…'));
});

test('wrap text keeps short lines', () => {
  assert.equal('pastel', wrapText('pastel', 20));
  assert.equal('pastel colors\n', wrapText('pastel colors\n', 20));
  assert.equal('pastel\ncolors\n', wrapText('pastel colors\n', 7));
});

test('wrap text breaks lines at spaces', () => {
  assert.equal('pastel\ncolors', wrapText('pastel colors', 7));
  assert.equal('pastel colors\nare nice', wrapText('pastel colors are nice', 14));
});

test('wrap text keeps the indent of the source line', () => {
  assert.equal('  pastel\n  colors', wrapText('  pastel colors', 9));
});

test('wrap text keeps trailing whitespace when it fits', () => {
  // A trailing space is kept when it fits within the width ...
  assert.equal('tritanopia \n', wrapText('tritanopia \n', 11));
  assert.equal('or tritanopia \n', wrapText('or tritanopia \n', 14));
  // ... and moved to a line of its own, which renders as an empty line, when
  // it does not.
  assert.equal('tritanopia\n\n', wrapText('tritanopia \n', 10));
  assert.equal('or tritanopia\n\n', wrapText('or tritanopia \n', 13));
});

test('wrap text keeps empty lines', () => {
  assert.equal('a\n\nb', wrapText('a\n\nb', 20));
});

test('jaro similarity', () => {
  assert.equal(1, jaro('pastel', 'pastel'));
  assert.equal(0, jaro('abc', 'xyz'));
  assert.equal(0, jaro('', 'abc'));
  // A single matching character: (1/1 + 1/10 + 1/1) / 3.
  assert.ok(Math.abs(0.7 - jaro('c', 'color-mode')) < 1e-12);
  // The transpositions are counted over the matched characters, halved with
  // integer division.
  assert.ok(Math.abs(0.7094757094757095 - jaro('rgb-color', 'force-color')) < 1e-12);
  assert.ok(Math.abs(0.6523809523809524 - jaro('x-color', 'color-mode')) < 1e-12);
});

test('did you mean', () => {
  assert.deepEqual(['paint'], didYouMean('pant', ['paint', 'mix', 'show']));
  assert.deepEqual([], didYouMean('zzz', ['paint', 'mix', 'show']));
  // The most similar candidate comes last, so that callers can take it with
  // `pop()` like the original does.
  const longs = ['force-color', 'color-mode', 'color-picker', 'help', 'version'];
  // Only the closest candidate is above the threshold.
  assert.deepEqual(['force-color'], didYouMean('rgb-color', longs));
  assert.deepEqual([], didYouMean('rgbcolor', longs));
  assert.deepEqual([], didYouMean('bold', longs));
  // Several candidates can pass the threshold; they are ordered by
  // increasing confidence, so that callers take the closest one with `pop()`
  // like the original does.
  assert.deepEqual(['color-mode', 'color-picker'], didYouMean('colorspace', longs));
  assert.deepEqual(['color-picker', 'color-mode'], didYouMean('colour', longs));
  assert.equal('color-picker', didYouMean('colorspace', longs).pop());
  assert.equal('color-mode', didYouMean('colour', longs).pop());
  assert.equal('force-color', didYouMean('rgb-color', longs).pop());
});

test('usage names follow the name of the executable', () => {
  // The name of the program itself comes from the executable, like the
  // original's command line library takes it from `argv[0]`.
  const root = new Command('pastel');
  const mix = new Command('mix');
  root.subcommands.push(mix);
  mix.parent = root;

  assert.equal('pastel', root.usageName());
  assert.equal('pastel mix', mix.usageName());

  root.binName = 'foo';
  assert.equal('foo', root.usageName());
  assert.equal('foo mix', mix.usageName());
});
