// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { NAMED_COLORS } from '../named.js';
import { asI32 } from '../number.js';

/**
 * Returns a list of named colors, sorted by the perceived distance to the given
 * color, with duplicate colors removed.
 *
 * @param {import('../index.js').Color} color
 * @returns {import('../named.js').NamedColor[]}
 */
export function similarColors(color) {
  const colors = NAMED_COLORS.map((namedColor) => ({
    namedColor,
    key: asI32(1000 * namedColor.color.distanceDeltaE2000(color)),
  }));
  colors.sort((a, b) => a.key - b.key);

  /** @type {import('../named.js').NamedColor[]} */
  const unique = [];
  for (const { namedColor } of colors) {
    if (unique.length === 0 || !unique[unique.length - 1].color.equals(namedColor.color)) {
      unique.push(namedColor);
    }
  }
  return unique;
}
