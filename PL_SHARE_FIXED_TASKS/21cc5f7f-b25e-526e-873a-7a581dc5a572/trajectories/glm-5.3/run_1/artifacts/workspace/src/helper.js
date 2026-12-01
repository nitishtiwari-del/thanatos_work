// Shared helpers for color arithmetic, ported from the original `pastel`
// library (`src/helper.rs`).
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import * as numbers from './numbers.js';

/** The largest number of decimal places kept when rendering values. */
export const MAX_PRECISION = 3;

/**
 * Whether a character has the Unicode White_Space property, which Rust's
 * `str::trim` removes from both ends of a string.
 *
 * @param {string} char
 * @returns {boolean}
 */
function isWhitespace(char) {
  const codePoint = /** @type {number} */ (char.codePointAt(0));
  return (
    (codePoint >= 0x09 && codePoint <= 0x0d) ||
    codePoint === 0x20 ||
    codePoint === 0x85 ||
    codePoint === 0xa0 ||
    codePoint === 0x1680 ||
    (codePoint >= 0x2000 && codePoint <= 0x200a) ||
    codePoint === 0x2028 ||
    codePoint === 0x2029 ||
    codePoint === 0x202f ||
    codePoint === 0x205f ||
    codePoint === 0x3000
  );
}

/**
 * Remove the whitespace from both ends of a string, like Rust's `str::trim`.
 *
 * @param {string} text
 * @returns {string}
 */
export function trim(text) {
  const chars = [...text];
  let start = 0;
  let end = chars.length;
  while (start < end && isWhitespace(chars[start])) {
    start += 1;
  }
  while (end > start && isWhitespace(chars[end - 1])) {
    end -= 1;
  }
  return chars.slice(start, end).join('');
}

/**
 * Euclidean modulo that always returns a value in `[0, rhs)`.
 *
 * @param {number} lhs
 * @param {number} rhs
 * @returns {number}
 */
export function modPositive(lhs, rhs) {
  return ((lhs % rhs) + rhs) % rhs;
}

/**
 * Clamp `x` into `[lower, upper]`, using the `NaN`-ignoring min/max of the Rust
 * runtime: a `NaN` input is replaced by the upper bound.
 *
 * @param {number} lower
 * @param {number} upper
 * @param {number} x
 * @returns {number}
 */
export function clamp(lower, upper, x) {
  return numbers.max(numbers.min(upper, x), lower);
}

/**
 * Linearly interpolate between two values.
 *
 * @param {number} a - value at fraction 0
 * @param {number} b - value at fraction 1
 * @param {number} fraction - interpolation factor
 * @returns {number}
 */
export function interpolate(a, b, fraction) {
  return a + fraction * (b - a);
}

/**
 * Interpolate between two angles, taking the shortest path around the circle.
 *
 * @param {number} a - angle at fraction 0, in degrees
 * @param {number} b - angle at fraction 1, in degrees
 * @param {number} fraction - interpolation factor
 * @returns {number}
 */
export function interpolateAngle(a, b, fraction) {
  const paths = [
    [a, b],
    [a, b + 360.0],
    [a + 360.0, b],
  ];
  // The original uses `min_by`, which keeps the first path when two distances
  // are equal.
  let shortest = paths[0];
  let shortestDistance = Math.abs(shortest[0] - shortest[1]);
  for (const path of paths.slice(1)) {
    const distance = Math.abs(path[0] - path[1]);
    if (distance < shortestDistance) {
      shortest = path;
      shortestDistance = distance;
    }
  }
  return modPositive(interpolate(shortest[0], shortest[1], fraction), 360.0);
}

/**
 * Render a value with at most `MAX_PRECISION` decimal places.
 *
 * @param {number} value
 * @returns {string}
 */
export function maxPrecision(value) {
  return numbers.maxPrecision(MAX_PRECISION, value);
}
