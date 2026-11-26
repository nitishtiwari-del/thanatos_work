// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Brush, Mode } from '../../ansi.js';
import { Color } from '../../index.js';
import { Canvas } from '../hdcanvas.js';

/**
 * @param {import('../output.js').Output} out
 * @param {import('../config.js').Config} config
 * @param {string} mode one of the {@link Mode} values
 */
function printBoard(out, config, mode) {
  // These colors have been chosen/computed such that the perceived color
  // difference (CIE delta-E 2000) to the closest ANSI 8-bit color is maximal.
  const c1 = Color.fromRGB(73, 39, 50);
  const c2 = Color.fromRGB(16, 51, 30);
  const c3 = Color.fromRGB(29, 54, 90);

  const width = config.colorcheckWidth;

  const canvas = new Canvas(
    width + 2 * config.padding,
    3 * width + 3 * config.padding,
    Brush.fromMode(mode),
  );

  canvas.drawRect(config.padding, config.padding, width, width, c1);
  canvas.drawRect(config.padding, 2 * config.padding + width, width, width, c2);
  canvas.drawRect(config.padding, 3 * config.padding + 2 * width, width, width, c3);

  canvas.print(out.handle);
}

/**
 * Check if the terminal emulator supports 24-bit colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function colorcheckCommand(out, matches, config) {
  out.handle.writeLine('\n8-bit mode:');
  printBoard(out, config, Mode.Ansi8Bit);

  out.handle.writeLine('24-bit mode:');
  printBoard(out, config, Mode.TrueColor);

  out.handle.writeLine(
    'If your terminal emulator supports 24-bit colors, you should see three square color ' +
      'panels in the lower row and the colors should look similar (but slightly different ' +
      'from) the colors in the top row panels.\nThe panels in the lower row should look ' +
      'like squares that are filled with a uniform color (no stripes or other artifacts).\n' +
      '\n' +
      'You can also open https://github.com/sharkdp/pastel/blob/master/doc/colorcheck.md in ' +
      'a browser to compare how the output should look like.',
  );
}
