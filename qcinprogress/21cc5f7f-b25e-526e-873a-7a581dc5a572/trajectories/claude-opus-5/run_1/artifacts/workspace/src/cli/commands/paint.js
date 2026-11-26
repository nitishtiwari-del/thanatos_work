// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Style } from '../../ansi.js';
import { parseColor, rustTrim } from '../../parser.js';
import { PastelError, PastelErrorKind } from '../error.js';
import { colorFromArg, PrintSpectrum } from './io.js';

/**
 * Print colored text using ANSI escape sequences.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function paintCommand(out, matches, config) {
  const fgArg = /** @type {string} */ (matches.getOne('color'));
  const fg =
    rustTrim(fgArg) === 'default' ? null : colorFromArg(config, fgArg, new PrintSpectrum());

  const bgArg = matches.getOne('on');
  let bg = null;
  if (bgArg !== undefined) {
    bg = parseColor(bgArg);
    if (bg === null) {
      throw new PastelError(PastelErrorKind.ColorParseError, bgArg);
    }
  }

  const textArgs = matches.getMany('text');
  const text = textArgs !== undefined ? textArgs.join(' ') : config.stdin.readToEnd();

  const style = new Style();

  if (fg !== null) {
    style.foreground(fg);
  }
  if (bg !== null) {
    style.on(bg);
  }

  style.bold(matches.getFlag('bold'));
  style.italic(matches.getFlag('italic'));
  style.underline(matches.getFlag('underline'));

  out.handle.write(
    `${config.brush.paint(text, style)}${matches.getFlag('no-newline') ? '' : '\n'}`,
  );
}
