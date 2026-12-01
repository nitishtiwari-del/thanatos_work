// The `paint` command: print colored text, ported from
// `src/cli/commands/paint.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { readSync } from 'node:fs';

import { Config } from '../config.js';
import { fromColorArg, PrintSpectrum } from './io.js';
import { PastelError } from '../error.js';
import { Style } from '../../ansi.js';
import { Color } from '../../color.js';
import { parseColor } from '../../parser.js';

/**
 * The `paint` command: print colored text.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function paint(out, matches, config) {
  const fgValue = matches.valueOfArg('color');
  let fg = null;
  if (fgValue.trim() !== 'default') {
    fg = fromColorArg(config, fgValue, new PrintSpectrum(true));
  }

  let bg = null;
  const bgValue = matches.has('on') ? matches.valueOfArg('on') : null;
  if (bgValue !== null) {
    bg = parseColorOrError(bgValue);
  }

  let text;
  if (matches.has('text')) {
    text = matches.valuesOfArg('text').join(' ');
  } else {
    text = readAllStdin();
  }

  const style = new Style();
  if (fg !== null) {
    style.foreground(fg);
  }
  if (bg !== null) {
    style.on(bg);
  }
  style.bold(matches.has('bold'));
  style.italic(matches.has('italic'));
  style.underline(matches.has('underline'));

  out.handle.write(config.brush.paint(text, style));
  if (!matches.has('no-newline')) {
    out.handle.write('\n');
  }
}

/**
 * @param {string} value
 * @returns {Color}
 */
function parseColorOrError(value) {
  const color = parseColor(value);
  if (color === null) {
    throw new PastelError('color-parse-error', { color: value });
  }
  return color;
}

/**
 * Read all of standard input as a string, like `io::read_to_string`.
 *
 * @returns {string}
 */
export function readAllStdin() {
  const chunks = [];
  const size = 65536;
  while (true) {
    const buffer = Buffer.alloc(size);
    const read = readSync(0, buffer, 0, size);
    if (read === 0) {
      break;
    }
    chunks.push(buffer.subarray(0, read));
  }
  return Buffer.concat(chunks).toString('utf8');
}
