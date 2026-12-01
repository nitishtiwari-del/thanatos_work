// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { asI32 } from '../../number.js';
import { defaultRng } from '../../random.js';
import { colorArgs } from './io.js';

/**
 * The sort key of a color for the given sort order.
 *
 * @param {string} sortOrder
 * @param {import('../../index.js').Color} color
 * @returns {number}
 */
export function keyFunction(sortOrder, color) {
  switch (sortOrder) {
    case 'brightness':
      return asI32(color.brightness() * 1000);
    case 'luminance':
      return asI32(color.luminance() * 1000);
    case 'hue':
      return asI32(color.toLCh().h * 1000);
    case 'chroma':
      return asI32(color.toLCh().c * 1000);
    default:
      return defaultRng.nextI32();
  }
}

/**
 * Sort a list of colors by the given property.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function sortCommand(out, matches, config) {
  const sortOrder = /** @type {string} */ (matches.getOne('sort-order'));

  /** @type {import('../../index.js').Color[]} */
  let colors = [];
  for (const color of colorArgs(config, matches.getMany('color'))) {
    colors.push(color);
  }

  if (matches.getFlag('unique')) {
    colors = dedupBy(stableSortBy(colors, (color) => color.toU32()), (color) => color.toU32());
  }

  colors = stableSortBy(colors, (color) => keyFunction(sortOrder, color));

  if (matches.getFlag('reverse')) {
    colors.reverse();
  }

  for (const color of colors) {
    out.showColor(config, color);
  }
}

/**
 * Sort by a cached key, keeping the relative order of equal elements.
 *
 * @template T
 * @param {T[]} items
 * @param {(item: T) => number} key
 * @returns {T[]}
 */
export function stableSortBy(items, key) {
  return items
    .map((item) => ({ item, key: key(item) }))
    .sort((a, b) => a.key - b.key)
    .map((entry) => entry.item);
}

/**
 * Remove consecutive elements with the same key.
 *
 * @template T
 * @param {T[]} items
 * @param {(item: T) => number} key
 * @returns {T[]}
 */
function dedupBy(items, key) {
  /** @type {T[]} */
  const unique = [];
  for (const item of items) {
    if (unique.length === 0 || key(unique[unique.length - 1]) !== key(item)) {
      unique.push(item);
    }
  }
  return unique;
}
