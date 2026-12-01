// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { ansiStyle } from '../../ansi.js';
import { NAMED_COLORS } from '../../named.js';
import { keyFunction, stableSortBy } from './sort.js';

/**
 * Show the list of available color names.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function listCommand(out, matches, config) {
  const sortOrder = /** @type {string} */ (matches.getOne('sort-order'));

  const sorted = stableSortBy([...NAMED_COLORS], (namedColor) =>
    keyFunction(sortOrder, namedColor.color),
  );

  /** @type {import('../../named.js').NamedColor[]} */
  const colors = [];
  for (const namedColor of sorted) {
    if (colors.length === 0 || !colors[colors.length - 1].color.equals(namedColor.color)) {
      colors.push(namedColor);
    }
  }

  if (config.interactiveMode) {
    for (const namedColor of colors) {
      const bg = namedColor.color;
      const fg = bg.textColor();
      out.handle.writeLine(
        config.brush.paint(` ${namedColor.name.padEnd(24)}`, ansiStyle(fg).on(bg)),
      );
    }
  } else {
    for (const namedColor of colors) {
      out.handle.writeLine(namedColor.name);
    }
  }
}
