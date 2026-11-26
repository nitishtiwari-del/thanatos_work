// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { fmax, fmin } from './number.js';

/**
 * Like `%`, but always positive.
 *
 * @param {number} x
 * @param {number} y
 * @returns {number}
 */
export function modPositive(x, y) {
  return ((x % y) + y) % y;
}

/**
 * Trim a number such that it fits into the range [lower, upper].
 *
 * @param {number} lower
 * @param {number} upper
 * @param {number} x
 * @returns {number}
 */
export function clamp(lower, upper, x) {
  return fmax(fmin(upper, x), lower);
}

/** A number that is clamped to the range [0, 1]. */
export class Fraction {
  /**
   * @param {number} value
   */
  constructor(value) {
    /** @type {number} */
    this.value = clamp(0, 1, value);
  }

  /**
   * @param {number} value
   * @returns {Fraction}
   */
  static from(value) {
    return new Fraction(value);
  }
}

/**
 * Linearly interpolate between two values.
 *
 * @param {number} a
 * @param {number} b
 * @param {Fraction} fraction
 * @returns {number}
 */
export function interpolate(a, b, fraction) {
  return a + fraction.value * (b - a);
}

/**
 * Linearly interpolate between two angles, always taking the shortest path
 * along the circle.
 *
 * @param {number} a
 * @param {number} b
 * @param {Fraction} fraction
 * @returns {number}
 */
export function interpolateAngle(a, b, fraction) {
  const paths = [
    [a, b],
    [a, b + 360],
    [a + 360, b],
  ];

  // `Iterator::min_by` keeps the first element when the comparison is not
  // `Greater`, and the original falls back to `Less` for incomparable values.
  let shortest = paths[0];
  for (const candidate of paths.slice(1)) {
    const current = Math.abs(shortest[0] - shortest[1]);
    const next = Math.abs(candidate[0] - candidate[1]);
    if (next < current) {
      shortest = candidate;
    }
  }

  return modPositive(interpolate(shortest[0], shortest[1], fraction), 360);
}
