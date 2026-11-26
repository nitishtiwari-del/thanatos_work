// The `sort-by` command and the sort key functions shared with the `list`
// command, ported from `src/cli/commands/sort.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Color } from '../../color.js';
import { ColorArgIterator } from './io.js';

/**
 * Cast a double to a 32-bit signed integer like Rust's `as i32`: truncating
 * toward zero, saturating at the bounds, and mapping `NaN` to zero.
 *
 * @param {number} value
 * @returns {number}
 */
function toI32(value) {
  if (Number.isNaN(value)) {
    return 0;
  }
  if (value >= 2147483647) {
    return 2147483647;
  }
  if (value <= -2147483648) {
    return -2147483648;
  }
  return Math.trunc(value);
}

/**
 * The sort key of a color for the given sort order.
 *
 * @param {string} sortOrder
 * @param {Color} color
 * @returns {number}
 */
export function keyFunction(sortOrder, color) {
  switch (sortOrder) {
    case 'brightness':
      return toI32(color.brightness() * 1000.0);
    case 'luminance':
      return toI32(color.luminance() * 1000.0);
    case 'hue':
      return toI32(color.toLch().h * 1000.0);
    case 'chroma':
      return toI32(color.toLch().c * 1000.0);
    case 'random':
      return randomKey();
    default:
      throw new Error(`Unknown sort order: ${sortOrder}`);
  }
}

/**
 * A random sort key, like `rand::random::<i32>()`.
 *
 * @returns {number}
 */
function randomKey() {
  // A uniformly distributed 32-bit signed integer.
  const buffer = new ArrayBuffer(8);
  const view = new DataView(buffer);
  globalThis.crypto.getRandomValues(new Uint8Array(buffer));
  const value = view.getInt32(0);
  return value;
}

/**
 * The `sort-by` command: sort colors by a property, ported from the
 * `SortCommand` in `src/cli/commands/sort.rs`.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 */
export function sortBy(out, matches, config) {
  const sortOrder = matches.valueOfArg('sort-order');

  const colors = [...ColorArgIterator.fromArgs(config, colorsArg(matches))];

  if (matches.has('unique')) {
    colors.sort((a, b) => a.toU32() - b.toU32());
    const unique = [];
    for (const color of colors) {
      const last = unique[unique.length - 1];
      if (last === undefined || last.toU32() !== color.toU32()) {
        unique.push(color);
      }
    }
    colors.length = 0;
    colors.push(...unique);
  }

  // `sort_by_cached_key` is a stable sort; the colors keep their relative
  // order when their keys are equal.
  const keys = colors.map((color) => keyFunction(sortOrder, color));
  const sorted = colors
    .map((color, index) => ({ color, key: keys[index], index }))
    .sort((a, b) => a.key - b.key || a.index - b.index)
    .map((entry) => entry.color);

  if (matches.has('reverse')) {
    sorted.reverse();
  }

  for (const color of sorted) {
    out.showColor(config, color);
  }
}

/**
 * The color arguments of a command, or null if colors are read from standard
 * input.
 *
 * @param {import('../clap.js').Matches} matches
 * @returns {string[] | null}
 */
function colorsArg(matches) {
  return matches.has('color') ? matches.valuesOfArg('color') : null;
}
